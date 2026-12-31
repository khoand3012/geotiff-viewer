package raster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// NDVIChoice says which bands of the TIFF file at src can give its NDVI. NDVI
// needs a real position that GDAL can convert to the map, and no rotation, so
// that an outline on the map is an area of the pixels.
func (r Renderer) NDVIChoice(ctx context.Context, src string) (_ domain.NDVIChoice, err error) {
	defer func() { err = domainError(err) }()
	meta, info, err := r.inspect(ctx, src)
	if err != nil {
		return domain.NDVIChoice{}, err
	}
	choice := domain.ChooseNDVIBands(info.Bands)
	if choice.Reason == "" && (info.Source != domain.SourceGeotransform ||
		meta.GeoTransform[2] != 0 || meta.GeoTransform[4] != 0) {
		return domain.NDVIChoice{Reason: domain.ReasonNoPosition}, nil
	}
	if choice.Reason != "" {
		return choice, nil
	}
	if beyondDateLine(meta) {
		return domain.NDVIChoice{Reason: domain.ReasonNoPosition}, nil
	}
	// As for the map: an image of another planet, for example, cannot be converted.
	_, err = r.gdal().WarpVRT(ctx, upload(src), gdal.WarpOptions{To: gdal.WebMercator})
	if errors.Is(err, gdal.ErrFailed) {
		return domain.NDVIChoice{Reason: domain.ReasonNoPosition}, nil
	}
	if err != nil {
		return domain.NDVIChoice{}, err
	}
	return choice, nil
}

// beyondDateLine says that an image in degrees, without rotation, reaches past
// -180 or 180, as one with longitudes from 0 to 360. A parcel on that part has
// other numbers than its pixels.
func beyondDateLine(meta gdal.Info) bool {
	const limit = 180 + 1e-6 // the edges of a world image can be rounded
	west := meta.GeoTransform[0]
	east := west + float64(meta.Size.Width)*meta.GeoTransform[1]
	return inDegrees(meta.WKT) && (math.Min(west, east) < -limit || math.Max(west, east) > limit)
}

// The most pixels in each side of a picture of the classes. A browser can show
// it.
const mostPictureSide = 4096

// NDVI calculates the numbers of the pixels of the TIFF file at src that have
// their centre inside o, and makes a picture of their classes. red and nir are
// bands of the file, NDVIChoice must say that NDVI is available, and o must pass
// Check.
func (r Renderer) NDVI(ctx context.Context, src string, red, nir int, o domain.Outline) (_ domain.NDVIResult, err error) {
	defer func() { err = domainError(err) }()
	var none domain.NDVIResult
	meta, info, err := r.inspect(ctx, src)
	if err != nil {
		return none, err
	}
	// The files are in the temporary folder of the system, never in the data folder.
	tmp, err := os.MkdirTemp("", "ndvi-*")
	if err != nil {
		return none, err
	}
	defer os.RemoveAll(tmp)

	window, err := r.parcelWindow(ctx, src, tmp, meta, info, o)
	if err != nil {
		return none, err
	}

	// Red, near infrared, and then their masks.
	bands := []gdal.Band{{Number: red}, {Number: nir}}
	for _, band := range []int{red, nir} {
		if alpha := alphaFor(meta.Bands, band); alpha != 0 {
			bands = append(bands, gdal.Band{Number: alpha})
		} else {
			bands = append(bands, gdal.Band{Number: band, Mask: true})
		}
	}
	cut := filepath.Join(tmp, "window.tif")
	err = r.gdal().Translate(ctx, upload(src), cut, gdal.TranslateOptions{
		Format: gdal.GTiff, DataType: gdal.Float64, Bands: bands, Window: &window,
		RemoveNoData: true, Gray: true,
	})
	if err != nil {
		return none, markFailure(err, domain.ErrUnreadable)
	}

	// The same grid again, with one more band that says what is inside.
	outline := filepath.Join(tmp, "outline.geojson")
	if err := writeOutline(outline, o); err != nil {
		return none, err
	}
	box := windowBox(meta, window)
	inside := filepath.Join(tmp, "inside.tif")
	err = r.gdal().Warp(ctx, gdal.Input{Path: cut}, inside, gdal.WarpOptions{
		Format: gdal.GTiff, Cutline: outline, Alpha: true, Resampling: gdal.Nearest,
		Extent: &box,
		Size:   &gdal.Size{Width: window.Width, Height: window.Height},
	})
	// Outline.Check accepts a gap of some nanometres, which can close in pixels.
	if errors.Is(err, gdal.ErrInvalidCutline) {
		return none, domain.ErrCrosses
	}
	if err != nil {
		return none, err
	}

	pixels := window.Width * window.Height
	values, err := r.readValues(ctx, inside, filepath.Join(tmp, "inside.raw"), 5*pixels)
	if err != nil {
		return none, err
	}
	band := func(i int) []float64 { return values[i*pixels : (i+1)*pixels] }
	skipNoData(band(0), band(2), meta.Bands[red-1])
	skipNoData(band(1), band(3), meta.Bands[nir-1])
	result, classes := domain.NDVI(band(0), band(1), band(2), band(3), band(4))
	if result.Valid > 0 {
		result.Picture, err = r.classPicture(ctx, tmp, meta, window, classes)
		if err != nil {
			return none, err
		}
	}
	return result, nil
}

