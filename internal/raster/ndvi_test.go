package raster

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// The small images of these tests have pixels of 10 m and their upper left
// corner here, in EPSG:3857.
const smallWest, smallNorth = 1_000_000, 1_000_040

// small makes a 4 x 4 UInt16 image in EPSG:3857 from the values that value
// gives for each band, from 1. options are more options of gdal_translate.
func small(t *testing.T, bands int, value func(band, col, row int) uint16, options ...string) string {
	t.Helper()
	dir := t.TempDir()
	var data []byte
	for band := 1; band <= bands; band++ {
		for row := range 4 {
			for col := range 4 {
				data = binary.LittleEndian.AppendUint16(data, value(band, col, row))
			}
		}
	}
	header := fmt.Sprintf("ENVI\nsamples = 4\nlines = 4\nbands = %d\nheader offset = 0\n"+
		"data type = 12\ninterleave = bsq\nbyte order = 0\n", bands)
	raw, dst := filepath.Join(dir, "in.raw"), filepath.Join(dir, "small.tif")
	for name, content := range map[string][]byte{raw: data, filepath.Join(dir, "in.hdr"): []byte(header)} {
		if err := os.WriteFile(name, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"-q", "-a_srs", "EPSG:3857", "-a_ullr", strconv.Itoa(smallWest), strconv.Itoa(smallNorth),
		strconv.Itoa(smallWest + 40), strconv.Itoa(smallNorth - 40)}
	gdaltest.Run(t, "gdal_translate", append(append(args, options...), raw, dst)...)
	return dst
}

// box is a rectangle in the pixels of a small image, as an outline.
func box(col0, row0, col1, row1 float64) domain.Outline {
	x0, x1 := smallWest+10*col0, smallWest+10*col1
	y0, y1 := smallNorth-10*row0, smallNorth-10*row1
	return domain.Outline{{X: x0, Y: y0}, {X: x1, Y: y0}, {X: x1, Y: y1}, {X: x0, Y: y1}}
}

// slope is a small image where each pixel has its own NDVI, so that a shift by
// one pixel changes the mean.
func slope(band, col, row int) uint16 {
	if band == 1 {
		return 10
	}
	return uint16(20 + 10*row + col)
}

// meanOfSlope is the mean NDVI of the pixels of slope in these columns and rows.
func meanOfSlope(col0, col1, row0, row1 int) float64 {
	var sum float64
	var n int
	for row := row0; row <= row1; row++ {
		for col := col0; col <= col1; col++ {
			nir := float64(slope(2, col, row))
			sum += (nir - 10) / (nir + 10)
			n++
		}
	}
	return sum / float64(n)
}

func ndviOf(t *testing.T, src string, red, nir int, o domain.Outline) domain.NDVIResult {
	t.Helper()
	got, err := testRenderer.NDVI(context.Background(), src, red, nir, o)
	if err != nil {
		t.Fatalf("NDVI() error: %v", err)
	}
	return got
}

func checkCounts(t *testing.T, got domain.NDVIResult, pixels, valid int, mean float64) {
	t.Helper()
	if got.Pixels != pixels || got.Valid != valid || math.Abs(got.Mean-mean) > 1e-9 {
		t.Errorf("NDVI() = %d pixels, %d valid, mean %.10f, want %d, %d, %.10f",
			got.Pixels, got.Valid, got.Mean, pixels, valid, mean)
	}
}

// The outlines of the design, on testdata/multispectral_4band.tif.
var (
	insideTheImage = domain.Outline{{X: 13467837.006, Y: 1668050.045}, {X: 13469082.842, Y: 1667952.044},
		{X: 13469203.217, Y: 1666507.865}, {X: 13467951.041, Y: 1666397.723}}
	pastTheWestEdge = domain.Outline{{X: 13467213.544, Y: 1668044.388}, {X: 13469082.842, Y: 1667952.044},
		{X: 13469203.217, Y: 1666507.865}, {X: 13467124.982, Y: 1666390.236}}
)

// inDegreesImage is the test image in degrees, with pixels that are not square.
func inDegreesImage(t *testing.T) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "degrees.tif")
	gdaltest.Run(t, "gdalwarp", "-q", "-t_srs", "EPSG:4326", "-tr", "0.0001", "0.00013", "-r", "near",
		testdata("multispectral_4band.tif"), dst)
	return dst
}

