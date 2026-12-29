package raster

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// enviTypes are the numbers that an ENVI header has for the types of the values.
var enviTypes = map[any]int{uint8(0): 1, float32(0): 4, uint16(0): 12}

// bandImage makes original.tif in a new folder, as the server stores an image.
// bands holds the values of each band, row by row. The options of
// gdal_translate say what the file declares.
func bandImage[T uint8 | uint16 | float32](t *testing.T, width int, bands [][]T, options ...string) (src, dir string) {
	t.Helper()
	var data bytes.Buffer
	for _, band := range bands {
		if err := binary.Write(&data, binary.LittleEndian, band); err != nil {
			t.Fatal(err)
		}
	}
	made := t.TempDir()
	raw := filepath.Join(made, "image.raw")
	header := fmt.Sprintf("ENVI\nsamples = %d\nlines = %d\nbands = %d\nheader offset = 0\n"+
		"data type = %d\ninterleave = bsq\nbyte order = 0\n", width, len(bands[0])/width, len(bands), enviTypes[T(0)])
	for path, content := range map[string][]byte{raw: data.Bytes(), filepath.Join(made, "image.hdr"): []byte(header)} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dir = t.TempDir()
	src = filepath.Join(dir, "original.tif")
	gdaltest.Run(t, "gdal_translate", append(append([]string{"-q"}, options...), raw, src)...)
	return src, dir
}

// maskOption makes the second band of the source the internal mask of the file.
var maskOption = []string{"--config", "GDAL_TIFF_INTERNAL_MASK", "YES", "-b", "1", "-mask", "2"}

func bandNumbers(t *testing.T, src, dir string) domain.BandNumbers {
	t.Helper()
	got, err := testRenderer.BandNumbers(context.Background(), src, dir, 1)
	if err != nil {
		t.Fatalf("BandNumbers() error: %v", err)
	}
	// Only the answer stays.
	if names := fileNames(t, dir); !slices.Equal(names, []string{"bands", "original.tif"}) {
		t.Errorf("files in dir = %v, want bands and original.tif", names)
	}
	if names := fileNames(t, filepath.Join(dir, "bands")); !slices.Equal(names, []string{"1.json"}) {
		t.Errorf("files in bands = %v, want 1.json", names)
	}
	return got
}

// checkNumbers compares all but Mean and StdDev, which the tests of
// gdal.Statistics check.
func checkNumbers(t *testing.T, got domain.BandNumbers, minimum, maximum, low, high float64, codes []int) {
	t.Helper()
	if got.Min != minimum || got.Max != maximum || got.Low != low || got.High != high ||
		!reflect.DeepEqual(got.Codes, codes) {
		t.Errorf("BandNumbers() = %+v, want min %v, max %v, low %v, high %v, codes %v",
			got, minimum, maximum, low, high, codes)
	}
}

func TestBandNumbers(t *testing.T) {
	t.Run("16-bit", func(t *testing.T) {
		// Each column holds its number, and 0 is NoData.
		values := make([]uint16, 100*100)
		for i := range values {
			values[i] = uint16(i % 100)
		}
		src, dir := bandImage(t, 100, [][]uint16{values}, "-a_nodata", "0")
		codes := make([]int, 99)
		for i := range codes {
			codes[i] = i + 1
		}
		got := bandNumbers(t, src, dir)
		checkNumbers(t, got, 1, 99, 2, 98, codes)
		if got.Mean != 50 || math.Abs(got.StdDev-math.Sqrt((99*99-1)/12.)) > 1e-9 {
			t.Errorf("mean %v, stddev %v", got.Mean, got.StdDev)
		}
	})

	t.Run("internal mask", func(t *testing.T) {
		src, dir := bandImage(t, 4, [][]uint16{{1, 100, 2, 5}, {255, 0, 255, 255}}, maskOption...)
		checkNumbers(t, bandNumbers(t, src, dir), 1, 5, 1, 2, []int{1, 2, 5})
	})

	// The mask of such a file holds only the internal mask.
	t.Run("internal mask and NoData", func(t *testing.T) {
		src, dir := bandImage(t, 5, [][]uint16{{1, 100, 9, 2, 5}, {255, 0, 255, 255, 255}},
			append([]string{"-a_nodata", "9"}, maskOption...)...)
		got := bandNumbers(t, src, dir)
		if got.Low != 1 || got.High != 2 || !slices.Equal(got.Codes, []int{1, 2, 5}) {
			t.Errorf("BandNumbers() = %+v, want low 1, high 2, codes [1 2 5]", got)
		}
	})

	t.Run("internal mask and NoData, range of whole numbers", func(t *testing.T) {
		src, dir := bandImage(t, 5, [][]uint16{{1, 100, 9, 2, 5}, {255, 0, 255, 255, 255}},
			append([]string{"-a_nodata", "9"}, maskOption...)...)
		checkNumbers(t, bandNumbers(t, src, dir), 1, 5, 1, 2, []int{1, 2, 5})
	})

	t.Run("internal mask and Float32 NoData", func(t *testing.T) {
		// The text "0.1" is not the Float64 of the Float32 value.
		src, dir := bandImage(t, 4, [][]float32{{0.1, 3, 4, 5}, {255, 255, 255, 255}},
			append([]string{"-a_nodata", "0.1"}, maskOption...)...)
		checkNumbers(t, bandNumbers(t, src, dir), 3, 5, 3, 4, []int{3, 4, 5})
	})

	t.Run("NaN", func(t *testing.T) {
		src, dir := bandImage(t, 4, [][]float32{{1.5, float32(math.NaN()), 2.5, 3.5}})
		checkNumbers(t, bandNumbers(t, src, dir), 1.5, 3.5, 1.5, 2.5, nil)
	})

	t.Run("infinite", func(t *testing.T) {
		inf := float32(math.Inf(1))
		src, dir := bandImage(t, 4, [][]float32{{1, inf, -inf, 5}})
		checkNumbers(t, bandNumbers(t, src, dir), 1, 5, 1, 1, []int{1, 5})
	})

	// The small version of a large image can miss every value. The band still has
	// values: then all pixels give the range of the small version too.
	t.Run("the small version has no value", func(t *testing.T) {
		// Two rows: GDAL reads the second one for the small version.
		values := make([]uint8, 2*4096)
		values[0] = 7
		src, dir := bandImage(t, 4096, [][]uint8{values}, "-a_nodata", "0")
		checkNumbers(t, bandNumbers(t, src, dir), 7, 7, 7, 7, nil)
	})
}