// windowBox is the window as west, south, east, north in the CRS of the image.
func windowBox(meta gdal.Info, window gdal.Window) [4]float64 {
	gt := meta.GeoTransform
	x0, x1 := gt[0]+float64(window.X)*gt[1], gt[0]+float64(window.X+window.Width)*gt[1]
	y0, y1 := gt[3]+float64(window.Y)*gt[5], gt[3]+float64(window.Y+window.Height)*gt[5]
	return [4]float64{math.Min(x0, x1), math.Min(y0, y1), math.Max(x0, x1), math.Max(y0, y1)}
}

// classPicture makes a picture in EPSG:3857 of the classes of the pixels of
// window, one byte for each pixel as domain.NDVI returns them. It writes its
// files in tmp.
func (r Renderer) classPicture(ctx context.Context, tmp string, meta gdal.Info, window gdal.Window,
	classes []byte) (*domain.NDVIPicture, error) {
	// The bytes as a raw file, which the header beside it describes.
	raw := filepath.Join(tmp, "classes.raw")
	header := fmt.Sprintf("ENVI\nsamples = %d\nlines = %d\nbands = 1\nheader offset = 0\n"+
		"data type = 1\ninterleave = bsq\nbyte order = 0\n", window.Width, window.Height)
	// GDAL does not open a raw file of 1 byte. It reads no more than the header
	// says.
	content := classes
	if len(content) < 2 {
		content = []byte{classes[0], 0}
	}
	for file, content := range map[string][]byte{raw: content, filepath.Join(tmp, "classes.hdr"): []byte(header)} {
		if err := os.WriteFile(file, content, 0o600); err != nil {
			return nil, err
		}
	}

	// The values, and so the classes, have north at the top and west at the left,
	// also when the image does not: the warp to the box above turns them.
	box := windowBox(meta, window)
	placed := filepath.Join(tmp, "classes.vrt")
	err := r.gdal().Translate(ctx, gdal.Input{Path: raw}, placed, gdal.TranslateOptions{
		Format: gdal.VRT, AssignCRS: gdal.CRS(meta.WKT),
		Corners: &[4]float64{box[0], box[3], box[2], box[1]},
	})
	if err != nil {
		return nil, err
	}

	extent, size, ok, err := r.pictureGrid(ctx, placed, window.Width, window.Height)
	if err != nil || !ok {
		return nil, err
	}

	// The nearest pixel, never a mix: a mix of two classes is not a class.
	moved := filepath.Join(tmp, "picture.raw")
	err = r.gdal().Warp(ctx, gdal.Input{Path: placed}, moved, gdal.WarpOptions{
		Format: gdal.ENVI, To: gdal.WebMercator, Extent: &extent, Size: &size, Resampling: gdal.Nearest,
	})
	if err != nil {
		return nil, err
	}
	pixels, err := os.ReadFile(moved)
	if err != nil {
		return nil, err
	}
	// GDAL also writes 2 bytes for a picture of 1 pixel.
	count := size.Width * size.Height
	if len(pixels) != max(count, 2) {
		return nil, fmt.Errorf("raw picture has %d bytes, want %d", len(pixels), count)
	}
	data, err := encodeClasses(pixels[:count], size.Width, size.Height)
	if err != nil {
		return nil, err
	}
	return &domain.NDVIPicture{PNG: data, Extent: extent}, nil
}

