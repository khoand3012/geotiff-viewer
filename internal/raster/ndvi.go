package raster

import (
	"context"
	"encoding/json"
	"errors"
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

// NDVI calculates the numbers of the pixels of the TIFF file at src that have
// their centre inside o. red and nir are bands of the file, NDVIChoice must say
// that NDVI is available, and o must pass Check.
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
	gt := meta.GeoTransform
	x0, x1 := gt[0]+float64(window.X)*gt[1], gt[0]+float64(window.X+window.Width)*gt[1]
	y0, y1 := gt[3]+float64(window.Y)*gt[5], gt[3]+float64(window.Y+window.Height)*gt[5]
	inside := filepath.Join(tmp, "inside.tif")
	err = r.gdal().Warp(ctx, gdal.Input{Path: cut}, inside, gdal.WarpOptions{
		Format: gdal.GTiff, Cutline: outline, Alpha: true, Resampling: gdal.Nearest,
		Extent: &[4]float64{math.Min(x0, x1), math.Min(y0, y1), math.Max(x0, x1), math.Max(y0, y1)},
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
	return domain.NDVI(band(0), band(1), band(2), band(3), band(4)), nil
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