// The small copies in a file can be averages: codes that do not exist.
func TestBandNumbersAveragedOverviews(t *testing.T) {
	const width, height = 4200, 100
	values := make([]uint8, width*height)
	for i := range values {
		values[i] = 1 + 8*uint8(i%2)
	}
	src, dir := bandImage(t, width, [][]uint8{values})
	gdaltest.Run(t, "gdaladdo", "-q", "-r", "average", src, "2", "4")

	got := bandNumbers(t, src, dir)
	checkNumbers(t, got, 1, 9, 1, 9, []int{1, 9})
	if got.Mean != 5 {
		t.Errorf("mean = %v, want 5", got.Mean)
	}
}

func TestBandNumbersTwice(t *testing.T) {
	src, dir := bandImage(t, 3, [][]float32{{1.5, 2, 3}})
	commands := 0
	r := Renderer{Timeout: time.Minute, trace: func(gdal.Command) { commands++ }}
	first, err := r.BandNumbers(context.Background(), src, dir, 1)
	if err != nil || commands == 0 {
		t.Fatalf("BandNumbers() error %v after %d commands", err, commands)
	}
	commands = 0
	again, err := r.BandNumbers(context.Background(), src, dir, 1)
	if err != nil || !reflect.DeepEqual(again, first) || commands != 0 {
		t.Errorf("second BandNumbers() = %+v, %v after %d commands, want %+v and none", again, err, commands, first)
	}
}

func TestBandNumbersFailures(t *testing.T) {
	// check also sees that no file of the calculation stays.
	check := func(t *testing.T, r Renderer, src, dir string, want error) {
		t.Helper()
		if _, err := r.BandNumbers(context.Background(), src, dir, 1); !errors.Is(err, want) {
			t.Errorf("BandNumbers() error = %v, want %v", err, want)
		}
		if names := fileNames(t, dir); !slices.Equal(names, []string{"original.tif"}) &&
			!slices.Equal(names, []string{"bands", "original.tif"}) {
			t.Errorf("files in dir = %v", names)
		}
		if found, _ := filepath.Glob(filepath.Join(dir, "bands", "*")); len(found) != 0 {
			t.Errorf("files in bands = %v, want none", found)
		}
	}

	t.Run("only NoData", func(t *testing.T) {
		src, dir := bandImage(t, 2, [][]uint16{{0, 0}}, "-a_nodata", "0")
		check(t, testRenderer, src, dir, domain.ErrNoValues)
	})

	t.Run("only infinite", func(t *testing.T) {
		src, dir := bandImage(t, 2, [][]float32{{float32(math.Inf(1)), float32(math.Inf(-1))}})
		check(t, testRenderer, src, dir, domain.ErrNoValues)
	})

	t.Run("time limit", func(t *testing.T) {
		src, dir := bandImage(t, 2, [][]uint16{{1, 2}})
		check(t, Renderer{Timeout: time.Nanosecond}, src, dir, domain.ErrTimeout)
	})

	t.Run("fully masked", func(t *testing.T) {
		src, dir := bandImage(t, 2, [][]uint16{{1, 2}, {0, 0}}, maskOption...)
		check(t, testRenderer, src, dir, domain.ErrNoValues)
	})

	// GDAL gives no statistics for damaged data, as for a band without values.
	t.Run("damaged pixels", func(t *testing.T) {
		src := translate(t, "multispectral_4band.tif", "-co", "COMPRESS=DEFLATE")
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		copy(data[len(data)/2:], bytes.Repeat([]byte{0xFF}, 4000))
		dir := t.TempDir()
		original := filepath.Join(dir, "original.tif")
		if err := os.WriteFile(original, data, 0o600); err != nil {
			t.Fatal(err)
		}
		check(t, testRenderer, original, dir, domain.ErrUnreadable)
	})
}

// Almost every pixel of this large image is NoData, and the small version misses
// the only value.
func TestBandNumbersAlmostEmpty(t *testing.T) {
	const side = 3000
	values := make([]uint8, side*side)
	values[side+1] = 7
	src, dir := bandImage(t, side, [][]uint8{values}, "-a_nodata", "0")
	checkNumbers(t, bandNumbers(t, src, dir), 7, 7, 7, 7, nil)
}

// The same with an internal mask in place of NoData.
func TestBandNumbersAlmostFullyMasked(t *testing.T) {
	const side = 3000
	values, mask := make([]uint8, side*side), make([]uint8, side*side)
	values[side+1], mask[side+1] = 7, 255
	src, dir := bandImage(t, side, [][]uint8{values, mask}, maskOption...)
	checkNumbers(t, bandNumbers(t, src, dir), 7, 7, 7, 7, nil)
}