func TestNDVIKnownNumbers(t *testing.T) {
	src := testdata("multispectral_4band.tif")

	got := ndviOf(t, src, 3, 4, insideTheImage)
	checkCounts(t, got, 17980, 17711, 0.5116765629)
	if math.Abs(got.StdDev-0.6148239386) > 1e-9 || math.Abs(got.Min+0.994012) > 5e-7 ||
		math.Abs(got.Max-0.972077) > 5e-7 || got.Classes != [4]int{4668, 44, 4, 12995} {
		t.Errorf("NDVI() = %+v", got)
	}

	checkCounts(t, ndviOf(t, src, 3, 4, pastTheWestEdge), 28424, 23976, 0.5160823771)
	checkCounts(t, ndviOf(t, inDegreesImage(t), 3, 4, pastTheWestEdge), 18352, 15491, 0.5159682707)
}

func TestNDVIPastTheEdges(t *testing.T) {
	// Without NoData, so that only the masks say where the image ends.
	src := small(t, 2, slope)
	withNoData := small(t, 2, slope, "-a_nodata", "0")
	for _, tt := range []struct {
		name                   string
		o                      domain.Outline
		pixels, valid          int
		col0, col1, row0, row1 int // the pixels of the image inside the box
	}{
		{"inside", box(1.25, 0.25, 2.75, 1.75), 4, 4, 1, 2, 0, 1},
		{"west", box(-1.75, 1.25, 1.75, 2.75), 8, 4, 0, 1, 1, 2},
		{"east", box(2.25, 1.25, 5.75, 2.75), 8, 4, 2, 3, 1, 2},
		{"north", box(1.25, -1.75, 2.75, 1.75), 8, 4, 1, 2, 0, 1},
		{"south", box(1.25, 2.25, 2.75, 5.75), 8, 4, 1, 2, 2, 3},
		{"all four", box(-1.75, -1.75, 5.75, 5.75), 64, 16, 0, 3, 0, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mean := meanOfSlope(tt.col0, tt.col1, tt.row0, tt.row1)
			checkCounts(t, ndviOf(t, src, 1, 2, tt.o), tt.pixels, tt.valid, mean)
			checkCounts(t, ndviOf(t, withNoData, 1, 2, tt.o), tt.pixels, tt.valid, mean)
		})
	}
}

func TestNDVINoDataInOneBand(t *testing.T) {
	// Red has no data at 1,1 and near infrared at 2,2.
	src := small(t, 2, func(band, col, row int) uint16 {
		if band == 1 && col == 1 && row == 1 || band == 2 && col == 2 && row == 2 {
			return 0
		}
		return uint16(band * 10)
	}, "-a_nodata", "0")
	got := ndviOf(t, src, 1, 2, box(0.25, 0.25, 3.75, 3.75))
	checkCounts(t, got, 16, 14, 1.0/3)
}

func TestNDVIAlphaBand(t *testing.T) {
	// Band 3 is alpha, with 0 at two corners. Red has no data at 1,1.
	value := func(band, col, row int) uint16 {
		switch {
		case band == 3 && col == row && (col == 0 || col == 3):
			return 0
		case band == 3:
			return 255
		case band == 1 && col == 1 && row == 1:
			return 0
		}
		return uint16(band * 10)
	}
	for name, tt := range map[string]struct {
		options []string
		valid   int
		mean    float64
	}{
		// Without NoData, red 0 is a value, and the NDVI there is 1.
		"without NoData": {nil, 14, (13.0/3 + 1) / 14},
		"with NoData":    {[]string{"-a_nodata", "0"}, 13, 1.0 / 3},
	} {
		t.Run(name, func(t *testing.T) {
			src := small(t, 3, value, append([]string{"-colorinterp", "gray,undefined,alpha"}, tt.options...)...)
			if got := gdaltest.Info(t, src).Bands[2].ColorInterp; got != "Alpha" {
				t.Fatalf("band 3 is %s", got)
			}
			checkCounts(t, ndviOf(t, src, 1, 2, box(0.25, 0.25, 3.75, 3.75)), 16, tt.valid, tt.mean)
			checkCounts(t, ndviOf(t, src, 1, 2, box(-1.75, -1.75, 5.75, 5.75)), 64, tt.valid, tt.mean)
		})
	}
}

// Masked pixels are inside, and have no data.
func TestNDVIInternalMask(t *testing.T) {
	// Band 3 becomes the mask: 0 in the first column.
	three := small(t, 3, func(band, col, row int) uint16 {
		switch {
		case band < 3:
			return slope(band, col, row)
		case col == 0:
			return 0
		}
		return 255
	})
	src := filepath.Join(t.TempDir(), "masked.tif")
	gdaltest.Run(t, "gdal_translate", "-q", "--config", "GDAL_TIFF_INTERNAL_MASK", "YES",
		"-b", "1", "-b", "2", "-mask", "3", three, src)
	if info := string(gdaltest.Run(t, "gdalinfo", src)); !strings.Contains(info, "PER_DATASET") {
		t.Fatalf("no mask: %s", info)
	}
	if _, err := os.Stat(src + ".msk"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the mask is not inside the file: %v", err)
	}
	checkCounts(t, ndviOf(t, src, 1, 2, box(0.25, 0.25, 3.75, 3.75)), 16, 12, meanOfSlope(1, 3, 0, 3))
}

