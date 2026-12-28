package gdaltest_test

import (
	"math"
	"path/filepath"
	"testing"

	"geotiff-viewer/internal/gdal/gdaltest"
)

func TestHelpers(t *testing.T) {
	src := filepath.Join(t.TempDir(), "placed.tif")
	gdaltest.Run(t, "gdal_translate", "-q", "-a_srs", "EPSG:4326", "-a_ullr", "0", "1", "1", "0",
		filepath.Join("..", "..", "..", "testdata", "scene_a_no_crs.tif"), src)
	if size := gdaltest.Info(t, src).Size; size.Width != 400 || size.Height != 400 {
		t.Errorf("Info() size = %v", size)
	}
	// Pixel 0, 400 is at longitude 0, latitude 0.
	if x, y := gdaltest.Transform(t, 0, 400, src); math.Abs(x) > 1e-6 || math.Abs(y) > 1e-6 {
		t.Errorf("Transform() = %v, %v", x, y)
	}
}
