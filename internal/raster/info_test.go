package raster

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// gdalInfoJSON runs gdalinfo on a file in testdata. ParseInfo itself runs no command.
func gdalInfoJSON(t *testing.T, name string) []byte {
	t.Helper()
	cmd := exec.Command("gdalinfo", "-json", "-if", "GTiff", filepath.Join("..", "..", "testdata", name))
	// The rules for GDAL commands in REQUIREMENTS section 6.
	cmd.Env = append(os.Environ(), "GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR", "GDAL_PAM_ENABLED=NO")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("gdalinfo %s: %v", name, err)
	}
	return out
}

func TestParseInfo(t *testing.T) {
	text := func(s string) *string { return &s }
	bands := func(dataType string, noData *string, tags, names []string) []Band {
		out := make([]Band, len(tags))
		for i := range out {
			out[i] = Band{ColorInterp: tags[i], DataType: dataType, NoData: noData}
			if names != nil {
				out[i].Name = names[i]
			}
		}
		return out
	}

	tests := []struct {
		file string
		want Info
	}{
		{"multispectral_4band.tif", Info{
			Width:  480,
			Height: 480,
			Bands: bands("UInt16", text("0"),
				[]string{"Gray", "Undefined", "Undefined", "Undefined"},
				[]string{"blue", "green", "red", "nir"}),
			CRS:       text("WGS 84 / UTM zone 51N (EPSG:32651)"),
			PixelSize: &[2]float64{10, 10},
		}},
		{"scene_a_no_crs.tif", Info{
			Width:  400,
			Height: 400,
			Bands:  bands("Byte", nil, []string{"Red", "Green", "Blue"}, nil),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			got, err := ParseInfo(gdalInfoJSON(t, tt.file))
			if err != nil {
				t.Fatalf("ParseInfo() error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseInfo() = %s\nwant %s", show(got), show(tt.want))
			}
		})
	}
}

func TestParseInfoNaNNoData(t *testing.T) {
	got, err := ParseInfo([]byte(`{"size":[1,1],"bands":[{"type":"Float32","noDataValue":"NaN"}]}`))
	if err != nil {
		t.Fatalf("ParseInfo() error: %v", err)
	}
	if len(got.Bands) != 1 || got.Bands[0].NoData == nil || *got.Bands[0].NoData != "NaN" {
		t.Errorf("ParseInfo() = %s, want one band with NoData \"NaN\"", show(got))
	}
}

func TestParseInfoInvalid(t *testing.T) {
	if _, err := ParseInfo([]byte("not json")); err == nil {
		t.Error("ParseInfo() error = nil, want an error")
	}
}

// show prints an Info with the values behind its pointers.
func show(info Info) string {
	b, err := json.Marshal(info)
	if err != nil {
		return err.Error()
	}
	return string(b)
}
