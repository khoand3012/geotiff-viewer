package raster

import (
	"context"
	"os"
	"path/filepath"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// noElevation is the value of the places without elevation in the files of a
// hillshade.
const noElevation = -99999.0

// The elevation of a tile has one more pixel on each side, so that gdaldem sees
// the neighbours of the pixels at the edges.
const (
	margin   = 1
	shadeAll = domain.TileSize + 2*margin
)

// hillshadeTile is tile for the elevation of folder under light.
func (r Renderer) hillshadeTile(ctx context.Context, folder string, p domain.Placement, light domain.Light,
	z, x, y int, dst string) error {
	// Beside dst, so that nothing is left when a command fails.
	tmp, err := os.MkdirTemp(filepath.Dir(dst), "hillshade-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	shade, err := r.shade(ctx, folder, p, light, z, x, y, tmp)
	if err != nil {
		return err
	}
	// Without the margin. gdaldem gives NoData where there is no elevation, so the
	// mask says what is transparent.
	grey := gdal.Band{Number: 1}
	return r.gdal().Translate(ctx, gdal.Input{Path: shade}, dst, gdal.TranslateOptions{
		Format: gdal.WebP, Quality: webpQuality, RemoveNoData: true, RGBA: true,
		Bands:  []gdal.Band{grey, grey, grey, {Number: 1, Mask: true}},
		Window: &gdal.Window{X: margin, Y: margin, Width: domain.TileSize, Height: domain.TileSize},
	})
}

// shade writes the light and shadow of the tile and its margin to a file in tmp.
func (r Renderer) shade(ctx context.Context, folder string, p domain.Placement, light domain.Light,
	z, x, y int, tmp string) (string, error) {
	file, resampling := tileSource(p, z)
	if resampling == gdal.Nearest {
		// Steps in the elevation would show as lines in the shadow.
		resampling = gdal.Bilinear
	}
	extent := domain.TileBounds(z, x, y)
	width := margin * domain.PixelWidth(z)
	extent = [4]float64{extent[0] - width, extent[1] - width, extent[2] + width, extent[3] + width}
	noData := noElevation
	dem := filepath.Join(tmp, "dem.tif")
	err := r.gdal().Warp(ctx, gdal.Input{Path: filepath.Join(folder, file), Upload: true}, dem, gdal.WarpOptions{
		Format: gdal.GTiff, DataType: gdal.Float32, NoData: &noData, To: gdal.WebMercator, Extent: &extent,
		Size: &gdal.Size{Width: shadeAll, Height: shadeAll}, Resampling: resampling,
		ControlPoints: p.Source == domain.SourceControlPoints,
		// An error of a part of a pixel differs between tiles, and the light and
		// shadow make it visible at the borders. It is slow with many control points.
		Exact: true,
	})
	if err != nil {
		return "", err
	}

	// Web Mercator makes distances too long, more so far from the equator. One
	// number for the whole image, so that tiles have no visible borders. An image
	// with a reason has no real place.
	factor := 1.0
	if p.Reason == "" {
		factor = domain.LatitudeFactor(p.Extent)
	}
	shade := filepath.Join(tmp, "shade.tif")
	err = r.gdal().Hillshade(ctx, gdal.Input{Path: dem}, shade, gdal.HillshadeOptions{
		Azimuth: light.Azimuth, Altitude: light.Altitude, Exaggeration: light.Exaggeration, Scale: factor,
	})
	return shade, err
}
