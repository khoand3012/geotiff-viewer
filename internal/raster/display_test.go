package raster

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

func greyDisplay(band int, low, high float64) domain.Display {
	return domain.Display{Type: domain.DisplayGrey, Bands: []int{band}, Ranges: [][2]float64{{low, high}}}
}

func rgbDisplay(bands [3]int, ranges ...[2]float64) domain.Display {
	return domain.Display{Type: domain.DisplayRGB, Bands: bands[:], Ranges: ranges}
}

// utm places a file of bandImage: 10 m for each pixel of an image of this size.
func utm(width, height int) []string {
	return []string{"-a_srs", "EPSG:32651", "-a_ullr", "500000", "1700000",
		strconv.Itoa(500000 + 10*width), strconv.Itoa(1700000 - 10*height)}
}

// halves returns the values of one band: left in the left half, else right.
func halves[T uint8 | uint16](width, height int, left, right T) []T {
	values := make([]T, width*height)
	for i := range values {
		values[i] = right
		if i%width < width/2 {
			values[i] = left
		}
	}
	return values
}

// showOn places src, as place does, and prepares the display.
func showOn(t *testing.T, src string, d domain.Display) (domain.Placement, string) {
	t.Helper()
	p, dir := place(t, src)
	if !p.Placed {
		t.Fatalf("PrepareMap() = %+v, want placed", p)
	}
	err := testRenderer.PrepareDisplay(context.Background(), filepath.Join(dir, "original.tif"), dir, p, d)
	if err != nil {
		t.Fatalf("PrepareDisplay() error: %v", err)
	}
	return p, dir
}

// displayAt makes the tile of the display at zoom z that has the pixel (x, y) of
// the image, and returns the place of that pixel in the tile.
func displayAt(t *testing.T, dir string, p domain.Placement, d domain.Display, z int, x, y float64) (
	path string, col, row int) {
	t.Helper()
	mx, my := gdaltest.Transform(t, x, y, filepath.Join(dir, "original.tif"))
	side := domain.TileSize * domain.PixelWidth(z)
	tx := int(math.Floor((mx + domain.WorldHalf) / side))
	ty := int(math.Floor((domain.WorldHalf - my) / side))
	bounds := domain.TileBounds(z, tx, ty)
	col = int((mx - bounds[0]) / domain.PixelWidth(z))
	row = int((bounds[3] - my) / domain.PixelWidth(z))
	path = filepath.Join(t.TempDir(), "tile.webp")
	if err := testRenderer.DisplayTile(context.Background(), dir, p, d, z, tx, ty, path); err != nil {
		t.Fatalf("DisplayTile(%d, %d, %d) error: %v", z, tx, ty, err)
	}
	return path, col, row
}

// zoomFor returns a zoom whose tiles are read from the wanted file.
func zoomFor(t *testing.T, p domain.Placement, file string) int {
	t.Helper()
	for z := p.MaxZoom; z >= 0; z-- {
		if got, _ := tileSource(p, z); got == file {
			return z
		}
	}
	t.Fatalf("no zoom reads %s of %+v", file, p)
	return 0
}

func TestDisplayColours(t *testing.T) {
	t.Parallel()
	const width, height = 5000, 1000
	band := func(left, right uint16) []uint16 { return halves(width, height, left, right) }
	src, _ := bandImage(t, width, [][]uint16{band(100, 1000), band(200, 2000), band(300, 3000)}, utm(width, height)...)
	// Bands 3, 1, 2, each with its own range.
	d := rgbDisplay([3]int{3, 1, 2}, [2]float64{300, 3000}, [2]float64{0, 1000}, [2]float64{200, 4200})
	p, dir := showOn(t, src, d)

	folder := filepath.Join(dir, "displays", d.Key())
	want := []string{"base.vrt", "level-0.vrt", "level-1.vrt", "picture.tif"}
	if got := fileNames(t, folder); !slices.Equal(got, want) {
		t.Errorf("files of the display = %v, want %v", got, want)
	}
	if got := pictureInfo(t, filepath.Join(folder, "picture.tif")); got.Width != 2048 || got.Height != 410 ||
		len(got.Bands) != 4 || got.Bands[0].DataType != "Byte" || got.PixelSize != nil {
		t.Errorf("picture.tif = %+v, want 2048 x 410, four Byte bands and no position", got)
	}
	// The data folder can be moved.
	level, err := os.ReadFile(filepath.Join(folder, "level-1.vrt"))
	if err != nil || !bytes.Contains(level, []byte(`relativeToVRT="1">../../original.tif<`)) {
		t.Errorf("level-1.vrt does not point to ../../original.tif: %v", err)
	}

	for _, file := range []string{"level-0.vrt", "level-1.vrt", "base.vrt"} {
		t.Run(file, func(t *testing.T) {
			z := zoomFor(t, p, file)
			for _, at := range []struct {
				x    float64
				want []int
			}{{width / 4, []int{0, 26, 0}}, {3 * width / 4, []int{255, 255, 115}}} {
				path, col, row := displayAt(t, dir, p, d, z, at.x, height/2)
				checkColour(t, path, col, row, at.want)
			}
		})
	}
}

