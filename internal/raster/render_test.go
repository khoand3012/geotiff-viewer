package raster

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
)

var testRenderer = Renderer{Timeout: time.Minute}

func testdata(name string) string {
	return filepath.Join("..", "..", "testdata", name)
}

// gdal runs a GDAL tool for the test itself and returns its standard output.
func gdal(t *testing.T, tool string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command(tool, args...)
	cmd.Env = append(os.Environ(), "GDAL_PAM_ENABLED=NO")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", tool, args, err, stderr.String())
	}
	return out
}

// translate makes a new TIFF from a testdata file in a temporary folder.
func translate(t *testing.T, name string, options ...string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "made.tif")
	gdal(t, "gdal_translate", append(options, testdata(name), dst)...)
	return dst
}

// pictureInfo returns the size and bands of a WebP picture.
func pictureInfo(t *testing.T, path string) domain.Info {
	t.Helper()
	info, err := ParseInfo(gdal(t, "gdalinfo", "-json", path))
	if err != nil {
		t.Fatalf("ParseInfo(%s): %v", path, err)
	}
	return info
}

// pixel returns the value of each band at one pixel.
func pixel(t *testing.T, path string, x, y int) []int {
	t.Helper()
	out := gdal(t, "gdallocationinfo", "-valonly", path, strconv.Itoa(x), strconv.Itoa(y))
	var values []int
	for _, field := range strings.Fields(string(out)) {
		v, err := strconv.Atoi(field)
		if err != nil {
			t.Fatalf("gdallocationinfo %s: %v", path, err)
		}
		values = append(values, v)
	}
	return values
}

// fileNames returns the sorted names in a folder.
func fileNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// render inspects src and renders it into a new folder.
func render(t *testing.T, src string) (domain.Selection, string) {
	t.Helper()
	info, err := testRenderer.Inspect(context.Background(), src)
	if err != nil {
		t.Fatalf("Inspect() error: %v", err)
	}
	dir := t.TempDir()
	sel, err := testRenderer.Render(context.Background(), src, info, dir)
	if err != nil {
		t.Fatalf("Render() error: %v", err)
	}
	want := []string{"display.json", "preview.webp", "thumbnail.webp"}
	if got := fileNames(t, dir); !slices.Equal(got, want) {
		t.Errorf("files in dir = %v, want %v", got, want)
	}
	return sel, dir
}

