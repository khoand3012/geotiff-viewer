package raster

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// parseInfo reads the output of "gdalinfo -json", as Inspect does with the
// answer of the gdal package.
func parseInfo(data []byte) (domain.Info, error) {
	info, err := gdal.ParseInfo(data)
	if err != nil {
		return domain.Info{}, err
	}
	return describe(info), nil
}

// gdalInfoJSON runs gdalinfo on a file in testdata.
func gdalInfoJSON(t *testing.T, name string) []byte {
	t.Helper()
	return gdaltest.Run(t, "gdalinfo", "-json", "-if", "GTiff", testdata(name))
}

func TestParseInfo(t *testing.T) {
	text := func(s string) *string { return &s }
	bands := func(dataType string, noData *string, tags, names []string) []domain.Band {
		out := make([]domain.Band, len(tags))
		for i := range out {
			out[i] = domain.Band{ColorInterp: tags[i], DataType: dataType, NoData: noData}
			if names != nil {
				out[i].Name = names[i]
			}
		}
		return out
	}

	tests := []struct {
		file string
		want domain.Info
	}{
		{"multispectral_4band.tif", domain.Info{
			Width:  480,
			Height: 480,
			Bands: bands("UInt16", text("0"),
				[]string{"Gray", "Undefined", "Undefined", "Undefined"},
				[]string{"blue", "green", "red", "nir"}),
			CRS:       text("WGS 84 / UTM zone 51N (EPSG:32651)"),
			PixelSize: &[2]float64{10, 10},
			Source:    domain.SourceGeotransform,
		}},
		{"scene_a_no_crs.tif", domain.Info{
			Width:  400,
			Height: 400,
			Bands:  bands("Byte", nil, []string{"Red", "Green", "Blue"}, nil),
			Reason: domain.ReasonNoCRS,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			got, err := parseInfo(gdalInfoJSON(t, tt.file))
			if err != nil {
				t.Fatalf("ParseInfo() error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseInfo() = %s\nwant %s", show(got), show(tt.want))
			}
		})
	}
}

func TestParseInfoPosition(t *testing.T) {
	const (
		transform = `"geoTransform":[500000,10,0,1700000,0,-10]`
		mainCRS   = `"coordinateSystem":{"wkt":"PROJCRS[\"X\",ID[\"EPSG\",1]]"}`
		points    = `"gcpList":[{"pixel":0,"line":0,"x":120,"y":15},{"pixel":1,"line":0,"x":121,"y":15},` +
			`{"pixel":0,"line":1,"x":120,"y":14},{"pixel":1,"line":1,"x":121,"y":14}]`
		gcps      = `"gcps":{"coordinateSystem":{"wkt":"GEOGCRS[\"WGS 84\"]"},` + points + `}`
		gcpsNoCRS = `"gcps":{` + points + `}`
	)
	// local is a coordinate system that has no relation to the earth.
	local := func(keyword string) string {
		return `"coordinateSystem":{"wkt":"` + keyword + `[\"Site grid\"]"}`
	}
	join := func(parts ...string) []byte {
		return []byte(`{` + strings.Join(append([]string{`"size":[2,2]`}, parts...), ",") + `}`)
	}

	tests := []struct {
		name           string
		json           []byte
		source, reason string
		crs            string // "" means no CRS
	}{
		{"geotransform and CRS", join(transform, mainCRS), domain.SourceGeotransform, "", "X"},
		{"control points", join(gcps), domain.SourceControlPoints, "", "WGS 84"},
		{"geotransform, CRS and control points", join(transform, mainCRS, gcps), domain.SourceGeotransform, "", "X"},
		{"geotransform only", join(transform), "", domain.ReasonNoCRS, ""},
		{"control points without a CRS", join(gcpsNoCRS), "", domain.ReasonNoCRS, ""},
		{"local CRS, ENGCRS", join(transform, local("ENGCRS")), "", domain.ReasonLocalCRS, "Site grid"},
		{"local CRS, LOCAL_CS", join(transform, local("LOCAL_CS")), "", domain.ReasonLocalCRS, "Site grid"},
		{"local CRS ENGCRS and control points", join(local("ENGCRS"), gcps), domain.SourceControlPoints, "", "WGS 84"},
		{"local CRS LOCAL_CS and control points", join(local("LOCAL_CS"), gcps), domain.SourceControlPoints, "", "WGS 84"},
		{"CRS only", join(mainCRS), "", domain.ReasonNoPosition, "X"},
		{"CRS and control points without a CRS", join(mainCRS, gcpsNoCRS), "", domain.ReasonNoPosition, "X"},
		{"nothing", join(), "", domain.ReasonNoCRS, ""},
		{"multispectral_4band.tif", gdalInfoJSON(t, "multispectral_4band.tif"),
			domain.SourceGeotransform, "", "WGS 84 / UTM zone 51N (EPSG:32651)"},
		{"scene_a_no_crs.tif", gdalInfoJSON(t, "scene_a_no_crs.tif"), "", domain.ReasonNoCRS, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseInfo(tt.json)
			if err != nil {
				t.Fatalf("ParseInfo() error: %v", err)
			}
			crs := ""
			if got.CRS != nil {
				crs = *got.CRS
			}
			if got.Source != tt.source || got.Reason != tt.reason || crs != tt.crs {
				t.Errorf("ParseInfo() source %q, reason %q, CRS %q, want %q, %q, %q",
					got.Source, got.Reason, crs, tt.source, tt.reason, tt.crs)
			}
		})
	}
}

func TestParseInfoNaNNoData(t *testing.T) {
	got, err := parseInfo([]byte(`{"size":[1,1],"bands":[{"type":"Float32","noDataValue":"NaN"}]}`))
	if err != nil {
		t.Fatalf("ParseInfo() error: %v", err)
	}
	if len(got.Bands) != 1 || got.Bands[0].NoData == nil || *got.Bands[0].NoData != "NaN" {
		t.Errorf("ParseInfo() = %s, want one band with NoData \"NaN\"", show(got))
	}
}

func TestParseInfoInvalid(t *testing.T) {
	if _, err := parseInfo([]byte("not json")); err == nil {
		t.Error("ParseInfo() error = nil, want an error")
	}
}

// show prints an Info with the values behind its pointers.
func show(info domain.Info) string {
	b, err := json.Marshal(info)
	if err != nil {
		return err.Error()
	}
	return string(b)
}
