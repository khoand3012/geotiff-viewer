package gdal_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// greySource makes a TIFF with one row of these Byte values, or of the values of
// kind.
func greySource(t *testing.T, values []string, options ...string) string {
	t.Helper()
	dir := t.TempDir()
	grid := "ncols " + strconv.Itoa(len(values)) + "\nnrows 1\nxllcorner 0\nyllcorner 0\ncellsize 1\n" +
		strings.Join(values, " ") + "\n"
	asc, tif := filepath.Join(dir, "a.asc"), filepath.Join(dir, "a.tif")
	if err := os.WriteFile(asc, []byte(grid), 0o600); err != nil {
		t.Fatal(err)
	}
	gdaltest.Run(t, "gdal_translate", append(append([]string{"-q"}, options...), asc, tif)...)
	return tif
}

// pictureVRT makes a VRT of src as a display has it: three picture bands from
// the first band, scaled from the range, and the mask.
func pictureVRT(t *testing.T, src string, scale *gdal.Range) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "picture.vrt")
	err := gdal.Client{Timeout: time.Minute}.Translate(context.Background(), gdal.Input{Path: src}, dst,
		gdal.TranslateOptions{Format: gdal.VRT, DataType: gdal.Byte, RemoveNoData: true, RGBA: true,
			Bands: []gdal.Band{{Number: 1}, {Number: 1}, {Number: 1}, {Number: 1, Mask: true}},
			Scale: []*gdal.Range{scale, scale, scale}})
	if err != nil {
		t.Fatalf("Translate() error: %v", err)
	}
	return dst
}

// values returns the four bands of each of the first n pixels of a row.
func values(t *testing.T, file string, n int) [][]string {
	t.Helper()
	out := make([][]string, n)
	for x := range out {
		out[x] = strings.Fields(string(gdaltest.Run(t, "gdallocationinfo", "-valonly", file, strconv.Itoa(x), "0")))
	}
	return out
}

func TestSetVRTLookup(t *testing.T) {
	// The first pixel is NoData, so it is transparent.
	source := []string{"0", "1", "80", "100", "200", "255"}
	tests := []struct {
		name    string
		entries []gdal.LookupPoint
		want    []string // of the pixels after the first
	}{
		// Below and above the entries the ends stay.
		{"a range", []gdal.LookupPoint{{In: 80, Out: 0}, {In: 200, Out: 240}}, []string{"0", "0", "40", "240", "240"}},
		// GDAL writes no scale for this range, so it is not the range of the VRT.
		{"0 to 255", []gdal.LookupPoint{{In: 0, Out: 0}, {In: 255, Out: 255}}, []string{"1", "80", "100", "200", "255"}},
		{"one entry", []gdal.LookupPoint{{In: 80, Out: 128}}, []string{"128", "128", "128", "128", "128"}},
		{"large numbers", []gdal.LookupPoint{{In: -1e21, Out: 0}, {In: 1e21, Out: 254}},
			[]string{"127", "127", "127", "127", "127"}},
	}
	src := greySource(t, source, "-ot", "Byte", "-a_nodata", "0")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := pictureVRT(t, src, &gdal.Range{Low: 0, High: 1})
			if err := gdal.SetVRTLookup(file, [3][]gdal.LookupPoint{tt.entries, tt.entries, tt.entries}); err != nil {
				t.Fatalf("SetVRTLookup() error: %v", err)
			}
			got := values(t, file, len(source))
			if got[0][3] != "0" {
				t.Errorf("alpha of NoData = %v, want 0", got[0])
			}
			for i, want := range tt.want {
				if pixel := got[i+1]; !slices.Equal(pixel, []string{want, want, want, "255"}) {
					t.Errorf("value %s = %v, want %s and alpha 255", source[i+1], pixel, want)
				}
			}
		})
	}
}

// Each colour has its own entries.
func TestSetVRTLookupEachBand(t *testing.T) {
	file := pictureVRT(t, greySource(t, []string{"10"}, "-ot", "Byte"), &gdal.Range{Low: 0, High: 1})
	one := func(out uint8) []gdal.LookupPoint { return []gdal.LookupPoint{{In: 10, Out: out}} }
	if err := gdal.SetVRTLookup(file, [3][]gdal.LookupPoint{one(1), one(2), one(3)}); err != nil {
		t.Fatalf("SetVRTLookup() error: %v", err)
	}
	if got := values(t, file, 1)[0]; !slices.Equal(got, []string{"1", "2", "3", "255"}) {
		t.Errorf("pixel = %v, want 1 2 3 255", got)
	}
}

// GDAL cannot write a colour table in a picture of four bands, and says so.
func TestSetVRTLookupColourTable(t *testing.T) {
	file := vrtFile(t, "a.vrt", `<VRTDataset><VRTRasterBand dataType="Byte" band="1" blockXSize="128">`+
		"<ColorTable>\n<Entry c1=\"1\"/>\n</ColorTable><ScaleOffset>0</ScaleOffset>\n<ScaleRatio>255</ScaleRatio>"+
		`</VRTRasterBand><VRTRasterBand band="2"><ColorTable/><ScaleOffset>0</ScaleOffset><ScaleRatio>255</ScaleRatio>`+
		`</VRTRasterBand><VRTRasterBand band="3"><ScaleOffset>0</ScaleOffset><ScaleRatio>255</ScaleRatio>`+
		`</VRTRasterBand><VRTRasterBand band="4"><ScaleOffset>9</ScaleOffset><ScaleRatio>9</ScaleRatio>`+
		`</VRTRasterBand></VRTDataset>`)
	points := []gdal.LookupPoint{{In: 0.5, Out: 0}, {In: 2, Out: 255}}
	if err := gdal.SetVRTLookup(file, [3][]gdal.LookupPoint{points, points, points}); err != nil {
		t.Fatalf("SetVRTLookup() error: %v", err)
	}
	lut := `<LUT>0.5:0,2:255</LUT>`
	want := `<VRTDataset><VRTRasterBand dataType="Byte" band="1" blockXSize="128">` + lut +
		`</VRTRasterBand><VRTRasterBand band="2">` + lut + `</VRTRasterBand><VRTRasterBand band="3">` + lut +
		`</VRTRasterBand><VRTRasterBand band="4"><ScaleOffset>9</ScaleOffset><ScaleRatio>9</ScaleRatio>` +
		`</VRTRasterBand></VRTDataset>`
	if got := readFile(t, file); got != want {
		t.Errorf("file = %s\nwant %s", got, want)
	}
}

func TestSetVRTLookupWithoutScale(t *testing.T) {
	// The range 0 to 255 leaves no scale in the VRT.
	file := pictureVRT(t, greySource(t, []string{"10"}, "-ot", "Byte"), &gdal.Range{Low: 0, High: 255})
	before := readFile(t, file)
	points := []gdal.LookupPoint{{In: 0, Out: 0}}
	err := gdal.SetVRTLookup(file, [3][]gdal.LookupPoint{points, points, points})
	if err == nil || !strings.Contains(err.Error(), "picture.vrt has no scale in band 1") {
		t.Errorf("SetVRTLookup() error = %v", err)
	}
	if readFile(t, file) != before {
		t.Error("the file changed")
	}
}
