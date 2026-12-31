package raster

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// The grid of the picture: windows and places where a grid can go wrong.

// classOf gives each pixel a class that differs from those beside it.
func classOf(col, row int) int { return 1 + (col+2*row)%4 }

// classesImage is an image of w x h pixels with the classes of classOf. Its
// upper left corner is at x, y and a pixel is dx by dy, in the units of crs.
func classesImage(t *testing.T, w, h int, crs string, x, y, dx, dy float64) string {
	t.Helper()
	values := [5][2]uint16{{0, 0}, {30, 10}, {10, 11}, {10, 20}, {10, 50}}
	var data []byte
	for band := range 2 {
		for row := range h {
			for col := range w {
				data = binary.LittleEndian.AppendUint16(data, values[classOf(col, row)][band])
			}
		}
	}
	dir := t.TempDir()
	header := fmt.Sprintf("ENVI\nsamples = %d\nlines = %d\nbands = 2\nheader offset = 0\n"+
		"data type = 12\ninterleave = bsq\nbyte order = 0\n", w, h)
	raw, dst := filepath.Join(dir, "in.raw"), filepath.Join(dir, "classes.tif")
	for name, content := range map[string][]byte{raw: data, filepath.Join(dir, "in.hdr"): []byte(header)} {
		if err := os.WriteFile(name, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gdaltest.Run(t, "gdal_translate", "-q", "-a_srs", crs, "-a_ullr", fmt.Sprint(x), fmt.Sprint(y),
		fmt.Sprint(x+float64(w)*dx), fmt.Sprint(y-float64(h)*dy), raw, dst)
	return dst
}

// around is the outline, on the map, of the pixels of src from col0, row0 to
// col1, row1.
func around(t *testing.T, src string, col0, row0, col1, row1 float64) domain.Outline {
	t.Helper()
	var o domain.Outline
	for _, p := range gdaltransform(t, src, []gdal.Point{{X: col0, Y: row0}, {X: col1, Y: row0},
		{X: col1, Y: row1}, {X: col0, Y: row1}}, false) {
		o = append(o, domain.Point(p))
	}
	return o
}

// pixelsSeen looks up each pixel of the picture in src. It fails for a colour
// that is not that of the class there, and returns the pixels of src that have
// a pixel of the picture.
func pixelsSeen(t *testing.T, src string, p *domain.NDVIPicture) map[[2]int]bool {
	t.Helper()
	picture := classImage(t, p)
	height, width := len(picture), len(picture[0])
	dx, dy := (p.Extent[2]-p.Extent[0])/float64(width), (p.Extent[3]-p.Extent[1])/float64(height)
	var centres []gdal.Point
	for y := range height {
		for x := range width {
			centres = append(centres,
				gdal.Point{X: p.Extent[0] + (float64(x)+0.5)*dx, Y: p.Extent[3] - (float64(y)+0.5)*dy})
		}
	}
	seen := map[[2]int]bool{}
	for i, at := range gdaltransform(t, src, centres, true) {
		class := picture[i/width][i%width]
		if class == 0 {
			continue
		}
		// Very near to an edge of a pixel, both pixels beside it are right.
		matched := false
		for _, d := range [][2]float64{{0, 0}, {-0.01, 0}, {0.01, 0}, {0, -0.01}, {0, 0.01}} {
			col, row := int(math.Floor(at.X+d[0])), int(math.Floor(at.Y+d[1]))
			if col >= 0 && row >= 0 && class == classOf(col, row) {
				seen[[2]int{col, row}] = true
				matched = true
				break
			}
		}
		if !matched {
			t.Fatalf("pixel %d,%d of the picture has class %d, at %.3f,%.3f of the image",
				i%width, i/width, class, at.X, at.Y)
		}
	}
	return seen
}

// Thin windows, and pixels that are not square on the map: every pixel of the
// image is in the picture.
func TestNDVIPictureOfThinWindows(t *testing.T) {
	sizes := [][2]int{{1, 1}, {2, 2}, {1, 2}, {2, 1}, {1, 50}, {50, 1}, {3, 200}, {200, 3}}
	for _, tt := range []struct {
		name, crs    string
		x, y, dx, dy float64
	}{
		{"3857", "EPSG:3857", 1_000_000, 1_000_000, 10, 10},
		{"3857, 10 by 30 m", "EPSG:3857", 1_000_000, 1_000_000, 10, 30},
		{"UTM", "EPSG:32651", 700000, 5000000, 10, 10},
		{"UTM, 10 by 30 m", "EPSG:32651", 500000, 1500000, 10, 30},
		{"UTM, 30 by 10 m", "EPSG:32651", 500000, 1500000, 30, 10},
		{"degrees", "EPSG:4326", 121, 1, 0.0001, 0.0001},
		{"degrees, 5 to 1", "EPSG:4326", 121, 1, 0.0005, 0.0001},
		{"degrees at 70N", "EPSG:4326", 25, 70, 0.0001, 0.0001},
		{"degrees at 72N", "EPSG:4326", 25, 72, 0.0001, 0.0001},
		// A negative side: the first row of the file is in the south, or the
		// first column in the east.
		{"3857, south at the top", "EPSG:3857", 1_000_000, 1_000_000, 10, -10},
		{"3857, east at the left", "EPSG:3857", 1_000_000, 1_000_000, -10, 10},
		{"UTM, south at the top", "EPSG:32651", 700000, 5000000, 10, -10},
		{"UTM, east at the left", "EPSG:32651", 700000, 5000000, -10, 10},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := classesImage(t, 256, 256, tt.crs, tt.x, tt.y, tt.dx, tt.dy)
			for _, size := range sizes {
				w, h := size[0], size[1]
				got, err := testRenderer.NDVI(context.Background(), src, 1, 2,
					around(t, src, 20.1, 20.1, 19.9+float64(w), 19.9+float64(h)))
				if err != nil {
					t.Errorf("%d x %d: %v", w, h, err)
					continue
				}
				if got.Valid != w*h || got.Picture == nil {
					t.Errorf("%d x %d: %d valid pixels, picture %v", w, h, got.Valid, got.Picture != nil)
					continue
				}
				if seen := pixelsSeen(t, src, got.Picture); len(seen) != w*h {
					t.Errorf("%d x %d: %d pixels of the image are in the picture", w, h, len(seen))
				}
			}
		})
	}
}

