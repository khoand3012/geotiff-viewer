package raster

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// lateCommand returns a Renderer whose command number n starts after its time
// limit, so that this command alone takes too long. n = 0 makes no command
// late. count is the number of commands that started.
func lateCommand(n int) (r Renderer, count *int) {
	const limit = 5 * time.Second
	count = new(int)
	return Renderer{Timeout: limit, trace: func(gdal.Command) {
		if *count++; *count == n {
			time.Sleep(limit + 100*time.Millisecond)
		}
	}}, count
}

// checkKinds checks that err is want, and no other error of domain. A nil want
// means an error that is none of them.
func checkKinds(t *testing.T, err, want error) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want an error")
	}
	for _, kind := range []error{domain.ErrTimeout, domain.ErrNotTIFF, domain.ErrUnreadable, domain.ErrComplex} {
		if errors.Is(err, kind) != (kind == want) {
			t.Errorf("error = %v; errors.Is(err, %q) = %v", err, kind, kind != want)
		}
	}
}

// The API tells the user that GDAL took too long, whichever command it was.
func TestTimeLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// 16-bit values, for the command that measures the brightness. The whole
	// world, for the commands of the check for 180 degrees.
	wide := translate(t, "scene_a_no_crs.tif", "-ot", "UInt16", "-outsize", "401", "399",
		"-a_srs", "EPSG:4326", "-a_ullr", "-180", "90", "180", "-90")
	table := classMap(t)
	info, err := testRenderer.Inspect(ctx, wide)
	if err != nil {
		t.Fatal(err)
	}
	// rendered makes a new folder of an image.
	rendered := func(t *testing.T, src string) (dir, original string) {
		t.Helper()
		_, dir = render(t, src)
		original = filepath.Join(dir, "original.tif")
		copyFile(t, src, original)
		return dir, original
	}

	tests := []struct {
		name     string
		commands int
		run      func(t *testing.T, r Renderer) error
	}{
		{"Inspect", 1, func(t *testing.T, r Renderer) error {
			_, err := r.Inspect(ctx, wide)
			return err
		}},
		{"Render", 4, func(t *testing.T, r Renderer) error {
			_, err := r.Render(ctx, wide, info, t.TempDir())
			return err
		}},
		{"PrepareMap", 8, func(t *testing.T, r Renderer) error {
			dir, original := rendered(t, wide)
			before := fileNames(t, dir)
			p, err := r.PrepareMap(ctx, original, dir)
			// A time limit is not saved as the answer.
			if after := fileNames(t, dir); err != nil && !slices.Equal(after, before) {
				t.Errorf("PrepareMap() = %+v, files in dir = %v, want %v", p, after, before)
			}
			return err
		}},
		{"Region", 2, func(t *testing.T, r Renderer) error {
			dir, original := rendered(t, table)
			return r.Region(ctx, original, dir, domain.Window{Width: 100, Height: 100},
				filepath.Join(t.TempDir(), "region.webp"))
		}},
		{"Tile", 1, func(t *testing.T, r Renderer) error {
			p, dir := place(t, wide)
			return r.Tile(ctx, dir, p, p.MinZoom, 0, 0, filepath.Join(t.TempDir(), "tile.webp"))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r, count := lateCommand(0)
			if err := tt.run(t, r); err != nil {
				t.Fatalf("error without a late command: %v", err)
			}
			if *count != tt.commands {
				t.Fatalf("%d commands, want %d", *count, tt.commands)
			}
			for n := 1; n <= tt.commands; n++ {
				t.Run(fmt.Sprintf("command %d", n), func(t *testing.T) {
					t.Parallel()
					r, count := lateCommand(n)
					checkKinds(t, tt.run(t, r), domain.ErrTimeout)
					// On a busy computer an earlier command can pass its limit,
					// and then command n never ran.
					if *count != n {
						t.Errorf("stopped at command %d, want %d", *count, n)
					}
				})
			}
		})
	}
}

// A tool that is not there is a fault of the server, not of the file.
func TestMissingTool(t *testing.T) {
	src := testdata("scene_c_utm.tif")
	_, dir := render(t, src)
	before := fileNames(t, dir)
	t.Setenv("PATH", t.TempDir())

	t.Run("Inspect", func(t *testing.T) {
		_, err := testRenderer.Inspect(context.Background(), src)
		checkKinds(t, err, nil)
	})
	t.Run("PrepareMap", func(t *testing.T) {
		_, err := testRenderer.PrepareMap(context.Background(), src, dir)
		checkKinds(t, err, nil)
		if after := fileNames(t, dir); !slices.Equal(after, before) {
			t.Errorf("files in dir = %v, want %v", after, before)
		}
	})
}

// The text is for the log: it must not name a command of another package.
func TestGridWithoutGeoTransform(t *testing.T) {
	_, _, err := testRenderer.gridExtent(context.Background(), testdata("scene_a_no_crs.tif"))
	const want = "the warped VRT has no geotransform"
	if err == nil || err.Error() != want {
		t.Errorf("gridExtent() error = %v, want %q", err, want)
	}
}
