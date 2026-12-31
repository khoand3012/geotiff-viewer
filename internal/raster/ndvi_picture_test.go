package raster

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// The classes of the pixels of the small images of these tests, row by row from
// the first row of the file. 0 has no data. Each class is in places that no flip,
// turn or shift gives again.
var classPattern = [4][4]int{
	{1, 1, 2, 3},
	{4, 0, 2, 2},
	{4, 4, 3, 1},
	{2, 3, 0, 4},
}

// patterned gives red and near infrared values with the classes of classPattern.
func patterned(band, col, row int) uint16 {
	// no data, -0.5, 0.048, 0.333 and 0.667
	values := [5][2]uint16{{0, 0}, {30, 10}, {10, 11}, {10, 20}, {10, 50}}
	return values[classPattern[row][col]][band-1]
}

// classColours are the colours of the classes 1 to 4, as in the design.
var classColours = [4]color.NRGBA{
	{0x25, 0x63, 0xeb, 0xff}, {0xd6, 0xa1, 0x5c, 0xff}, {0xc7, 0xe3, 0x4b, 0xff}, {0x15, 0x80, 0x3d, 0xff},
}

// classImage reads a picture back into classes, row by row from the north. It
// fails for a colour that is not one of the four and not transparent.
func classImage(t *testing.T, p *domain.NDVIPicture) [][]int {
	t.Helper()
	if p == nil {
		t.Fatal("no picture")
	}
	img, err := png.Decode(bytes.NewReader(p.PNG))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := img.(*image.Paletted); !ok {
		t.Fatalf("the picture is %T, want a palette", img)
	}
	size := img.Bounds().Size()
	out := make([][]int, size.Y)
	for y := range out {
		out[y] = make([]int, size.X)
		for x := range out[y] {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if c.A == 0 {
				continue
			}
			i := slices.Index(classColours[:], c)
			if i < 0 {
				t.Fatalf("pixel %d,%d has the colour %v", x, y, c)
			}
			out[y][x] = i + 1
		}
	}
	return out
}

func checkExtent(t *testing.T, got, want [4]float64, tolerance float64) {
	t.Helper()
	for i := range got {
		if math.Abs(got[i]-want[i]) > tolerance {
			t.Fatalf("extent = %v, want %v", got, want)
		}
	}
}

// triangle covers the pixels where column + row is at most 3.
var triangle = domain.Outline{{X: smallWest, Y: smallNorth}, {X: smallWest + 42, Y: smallNorth},
	{X: smallWest, Y: smallNorth - 42}}

// The image is in EPSG:3857, so the picture has exactly its pixels.
func TestNDVIPicturePixels(t *testing.T) {
	src := small(t, 2, patterned)
	// The same ground, with the first row of the file in the south.
	southUp := filepath.Join(t.TempDir(), "south-up.tif")
	gdaltest.Run(t, "gdal_translate", "-q", "-a_ullr", strconv.Itoa(smallWest), strconv.Itoa(smallNorth-40),
		strconv.Itoa(smallWest+40), strconv.Itoa(smallNorth), src, southUp)
	if gt := gdaltest.Info(t, southUp).GeoTransform; gt[5] <= 0 {
		t.Fatalf("geotransform = %v, want south at the top", gt)
	}

	// And with the first column of the file in the east.
	eastFirst := filepath.Join(t.TempDir(), "east-first.tif")
	gdaltest.Run(t, "gdal_translate", "-q", "-a_ullr", strconv.Itoa(smallWest+40), strconv.Itoa(smallNorth),
		strconv.Itoa(smallWest), strconv.Itoa(smallNorth-40), src, eastFirst)
	if gt := gdaltest.Info(t, eastFirst).GeoTransform; gt[1] >= 0 {
		t.Fatalf("geotransform = %v, want east at the left", gt)
	}

	for _, tt := range []struct {
		name                   string
		src                    string
		o                      domain.Outline
		col0, row0, cols, rows int // the window, in pixels from the north west
		southUp, eastFirst     bool
		inside                 func(col, row int) bool // nil: every pixel of the window
	}{
		{name: "the whole image", src: src, o: box(0.25, 0.25, 3.75, 3.75), cols: 4, rows: 4},
		{name: "a part", src: src, o: box(1.25, 0.25, 2.75, 1.75), col0: 1, cols: 2, rows: 2},
		{name: "past all edges", src: src, o: box(-1.75, -1.75, 5.75, 5.75), col0: -2, row0: -2, cols: 8, rows: 8},
		{name: "past one edge", src: src, o: box(2.25, 1.25, 5.75, 2.75), col0: 2, row0: 1, cols: 4, rows: 2},
		{name: "a triangle", src: src, o: triangle, cols: 5, rows: 5,
			inside: func(col, row int) bool { return col+row <= 3 }},
		{name: "south at the top", src: southUp, o: box(1.25, 0.25, 3.75, 2.75), col0: 1, cols: 3, rows: 3,
			southUp: true},
		{name: "east at the left", src: eastFirst, o: box(1.25, 0.25, 3.75, 2.75), col0: 1, cols: 3, rows: 3,
			eastFirst: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := ndviOf(t, tt.src, 1, 2, tt.o)
			picture := classImage(t, got.Picture)
			checkExtent(t, got.Picture.Extent, [4]float64{
				float64(smallWest + 10*tt.col0), float64(smallNorth - 10*(tt.row0+tt.rows)),
				float64(smallWest + 10*(tt.col0+tt.cols)), float64(smallNorth - 10*tt.row0)}, 1e-6)
			if len(picture) != tt.rows || len(picture[0]) != tt.cols {
				t.Fatalf("size = %d x %d, want %d x %d", len(picture[0]), len(picture), tt.cols, tt.rows)
			}
			var counts [5]int
			for y := range tt.rows {
				for x := range tt.cols {
					col, row := tt.col0+x, tt.row0+y // from the north
					want := 0
					if col >= 0 && col < 4 && row >= 0 && row < 4 && (tt.inside == nil || tt.inside(col, row)) {
						fileRow := row
						if tt.southUp {
							fileRow = 3 - row
						}
						fileCol := col
						if tt.eastFirst {
							fileCol = 3 - col
						}
						want = classPattern[fileRow][fileCol]
					}
					counts[want]++
					if picture[y][x] != want {
						t.Errorf("pixel %d,%d has class %d, want %d", x, y, picture[y][x], want)
					}
				}
			}
			if got.Classes != [4]int(counts[1:]) {
				t.Errorf("Classes = %v, the picture has %v", got.Classes, counts[1:])
			}
		})
	}
}