// A side above 4096 is cut to 4096. The other side keeps all its pixels.
func TestNDVIPictureKeepsTheShortSide(t *testing.T) {
	// 100 columns of 10 m and 2000 rows of 30 m: 100 x 6000 pixels of 10 m.
	src := classesImage(t, 100, 2000, "EPSG:3857", 1_000_000, 1_000_000, 10, 30)
	got := ndviOf(t, src, 1, 2, around(t, src, 0.1, 0.1, 99.9, 1999.9))
	picture := classImage(t, got.Picture)
	if len(picture) != 4096 || len(picture[0]) != 100 {
		t.Fatalf("size = %d x %d, want 100 x 4096", len(picture[0]), len(picture))
	}
	checkExtent(t, got.Picture.Extent, [4]float64{1_000_000, 940_000, 1_001_000, 1_000_000}, 1e-6)
	if seen := pixelsSeen(t, src, got.Picture); len(seen) != 100*2000 {
		t.Errorf("%d pixels of the image are in the picture, want all", len(seen))
	}
}

// A grid that is turned by about 45 degrees on the map. The nearest pixel leaves
// some pixels of the image out, so not all are asked for.
func TestNDVIPictureOfATurnedGrid(t *testing.T) {
	// EPSG:3413 has 45 degrees west at the bottom, so this is at longitude 0.
	src := classesImage(t, 256, 256, "EPSG:3413", 1_500_000, -1_500_000, 10, 10)
	ends := gdaltransform(t, src, []gdal.Point{{X: 0, Y: 0}, {X: 256, Y: 0}}, false)
	turn := math.Atan2(ends[1].Y-ends[0].Y, ends[1].X-ends[0].X) * 180 / math.Pi
	if a := math.Abs(turn); a < 40 || a > 50 {
		t.Fatalf("the grid is turned by %.1f degrees", turn)
	}
	for _, size := range [][2]int{{1, 1}, {3, 200}, {100, 100}} {
		w, h := size[0], size[1]
		got, err := testRenderer.NDVI(context.Background(), src, 1, 2,
			around(t, src, 20.1, 20.1, 19.9+float64(w), 19.9+float64(h)))
		if err != nil || got.Valid != w*h || got.Picture == nil {
			t.Errorf("%d x %d: %d valid pixels, picture %v, %v", w, h, got.Valid, got.Picture != nil, err)
			continue
		}
		// pixelsSeen fails for a pixel with the class of another place.
		if len(pixelsSeen(t, src, got.Picture)) == 0 {
			t.Errorf("%d x %d: no coloured pixel", w, h)
		}
	}
}

