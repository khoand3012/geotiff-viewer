package gdal_test

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

func TestInfoArgs(t *testing.T) {
	tests := []struct {
		name string
		in   gdal.Input
		want string
	}{
		{"zero", gdal.Input{Path: "a.vrt"}, "-json a.vrt"},
		{"TIFF only", gdal.Input{Path: "a.tif", TIFFOnly: true}, "-json -if GTiff a.tif"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := record(t, func(ctx context.Context, client gdal.Client) error {
				_, err := client.Info(ctx, tt.in)
				return err
			})
			checkArgs(t, c, "gdalinfo", tt.want)
		})
	}
}

func TestInfo(t *testing.T) {
	got, err := gdal.Client{Timeout: time.Minute}.Info(context.Background(),
		gdal.Input{Path: testdata("multispectral_4band.tif"), Upload: true, TIFFOnly: true})
	if err != nil {
		t.Fatalf("Info() error: %v", err)
	}
	if got.Size != (gdal.Size{Width: 480, Height: 480}) || len(got.Bands) != 4 {
		t.Fatalf("size %v, %d bands", got.Size, len(got.Bands))
	}
	noData := "0"
	want := gdal.BandInfo{Description: "blue", ColorInterp: "Gray", Type: "UInt16", NoData: &noData}
	if !reflect.DeepEqual(got.Bands[0], want) {
		t.Errorf("band 1 = %+v, want %+v", got.Bands[0], want)
	}
	if !strings.HasPrefix(got.WKT, `PROJCRS["WGS 84 / UTM zone 51N"`) || got.EPSG == nil || *got.EPSG != 32651 {
		t.Errorf("WKT %.40q, EPSG %v", got.WKT, got.EPSG)
	}
	if gt := got.GeoTransform; gt == nil || gt[1] != 10 || gt[5] != -10 {
		t.Errorf("geotransform = %v", gt)
	}
}

func TestParseInfo(t *testing.T) {
	const (
		transform = `"geoTransform":[500000,10,0,1700000,0,-10]`
		mainCRS   = `"coordinateSystem":{"wkt":"PROJCRS[\"X\",ID[\"EPSG\",1]]"}`
		points    = `"gcpList":[{"pixel":0,"line":0,"x":120,"y":15},{"pixel":1,"line":0,"x":121,"y":15},` +
			`{"pixel":0,"line":1,"x":120,"y":14},{"pixel":1,"line":1,"x":121,"y":14}]`
		gcps      = `"gcps":{"coordinateSystem":{"wkt":"GEOGCRS[\"WGS 84\"]"},` + points + `}`
		gcpsNoCRS = `"gcps":{` + points + `}`
		wkt       = `PROJCRS["X",ID["EPSG",1]]`
		gcpWKT    = `GEOGCRS["WGS 84"]`
	)
	join := func(parts ...string) []byte {
		return []byte(`{` + strings.Join(append([]string{`"size":[3,2]`}, parts...), ",") + `}`)
	}
	size := gdal.Size{Width: 3, Height: 2}
	gt := &[6]float64{500000, 10, 0, 1700000, 0, -10}
	epsg := 32651

	tests := []struct {
		name string
		json []byte
		want gdal.Info
	}{
		{"nothing", join(), gdal.Info{Size: size}},
		{"geotransform and CRS", join(transform, mainCRS), gdal.Info{Size: size, WKT: wkt, GeoTransform: gt}},
		{"control points", join(gcps), gdal.Info{Size: size, ControlPoints: 4, ControlWKT: gcpWKT}},
		{"control points without a CRS", join(gcpsNoCRS), gdal.Info{Size: size, ControlPoints: 4}},
		{"EPSG", join(`"stac":{"proj:epsg":32651}`), gdal.Info{Size: size, EPSG: &epsg}},
		{"short geotransform", join(`"geoTransform":[1,2]`), gdal.Info{Size: size}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := gdal.ParseInfo(tt.json)
			if err != nil {
				t.Fatalf("ParseInfo() error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseInfo() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseInfoNoData(t *testing.T) {
	got, err := gdal.ParseInfo([]byte(`{"size":[1,1],"bands":[{"type":"Float32","noDataValue":"NaN"},` +
		`{"noDataValue":-9999.0},{"noDataValue":null},{}]}`))
	if err != nil {
		t.Fatalf("ParseInfo() error: %v", err)
	}
	if len(got.Bands) != 4 {
		t.Fatalf("%d bands", len(got.Bands))
	}
	for i, want := range []string{"NaN", "-9999.0"} {
		if n := got.Bands[i].NoData; n == nil || *n != want {
			t.Errorf("band %d: NoData %v, want %q", i+1, n, want)
		}
	}
	if got.Bands[2].NoData != nil || got.Bands[3].NoData != nil {
		t.Error("NoData of bands 3 and 4 is not nil")
	}
}

func TestParseInfoInvalid(t *testing.T) {
	for _, text := range []string{"not json", "{}", `{"size":[1]}`} {
		if _, err := gdal.ParseInfo([]byte(text)); err == nil {
			t.Errorf("ParseInfo(%s) error = nil", text)
		}
	}
}

// A TIFF file from testdata gives the same answer by both ways.
func TestParseInfoOfFile(t *testing.T) {
	path := testdata("scene_a_no_crs.tif")
	got, err := gdal.ParseInfo(gdaltest.Run(t, "gdalinfo", "-json", path))
	if err != nil {
		t.Fatalf("ParseInfo() error: %v", err)
	}
	if got.Size.Width != 400 || len(got.Bands) != 3 || got.WKT != "" || got.GeoTransform != nil {
		t.Errorf("ParseInfo() = %+v", got)
	}
}

func TestParseInfoMaskFlags(t *testing.T) {
	got, err := gdal.ParseInfo([]byte(`{"size":[1,1],"bands":[{"mask":{"flags":["PER_DATASET","ALPHA"]}},{}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"PER_DATASET", "ALPHA"}; !reflect.DeepEqual(got.Bands[0].MaskFlags, want) ||
		got.Bands[1].MaskFlags != nil {
		t.Errorf("mask flags = %v and %v, want %v and none", got.Bands[0].MaskFlags, got.Bands[1].MaskFlags, want)
	}
}