// The most parts of an edge of a window: enough to follow a curved edge.
const edgeParts = 20

// pictureGrid is the grid on the map for the picture of the file placed, which
// has w x h pixels. ok is false when it cannot be placed in one piece: it
// crosses the 180 degree line, or GDAL cannot convert its edge.
//
// GDAL can suggest a grid too, but that one can have 0 pixels on one side,
// leaves out pixels that are not square on the map, and covers the whole world
// at the 180 degree line.
func (r Renderer) pictureGrid(ctx context.Context, placed string, w, h int) (
	extent [4]float64, size gdal.Size, ok bool, err error) {
	// Each point on the edge, in order around the window, then the points one
	// pixel beside it along its row and its column.
	var points []gdal.Point
	add := func(x, y float64) {
		beside := func(v float64, end int) float64 {
			if v+1 > float64(end) {
				return v - 1
			}
			return v + 1
		}
		points = append(points, gdal.Point{X: x, Y: y},
			gdal.Point{X: beside(x, w), Y: y}, gdal.Point{X: x, Y: beside(y, h)})
	}
	width, height := float64(w), float64(h)
	across, down := min(w, edgeParts), min(h, edgeParts)
	for i := range across {
		add(width*float64(i)/float64(across), 0)
	}
	for i := range down {
		add(width, height*float64(i)/float64(down))
	}
	for i := range across {
		add(width-width*float64(i)/float64(across), height)
	}
	for i := range down {
		add(0, height-height*float64(i)/float64(down))
	}
	onMap, err := r.gdal().Transform(ctx, gdal.Input{Path: placed}, points,
		gdal.TransformOptions{To: gdal.WebMercator})
	if errors.Is(err, gdal.ErrNotConverted) {
		return extent, size, false, nil
	}
	if err != nil {
		return extent, size, false, err
	}

	west, south := math.Inf(1), math.Inf(1)
	east, north := math.Inf(-1), math.Inf(-1)
	side := math.Inf(1) // the shortest side of a pixel of the window on the map
	for i := 0; i < len(onMap); i += 3 {
		p, next := onMap[i], onMap[(i+3)%len(onMap)]
		if math.Abs(next.X-p.X) > domain.WorldHalf {
			return extent, size, false, nil
		}
		west, east = math.Min(west, p.X), math.Max(east, p.X)
		south, north = math.Min(south, p.Y), math.Max(north, p.Y)
		for _, q := range onMap[i+1 : i+3] {
			if d := math.Hypot(q.X-p.X, q.Y-p.Y); d > 0 {
				side = math.Min(side, d)
			}
		}
	}
	extent = [4]float64{math.Max(west, -domain.WorldHalf), math.Max(south, -domain.WorldHalf),
		math.Min(east, domain.WorldHalf), math.Min(north, domain.WorldHalf)}
	if !(extent[0] < extent[2] && extent[1] < extent[3]) || math.IsInf(side, 1) {
		return extent, size, false, nil
	}
	// Rounded up, so that no pixel is larger than side. The 0.01 keeps the grid
	// of an image in EPSG:3857 as it is, despite rounding errors. Each side has
	// its own limit: the map stretches the picture over the extent, so a long
	// side does not take pixels from the other one.
	count := func(length float64) int {
		return int(math.Max(1, math.Min(mostPictureSide, math.Ceil(length/side-0.01))))
	}
	size = gdal.Size{Width: count(extent[2] - extent[0]), Height: count(extent[3] - extent[1])}
	return extent, size, true, nil
}

