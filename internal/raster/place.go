package raster

import (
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

// mapRecord is the content of map.json. It has the fields of domain.Placement.
type mapRecord struct {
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

// PrepareMap makes the folder "map" in dir and returns its map.json. When the
// folder is there, it only reads map.json. dir must hold the files of Render.
// An image that cannot be placed is not an error.
func (r Renderer) PrepareMap(ctx context.Context, src, dir string) (_ domain.Placement, err error) {
	defer func() { err = domainError(err) }()
	mapDir := filepath.Join(dir, mapFolder)
	data, err := os.ReadFile(filepath.Join(mapDir, mapFile))
	if err == nil {
		var p mapRecord
		if err := json.Unmarshal(data, &p); err != nil {
			return domain.Placement{}, fmt.Errorf("read %s: %w", mapFile, err)
		}
		return domain.Placement(p), nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return domain.Placement{}, err
	}

	info, err := r.Inspect(ctx, src)
	if err != nil {
		return domain.Placement{}, err
	}

	// The work is done in tmp, so that a failure leaves nothing behind.
	tmp, err := os.MkdirTemp(dir, "map-*")
	if err != nil {
		return domain.Placement{}, err
	}
	defer os.RemoveAll(tmp)

	p, err := r.position(ctx, src, tmp, info)
	if err != nil {
		return domain.Placement{}, err
	}
	if p.Placed {
		p.Levels, err = r.writeVRTs(ctx, src, dir, tmp, info)
		if err != nil {
			return domain.Placement{}, err
		}
	}

	data, err = json.Marshal(mapRecord(p))
	if err != nil {
		return domain.Placement{}, err
	}
	if err := os.WriteFile(filepath.Join(tmp, mapFile), data, 0o644); err != nil {
		return domain.Placement{}, err
	}
	if err := os.Rename(tmp, mapDir); err != nil {
		return domain.Placement{}, err
	}
	return p, nil
}

// position finds where the image is on the map, or why it cannot be placed. It
// writes temporary files in tmp and removes them. Levels is not set.
func (r Renderer) position(ctx context.Context, src, tmp string, info domain.Info) (domain.Placement, error) {
	if info.Reason != "" {
		return domain.Placement{Reason: info.Reason}, nil
	}

	in := gdal.Input{Path: src, Upload: true}
	options := gdal.WarpOptions{To: gdal.WebMercator, ControlPoints: info.Source == domain.SourceControlPoints}
	// The VRT comes back to us and we write it, so a full disk is never the
	// reason that the tool fails.
	vrt, err := r.gdal().WarpVRT(ctx, in, options)
	if errors.Is(err, gdal.ErrFailed) {
		return domain.Placement{Reason: domain.ReasonNotConvertible}, nil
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
	if south >= domain.WorldHalf || north <= -domain.WorldHalf {
		return domain.Placement{Reason: domain.ReasonOutsideMap}, nil
	}
	if east-west >= 0.25*2*domain.WorldHalf {
		pixel, ok, err := r.centrePixelWidth(ctx, in, info, options.ControlPoints)
		if err != nil {
			return domain.Placement{}, err
		}
		if !ok || resolution > 4*pixel {
			return domain.Placement{Reason: domain.ReasonCrosses180}, nil
		}
	}
	for i, v := range extent {
		extent[i] = math.Max(-domain.WorldHalf, math.Min(domain.WorldHalf, v))
	}

	p := domain.Placement{Placed: true, Source: info.Source, Extent: extent, Resolution: resolution}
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
		return extent, 0, errors.New("read gdalinfo output: no geotransform")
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
// folder. It returns the number of levels.
func (r Renderer) writeVRTs(ctx context.Context, src, dir, tmp string, info domain.Info) (int, error) {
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

	levels := 0
	for k := 0; ; k++ {
		width, height := levelSide(info.Width, k), levelSide(info.Height, k)
		if k > 0 && max(width, height) <= previewSide {
			break
		}
		var size *gdal.Size
		if k > 0 {
			size = &gdal.Size{Width: width, Height: height}
		}

		level := filepath.Join(tmp, fmt.Sprintf("level-%d.vrt", k))
		var options gdal.TranslateOptions
		var in gdal.Input
		source := original // what level points to
		if d.Palette {
			source = fmt.Sprintf("expanded-%d.vrt", k)
			from := filepath.Join(tmp, source)
			expand := expanded(gdal.VRT, d.Bands[0])
			expand.Size = size
			if err := r.gdal().Translate(ctx, upload(src), from, expand); err != nil {
				return 0, err
			}
			if err := gdal.SetVRTSource(from, original); err != nil {
				return 0, err
			}
			options = gdal.TranslateOptions{Bands: pictureBands(expandedBands)}
			in = gdal.Input{Path: from, Upload: true}
		} else {
			options = gdal.TranslateOptions{Bands: pictureBands(d.Bands), Scale: ranges(d.Scale), Size: size}
			in = upload(src)
		}
		options.Format, options.DataType = gdal.VRT, gdal.Byte
		options.RemoveNoData, options.RGBA = true, true
		if err := r.gdal().Translate(ctx, in, level, options); err != nil {
			return 0, err
		}
		if err := gdal.SetVRTSource(level, source); err != nil {
			return 0, err
		}
		levels++
	}

	return levels, r.writeBase(ctx, src, info, preview, fromMap, tmp)
}

// writeBase writes base.vrt in tmp: the preview with the position of src.
func (r Renderer) writeBase(ctx context.Context, src string, info domain.Info, preview, fromMap, tmp string) error {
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
		gdal.TranslateOptions{Format: gdal.VRT, Size: &gdal.Size{Width: width, Height: height}})
	if err != nil {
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
