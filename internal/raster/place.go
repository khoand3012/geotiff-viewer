package raster

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// The folder of PrepareMap, inside the folder of the image, and its files.
const (
	mapFolder = "map"
	mapFile   = "map.json"
	baseFile  = "base.vrt"
)

// mapVersion goes up when an answer of an older version is no longer right.
const mapVersion = 2

// mapRecord is the content of map.json.
type mapRecord struct {
	Version int `json:"version"`
	mapPlacement
}

// mapPlacement has the fields of domain.Placement.
type mapPlacement struct {
	Placed      bool       `json:"placed"`
	Reason      string     `json:"reason,omitempty"`
	CRS         string     `json:"crs,omitempty"`
	Source      string     `json:"source,omitempty"`
	Approximate bool       `json:"approximate,omitempty"`
	Extent      [4]float64 `json:"extent"` // west, south, east, north, cut at the world
	MinZoom     int        `json:"min_zoom"`
	MaxZoom     int        `json:"max_zoom"`
	Resolution  float64    `json:"resolution"` // metres on the map for one image pixel
	Levels      int        `json:"levels"`     // number of level-K.vrt files
}

// outdated reports whether an older version did not place an image that is
// placed now.
func (m mapRecord) outdated() bool {
	if m.Version >= mapVersion || m.Placed {
		return false
	}
	switch m.Reason {
	case domain.ReasonNoCRS, domain.ReasonLocalCRS, domain.ReasonNoPosition:
		return true
	}
	return false
}