// A window that reaches past the edge of the globe: GDAL cannot convert its
// edge, so there are numbers and no picture.
func TestNDVIPicturePastTheGlobe(t *testing.T) {
	// Seen from far away, with the globe 6378 km to each side. The last column of
	// the image is from 5500 to 6500 km.
	src := classesImage(t, 13, 13, "+proj=ortho +lat_0=0 +lon_0=0 +datum=WGS84", -6_500_000, 6_500_000,
		1_000_000, 1_000_000)
	_, err := testRenderer.gdal().Transform(context.Background(), upload(src), []gdal.Point{{X: 13, Y: 6}},
		gdal.TransformOptions{To: gdal.WebMercator})
	if !errors.Is(err, gdal.ErrNotConverted) {
		t.Fatalf("Transform() of the edge of the image = %v", err)
	}
	// From 60 to 80 degrees east, at the equator.
	o := domain.Outline{{X: 6_679_000, Y: -200_000}, {X: 8_905_000, Y: -200_000},
		{X: 8_905_000, Y: 200_000}, {X: 6_679_000, Y: 200_000}}
	got, err := testRenderer.NDVI(context.Background(), src, 1, 2, o)
	if err != nil || got.Valid == 0 || got.Picture != nil {
		t.Errorf("%d valid pixels, picture %v, %v", got.Valid, got.Picture != nil, err)
	}
}

// coloured counts the pixels of the picture that are not transparent.
func coloured(t *testing.T, p *domain.NDVIPicture) int {
	t.Helper()
	n := 0
	for _, row := range classImage(t, p) {
		for _, class := range row {
			if class != 0 {
				n++
			}
		}
	}
	return n
}

// A parcel near the 180 degree line, on an image that crosses it: always the
// numbers, and a picture only when the window can be placed in one piece.
func TestNDVIPictureAtTheDateLine(t *testing.T) {
	const w = domain.WorldHalf
	// UTM zone 60 at 17 degrees south: 180 is near the easting 819000.
	src := classesImage(t, 1000, 1000, "EPSG:32760", 815000, 8120000, 10, 10)
	y := gdaltransform(t, src, []gdal.Point{{X: 0, Y: 500}}, false)[0].Y
	for _, gap := range []float64{0, 3, 8, 30, 300, 2000} {
		for _, side := range []float64{50, 200, 1000, 3000} {
			e := w - gap
			o := domain.Outline{{X: e - side, Y: y}, {X: e, Y: y}, {X: e, Y: y + side}, {X: e - side, Y: y + side}}
			got, err := testRenderer.NDVI(context.Background(), src, 1, 2, o)
			if err != nil || got.Valid == 0 {
				t.Errorf("gap %v, side %v: %d valid pixels, %v", gap, side, got.Valid, err)
				continue
			}
			p := got.Picture
			switch {
			// The window has whole pixels, so it reaches past the parcel.
			case gap == 0 && p != nil:
				t.Errorf("gap %v, side %v: a picture, %v", gap, side, p.Extent)
			case gap >= 300 && p == nil:
				t.Errorf("gap %v, side %v: no picture", gap, side)
			case p != nil && (p.Extent[2]-p.Extent[0] > 2*side+100 || coloured(t, p) == 0):
				t.Errorf("gap %v, side %v: extent %v, %d coloured", gap, side, p.Extent, coloured(t, p))
			}
		}
	}
}

