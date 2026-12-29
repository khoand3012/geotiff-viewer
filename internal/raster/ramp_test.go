package raster

import (
	"context"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"geotiff-viewer/internal/domain"
)

func rampDisplay(name string, low, high float64, limits ...float64) domain.Display {
	return domain.Display{Type: domain.DisplayRamp, Bands: []int{1}, Ranges: [][2]float64{{low, high}},
		Ramp: name, Limits: limits}
}

// stripes returns a band of stripes of the same width, from left to right.
func stripes(width, height int, values ...float32) []float32 {
	band := make([]float32, width*height)
	for i := range band {
		band[i] = values[i%width*len(values)/width]
	}
	return band
}

// opaqueColours returns each colour of the opaque pixels of a tile once.
func opaqueColours(t *testing.T, path string) [][3]byte {
	t.Helper()
	data := rawPixels(t, path)
	// One band after the other: red, green, blue and, with transparency, alpha.
	const pixels = domain.TileSize * domain.TileSize
	var found [][3]byte
	seen := map[[3]byte]bool{}
	for i := range pixels {
		if len(data) == 4*pixels && data[3*pixels+i] == 0 {
			continue
		}
		c := [3]byte{data[i], data[pixels+i], data[2*pixels+i]}
		if !seen[c] {
			seen[c] = true
			found = append(found, c)
		}
	}
	return found
}

// viridis at 0, 1/2 and 1.
var threeClasses = [][3]byte{{0x44, 0x01, 0x54}, {0x21, 0x91, 0x8c}, {0xfd, 0xe7, 0x25}}

func TestDisplayClasses(t *testing.T) {
	t.Parallel()
	const width, height = 1000, 200
	for _, tt := range []struct {
		name    string
		values  []float32
		limits  []float64
		classes []int // of each stripe
		colours [][3]byte
	}{
		// A value on a limit is in the lower class.
		{"limits", []float32{299.5, 300, 300.0001, 500, 501}, []float64{300, 500}, []int{0, 0, 1, 1, 2}, threeClasses},
		// The next number after 0 is the smallest that there is.
		{"a limit of 0", []float32{-1, 0, 0.001, 1, 2}, []float64{0, 1}, []int{0, 0, 1, 1, 2}, threeClasses},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src, _ := bandImage(t, width, [][]float32{stripes(width, height, tt.values...)}, utm(width, height)...)
			d := rampDisplay("viridis", -1, 501, tt.limits...)
			p, dir := showOn(t, src, d)
			for _, file := range []string{"level-0.vrt", "base.vrt"} {
				z := zoomFor(t, p, file)
				for i, class := range tt.classes {
					x := (float64(i) + 0.5) * width / float64(len(tt.values))
					path, col, row := displayAt(t, dir, p, d, z, x, height/2)
					c := tt.colours[class]
					got := pixel(t, path, col, row)
					if len(got) < 3 || !slices.Equal(got[:3], []int{int(c[0]), int(c[1]), int(c[2])}) {
						t.Errorf("%s: value %v = %v, want %v", file, tt.values[i], got, c)
					}
					// Borders too have no mixed colour.
					for _, found := range opaqueColours(t, path) {
						if !slices.Contains(tt.colours, found) {
							t.Errorf("%s: a pixel has the colour %v of no class", file, found)
							break
						}
					}
				}
			}
		})
	}
}

func TestDisplaySmooth(t *testing.T) {
	t.Parallel()
	const width, height = 900, 300
	src, _ := bandImage(t, width, [][]float32{stripes(width, height, 0, 250, 1000)}, utm(width, height)...)
	d := rampDisplay("viridis", 0, 1000)
	p, dir := showOn(t, src, d)
	for _, file := range []string{"level-0.vrt", "base.vrt"} {
		z := zoomFor(t, p, file)
		// The stops 0, 4 and 16.
		for i, want := range [][]int{{0x44, 0x01, 0x54}, {0x3b, 0x52, 0x8b}, {0xfd, 0xe7, 0x25}} {
			path, col, row := displayAt(t, dir, p, d, z, float64(width*(2*i+1))/6, height/2)
			got := pixel(t, path, col, row)
			near := len(got) >= 3
			for c := 0; near && c < 3; c++ {
				near = max(got[c]-want[c], want[c]-got[c]) <= 3
			}
			if !near {
				t.Errorf("%s: stripe %d = %v, want %v", file, i, got, want)
			}
		}
	}
}

// The values for quantiles: without NoData, masked and infinite values, sorted.
func TestBandValues(t *testing.T) {
	src, dir := bandImage(t, 3, [][]float32{{5, -9999, 1, 100, 3, 3}, {255, 255, 255, 0, 255, 255}},
		append(slices.Clone(maskOption), "-a_nodata", "-9999")...)
	got, err := testRenderer.BandValues(context.Background(), src, dir, 1)
	if want := []float64{1, 3, 3, 5}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("BandValues() = %v, %v, want %v", got, err, want)
	}
	// Nothing stays.
	if names := fileNames(t, dir); !slices.Equal(names, []string{filepath.Base(src)}) {
		t.Errorf("files in dir = %v", names)
	}
}