// PrepareMap makes the folder "map" in dir and returns its map.json. When the
// folder is there, it only reads map.json, unless that is outdated. dir must
// hold the files of Render. An image that cannot be placed is not an error.
func (r Renderer) PrepareMap(ctx context.Context, src, dir string) (_ domain.Placement, err error) {
	defer func() { err = domainError(err) }()
	mapDir := filepath.Join(dir, mapFolder)
	data, err := os.ReadFile(filepath.Join(mapDir, mapFile))
	if err == nil {
		var p mapRecord
		if err := json.Unmarshal(data, &p); err != nil {
			return domain.Placement{}, fmt.Errorf("read %s: %w", mapFile, err)
		}
		if !p.outdated() {
			return domain.Placement(p.mapPlacement), nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return domain.Placement{}, err
	}

	meta, info, err := r.inspect(ctx, src)
	if err != nil {
		return domain.Placement{}, err
	}

	// The work is done in tmp, so that a failure leaves nothing behind.
	tmp, err := os.MkdirTemp(dir, "map-*")
	if err != nil {
		return domain.Placement{}, err
	}
	defer os.RemoveAll(tmp)

	how := placingOf(meta, info)
	p, err := r.position(ctx, src, tmp, info, how)
	if err != nil {
		return domain.Placement{}, err
	}
	if p.Placed {
		p.Levels, err = r.writeVRTs(ctx, src, dir, tmp, info, how)
		if err != nil {
			return domain.Placement{}, err
		}
	}

	data, err = json.Marshal(mapRecord{mapVersion, mapPlacement(p)})
	if err != nil {
		return domain.Placement{}, err
	}
	if err := os.WriteFile(filepath.Join(tmp, mapFile), data, 0o644); err != nil {
		return domain.Placement{}, err
	}
	// An outdated folder has only map.json. It stays until the new one is complete.
	if err := os.RemoveAll(mapDir); err != nil {
		return domain.Placement{}, err
	}
	if err := os.Rename(tmp, mapDir); err != nil {
		return domain.Placement{}, err
	}
	return p, nil
}

// placing says how to put an image on the map.
type placing struct {
	source  string      // as domain.Info.Source; empty: the image cannot be placed
	crs     gdal.CRS    // given to the image; empty: it keeps its own
	corners *[4]float64 // given to the image; nil: it keeps its position
}

// placingOf places an image without a position as QGIS does: its numbers are
// metres on the map, or, when it has a CRS, its pixel numbers are coordinates of
// that CRS. So the image has a source and also keeps its reason. With a CRS in
// degrees, pixel numbers give a shape without meaning, so there is no source.
func placingOf(meta gdal.Info, info domain.Info) placing {
	how := placing{source: info.Source}
	switch info.Reason {
	case domain.ReasonNoCRS, domain.ReasonLocalCRS:
		how.crs = gdal.WebMercator
	case domain.ReasonNoPosition:
		// The CRS of the control points counts when the file has no other.
		if inDegrees(cmp.Or(meta.WKT, meta.ControlWKT)) {
			return how
		}
	default:
		return how
	}
	switch {
	case meta.GeoTransform != nil:
		how.source = domain.SourceGeotransform
	case meta.ControlPoints > 0:
		how.source = domain.SourceControlPoints
	default:
		how.source = domain.SourceGeotransform
		// From 0,0 to the east and south, one for each pixel.
		how.corners = &[4]float64{0, 0, float64(meta.Size.Width), -float64(meta.Size.Height)}
	}
	return how
}

// changes reports whether the image gets another CRS or position.
func (p placing) changes() bool { return p.crs != "" || p.corners != nil }

// assign adds the CRS and the position of p to the options of a new file.
func (p placing) assign(o gdal.TranslateOptions) gdal.TranslateOptions {
	o.AssignCRS, o.Corners = p.crs, p.corners
	return o
}

// setPoints gives the control points in a VRT of the image the CRS of p, which
// assign cannot do. A VRT of an image without control points does not change.
func (p placing) setPoints(vrt string) error {
	if p.crs == "" || p.source != domain.SourceControlPoints {
		return nil
	}
	return gdal.SetVRTGCPProjection(vrt, p.crs)
}

// position finds where the image is on the map, or why it cannot be placed. It
// writes temporary files in tmp and removes them. Levels is not set.
func (r Renderer) position(ctx context.Context, src, tmp string, info domain.Info, how placing) (_ domain.Placement, err error) {
	if how.source == "" {
		return domain.Placement{Reason: info.Reason}, nil
	}

	in := upload(src)
	if how.changes() {
		placed := filepath.Join(tmp, "placed.vrt")
		defer os.Remove(placed)
		err := r.gdal().Translate(ctx, in, placed, how.assign(gdal.TranslateOptions{Format: gdal.VRT}))
		if err != nil {
			return domain.Placement{}, err
		}
		if err := how.setPoints(placed); err != nil {
			return domain.Placement{}, err
		}
		in = gdal.Input{Path: placed, Upload: true}
	}
	// An image that QGIS would place keeps its first reason when it cannot be
	// placed: "Crosses the 180° line", for example, would confuse the user.
	notPlaced := func(reason string) (domain.Placement, error) {
		if info.Reason != "" {
			reason = info.Reason
		}
		return domain.Placement{Reason: reason}, nil
	}
	options := gdal.WarpOptions{To: gdal.WebMercator, ControlPoints: how.source == domain.SourceControlPoints}
	// The VRT comes back to us and we write it, so a full disk is never the
	// reason that the tool fails.
	vrt, err := r.gdal().WarpVRT(ctx, in, options)
	if errors.Is(err, gdal.ErrFailed) {
		return notPlaced(domain.ReasonNotConvertible)
	}
	if err != nil {
		return domain.Placement{}, err
	}
	grid := filepath.Join(tmp, "grid.vrt")
	defer os.Remove(grid)
	if err := os.WriteFile(grid, vrt, 0o600); err != nil {
		return domain.Placement{}, err
	}
	extent, resolution, err := r.gridExtent(ctx, grid)
	if err != nil {
		return domain.Placement{}, err
	}

	west, south, east, north := extent[0], extent[1], extent[2], extent[3]
	// The numbers of an image without a real position can also be beyond the east
	// or west edge. A real position is converted into the world.
	beside := info.Reason != "" && (west >= domain.WorldHalf || east <= -domain.WorldHalf)
	if south >= domain.WorldHalf || north <= -domain.WorldHalf || beside {
		return notPlaced(domain.ReasonOutsideMap)
	}
	if east-west >= 0.25*2*domain.WorldHalf {
		pixel, ok, err := r.centrePixelWidth(ctx, in, info, options.ControlPoints)
		if err != nil {
			return domain.Placement{}, err
		}
		if !ok || resolution > 4*pixel {
			return notPlaced(domain.ReasonCrosses180)
		}
	}
	for i, v := range extent {
		extent[i] = math.Max(-domain.WorldHalf, math.Min(domain.WorldHalf, v))
	}

	p := domain.Placement{Placed: true, Reason: info.Reason, Source: how.source, Extent: extent, Resolution: resolution}
	if info.CRS != nil {
		p.CRS = *info.CRS
	}
	p.MinZoom, p.MaxZoom = domain.ZoomRange(extent, resolution)

	// The same command, without the less exact methods.
	options.BestOnly = true
	if _, err := r.gdal().WarpVRT(ctx, in, options); err != nil {
		if !errors.Is(err, gdal.ErrFailed) {
			return domain.Placement{}, err
		}
		p.Approximate = true
	}
	return p, nil
}

// gridExtent reads the extent and the pixel width of a warped VRT, which has
// north at the top.
func (r Renderer) gridExtent(ctx context.Context, grid string) (extent [4]float64, resolution float64, err error) {
	info, err := r.gdal().Info(ctx, gdal.Input{Path: grid, Upload: true})
	if err != nil {
		return extent, 0, err
	}
	gt := info.GeoTransform
	if gt == nil {
		return extent, 0, errors.New("the warped VRT has no geotransform")
	}
	width, height := float64(info.Size.Width), float64(info.Size.Height)
	extent = [4]float64{gt[0], gt[3] + gt[5]*height, gt[0] + gt[1]*width, gt[3]}
	return extent, gt[1], nil
}

// centrePixelWidth is the distance on the map between the image centre and the
// point one pixel to its right. ok is false when GDAL cannot convert them.
func (r Renderer) centrePixelWidth(ctx context.Context, in gdal.Input, info domain.Info, controlPoints bool) (width float64, ok bool, err error) {
	x, y := float64(info.Width)/2, float64(info.Height)/2
	ends, err := r.gdal().Transform(ctx, in, []gdal.Point{{X: x, Y: y}, {X: x + 1, Y: y}},
		gdal.TransformOptions{To: gdal.WebMercator, ControlPoints: controlPoints})
	if errors.Is(err, gdal.ErrNotConverted) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	// The short way around the world: the two points can be on two sides of the
	// 180 degree line, at the two edges of the map.
	return math.Hypot(math.Remainder(ends[1].X-ends[0].X, 2*domain.WorldHalf), ends[1].Y-ends[0].Y), true, nil
}

// writeVRTs writes the level files and base.vrt in tmp, which becomes the map
// folder. It returns the number of levels. Each level and base.vrt have the
// position of how.
func (r Renderer) writeVRTs(ctx context.Context, src, dir, tmp string, info domain.Info, how placing) (int, error) {
	data, err := os.ReadFile(filepath.Join(dir, displayFile))
	if err != nil {
		return 0, err
	}
	var d display
	if err := json.Unmarshal(data, &d); err != nil {
		return 0, fmt.Errorf("read %s: %w", displayFile, err)
	}

	// The paths from the map folder, so that the data folder can be moved.
	mapDir := filepath.Join(dir, mapFolder)
	original, err := relativePath(mapDir, src)
	if err != nil {
		return 0, err
	}
	preview := filepath.Join(dir, domain.PreviewFile)
	fromMap, err := relativePath(mapDir, preview)
	if err != nil {
		return 0, err
	}

	levels, err := r.writeLevels(ctx, tmp, info, how,
		func(k int, size *gdal.Size) (gdal.Input, string, gdal.TranslateOptions, error) {
			if !d.Palette {
				options := gdal.TranslateOptions{Bands: pictureBands(d.Bands), Scale: ranges(d.Scale), Size: size}
				return upload(src), original, options, nil
			}
			source := fmt.Sprintf("expanded-%d.vrt", k)
			from := filepath.Join(tmp, source)
			expand := expanded(gdal.VRT, d.Bands[0])
			expand.Size = size
			// The position of this file does not count: the level file gets its own.
			if err := r.gdal().Translate(ctx, upload(src), from, expand); err != nil {
				return gdal.Input{}, "", gdal.TranslateOptions{}, err
			}
			if err := gdal.SetVRTSource(from, original); err != nil {
				return gdal.Input{}, "", gdal.TranslateOptions{}, err
			}
			options := gdal.TranslateOptions{Bands: pictureBands(expandedBands)}
			return gdal.Input{Path: from, Upload: true}, source, options, nil
		}, nil)
	if err != nil {
		return 0, err
	}
	return levels, r.writeBase(ctx, src, info, how, preview, fromMap, tmp)
}

// levelInput says what the level file k is made from: the input, the path from
// the folder of the level file to what it points to, and the options.
type levelInput func(k int, size *gdal.Size) (gdal.Input, string, gdal.TranslateOptions, error)

// writeLevels writes level-K.vrt for each level in tmp and returns their number.
// Each has the position of how. then changes a written file; it can be nil.
func (r Renderer) writeLevels(ctx context.Context, tmp string, info domain.Info, how placing,
	of levelInput, then func(file string) error) (int, error) {
	levels := 0
	for k := 0; ; k++ {
		width, height := levelSide(info.Width, k), levelSide(info.Height, k)
		if k > 0 && max(width, height) <= previewSide {
			return levels, nil
		}
		var size *gdal.Size
		if k > 0 {
			size = &gdal.Size{Width: width, Height: height}
		}
		level := filepath.Join(tmp, fmt.Sprintf("level-%d.vrt", k))
		in, source, options, err := of(k, size)
		if err != nil {
			return 0, err
		}
		if err := r.writeLevel(ctx, in, level, source, how.assign(options)); err != nil {
			return 0, err
		}
		if err := how.setPoints(level); err != nil {
			return 0, err
		}
		if then != nil {
			if err := then(level); err != nil {
				return 0, err
			}
		}
		levels++
	}
}

// writeLevel writes a VRT that points to source: of picture bands and mask, or,
// when o has a data type, of the values as they are.
func (r Renderer) writeLevel(ctx context.Context, in gdal.Input, dst, source string, o gdal.TranslateOptions) error {
	o.Format, o.RemoveNoData = gdal.VRT, true
	if o.DataType == "" {
		o.DataType, o.RGBA = gdal.Byte, true
	}
	if err := r.gdal().Translate(ctx, in, dst, o); err != nil {
		return err
	}
	return gdal.SetVRTSource(dst, source)
}

// writeBase writes base.vrt in tmp: the preview with the position of src.
func (r Renderer) writeBase(ctx context.Context, src string, info domain.Info, how placing, preview, fromMap, tmp string) error {
	base := filepath.Join(tmp, baseFile)
	err := r.gdal().Translate(ctx, gdal.Input{Path: preview}, base, gdal.TranslateOptions{Format: gdal.VRT})
	if err != nil {
		return err
	}
	// GDAL adapts the position numbers to the size of the preview.
	width, height := domain.FitSize(info.Width, info.Height, previewSide)
	position := filepath.Join(tmp, "position.vrt")
	defer os.Remove(position)
	err = r.gdal().Translate(ctx, upload(src), position,
		how.assign(gdal.TranslateOptions{Format: gdal.VRT, Size: &gdal.Size{Width: width, Height: height}}))
	if err != nil {
		return err
	}
	if err := how.setPoints(position); err != nil {
		return err
	}
	if err := gdal.CopyVRTPosition(position, base); err != nil {
		return err
	}
	return gdal.SetVRTSource(base, fromMap)
}

// relativePath is the path from the folder dir to the file, with "/".
func relativePath(dir, file string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if file, err = filepath.Abs(file); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(dir, file)
	return filepath.ToSlash(rel), err
}

// levelSide is a side of level k: side / 2^k, rounded up.
func levelSide(side, k int) int {
	return (side + 1<<k - 1) >> k
}
