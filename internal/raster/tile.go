package raster

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"strconv"

	"geotiff-viewer/internal/domain"
)

// Tile writes the map tile z, x, y to dst as a 512 x 512 WebP file. dir must
// hold the folder that PrepareMap made, and p is what it returned.
func (r Renderer) Tile(ctx context.Context, dir string, p domain.Placement, z, x, y int, dst string) error {
	file, resampling := tileSource(p, z)
	bounds := domain.TileBounds(z, x, y)
	side := strconv.Itoa(domain.TileSize)
	args := []string{"-q", "-of", "WEBP", "-co", "QUALITY=80", "-t_srs", "EPSG:3857",
		"-te", formatFloat(bounds[0]), formatFloat(bounds[1]), formatFloat(bounds[2]), formatFloat(bounds[3]),
		"-ts", side, side, "-dstalpha", "-r", resampling}
	if p.Source == domain.SourceControlPoints {
		args = append(args, "-tps")
	}
	args = append(args, filepath.Join(dir, mapFolder, file), dst)
	_, err := r.run(ctx, true, "gdalwarp", args...)
	return err
}

// tileSource chooses the file of the map folder for the tiles of zoom z, and
// how to resample it. Level k is the largest level whose pixels are not larger
// than the pixels of the tile. When it is not made, the small preview is used.
func tileSource(p domain.Placement, z int) (file, resampling string) {
	k := max(0, int(math.Floor(math.Log2(domain.PixelWidth(z)/p.Resolution))))
	if k < p.Levels {
		return fmt.Sprintf("level-%d.vrt", k), "near"
	}
	return baseFile, "average"
}
