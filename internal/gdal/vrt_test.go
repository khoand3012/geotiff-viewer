package gdal_test

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"geotiff-viewer/internal/gdal"
)

func vrtFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSetVRTSource(t *testing.T) {
	path := vrtFile(t, "a.vrt", `<VRTDataset><SourceFilename relativeToVRT="0">C:/x.tif</SourceFilename>`+
		"<SourceFilename>\ny.tif\n</SourceFilename></VRTDataset>")
	if err := gdal.SetVRTSource(path, "../a&b/o.tif"); err != nil {
		t.Fatalf("SetVRTSource() error: %v", err)
	}
	element := `<SourceFilename relativeToVRT="1">../a&amp;b/o.tif</SourceFilename>`
	if want, got := "<VRTDataset>"+element+element+"</VRTDataset>", readFile(t, path); got != want {
		t.Errorf("file = %s\nwant %s", got, want)
	}
}

func TestSetVRTSourceWithoutSource(t *testing.T) {
	path := vrtFile(t, "empty.vrt", "<VRTDataset></VRTDataset>")
	err := gdal.SetVRTSource(path, "o.tif")
	if err == nil || !strings.Contains(err.Error(), "empty.vrt has no source") {
		t.Errorf("SetVRTSource() error = %v", err)
	}
}

func TestSetVRTGCPProjection(t *testing.T) {
	const points = `<GCP Id="1"/></GCPList></VRTDataset>`
	tests := []struct{ name, list, want string }{
		{"no projection", `<GCPList>`, `<GCPList Projection="EPSG:3857">`},
		{"another projection", `<GCPList Projection="LOCAL_CS[&quot;a>b&quot;]" dataAxisToSRSAxisMapping="1,2">`,
			`<GCPList Projection="EPSG:3857" dataAxisToSRSAxisMapping="1,2">`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := vrtFile(t, "a.vrt", "<VRTDataset><SRS>s</SRS>"+tt.list+points)
			if err := gdal.SetVRTGCPProjection(path, gdal.WebMercator); err != nil {
				t.Fatalf("SetVRTGCPProjection() error: %v", err)
			}
			if want, got := "<VRTDataset><SRS>s</SRS>"+tt.want+points, readFile(t, path); got != want {
				t.Errorf("file = %s\nwant %s", got, want)
			}
		})
	}
}

func TestSetVRTGCPProjectionWithoutPoints(t *testing.T) {
	path := vrtFile(t, "empty.vrt", "<VRTDataset></VRTDataset>")
	err := gdal.SetVRTGCPProjection(path, gdal.WebMercator)
	if err == nil || !strings.Contains(err.Error(), "empty.vrt has no control points") {
		t.Errorf("SetVRTGCPProjection() error = %v", err)
	}
}

func TestCopyVRTPosition(t *testing.T) {
	from := vrtFile(t, "from.vrt", "<VRTDataset>\n<SRS>WGS</SRS>\n<GeoTransform>1, 2</GeoTransform>\n"+
		"<Metadata><MDI key=\"a\">\xff</MDI><SRS>inner</SRS></Metadata>\n"+
		"<GCPList Projection=\"p\"><GCP Info=\"\xfe\"/></GCPList>\n</VRTDataset>")
	to := vrtFile(t, "to.vrt", "<VRTDataset size=\"1\">\n<Metadata><MDI>\xff</MDI></Metadata>\n</VRTDataset>")
	if err := gdal.CopyVRTPosition(from, to); err != nil {
		t.Fatalf("CopyVRTPosition() error: %v", err)
	}
	got := readFile(t, to)
	want := "<VRTDataset size=\"1\">\n<SRS>WGS</SRS>\n<GeoTransform>1, 2</GeoTransform>\n" +
		"<GCPList Projection=\"p\"><GCP Info=\"\uFFFD\"/></GCPList>\n" +
		"<Metadata><MDI>\uFFFD</MDI></Metadata>\n</VRTDataset>"
	if got != want {
		t.Errorf("file = %q\nwant %q", got, want)
	}
	var doc struct{}
	if !utf8.ValidString(got) || xml.Unmarshal([]byte(got), &doc) != nil {
		t.Error("the result is not XML in UTF-8")
	}
}