// An image in another CRS is moved to the map. The place of each pixel of the
// picture is looked up in the image again, so a shift of half a pixel fails.
func TestNDVIPictureOtherCRS(t *testing.T) {
	// 8 x 8 pixels for each value, so that a turn of the grid keeps whole pixels.
	const scale = 8
	for _, tt := range []struct {
		name, crs string
		ullr      [4]string
	}{
		// Far from the middle of zone 51, so that the grid is turned on the map.
		{"UTM", "EPSG:32651", [4]string{"700000", "5000000", "700320", "4999680"}},
		// In degrees, with pixels that are not square.
		{"degrees", "EPSG:4326", [4]string{"121", "45", "121.004", "44.998"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			src := filepath.Join(t.TempDir(), "other.tif")
			gdaltest.Run(t, "gdal_translate", "-q", "-outsize", "800%", "800%", "-r", "near", "-a_srs", tt.crs,
				"-a_ullr", tt.ullr[0], tt.ullr[1], tt.ullr[2], tt.ullr[3], small(t, 2, patterned), src)

			// A box on the map around the whole image.
			west, south := math.Inf(1), math.Inf(1)
			east, north := math.Inf(-1), math.Inf(-1)
			for _, p := range [][2]float64{{0, 0}, {32, 0}, {0, 32}, {32, 32}} {
				out := gdaltransform(t, src, []gdal.Point{{X: p[0], Y: p[1]}}, false)[0]
				west, east = math.Min(west, out.X), math.Max(east, out.X)
				south, north = math.Min(south, out.Y), math.Max(north, out.Y)
			}
			marginX, marginY := (east-west)/10, (north-south)/10
			west, east, south, north = west-marginX, east+marginX, south-marginY, north+marginY
			o := domain.Outline{{X: west, Y: north}, {X: east, Y: north}, {X: east, Y: south}, {X: west, Y: south}}

			got := ndviOf(t, src, 1, 2, o)
			picture := classImage(t, got.Picture)
			e := got.Picture.Extent
			if e[0] > west || e[1] > south || e[2] < east || e[3] < north {
				t.Errorf("extent = %v does not hold the parcel %v", e, []float64{west, south, east, north})
			}

			height, width := len(picture), len(picture[0])
			dx, dy := (e[2]-e[0])/float64(width), (e[3]-e[1])/float64(height)
			var centres []gdal.Point
			for y := range height {
				for x := range width {
					centres = append(centres, gdal.Point{X: e[0] + (float64(x)+0.5)*dx, Y: e[3] - (float64(y)+0.5)*dy})
				}
			}
			var seen [5]int
			checked := 0
			for i, p := range gdaltransform(t, src, centres, true) {
				// Too near to an edge of a pixel to say which one it is.
				near := func(v float64) bool { return math.Abs(v-math.Round(v)) < 0.01 }
				if near(p.X) || near(p.Y) {
					continue
				}
				checked++
				want := 0
				if p.X > 0 && p.X < 4*scale && p.Y > 0 && p.Y < 4*scale {
					want = classPattern[int(p.Y)/scale][int(p.X)/scale]
				}
				seen[want]++
				if got := picture[i/width][i%width]; got != want {
					t.Fatalf("pixel %d,%d is at %.3f,%.3f of the image: class %d, want %d",
						i%width, i/width, p.X, p.Y, got, want)
				}
			}
			if checked < width*height*9/10 || slices.Min(seen[1:]) < scale*scale {
				t.Errorf("checked %d of %d pixels, classes %v", checked, width*height, seen)
			}
		})
	}
}

