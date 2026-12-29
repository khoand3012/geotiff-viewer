package raster

import (
	"context"
	"fmt"
	"math"
	"path/filepath"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// Tile writes the map tile z, x, y to dst as a 512 x 512 WebP file. dir must
// hold the folder that PrepareMap made, and p is what it returned.
func (r Renderer) Tile(ctx context.Context, dir string, p domain.Placement, z, x, y int, dst string) (err error) {
	defer func() { err = domainError(err) }()
	return r.tile(ctx, filepath.Join(dir, mapFolder), p, z, x, y, dst, false)
}

// tile makes a tile from the level files and base.vrt of folder. exact keeps
// each colour as it is in those files: classes and codes must not be mixed.
func (r Renderer) tile(ctx context.Context, folder string, p domain.Placement, z, x, y int, dst string,
	exact bool) error {
	file, resampling := tileSource(p, z)
	bounds := domain.TileBounds(z, x, y)
	in := gdal.Input{Path: filepath.Join(folder, file), Upload: true}
	options := gdal.WarpOptions{
		Format: gdal.WebP, Quality: webpQuality, To: gdal.WebMercator, Extent: &bounds,
		Size: &gdal.Size{Width: domain.TileSize, Height: domain.TileSize}, Alpha: true,
		Resampling: resampling, ControlPoints: p.Source == domain.SourceControlPoints,
	}
	if exact {
		// Lossy WebP makes new colours.
		options.Resampling, options.Quality, options.Lossless = gdal.Nearest, 0, true
	}
	return r.gdal().Warp(ctx, in, dst, options)
}

// tileSource chooses the file of the map folder or of a display for the tiles of
// zoom z, and how to resample it. Level k is the largest level whose pixels are not larger
// than the pixels of the tile. When it is not made, the small preview is used.
func tileSource(p domain.Placement, z int) (file string, resampling gdal.Resampling) {
	k := max(0, int(math.Floor(math.Log2(domain.PixelWidth(z)/p.Resolution))))
	if k < p.Levels {
		return fmt.Sprintf("level-%d.vrt", k), gdal.Nearest
	}
	return baseFile, gdal.Average
}
