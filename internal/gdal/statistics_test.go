package gdal_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// floatTIFF makes a Float32 GeoTIFF of one row with the values of each band. The
// options of gdal_translate say what the file declares.
func floatTIFF(t *testing.T, bands [][]float32, options ...string) string {
	t.Helper()
	var data bytes.Buffer
	for _, band := range bands {
		if err := binary.Write(&data, binary.LittleEndian, band); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	raw, src := filepath.Join(dir, "image.raw"), filepath.Join(t.TempDir(), "original.tif")
	header := fmt.Sprintf("ENVI\nsamples = %d\nlines = 1\nbands = %d\nheader offset = 0\n"+
		"data type = 4\ninterleave = bsq\nbyte order = 0\n", len(bands[0]), len(bands))
	for path, content := range map[string][]byte{raw: data.Bytes(), filepath.Join(dir, "image.hdr"): []byte(header)} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gdaltest.Run(t, "gdal_translate", append(append([]string{"-q"}, options...), raw, src)...)
	return src
}

func TestStatistics(t *testing.T) {
	inf, nan := float32(math.Inf(1)), float32(math.NaN())
	one := func(values ...float32) [][]float32 { return [][]float32{values} }
	// The second band of the source becomes the internal mask of the file.
	mask := []string{"--config", "GDAL_TIFF_INTERNAL_MASK", "YES", "-b", "1", "-mask", "2"}
	// 1, 2 and 5: what stays of the values below.
	oneTwoFive := gdal.Statistics{Min: 1, Max: 5, Mean: 8. / 3, StdDev: math.Sqrt(26. / 9)}
	// 1 and 5.
	oneFive := gdal.Statistics{Min: 1, Max: 5, Mean: 3, StdDev: 2}

	maskAndNoData := func() [][]float32 { return [][]float32{{1, 100, 9, 2, 5}, {255, 0, 255, 255, 255}} }
	typed := func(dataType string) []string {
		return append([]string{"-ot", dataType, "-a_nodata", "9"}, mask...)
	}

	tests := []struct {
		name     string
		bands    [][]float32
		options  []string
		band     int
		want     gdal.Statistics
		ok       bool
		commands int
	}{
		{"NoData", one(1, 2, -9999, 5), []string{"-a_nodata", "-9999"}, 1, oneTwoFive, true, 2},
		{"NaN", one(1, 2, nan, 5), nil, 1, oneTwoFive, true, 2},
		{"second band", [][]float32{{7, 7, 7, 7}, {1, 2, 2, 5}}, nil, 2,
			gdal.Statistics{Min: 1, Max: 5, Mean: 2.5, StdDev: 1.5}, true, 2},
		{"internal mask", [][]float32{{1, 100, 2, 5}, {255, 0, 255, 255}}, mask, 1, oneTwoFive, true, 2},
		{"mask and NoData", [][]float32{{1, 100, -9999, 5}, {255, 0, 255, 255}},
			append([]string{"-a_nodata", "-9999"}, mask...), 1, oneFive, true, 2},
		{"small values", one(0.000123456, 0.000123456), nil, 1,
			gdal.Statistics{Min: float64(float32(0.000123456)), Max: float64(float32(0.000123456)),
				Mean: float64(float32(0.000123456))}, true, 2},
		// GDAL would answer with the numbers that the file holds.
		{"wrong numbers in the file", one(1, 2, nan, 5), nil, 1, oneTwoFive, true, 2},

		{"infinite", one(1, inf, -inf, 5), nil, 1, oneFive, true, 3},
		{"infinite and NoData", one(1, inf, -9999, 5), []string{"-a_nodata", "-9999"}, 1, oneFive, true, 2},
		{"infinite and mask", [][]float32{{1, inf, 100, 5}, {255, 255, 0, 255}}, mask, 1, oneFive, true, 3},
		{"infinite, NoData and mask", [][]float32{{1, inf, 100, -9999, -inf, 5}, {255, 255, 0, 255, 255, 255}},
			append([]string{"-a_nodata", "-9999"}, mask...), 1, oneFive, true, 2},
		{"infinite and NaN as NoData", one(1, inf, nan, 5), []string{"-a_nodata", "nan"}, 1, oneFive, true, 2},
		{"infinite as NoData", one(1, inf, -inf, 5), []string{"-a_nodata", "inf"}, 1, oneFive, true, 2},
		{"infinite and the lowest number as NoData", one(1, inf, -math.MaxFloat32, 5),
			[]string{"-a_nodata", "-3.4028234663852886e+38"}, 1, oneFive, true, 2},

		// GDAL matches this value only when the mapping has the number of the pixel.
		{"NoData with a fraction", one(0.1, 1, 2, 5), []string{"-a_nodata", "0.1"}, 1, oneTwoFive, true, 2},
		{"rounded lowest number as NoData", one(-math.MaxFloat32, 1, 2, 5), []string{"-a_nodata", "-3.4e+38"}, 1,
			oneTwoFive, true, 2},
		// GDAL uses only one of the mask and NoData, for most types.
		{"mask and NoData, Byte", maskAndNoData(), typed("Byte"), 1, oneTwoFive, true, 2},
		{"mask and NoData, UInt16", maskAndNoData(), typed("UInt16"), 1, oneTwoFive, true, 2},
		{"mask and NoData, Int16", maskAndNoData(), typed("Int16"), 1, oneTwoFive, true, 2},
		{"mask and NoData, Float32", maskAndNoData(), typed("Float32"), 1, oneTwoFive, true, 2},
		{"mask and NoData, Float64", maskAndNoData(), typed("Float64"), 1, oneTwoFive, true, 2},
		{"infinite, NoData and mask, Float64", [][]float32{{1, inf, 100, -9999, -inf, 5}, {255, 255, 0, 255, 255, 255}},
			append([]string{"-ot", "Float64", "-a_nodata", "-9999"}, mask...), 1, oneFive, true, 2},
		// Through a plain VRT GDAL finds no value here.
		{"almost empty", one(oneValue(4096)...), []string{"-a_nodata", "0"}, 1,
			gdal.Statistics{Min: 7, Max: 7, Mean: 7}, true, 2},

		{"only NoData", one(-9999, -9999), []string{"-a_nodata", "-9999"}, 1, gdal.Statistics{}, false, 2},
		{"only NaN", one(nan, nan), nil, 1, gdal.Statistics{}, false, 3},
		{"only infinite", one(inf, -inf), nil, 1, gdal.Statistics{}, false, 3},
		{"fully masked", [][]float32{{1, 2}, {0, 0}}, mask, 1, gdal.Statistics{}, false, 3},
		// Through a plain VRT GDAL finds no value here.
		{"almost fully masked", [][]float32{oneValue(4096), oneValue(4096)}, mask, 1,
			gdal.Statistics{Min: 7, Max: 7, Mean: 7}, true, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := floatTIFF(t, tt.bands, tt.options...)
			if tt.name == "wrong numbers in the file" {
				src = withStatistics(t, src)
			}
			commands := 0
			client := gdal.Client{Timeout: time.Minute, Trace: func(gdal.Command) { commands++ }}
			got, ok, err := client.Statistics(context.Background(),
				gdal.Input{Path: src, Upload: true, TIFFOnly: true}, tt.band, 0)
			if err != nil || ok != tt.ok {
				t.Fatalf("Statistics() = %+v, %v, %v, want ok %v", got, ok, err, tt.ok)
			}
			// GDAL writes 14 digits.
			near := func(a, b float64) bool { return math.Abs(a-b) <= 1e-12*math.Max(1, math.Abs(b)) }
			if !near(got.Min, tt.want.Min) || !near(got.Max, tt.want.Max) ||
				!near(got.Mean, tt.want.Mean) || !near(got.StdDev, tt.want.StdDev) {
				t.Errorf("Statistics() = %+v, want %+v", got, tt.want)
			}
			if commands != tt.commands {
				t.Errorf("%d commands, want %d", commands, tt.commands)
			}
			// Nothing stays next to the original.
			entries, err := os.ReadDir(filepath.Dir(src))
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 {
				t.Errorf("folder of the original has %v, want only the original", entries)
			}
		})
	}
}