// Outline.Check accepts a corner that is 1 nanometre from another side. In the
// pixels of this image, it is on the other side of it.
var nanometreGap = domain.Outline{{X: 13468000, Y: 1667000}, {X: 13469000, Y: 1667000},
	{X: 13469000, Y: 1668000}, {X: 13468500, Y: 1667000.000000001}, {X: 13468000, Y: 1668000}}

func TestNDVICutlineRefused(t *testing.T) {
	if err := nanometreGap.Check(); err != nil {
		t.Fatalf("Check() = %v", err)
	}
	_, err := testRenderer.NDVI(context.Background(), testdata("multispectral_4band.tif"), 3, 4, nanometreGap)
	if !errors.Is(err, domain.ErrCrosses) {
		t.Errorf("NDVI() error = %v, want ErrCrosses", err)
	}
}

func TestNDVISmallerThanAPixel(t *testing.T) {
	got := ndviOf(t, small(t, 2, slope), 1, 2, box(1.1, 1.1, 1.3, 1.3))
	if got != (domain.NDVIResult{}) {
		t.Errorf("NDVI() = %+v, want no pixels", got)
	}
}

func TestNDVIOutside(t *testing.T) {
	src := small(t, 2, slope)
	world := domain.Outline{{X: -8_000_000, Y: 4_000_000}, {X: -7_999_000, Y: 4_000_000}, {X: -7_999_000, Y: 3_999_000}}
	south := domain.Outline{{X: -6_000_000, Y: -2_000_000}, {X: -5_999_000, Y: -2_000_000}, {X: -5_999_000, Y: -1_999_000}}
	for name, tt := range map[string]struct {
		src string
		o   domain.Outline
	}{
		// Each shares an edge with the image, and no pixel.
		"west of it":                 {src, box(-2, 1, 0, 2)},
		"east of it":                 {src, box(4.001, 1, 6, 2)},
		"north of it":                {src, box(1, -2, 2, -0.001)},
		"south of it":                {src, box(1, 4.001, 2, 6)},
		"another continent":          {testdata("multispectral_4band.tif"), world},
		"the other side of earth":    {testdata("multispectral_4band.tif"), south},
		"another continent, degrees": {inDegreesImage(t), world},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := testRenderer.NDVI(context.Background(), tt.src, 1, 2, tt.o)
			if !errors.Is(err, domain.ErrOutsideParcel) {
				t.Errorf("NDVI() error = %v, want ErrOutsideParcel", err)
			}
		})
	}
}

func TestNDVITooLarge(t *testing.T) {
	src := small(t, 2, slope)
	// The box of 2000 x 2000 pixels is the largest that is measured.
	got := ndviOf(t, src, 1, 2, box(0.25, 0.25, 1999.75, 1999.75))
	checkCounts(t, got, 4_000_000, 16, meanOfSlope(0, 3, 0, 3))

	// 10 m on the map is this much on the ground at the centre of the image.
	side := 10 * math.Cos(2*math.Atan(math.Exp((smallNorth-20)/6378137.0))-math.Pi/2)
	hectares := 4_000_000 * side * side / 10_000 // about 39,000
	want := int(math.Round(hectares/1000)) * 1000
	for name, o := range map[string]domain.Outline{
		"one row more":     box(0.25, 0.25, 1999.75, 2000.75),
		"the whole world":  box(-1_900_000, -1_800_000, 1_900_000, 1_800_000),
		"past the corners": box(-1500, -1500, 1500, 1500),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := testRenderer.NDVI(context.Background(), src, 1, 2, o)
			var large domain.TooLargeError
			if !errors.As(err, &large) || large.Hectares != want {
				t.Errorf("NDVI() error = %v, want TooLargeError with %d hectares", err, want)
			}
		})
	}
}

