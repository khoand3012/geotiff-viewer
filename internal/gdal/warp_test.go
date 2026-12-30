package gdal_test

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

func TestWarpArgs(t *testing.T) {
	own := gdal.Input{Path: "src"}
	tests := []struct {
		name string
		in   gdal.Input
		o    gdal.WarpOptions
		want string
	}{
		{"zero", own, gdal.WarpOptions{}, "-q src dst"},
		{"TIFF only", gdal.Input{Path: "src", TIFFOnly: true}, gdal.WarpOptions{}, "-q -if GTiff src dst"},
		{"format", own, gdal.WarpOptions{Format: gdal.WebP}, "-q -of WEBP src dst"},
		{"CRS", own, gdal.WarpOptions{To: gdal.WebMercator}, "-q -t_srs EPSG:3857 src dst"},
		{"control points", own, gdal.WarpOptions{ControlPoints: true}, "-q -tps src dst"},
		{"extent", own, gdal.WarpOptions{Extent: &[4]float64{13469885.998470329, 1665868.594447132, -1234567.5, 0}},
			"-q -te 1.3469885998470329e+07 1.665868594447132e+06 -1.2345675e+06 0 src dst"},
		{"size", own, gdal.WarpOptions{Size: &gdal.Size{Width: 512, Height: 256}}, "-q -ts 512 256 src dst"},
		{"alpha", own, gdal.WarpOptions{Alpha: true}, "-q -dstalpha src dst"},
		{"resampling", own, gdal.WarpOptions{Resampling: gdal.Nearest}, "-q -r near src dst"},
		{"quality", own, gdal.WarpOptions{Quality: 80}, "-q -co QUALITY=80 src dst"},
		{"best only", own, gdal.WarpOptions{BestOnly: true},
			"-q -to ONLY_BEST=YES -to ALLOW_BALLPARK=NO src dst"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := record(t, func(ctx context.Context, client gdal.Client) error {
				return client.Warp(ctx, tt.in, "dst", tt.o)
			})
			checkArgs(t, c, "gdalwarp", tt.want)
		})
	}
}

func TestWarpVRTArgs(t *testing.T) {
	c := record(t, func(ctx context.Context, client gdal.Client) error {
		// WarpVRT sets the format itself.
		_, err := client.WarpVRT(ctx, gdal.Input{Path: "src"}, gdal.WarpOptions{Format: gdal.WebP})
		return err
	})
	checkArgs(t, c, "gdalwarp", "-q -of VRT src /vsistdout/")
}

func TestWarp(t *testing.T) {
	client := gdal.Client{Timeout: time.Minute}
	src := filepath.Join(t.TempDir(), "placed.tif")
	gdaltest.Run(t, "gdal_translate", "-q", "-a_srs", "EPSG:4326", "-a_ullr", "120", "15", "121", "14",
		testdata("scene_a_no_crs.tif"), src)
	in := gdal.Input{Path: src, Upload: true}

	vrt, err := client.WarpVRT(context.Background(), in, gdal.WarpOptions{To: gdal.WebMercator})
	if err != nil {
		t.Fatalf("WarpVRT() error: %v", err)
	}
	if !bytes.HasPrefix(vrt, []byte("<VRTDataset")) {
		t.Errorf("WarpVRT() = %.60q", vrt)
	}

	dst := filepath.Join(t.TempDir(), "out.tif")
	err = client.Warp(context.Background(), in, dst, gdal.WarpOptions{Format: gdal.GTiff, To: gdal.WebMercator,
		Size: &gdal.Size{Width: 64, Height: 64}, Alpha: true})
	if err != nil {
		t.Fatalf("Warp() error: %v", err)
	}
	if got := gdaltest.Info(t, dst); got.Size != (gdal.Size{Width: 64, Height: 64}) || len(got.Bands) != 4 {
		t.Errorf("size %v, %d bands", got.Size, len(got.Bands))
	}
}

func TestWarpCutlineArgs(t *testing.T) {
	c := record(t, func(ctx context.Context, client gdal.Client) error {
		return client.Warp(ctx, gdal.Input{Path: "a.tif"}, "b.tif",
			gdal.WarpOptions{Cutline: "o.geojson", Alpha: true})
	})
	checkArgs(t, c, "gdalwarp", "-q -cutline o.geojson -dstalpha a.tif b.tif")
}
