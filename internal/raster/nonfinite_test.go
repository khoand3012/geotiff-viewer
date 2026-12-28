package raster

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// floatImage makes a 200 x 200 Float32 GeoTIFF without declared NoData. The
// first columns hold special, and the others hold their column number.
func floatImage(t *testing.T, special float32, columns int) string {
	t.Helper()
	const side = 200
	values := make([]float32, side*side)
	for i := range values {
		values[i] = float32(i % side)
		if i%side < columns {
			values[i] = special
		}
	}
	var data bytes.Buffer
	if err := binary.Write(&data, binary.LittleEndian, values); err != nil {
		t.Fatal(err)
	}
	raw := filepath.Join(t.TempDir(), "image.raw")
	header := "ENVI\nsamples = 200\nlines = 200\nbands = 1\nheader offset = 0\n" +
		"data type = 4\ninterleave = bsq\nbyte order = 0\n"
	for path, content := range map[string][]byte{raw: data.Bytes(), raw[:len(raw)-4] + ".hdr": []byte(header)} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	src := filepath.Join(t.TempDir(), "image.tif")
	gdaltest.Run(t, "gdal_translate", "-q", raw, src)
	return src
}

// Files can hold NaN or infinite values without declaring them as NoData. The
// brightness must come from the other values.
func TestRenderNonFinite(t *testing.T) {
	inf := float32(math.Inf(1))
	for _, tt := range []struct {
		name    string
		special float32
		want    int // the grey of the special pixels
	}{
		{"NaN", float32(math.NaN()), 0},
		{"infinite", inf, 255},
		{"minus infinite", -inf, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := floatImage(t, tt.special, 30)
			_, dir := render(t, src)
			// The other values are 30 to 199. 2% of them are cut at each end.
			checkDisplay(t, dir, `{"bands":[1,1,1],"scale":[[33,196],[33,196],[33,196]]}`)

			preview := filepath.Join(dir, "preview.webp")
			cut := region(t, src, dir, domain.Window{X: 0, Y: 0, Width: 200, Height: 200})
			for _, path := range []string{preview, cut} {
				checkGrey(t, path, 10, 100, tt.want)
				checkGrey(t, path, 114, 100, 127) // the middle of 33 to 196
			}
		})
	}

	t.Run("only NaN", func(t *testing.T) {
		_, dir := render(t, floatImage(t, float32(math.NaN()), 200))
		checkDisplay(t, dir, `{"bands":[1,1,1],"scale":[null,null,null]}`)
		checkGrey(t, filepath.Join(dir, "preview.webp"), 100, 100, 0)
	})
}

func checkGrey(t *testing.T, path string, x, y, want int) {
	t.Helper()
	p := pixel(t, path, x, y)
	if d := p[0] - want; d < -6 || d > 6 {
		t.Errorf("%s: pixel (%d,%d) = %v, want about %d", filepath.Base(path), x, y, p, want)
	}
}
