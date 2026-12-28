package raster

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// region cuts win from src into a new file, and checks that dir is unchanged.
func region(t *testing.T, src, dir string, win domain.Window) string {
	t.Helper()
	before := fileNames(t, dir)
	dst := filepath.Join(t.TempDir(), "region.webp")
	if err := testRenderer.Region(context.Background(), src, dir, win, dst); err != nil {
		t.Fatalf("Region(%+v) error: %v", win, err)
	}
	if after := fileNames(t, dir); !slices.Equal(after, before) {
		t.Errorf("files in dir = %v, want %v", after, before)
	}
	return dst
}

func checkSize(t *testing.T, path string, width, height int) {
	t.Helper()
	if info := pictureInfo(t, path); info.Width != width || info.Height != height {
		t.Errorf("size = %d x %d, want %d x %d", info.Width, info.Height, width, height)
	}
}

// rawPixels returns every value of a picture.
func rawPixels(t *testing.T, path string) []byte {
	t.Helper()
	raw := filepath.Join(t.TempDir(), "pixels.raw")
	gdaltest.Run(t, "gdal_translate", "-q", "-of", "ENVI", path, raw)
	data, err := os.ReadFile(raw)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func checkDisplay(t *testing.T, dir, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(dir, "display.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("display.json = %s, want %s", got, want)
	}
}

// blockColour returns the average colour of the 9 x 9 pixels around (x, y).
func blockColour(t *testing.T, path string, x, y int) []int {
	t.Helper()
	one := filepath.Join(t.TempDir(), "one.tif")
	gdaltest.Run(t, "gdal_translate", "-q", "-srcwin", strconv.Itoa(x-4), strconv.Itoa(y-4), "9", "9",
		"-outsize", "1", "1", "-r", "average", path, one)
	return pixel(t, one, 0, 0)
}

// closeToPreview compares places in the region of win with the same places in a
// preview that has the size of the image. WebP loses a little, mostly in single
// pixels, so the average of a small block is compared. WebP also leaves out the
// alpha band when every pixel is opaque, so only red, green and blue are
// compared, in blocks that are opaque.
func closeToPreview(t *testing.T, got, preview string, win domain.Window) {
	t.Helper()
	const allowed = 10
	for _, fx := range []int{1, 2, 3} {
		for _, fy := range []int{1, 2, 3} {
			x, y := win.Width*fx/4, win.Height*fy/4
			p, q := blockColour(t, got, x, y), blockColour(t, preview, win.X+x, win.Y+y)
			if len(p) < 3 || len(q) < 3 || (len(q) == 4 && q[3] != 255) {
				t.Fatalf("block (%d,%d) = %v, preview %v", x, y, p, q)
			}
			for i := range 3 {
				if d := p[i] - q[i]; d < -allowed || d > allowed {
					t.Errorf("block (%d,%d) = %v, preview %v", x, y, p, q)
					break
				}
			}
		}
	}
}

func TestRegion(t *testing.T) {
	src := testdata("multispectral_4band.tif")
	_, dir := render(t, src)
	preview := filepath.Join(dir, "preview.webp")

	t.Run("whole image has the pixels of the preview", func(t *testing.T) {
		got := region(t, src, dir, domain.Window{X: 0, Y: 0, Width: 480, Height: 480})
		checkSize(t, got, 480, 480)
		if !bytes.Equal(rawPixels(t, got), rawPixels(t, preview)) {
			t.Error("the pixels differ from preview.webp")
		}
	})

	t.Run("part of the image", func(t *testing.T) {
		win := domain.Window{X: 100, Y: 50, Width: 200, Height: 120}
		got := region(t, src, dir, win)
		checkSize(t, got, 200, 120)
		closeToPreview(t, got, preview, win)
	})

	t.Run("empty corner", func(t *testing.T) {
		got := region(t, src, dir, domain.Window{X: 0, Y: 0, Width: 40, Height: 40})
		checkSize(t, got, 40, 40)
		if p := pixel(t, got, 2, 2); len(p) != 4 || p[3] != 0 {
			t.Errorf("pixel (2,2) = %v, want alpha 0", p)
		}
	})

	t.Run("cancelled request", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := testRenderer.Region(ctx, src, dir, domain.Window{X: 0, Y: 0, Width: 40, Height: 40}, filepath.Join(t.TempDir(), "r.webp"))
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Region() error = %v, want context.Canceled", err)
		}
	})

	t.Run("no display.json", func(t *testing.T) {
		err := testRenderer.Region(context.Background(), src, t.TempDir(), domain.Window{X: 0, Y: 0, Width: 40, Height: 40},
			filepath.Join(t.TempDir(), "r.webp"))
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Region() error = %v, want os.ErrNotExist", err)
		}
	})
}

func TestRegionSpecialFiles(t *testing.T) {
	t.Run("8-bit", func(t *testing.T) {
		src := testdata("scene_c_utm.tif")
		_, dir := render(t, src)
		checkDisplay(t, dir, `{"bands":[1,2,3],"scale":[null,null,null]}`)
		win := domain.Window{X: 50, Y: 60, Width: 100, Height: 80}
		got := region(t, src, dir, win)
		checkSize(t, got, 100, 80)
		closeToPreview(t, got, filepath.Join(dir, "preview.webp"), win)
	})

	t.Run("one band", func(t *testing.T) {
		src := translate(t, "scene_c_utm.tif", "-b", "1")
		_, dir := render(t, src)
		got := region(t, src, dir, domain.Window{X: 100, Y: 100, Width: 200, Height: 200})
		for _, at := range [][2]int{{50, 50}, {100, 100}, {150, 150}} {
			p := pixel(t, got, at[0], at[1])
			if len(p) < 3 || slices.Max(p[:3])-slices.Min(p[:3]) > 3 {
				t.Errorf("pixel %v = %v, want red, green and blue nearly equal", at, p)
			}
		}
	})

	t.Run("no band is stretched", func(t *testing.T) {
		src := translate(t, "scene_c_utm.tif", "-ot", "UInt16", "-scale", "0", "255", "0", "0", "-a_nodata", "0")
		_, dir := render(t, src)
		checkDisplay(t, dir, `{"bands":[1,2,3],"scale":[null,null,null]}`)
		checkSize(t, region(t, src, dir, domain.Window{X: 0, Y: 0, Width: 40, Height: 40}), 40, 40)
	})

	t.Run("longest side over 2048", func(t *testing.T) {
		src := translate(t, "scene_c_utm.tif", "-outsize", "3000", "1000")
		_, dir := render(t, src)
		checkSize(t, region(t, src, dir, domain.Window{X: 0, Y: 0, Width: 3000, Height: 1000}), 2048, 683)
	})
}