// gdaltransform converts pixel positions of src to the map, or, with inverse,
// the other way.
func gdaltransform(t *testing.T, src string, points []gdal.Point, inverse bool) []gdal.Point {
	t.Helper()
	out, err := testRenderer.gdal().Transform(context.Background(), upload(src), points,
		gdal.TransformOptions{To: gdal.WebMercator, Inverse: inverse})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The picture of the large test image and the counts come from the same pixels.
func TestNDVIPictureAgreesWithTheCounts(t *testing.T) {
	for name, src := range map[string]string{
		"UTM":     testdata("multispectral_4band.tif"),
		"degrees": inDegreesImage(t),
	} {
		t.Run(name, func(t *testing.T) {
			got := ndviOf(t, src, 3, 4, pastTheWestEdge)
			var counts [5]int
			for _, row := range classImage(t, got.Picture) {
				for _, c := range row {
					counts[c]++
				}
			}
			coloured := counts[1] + counts[2] + counts[3] + counts[4]
			for i, n := range got.Classes {
				share := float64(counts[i+1])/float64(coloured) - float64(n)/float64(got.Valid)
				if math.Abs(share) > 0.005 {
					t.Errorf("class %d: %d of %d coloured pixels, %d of %d counted",
						i+1, counts[i+1], coloured, n, got.Valid)
				}
			}
		})
	}
}

func TestNDVINoPicture(t *testing.T) {
	for name, tt := range map[string]struct {
		src string
		o   domain.Outline
	}{
		"no data":              {small(t, 2, func(int, int, int) uint16 { return 0 }), box(0.25, 0.25, 3.75, 3.75)},
		"no pixel inside":      {small(t, 2, patterned), box(1.1, 1.1, 1.3, 1.3)},
		"only past the pixels": {small(t, 2, patterned), box(1.1, 1.1, 1.9, 1.9)}, // the pixel without data
	} {
		t.Run(name, func(t *testing.T) {
			if got := ndviOf(t, tt.src, 1, 2, tt.o); got.Valid != 0 || got.Picture != nil {
				t.Errorf("NDVI() = %+v, want no picture", got)
			}
		})
	}
}

// The longest side of a picture is at most 4096.
func TestNDVIPictureMadeSmaller(t *testing.T) {
	got := ndviOf(t, small(t, 2, patterned), 1, 2, box(0.25, 0.25, 4999.75, 3.75))
	picture := classImage(t, got.Picture)
	// 5000 x 4 pixels become 4096 x 3.
	if len(picture) != 3 || len(picture[0]) != 4096 {
		t.Fatalf("size = %d x %d, want 4096 x 3", len(picture[0]), len(picture))
	}
	checkExtent(t, got.Picture.Extent, [4]float64{smallWest, smallNorth - 40, smallWest + 50_000, smallNorth}, 1e-6)
	// The first 4 columns of the image are the first 40 m. Row 1 of the picture
	// has its centre 20 m from the north, in row 2 of the image.
	for x, col := range map[int]int{0: 0, 1: 1, 2: 3} {
		if want := classPattern[2][col]; picture[1][x] != want {
			t.Errorf("pixel %d,1 has class %d, want %d", x, picture[1][x], want)
		}
	}
	if picture[1][4] != 0 || picture[1][4095] != 0 {
		t.Errorf("past the image: classes %d and %d, want 0", picture[1][4], picture[1][4095])
	}
}

// A cancel at each command of the picture stops the calculation, and no file stays.
func TestNDVIPictureCancelled(t *testing.T) {
	src := testdata("multispectral_4band.tif")
	tmp := t.TempDir()
	for _, name := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(name, tmp)
	}
	var commands []gdal.Command
	var stopAt int
	var cancel context.CancelFunc
	r := Renderer{Timeout: time.Minute, trace: func(c gdal.Command) {
		commands = append(commands, c)
		if len(commands) == stopAt {
			cancel()
		}
	}}
	run := func() error {
		var ctx context.Context
		ctx, cancel = context.WithCancel(context.Background())
		defer cancel()
		commands = nil
		_, err := r.NDVI(ctx, src, 3, 4, insideTheImage)
		return err
	}
	if err := run(); err != nil {
		t.Fatalf("NDVI() error: %v", err)
	}
	all := len(commands)
	cut := slices.IndexFunc(commands, func(c gdal.Command) bool { return c.Tool == "gdalwarp" })
	// gdal_translate of the values, then the three commands of the picture.
	first := cut + 3
	if cut < 0 || all != first+2 {
		t.Fatalf("%d commands, the outline is command %d: no commands for a picture", all, cut+1)
	}
	for stopAt = first; stopAt <= all; stopAt++ {
		if err := run(); !errors.Is(err, context.Canceled) {
			t.Errorf("cancel at command %d: error = %v", stopAt, err)
		}
		if len(commands) != stopAt {
			t.Errorf("cancel at command %d: %d commands ran", stopAt, len(commands))
		}
		if names := fileNames(t, tmp); len(names) != 0 {
			t.Errorf("cancel at command %d: temporary folder holds %v", stopAt, names)
		}
	}
}
