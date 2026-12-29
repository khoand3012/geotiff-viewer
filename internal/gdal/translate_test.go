package gdal_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

func TestTranslateArgs(t *testing.T) {
	own := gdal.Input{Path: "src"}
	tests := []struct {
		name string
		in   gdal.Input
		o    gdal.TranslateOptions
		want string
	}{
		{"zero", own, gdal.TranslateOptions{}, "-q src dst"},
		{"TIFF only", gdal.Input{Path: "src", TIFFOnly: true}, gdal.TranslateOptions{}, "-q -if GTiff src dst"},
		{"format", own, gdal.TranslateOptions{Format: gdal.ENVI}, "-q -of ENVI src dst"},
		{"no overviews", own, gdal.TranslateOptions{NoOverviews: true}, "-q -oo OVERVIEW_LEVEL=NONE src dst"},
		{"data type", own, gdal.TranslateOptions{DataType: gdal.Float64}, "-q -ot Float64 src dst"},
		{"bands", own, gdal.TranslateOptions{Bands: []gdal.Band{{Number: 3}, {Number: 1}, {Number: 3, Mask: true}}},
			"-q -b 3 -b 1 -b mask,3 src dst"},
		{"scale", own, gdal.TranslateOptions{Scale: []*gdal.Range{
			{Low: 222, High: 2152}, nil, {Low: 0.1428571492433548, High: 1234567.5}}},
			"-q -scale_1 222 2152 0 255 -scale_3 0.1428571492433548 1.2345675e+06 0 255 src dst"},
		{"expand", own, gdal.TranslateOptions{ExpandRGB: true}, "-q -expand rgb src dst"},
		{"mask", own, gdal.TranslateOptions{Mask: &gdal.Band{Number: 2, Mask: true}},
			"-q --config GDAL_TIFF_INTERNAL_MASK YES -mask mask,2 src dst"},
		{"window", own, gdal.TranslateOptions{Window: &gdal.Window{X: 10, Y: 20, Width: 400, Height: 300}},
			"-q -srcwin 10 20 400 300 src dst"},
		{"size", own, gdal.TranslateOptions{Size: &gdal.Size{Width: 256, Height: 51}}, "-q -outsize 256 51 src dst"},
		{"resampling", own, gdal.TranslateOptions{Resampling: gdal.Average}, "-q -r average src dst"},
		{"remove NoData", own, gdal.TranslateOptions{RemoveNoData: true}, "-q -a_nodata none src dst"},
		{"RGBA", own, gdal.TranslateOptions{RGBA: true}, "-q -colorinterp red,green,blue,alpha src dst"},
		{"quality", own, gdal.TranslateOptions{Quality: 80}, "-q -co QUALITY=80 src dst"},
		{"band after band", own, gdal.TranslateOptions{BandAfterBand: true}, "-q -co INTERLEAVE=BSQ src dst"},
		{"compress", own, gdal.TranslateOptions{Compress: true}, "-q -co COMPRESS=DEFLATE src dst"},
		{"no position", own, gdal.TranslateOptions{NoPosition: true}, "-q -co PROFILE=BASELINE src dst"},
		{"position", own, gdal.TranslateOptions{AssignCRS: gdal.WebMercator, Corners: &[4]float64{0, 0, 400, -400}},
			"-q -a_srs EPSG:3857 -a_ullr 0 0 400 -400 src dst"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := record(t, func(ctx context.Context, client gdal.Client) error {
				return client.Translate(ctx, tt.in, "dst", tt.o)
			})
			checkArgs(t, c, "gdal_translate", tt.want)
		})
	}
}

func TestTranslate(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "small.webp")
	err := gdal.Client{Timeout: time.Minute}.Translate(context.Background(),
		gdal.Input{Path: testdata("scene_a_no_crs.tif"), Upload: true, TIFFOnly: true}, dst,
		gdal.TranslateOptions{Format: gdal.WebP, Quality: 80, Resampling: gdal.Average,
			Size: &gdal.Size{Width: 100, Height: 50}})
	if err != nil {
		t.Fatalf("Translate() error: %v", err)
	}
	if got := gdaltest.Info(t, dst).Size; got != (gdal.Size{Width: 100, Height: 50}) {
		t.Errorf("size = %v", got)
	}
}