func TestNDVIChoice(t *testing.T) {
	located4 := func(options ...string) string {
		return translate(t, "multispectral_4band.tif", options...)
	}
	noCRS := testdata("multispectral_bad_no_crs.tif")
	points := located4("-a_srs", "EPSG:4326", "-gcp", "0", "0", "121", "15", "-gcp", "480", "0", "121.05", "15",
		"-gcp", "0", "480", "121", "14.95")
	rotated := located4("-a_gt", "282610", "10", "1", "1639400", "1", "-10")
	// Another planet: GDAL cannot convert it to the map.
	moon := located4("-a_srs", "IAU_2015:30100", "-a_ullr", "10", "10", "11", "9")
	// Longitudes in degrees, from the west edge to the east edge.
	degrees := func(west, east string) string {
		return located4("-a_srs", "EPSG:4326", "-a_ullr", west, "20", east, "10")
	}
	available := domain.NDVIChoice{Bands: []int{1, 2, 3, 4}, Red: 3, NIR: 4}
	noPosition := domain.NDVIChoice{Reason: domain.ReasonNoPosition}
	for name, tt := range map[string]struct {
		src  string
		want domain.NDVIChoice
	}{
		"the test image":  {testdata("multispectral_4band.tif"), available},
		"in degrees":      {inDegreesImage(t), available},
		"no CRS":          {noCRS, noPosition},
		"control points":  {points, noPosition},
		"rotated":         {rotated, noPosition},
		"the Moon":        {moon, noPosition},
		"0 to 360":        {degrees("0", "360"), noPosition},
		"past 180 east":   {degrees("170", "190"), noPosition},
		"past 180 west":   {degrees("-190", "-170"), noPosition},
		"the whole world": {degrees("-180", "180"), available},
		// As rounding can leave it.
		"the world, rounded": {degrees("-180.0000001", "180.0000001"), available},
		"RGB":                {testdata("scene_c_utm.tif"), domain.NDVIChoice{Reason: domain.ReasonNoNIR}},
		"one band":           {located4("-b", "1"), domain.NDVIChoice{Reason: domain.ReasonOneBand}},
		"RGB without CRS":    {testdata("scene_a_no_crs.tif"), domain.NDVIChoice{Reason: domain.ReasonNoNIR}},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := testRenderer.NDVIChoice(context.Background(), tt.src)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NDVIChoice() = %+v, %v, want %+v", got, err, tt.want)
			}
		})
	}
}

// Every command that opens the upload limits what GDAL reads, and no file stays.
func TestNDVICommands(t *testing.T) {
	src := testdata("multispectral_4band.tif")
	tmp := t.TempDir()
	for _, name := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(name, tmp)
	}
	var commands []gdal.Command
	r := Renderer{Timeout: time.Minute, trace: func(c gdal.Command) { commands = append(commands, c) }}
	empty := func() {
		t.Helper()
		if names := fileNames(t, tmp); len(names) != 0 {
			t.Errorf("temporary folder holds %v", names)
		}
	}

	if _, err := r.NDVI(context.Background(), src, 3, 4, insideTheImage); err != nil {
		t.Fatalf("NDVI() error: %v", err)
	}
	empty()
	opened := 0
	for _, c := range commands {
		if !slices.Contains(c.Args, src) {
			continue
		}
		opened++
		i := slices.Index(c.Args, "-if")
		if !slices.Contains(c.Env, "GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR") ||
			c.Tool != "gdaltransform" && (i < 0 || c.Args[i+1] != "GTiff") {
			t.Errorf("%s %v, env %v", c.Tool, c.Args, c.Env)
		}
	}
	if opened != 3 { // gdalinfo, gdaltransform, gdal_translate
		t.Errorf("%d commands open the upload, want 3", opened)
	}

	// A cancelled request stops the calculation.
	for _, tool := range []string{"gdaltransform", "gdalwarp"} {
		ctx, cancel := context.WithCancel(context.Background())
		commands = nil
		r.trace = func(c gdal.Command) {
			commands = append(commands, c)
			if c.Tool == tool {
				cancel()
			}
		}
		if _, err := r.NDVI(ctx, src, 3, 4, insideTheImage); !errors.Is(err, context.Canceled) {
			t.Errorf("cancel at %s: error = %v", tool, err)
		}
		if last := commands[len(commands)-1].Tool; last != tool {
			t.Errorf("cancel at %s: %s ran after it", tool, last)
		}
		empty()
		cancel()
	}

	late := Renderer{Timeout: time.Nanosecond}
	if _, err := late.NDVI(context.Background(), src, 3, 4, insideTheImage); !errors.Is(err, domain.ErrTimeout) {
		t.Errorf("NDVI() error = %v, want ErrTimeout", err)
	}
	if _, err := late.NDVIChoice(context.Background(), src); !errors.Is(err, domain.ErrTimeout) {
		t.Errorf("NDVIChoice() error = %v, want ErrTimeout", err)
	}
}