func TestDisplayTransparent(t *testing.T) {
	t.Parallel()
	const side = 400
	// The left half is hidden, and shows the value 100 in the right half.
	values := halves[uint8](side, side, 40, 100)
	hidden := halves[uint8](side, side, 0, 255)
	tests := []struct {
		name    string
		bands   [][]uint8
		options []string
		d       domain.Display
		want    []int // of the right half
	}{
		{"internal mask", [][]uint8{values, hidden}, maskOption, greyDisplay(1, 0, 200), []int{128, 128, 128}},
		{"alpha band", [][]uint8{values, hidden}, []string{"-colorinterp", "gray,alpha"}, greyDisplay(1, 0, 200),
			[]int{128, 128, 128}},
		// GDAL has no mask for the alpha band itself.
		{"the alpha band itself", [][]uint8{values, hidden}, []string{"-colorinterp", "gray,alpha"},
			greyDisplay(2, 0, 255), []int{255, 255, 255}},
		{"NoData", [][]uint8{values}, []string{"-a_nodata", "40"}, greyDisplay(1, 0, 200), []int{128, 128, 128}},
		{"NoData, rgb", [][]uint8{values, values, values}, []string{"-a_nodata", "40"},
			rgbDisplay([3]int{1, 2, 3}, [2]float64{0, 100}, [2]float64{100, 200}, [2]float64{0, 200}),
			[]int{255, 0, 128}},
		{"internal mask, ramp", [][]uint8{values, hidden}, maskOption, rampDisplay("viridis", 0, 200),
			[]int{33, 145, 140}},
		{"internal mask, classes", [][]uint8{values, hidden}, maskOption, rampDisplay("grey", 0, 200, 50),
			[]int{255, 255, 255}},
		{"NoData, classes", [][]uint8{values}, []string{"-a_nodata", "40"}, rampDisplay("grey", 0, 200, 50),
			[]int{255, 255, 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src, _ := bandImage(t, side, tt.bands, append(utm(side, side), tt.options...)...)
			p, dir := showOn(t, src, tt.d)
			for _, file := range []string{"level-0.vrt", "base.vrt"} {
				z := zoomFor(t, p, file)
				path, col, row := displayAt(t, dir, p, tt.d, z, side/4, side/2)
				checkColour(t, path, col, row, nil)
				path, col, row = displayAt(t, dir, p, tt.d, z, 3*side/4, side/2)
				checkColour(t, path, col, row, tt.want)
			}
		})
	}
}

// A level above 0 has fewer pixels than the image, and its own mask.
func TestDisplayTransparentLevel(t *testing.T) {
	t.Parallel()
	const width, height = 5000, 1000
	values := halves[uint8](width, height, 40, 100)
	hidden := halves[uint8](width, height, 0, 255)
	for _, tt := range []struct {
		name    string
		bands   [][]uint8
		options []string
	}{
		{"internal mask", [][]uint8{values, hidden}, maskOption},
		{"alpha band", [][]uint8{values, hidden}, []string{"-colorinterp", "gray,alpha"}},
		{"NoData", [][]uint8{values}, []string{"-a_nodata", "40"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src, _ := bandImage(t, width, tt.bands, append(utm(width, height), tt.options...)...)
			d := greyDisplay(1, 0, 200)
			p, dir := showOn(t, src, d)
			z := zoomFor(t, p, "level-1.vrt")
			path, col, row := displayAt(t, dir, p, d, z, width/4, height/2)
			checkColour(t, path, col, row, nil)
			path, col, row = displayAt(t, dir, p, d, z, 3*width/4, height/2)
			checkColour(t, path, col, row, []int{128, 128, 128})
		})
	}
}

