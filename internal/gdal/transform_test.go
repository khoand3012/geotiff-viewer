package gdal_test

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

func TestTransformArgs(t *testing.T) {
	tests := []struct {
		name string
		in   gdal.Input
		o    gdal.TransformOptions
		want string
	}{
		{"zero", gdal.Input{Path: "src"}, gdal.TransformOptions{}, "-output_xy src"},
		{"CRS", gdal.Input{Path: "src"}, gdal.TransformOptions{To: gdal.WebMercator}, "-t_srs EPSG:3857 -output_xy src"},
		{"control points", gdal.Input{Path: "src"}, gdal.TransformOptions{ControlPoints: true}, "-output_xy -tps src"},
		// gdaltransform has no option for the driver.
		{"TIFF only", gdal.Input{Path: "src", TIFFOnly: true}, gdal.TransformOptions{}, "-output_xy src"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := record(t, func(ctx context.Context, client gdal.Client) error {
				_, err := client.Transform(ctx, tt.in, nil, tt.o)
				return err
			})
			checkArgs(t, c, "gdaltransform", tt.want)
		})
	}
}

// The text of the points is that of "%g": the shortest form that keeps all digits.
func TestTransformStdin(t *testing.T) {
	c := record(t, func(ctx context.Context, client gdal.Client) error {
		points := []gdal.Point{{X: 200.5, Y: 199.5}, {X: 1234567.5, Y: 200}}
		_, err := client.Transform(ctx, gdal.Input{Path: "src"}, points, gdal.TransformOptions{})
		return err
	})
	if want := "200.5 199.5\n1.2345675e+06 200\n"; c.Stdin != want {
		t.Errorf("stdin = %q, want %q", c.Stdin, want)
	}
}

func TestTransform(t *testing.T) {
	src := filepath.Join(t.TempDir(), "world.tif")
	// The top rows are north of latitude 90, so GDAL cannot convert them.
	gdaltest.Run(t, "gdal_translate", "-q", "-a_srs", "EPSG:4326", "-a_ullr", "-180", "100", "180", "-100",
		testdata("scene_a_no_crs.tif"), src)
	client := gdal.Client{Timeout: time.Minute}
	in := gdal.Input{Path: src, Upload: true}
	o := gdal.TransformOptions{To: gdal.WebMercator}

	got, err := client.Transform(context.Background(), in, []gdal.Point{{X: 200, Y: 200}, {X: 400, Y: 200}}, o)
	if err != nil {
		t.Fatalf("Transform() error: %v", err)
	}
	if len(got) != 2 || math.Abs(got[0].X) > 1 || math.Abs(got[0].Y) > 1 ||
		math.Abs(got[1].X-20037508.34) > 1 || math.Abs(got[1].Y) > 1 {
		t.Errorf("Transform() = %v", got)
	}

	got, err = client.Transform(context.Background(), in, []gdal.Point{{X: 200, Y: 200}, {X: 200, Y: 0}}, o)
	if !errors.Is(err, gdal.ErrNotConverted) || errors.Is(err, gdal.ErrFailed) || got != nil {
		t.Errorf("Transform() = %v, %v, want ErrNotConverted", got, err)
	}
}

func TestParsePoints(t *testing.T) {
	got, err := gdal.ParsePoints("1 2\n3.5e+06 -4\n", 2)
	if err != nil || len(got) != 2 || got[0] != (gdal.Point{X: 1, Y: 2}) || got[1] != (gdal.Point{X: 3.5e6, Y: -4}) {
		t.Errorf("ParsePoints() = %v, %v", got, err)
	}
	for _, text := range []string{"", "1 2\n", "1 2\n3 nan\n", "1 2\ninf 4\n", "-inf 2\n3 4\n",
		"1 2\ntransformation failed.\n", "1 2 3 4 5\n"} {
		if _, err := gdal.ParsePoints(text, 2); !errors.Is(err, gdal.ErrNotConverted) {
			t.Errorf("ParsePoints(%q) error = %v, want ErrNotConverted", text, err)
		}
	}
}

func TestTransformInverseArgs(t *testing.T) {
	c := record(t, func(ctx context.Context, client gdal.Client) error {
		_, err := client.Transform(ctx, gdal.Input{Path: "src"}, nil,
			gdal.TransformOptions{To: gdal.WebMercator, Inverse: true})
		return err
	})
	checkArgs(t, c, "gdaltransform", "-i -t_srs EPSG:3857 -output_xy src")
}