// oneValue returns n values of which only the first is not 0.
func oneValue(n int) []float32 {
	values := make([]float32, n)
	values[0] = 7
	return values
}

// withStatistics makes a copy of src that holds wrong statistics.
func withStatistics(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	vrt, dst := filepath.Join(dir, "stored.vrt"), filepath.Join(t.TempDir(), "original.tif")
	content := `<VRTDataset rasterXSize="4" rasterYSize="1"><VRTRasterBand dataType="Float32" band="1"><Metadata>` +
		`<MDI key="STATISTICS_MINIMUM">100</MDI><MDI key="STATISTICS_MAXIMUM">200</MDI>` +
		`<MDI key="STATISTICS_MEAN">150</MDI><MDI key="STATISTICS_STDDEV">1</MDI></Metadata>` +
		`<SimpleSource><SourceFilename relativeToVRT="0">` + filepath.ToSlash(src) + `</SourceFilename>` +
		`<SourceBand>1</SourceBand></SimpleSource></VRTRasterBand></VRTDataset>`
	if err := os.WriteFile(vrt, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	gdaltest.Run(t, "gdal_translate", "-q", vrt, dst)
	if info := gdaltest.Run(t, "gdalinfo", dst); !bytes.Contains(info, []byte("STATISTICS_MAXIMUM=200")) {
		t.Fatalf("the file does not hold the statistics: %s", info)
	}
	return dst
}

func TestStatisticsArgs(t *testing.T) {
	client := gdal.Client{Timeout: time.Minute}
	var commands []gdal.Command
	client.Trace = func(c gdal.Command) { commands = append(commands, c) }
	src := floatTIFF(t, [][]float32{{1, 2}})
	if _, _, err := client.Statistics(context.Background(), gdal.Input{Path: src, Upload: true, TIFFOnly: true}, 1, 0); err != nil {
		t.Fatal(err)
	}
	if len(commands) != 2 {
		t.Fatalf("%d commands, want 2", len(commands))
	}
	vrt := commands[1].Args[len(commands[1].Args)-1]
	checkArgs(t, commands[0], "gdal_translate", "-q -if GTiff -of VRT --config GDAL_TIFF_INTERNAL_MASK YES "+
		"-b 1 -mask mask,1 "+src+" "+vrt)
	// The VRT reads the upload, so the same setting holds for it.
	checkArgs(t, commands[1], "gdalinfo", "-json -stats "+vrt)
	if env := commands[1].Env; len(env) != 2 || env[1] != "GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR" {
		t.Errorf("env = %v, want EMPTY_DIR", env)
	}
}

// A VRT of a wide image has more attributes on its band than a small one.
func TestStatisticsWideImage(t *testing.T) {
	values := make([]float32, 600)
	for i := range values {
		values[i] = 1
	}
	values[0], values[500] = float32(math.Inf(1)), 5
	src := floatTIFF(t, [][]float32{values})
	client := gdal.Client{Timeout: time.Minute}
	got, ok, err := client.Statistics(context.Background(), gdal.Input{Path: src, Upload: true, TIFFOnly: true}, 1, 0)
	if err != nil || !ok || got.Min != 1 || got.Max != 5 {
		t.Errorf("Statistics() = %+v, %v, %v, want min 1, max 5", got, ok, err)
	}
}