// A display with the bands and range of the automatic picture has its tiles.
func TestDisplayPlacedAsAutomatic(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
	}{
		{"control points", controlPoints(t)},
		{"no CRS", testdata("scene_a_no_crs.tif")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			full := [2]float64{0, 255}
			d := rgbDisplay([3]int{1, 2, 3}, full, full, full)
			p, dir := showOn(t, tt.src, d)
			// Level 0, and base.vrt.
			for _, z := range []int{p.MaxZoom, zoomFor(t, p, "base.vrt")} {
				mx := (p.Extent[0] + p.Extent[2]) / 2
				my := (p.Extent[1] + p.Extent[3]) / 2
				side := domain.TileSize * domain.PixelWidth(z)
				x := int(math.Floor((mx + domain.WorldHalf) / side))
				y := int(math.Floor((domain.WorldHalf - my) / side))
				got := filepath.Join(t.TempDir(), "tile.webp")
				if err := testRenderer.DisplayTile(context.Background(), dir, p, d, z, x, y, got); err != nil {
					t.Fatalf("DisplayTile() error: %v", err)
				}
				want := rawPixels(t, makeTile(t, dir, p, z, x, y))
				pixels := rawPixels(t, got)
				if len(pixels) != len(want) {
					t.Fatalf("zoom %d: %d values, want %d", z, len(pixels), len(want))
				}
				differ := 0
				for i, v := range pixels {
					if max(int(v)-int(want[i]), int(want[i])-int(v)) > 10 {
						differ++
					}
				}
				// base.vrt reads another small picture, so a few edges differ.
				if differ > len(want)/100 {
					t.Errorf("zoom %d: %d of %d values differ from the automatic tile", z, differ, len(want))
				}
			}
		})
	}
}

// The colours of a file with a colour table are not used: its values are.
func TestDisplayColourTable(t *testing.T) {
	d := greyDisplay(1, 0, 2)
	p, dir := showOn(t, classMap(t, utm(600, 300)...), d)
	for _, file := range []string{"level-0.vrt", "base.vrt"} {
		z := zoomFor(t, p, file)
		for x, grey := range map[float64]int{100: 0, 300: 128, 500: 255} {
			path, col, row := displayAt(t, dir, p, d, z, x, 150)
			checkColour(t, path, col, row, []int{grey, grey, grey})
		}
	}
}

func TestPrepareDisplayTwice(t *testing.T) {
	d := greyDisplay(1, 0, 255)
	p, dir := showOn(t, testdata("scene_c_utm.tif"), d)
	r := Renderer{Timeout: time.Minute, trace: func(c gdal.Command) { t.Errorf("command %v", c) }}
	if err := r.PrepareDisplay(context.Background(), filepath.Join(dir, "original.tif"), dir, p, d); err != nil {
		t.Errorf("second PrepareDisplay() error: %v", err)
	}
}

func TestPrepareDisplayFailure(t *testing.T) {
	d := greyDisplay(1, 0, 1000)
	check := func(t *testing.T, r Renderer, src string, want error) {
		t.Helper()
		dir := t.TempDir()
		original := filepath.Join(dir, "original.tif")
		copyFile(t, src, original)
		err := r.PrepareDisplay(context.Background(), original, dir, domain.Placement{}, d)
		if err == nil || (want != nil && !errors.Is(err, want)) {
			t.Errorf("PrepareDisplay() error = %v, want %v", err, want)
		}
		if found, _ := filepath.Glob(filepath.Join(dir, "displays", "*")); len(found) != 0 {
			t.Errorf("folders = %v, want none", found)
		}
	}
	t.Run("time limit", func(t *testing.T) {
		check(t, Renderer{Timeout: time.Nanosecond}, testdata("scene_c_utm.tif"), domain.ErrTimeout)
	})
	// The level files are made, and picture.tif reads the damaged data.
	t.Run("damaged pixels", func(t *testing.T) {
		src := translate(t, "multispectral_4band.tif", "-co", "COMPRESS=DEFLATE")
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		copy(data[len(data)/2:], bytes.Repeat([]byte{0xFF}, 4000))
		if err := os.WriteFile(src, data, 0o600); err != nil {
			t.Fatal(err)
		}
		check(t, testRenderer, src, nil)
	})
}