func TestInspect(t *testing.T) {
	fake := func(content string) string {
		path := filepath.Join(t.TempDir(), "fake.tif")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()

	tests := []struct {
		name    string
		ctx     context.Context
		timeout time.Duration
		src     string
		want    error
	}{
		{"text file", context.Background(), time.Minute, fake("this is not an image"), domain.ErrNotTIFF},
		{"VRT file", context.Background(), time.Minute,
			fake(`<VRTDataset rasterXSize="1" rasterYSize="1"></VRTDataset>`), domain.ErrNotTIFF},
		{"complex data", context.Background(), time.Minute,
			translate(t, "scene_c_utm.tif", "-ot", "CInt16", "-b", "1"), domain.ErrComplex},
		{"time limit", context.Background(), time.Nanosecond, testdata("scene_c_utm.tif"), domain.ErrTimeout},
		{"cancelled request", cancelled, time.Minute, testdata("scene_c_utm.tif"), context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Renderer{Timeout: tt.timeout}.Inspect(tt.ctx, tt.src)
			if !errors.Is(err, tt.want) {
				t.Errorf("Inspect() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestRender(t *testing.T) {
	transparentCorner := func(t *testing.T, preview string) {
		if p := pixel(t, preview, 2, 2); len(p) != 4 || p[3] != 0 {
			t.Errorf("pixel (2,2) = %v, want alpha 0", p)
		}
	}
	size400 := func(t *testing.T, preview string) {
		if info := pictureInfo(t, preview); info.Width != 400 || info.Height != 400 {
			t.Errorf("preview size = %d x %d, want 400 x 400", info.Width, info.Height)
		}
	}

	tests := []struct {
		file  string
		want  domain.Selection
		check func(t *testing.T, preview string)
	}{
		{"multispectral_4band.tif", domain.Selection{Bands: [3]int{3, 2, 1}, Assumed: false}, func(t *testing.T, preview string) {
			transparentCorner(t, preview)
			if p := pixel(t, preview, 300, 240); p[2] <= p[0] {
				t.Errorf("river pixel = %v, want blue greater than red", p)
			}
		}},
		{"multispectral_4band_cog.tif", domain.Selection{Bands: [3]int{1, 2, 3}, Assumed: true}, func(t *testing.T, preview string) {
			transparentCorner(t, preview)
			if p := pixel(t, preview, 300, 240); p[0] <= p[2] {
				t.Errorf("river pixel = %v, want red greater than blue", p)
			}
		}},
		{"multispectral_bad_no_crs.tif", domain.Selection{Bands: [3]int{1, 2, 3}, Assumed: true}, func(t *testing.T, preview string) {
			if n := len(pictureInfo(t, preview).Bands); n != 3 {
				t.Errorf("preview has %d bands, want 3", n)
			}
		}},
		{"scene_a_no_crs.tif", domain.Selection{Bands: [3]int{1, 2, 3}, Assumed: false}, size400},
		{"scene_b_nodata.tif", domain.Selection{Bands: [3]int{1, 2, 3}, Assumed: false}, func(t *testing.T, preview string) {
			for _, at := range []struct{ x, y, alpha int }{{2, 2, 0}, {397, 200, 0}, {200, 200, 255}} {
				if p := pixel(t, preview, at.x, at.y); len(p) != 4 || p[3] != at.alpha {
					t.Errorf("pixel (%d,%d) = %v, want alpha %d", at.x, at.y, p, at.alpha)
				}
			}
		}},
		{"scene_c_utm.tif", domain.Selection{Bands: [3]int{1, 2, 3}, Assumed: false}, size400},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			sel, dir := render(t, testdata(tt.file))
			if sel != tt.want {
				t.Errorf("Render() = %+v, want %+v", sel, tt.want)
			}
			tt.check(t, filepath.Join(dir, "preview.webp"))
			thumb := pictureInfo(t, filepath.Join(dir, "thumbnail.webp"))
			if thumb.Width != 256 || thumb.Height != 256 {
				t.Errorf("thumbnail size = %d x %d, want 256 x 256", thumb.Width, thumb.Height)
			}
		})
	}
}

func TestRenderSpecialFiles(t *testing.T) {
	t.Run("one band", func(t *testing.T) {
		_, dir := render(t, translate(t, "scene_c_utm.tif", "-b", "1"))
		preview := filepath.Join(dir, "preview.webp")
		for _, at := range [][2]int{{50, 50}, {200, 200}, {350, 300}} {
			p := pixel(t, preview, at[0], at[1])
			if len(p) < 3 || slices.Max(p[:3])-slices.Min(p[:3]) > 3 {
				t.Errorf("pixel %v = %v, want red, green and blue nearly equal", at, p)
			}
		}
	})

	t.Run("10000 x 1 pixels", func(t *testing.T) {
		render(t, translate(t, "scene_c_utm.tif", "-b", "1", "-outsize", "10000", "1"))
	})

	t.Run("every pixel is NoData", func(t *testing.T) {
		// Scale every value to 0 and declare 0 as NoData. UInt16 also takes
		// this file through the percentile step.
		render(t, translate(t, "scene_c_utm.tif", "-ot", "UInt16", "-scale", "0", "255", "0", "0", "-a_nodata", "0"))
	})

	t.Run("stripes", func(t *testing.T) {
		// Columns repeat 0, 0, 200, 200. The thumbnail is 4 times smaller, so
		// the nearest pixel is 0 or 200 and the average is 100. PGM is a small
		// header followed by the raw bytes.
		const side = 1024
		row := bytes.Repeat([]byte{0, 0, 200, 200}, side/4)
		pgm := append([]byte("P5\n1024 1024\n255\n"), bytes.Repeat(row, side)...)
		dir := t.TempDir()
		source, src := filepath.Join(dir, "stripes.pgm"), filepath.Join(dir, "stripes.tif")
		if err := os.WriteFile(source, pgm, 0o600); err != nil {
			t.Fatal(err)
		}
		gdal(t, "gdal_translate", source, src)

		_, out := render(t, src)
		p := pixel(t, filepath.Join(out, "thumbnail.webp"), 128, 128)
		if len(p) < 3 || slices.Min(p[:3]) < 60 || slices.Max(p[:3]) > 140 {
			t.Errorf("thumbnail pixel (128,128) = %v, want 60 to 140 in red, green and blue", p)
		}
	})

	t.Run("damaged pixels", func(t *testing.T) {
		src := translate(t, "multispectral_4band.tif", "-co", "COMPRESS=DEFLATE")
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		middle := len(data) / 2
		if len(data) < middle+4000 {
			t.Fatalf("file has %d bytes, too small to damage", len(data))
		}
		copy(data[middle:], bytes.Repeat([]byte{0xFF}, 4000))
		if err := os.WriteFile(src, data, 0o600); err != nil {
			t.Fatal(err)
		}

		info, err := testRenderer.Inspect(context.Background(), src)
		if err != nil {
			t.Fatalf("Inspect() error: %v", err)
		}
		dir := t.TempDir()
		if _, err := testRenderer.Render(context.Background(), src, info, dir); !errors.Is(err, domain.ErrUnreadable) {
			t.Errorf("Render() error = %v, want ErrUnreadable", err)
		}
		if names := fileNames(t, dir); len(names) != 0 {
			t.Errorf("files in dir = %v, want none", names)
		}
	})
}