// encodeClasses makes a PNG with a palette from one byte for each pixel: 0 is
// transparent, 1 to 4 have the colours of the classes.
func encodeClasses(pixels []byte, width, height int) ([]byte, error) {
	palette := color.Palette{color.NRGBA{}}
	for _, hex := range domain.NDVIColors {
		c := color.NRGBA{A: 255}
		if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &c.R, &c.G, &c.B); err != nil {
			return nil, fmt.Errorf("colour %q: %w", hex, err)
		}
		palette = append(palette, c)
	}
	var out bytes.Buffer
	err := png.Encode(&out, &image.Paletted{
		Pix: pixels, Stride: width, Rect: image.Rect(0, 0, width, height), Palette: palette,
	})
	return out.Bytes(), err
}

// parcelWindow is the box of whole pixels around o. It can go past the image.
func (r Renderer) parcelWindow(ctx context.Context, src, tmp string, meta gdal.Info, info domain.Info,
	o domain.Outline) (gdal.Window, error) {
	corners := make([]gdal.Point, len(o))
	for i, p := range o {
		corners[i] = gdal.Point(p)
	}
	pixels, err := r.gdal().Transform(ctx, upload(src), corners,
		gdal.TransformOptions{To: gdal.WebMercator, Inverse: true})
	// A corner that has no place in the CRS of the image is far from it.
	if errors.Is(err, gdal.ErrNotConverted) {
		return gdal.Window{}, domain.ErrOutsideParcel
	}
	if err != nil {
		return gdal.Window{}, err
	}

	// In floats: a corner far away has numbers that no int holds.
	west, north := math.Inf(1), math.Inf(1)
	east, south := math.Inf(-1), math.Inf(-1)
	for _, p := range pixels {
		west, east = math.Min(west, p.X), math.Max(east, p.X)
		north, south = math.Min(north, p.Y), math.Max(south, p.Y)
	}
	west, north = math.Floor(west), math.Floor(north)
	east, south = math.Max(math.Ceil(east), west+1), math.Max(math.Ceil(south), north+1)
	if east <= 0 || south <= 0 || west >= float64(info.Width) || north >= float64(info.Height) {
		return gdal.Window{}, domain.ErrOutsideParcel
	}
	if (east-west)*(south-north) > domain.MostNDVIPixels {
		hectares, err := r.mostHectares(ctx, src, tmp, meta, info)
		if err != nil {
			return gdal.Window{}, err
		}
		return gdal.Window{}, domain.TooLargeError{Hectares: hectares}
	}
	return gdal.Window{X: int(west), Y: int(north), Width: int(east - west), Height: int(south - north)}, nil
}

// mostHectares is the ground area of MostNDVIPixels pixels of the image, to two
// digits, and at least 1.
func (r Renderer) mostHectares(ctx context.Context, src, tmp string, meta gdal.Info, info domain.Info) (int, error) {
	p, err := r.position(ctx, src, tmp, info, placingOf(meta, info))
	if err != nil {
		return 0, err
	}
	// The side of a pixel on the ground. It is 0 for an image that is not placed.
	side := p.Resolution * domain.LatitudeFactor(p.Extent)
	hectares := domain.MostNDVIPixels * side * side / 10_000
	if !(hectares >= 1) {
		return 1, nil
	}
	step := math.Pow(10, math.Floor(math.Log10(hectares))-1)
	return int(math.Round(math.Round(hectares/step) * step)), nil
}

// writeOutline writes o as a GeoJSON file in EPSG:3857. GDAL reads the member
// "crs" of older GeoJSON, and converts the outline to the CRS of the image.
func writeOutline(file string, o domain.Outline) error {
	ring := make([][2]float64, 0, len(o)+1)
	for _, p := range o {
		ring = append(ring, [2]float64{p.X, p.Y})
	}
	ring = append(ring, ring[0])
	data, err := json.Marshal(map[string]any{
		"type": "FeatureCollection",
		"crs":  map[string]any{"type": "name", "properties": map[string]any{"name": string(gdal.WebMercator)}},
		"features": []any{map[string]any{
			"type": "Feature", "properties": map[string]any{},
			"geometry": map[string]any{"type": "Polygon", "coordinates": [][][2]float64{ring}},
		}},
	})
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o600)
}