// A window around a pole keeps its numbers. Its edges cross the 180 degree
// line, so it has no picture.
func TestNDVIPictureAtAPole(t *testing.T) {
	const w = domain.WorldHalf
	for _, tt := range []struct {
		name, crs string
		sign      float64
	}{{"north", "EPSG:3413", 1}, {"south", "EPSG:3031", -1}} {
		t.Run(tt.name, func(t *testing.T) {
			// The pole is in the middle of the image.
			src := classesImage(t, 200, 200, tt.crs, -1_000_000, 1_000_000, 10_000, 10_000)
			// Corners at four longitudes, a quarter turn apart, near 85 degrees.
			near, far := tt.sign*0.999*w, tt.sign*0.95*w
			o := domain.Outline{{X: -0.75 * w, Y: near}, {X: -0.25 * w, Y: near}, {X: 0.25 * w, Y: near},
				{X: 0.75 * w, Y: near}, {X: 0.75 * w, Y: far}, {X: -0.75 * w, Y: far}}
			// The pole is inside the window.
			var left, right, up, down bool
			for _, p := range gdaltransform(t, src, []gdal.Point{{X: o[0].X, Y: o[0].Y}, {X: o[1].X, Y: o[1].Y},
				{X: o[2].X, Y: o[2].Y}, {X: o[3].X, Y: o[3].Y}}, true) {
				left, right = left || p.X < 100, right || p.X > 100
				up, down = up || p.Y < 100, down || p.Y > 100
			}
			if !left || !right || !up || !down {
				t.Fatal("the pole is not inside the window")
			}
			got, err := testRenderer.NDVI(context.Background(), src, 1, 2, o)
			if err != nil || got.Valid == 0 || got.Picture != nil {
				t.Errorf("%d valid pixels, picture %v, %v", got.Valid, got.Picture != nil, err)
			}
		})
	}
}

// An image in degrees of the whole world has a picture, also for a parcel over
// all of it.
func TestNDVIPictureOfTheWorld(t *testing.T) {
	const w = domain.WorldHalf
	src := classesImage(t, 360, 180, "EPSG:4326", -180, 90, 1, 1)
	for name, o := range map[string]domain.Outline{
		"a part":    around(t, src, 100.1, 60.1, 119.9, 79.9),
		"all of it": {{X: -w, Y: -w}, {X: w, Y: -w}, {X: w, Y: w}, {X: -w, Y: w}},
		"the east":  {{X: w - 2_000_000, Y: 0}, {X: w, Y: 0}, {X: w, Y: 2_000_000}, {X: w - 2_000_000, Y: 2_000_000}},
		"the west":  {{X: -w, Y: 0}, {X: -w + 2_000_000, Y: 0}, {X: -w + 2_000_000, Y: 2_000_000}, {X: -w, Y: 2_000_000}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := testRenderer.NDVI(context.Background(), src, 1, 2, o)
			if err != nil || got.Valid == 0 || got.Picture == nil {
				t.Fatalf("%d valid pixels, picture %v, %v", got.Valid, got.Picture != nil, err)
			}
			t.Logf("valid %d, coloured %d, extent %v", got.Valid, coloured(t, got.Picture), got.Picture.Extent)
			if coloured(t, got.Picture) == 0 {
				t.Error("no coloured pixel")
			}
		})
	}
}
