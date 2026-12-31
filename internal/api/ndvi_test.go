package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal/gdaltest"
	"geotiff-viewer/internal/raster"
	"geotiff-viewer/internal/service"
	"geotiff-viewer/internal/store/storetest"
)

// The first outline of the design, inside multispectral_4band.tif.
const parcel = `[[13467837.006,1668050.045],[13469082.842,1667952.044],` +
	`[13469203.217,1666507.865],[13467951.041,1666397.723]]`

// ndviBody is a request with these bands and outline.
func ndviBody(bands, outline string) string {
	return `{` + bands + `,"outline":` + outline + `}`
}

const bands34 = `"red":3,"nir":4`

func (a app) postNDVI(id, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec,
		httptest.NewRequest(http.MethodPost, "/api/images/"+id+"/ndvi", strings.NewReader(body)))
	return rec
}

func TestNDVIChoice(t *testing.T) {
	a := newApp(t, 500_000_000)
	for name, want := range map[string]map[string]any{
		"multispectral_4band.tif": {"available": true, "reason": nil, "bands": []any{1.0, 2.0, 3.0, 4.0},
			"red": 3.0, "nir": 4.0, "confirm": false},
		"scene_c_utm.tif": {"available": false, "reason": "no_nir", "bands": []any{},
			"red": nil, "nir": nil, "confirm": false},
	} {
		img := a.uploadFile(t, name)
		got := decode[map[string]any](t, a.get("/api/images/"+img.ID+"/ndvi"), http.StatusOK)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
}

func TestNDVI(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	before := folderFiles(t, a.dataDir)

	got := decode[map[string]any](t, a.postNDVI(img.ID, ndviBody(bands34, parcel)), http.StatusOK)
	number := func(name string, want float64) {
		t.Helper()
		if v, ok := got[name].(float64); !ok || math.Abs(v-want) > 5e-7 {
			t.Errorf("%s = %v, want %v", name, got[name], want)
		}
	}
	number("mean", 0.5116765629)
	number("min", -0.994012)
	number("max", 0.972077)
	number("stddev", 0.6148239386)
	number("pixels", 17980)
	number("valid", 17711)
	if !reflect.DeepEqual(got["classes"], []any{4668.0, 44.0, 4.0, 12995.0}) || len(got) != 8 {
		t.Errorf("answer = %v", got)
	}
	checkPicture(t, got["picture"])

	// A parcel without a pixel centre has no numbers.
	tiny := `[[13469000,1667000],[13469001,1667000],[13469001,1667001]]`
	got = decode[map[string]any](t, a.postNDVI(img.ID, ndviBody(bands34, tiny)), http.StatusOK)
	want := map[string]any{"mean": nil, "min": nil, "max": nil, "stddev": nil,
		"pixels": 0.0, "valid": 0.0, "classes": []any{0.0, 0.0, 0.0, 0.0},
		"picture": nil}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("answer = %v, want %v", got, want)
	}

	if after := folderFiles(t, a.dataDir); !reflect.DeepEqual(after, before) {
		t.Errorf("data folder = %v, was %v", after, before)
	}
}

// checkPicture checks the picture of the parcel above.
func checkPicture(t *testing.T, field any) {
	t.Helper()
	picture, ok := field.(map[string]any)
	if !ok || len(picture) != 3 {
		t.Fatalf("picture = %.100v", field)
	}
	colors := []any{"#2563eb", "#d6a15c", "#c7e34b", "#15803d"}
	if !reflect.DeepEqual(picture["colors"], colors) {
		t.Errorf("colors = %v, want %v", picture["colors"], colors)
	}
	extent, ok := picture["extent"].([]any)
	if !ok || len(extent) != 4 {
		t.Fatalf("extent = %v", picture["extent"])
	}
	// West, south, east, north, around the parcel and not more than 50 m from it.
	for i, want := range []float64{13467837, 1666398, 13469203, 1668050} {
		if v, ok := extent[i].(float64); !ok || math.Abs(v-want) > 50 {
			t.Errorf("extent = %v, want near %v at %d", extent, want, i)
		}
	}
	text, ok := picture["png"].(string)
	if !ok {
		t.Fatalf("png = %v", picture["png"])
	}
	data, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		t.Errorf("png: %v", err)
	}
}

// folderFiles lists every file and folder under dir.
func folderFiles(t *testing.T, dir string) []string {
	t.Helper()
	var names []string
	err := filepath.WalkDir(dir, func(path string, _ os.DirEntry, err error) error {
		names = append(names, path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func TestNDVIRefused(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	rgb := a.uploadFile(t, "scene_c_utm.tif")
	logged := captureLog(t)

	const invalid = "This parcel is not valid."
	good := ndviBody(bands34, parcel)
	tests := []struct {
		name, id, body string
		status         int
		message        string
	}{
		{"empty", img.ID, "", 400, invalid},
		{"not JSON", img.ID, "parcel", 400, invalid},
		{"text after the JSON", img.ID, good + " x", 400, invalid},
		{"over 100 KB", img.ID, good + strings.Repeat(" ", 100<<10), 400, invalid},
		{"no outline", img.ID, "{" + bands34 + "}", 400, invalid},
		{"2 corners", img.ID, ndviBody(bands34, `[[0,0],[10,0]]`), 400, invalid},
		{"3 numbers", img.ID, ndviBody(bands34, `[[0,0,0],[10,0],[10,10]]`), 400, invalid},
		{"1 number", img.ID, ndviBody(bands34, `[[0],[10,0],[10,10]]`), 400, invalid},
		{"null", img.ID, ndviBody(bands34, `[[null,0],[10,0],[10,10]]`), 400, invalid},
		{"too large a number", img.ID, ndviBody(bands34, `[[1e999,0],[10,0],[10,10]]`), 400, invalid},
		{"outside the world", img.ID, ndviBody(bands34, `[[3e7,0],[10,0],[10,10]]`), 400, invalid},
		{"crosses", img.ID, ndviBody(bands34, `[[0,0],[10,10],[10,0],[0,10]]`), 400,
			"The outline crosses itself. Draw it again."},
		{"too large", img.ID,
			ndviBody(bands34, `[[13000000,1200000],[13900000,1200000],[13900000,2100000]]`), 400,
			"This parcel is too large. The limit for this image is about 40000 hectares."},
		{"outside the image", img.ID, ndviBody(bands34, `[[0,0],[1000,0],[1000,1000]]`), 400,
			"This parcel is outside the image."},
		{"another continent", img.ID, ndviBody(bands34, `[[-8000000,4000000],[-7999000,4000000],[-7999000,3999000]]`),
			400, "This parcel is outside the image."},
		{"the same band twice", img.ID, ndviBody(`"red":3,"nir":3`, parcel), 400, "This band cannot be used for NDVI."},
		{"band 5", img.ID, ndviBody(`"red":3,"nir":5`, parcel), 404, "Not found."},
		{"no band", img.ID, ndviBody(`"nir":4`, parcel), 404, "Not found."},
		{"no near infrared", rgb.ID, ndviBody(`"red":1,"nir":2`, parcel), 422, "NDVI is not available for this image."},
		{"unknown image", "nothing", good, 404, "Image not found."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkError(t, a.postNDVI(tt.id, tt.body), tt.status, tt.message)
		})
	}

	a.delete("/api/images/" + img.ID)
	checkError(t, a.postNDVI(img.ID, good), 404, "Image not found.")
	checkError(t, a.get("/api/images/"+img.ID+"/ndvi"), 404, "Image not found.")
	if logged.Len() != 0 {
		t.Errorf("log = %q, want nothing", logged)
	}
}

// Images and outlines that GDAL cannot work with are no server errors.
func TestNDVIGDALCannot(t *testing.T) {
	a := newApp(t, 500_000_000)
	logged := captureLog(t)
	located := func(srs, west, north, east, south string) string {
		t.Helper()
		file := filepath.Join(t.TempDir(), "made.tif")
		gdaltest.Run(t, "gdal_translate", "-q", "-a_srs", srs, "-a_ullr", west, north, east, south,
			filepath.Join("..", "..", "testdata", "multispectral_4band.tif"), file)
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return decode[imageAnswer](t, a.upload(t, "made.tif", content), http.StatusCreated).ID
	}

	for name, id := range map[string]string{
		"the Moon": located("IAU_2015:30100", "10", "10", "11", "9"),
		"0 to 360": located("EPSG:4326", "0", "20", "360", "10"),
	} {
		got := decode[map[string]any](t, a.get("/api/images/"+id+"/ndvi"), http.StatusOK)
		if got["available"] != false || got["reason"] != "no_position" {
			t.Errorf("%s: %v, want no_position", name, got)
		}
		checkError(t, a.postNDVI(id, ndviBody(bands34, parcel)), 422, "NDVI is not available for this image.")
	}

	gap := `[[13468000,1667000],[13469000,1667000],[13469000,1668000],` +
		`[13468500,1667000.000000001],[13468000,1668000]]`
	checkError(t, a.postNDVI(a.uploadImage(t).ID, ndviBody(bands34, gap)), 400,
		"The outline crosses itself. Draw it again.")
	if logged.Len() != 0 {
		t.Errorf("log = %q, want nothing", logged)
	}
}

// waitingRenderer calculates until the request is cancelled.
type waitingRenderer struct {
	raster.Renderer
	started chan struct{}
	ended   chan error
}

func (r waitingRenderer) NDVI(ctx context.Context, _ string, _, _ int, _ domain.Outline) (domain.NDVIResult, error) {
	close(r.started)
	select {
	case <-ctx.Done():
	case <-time.After(10 * time.Second):
	}
	r.ended <- ctx.Err()
	return domain.NDVIResult{}, ctx.Err()
}

// Over a real connection, because only there does a client go away.
func TestNDVICancelled(t *testing.T) {
	st := storetest.New(t)
	r := waitingRenderer{raster.Renderer{Timeout: time.Minute}, make(chan struct{}), make(chan error, 1)}
	dataDir := filepath.Join(t.TempDir(), "data")
	svc := service.New(st, r, service.Config{DataDir: dataDir, MaxFileBytes: 500_000_000})
	a := app{handler: New(svc, Config{MaxFileBytes: 500_000_000}), dataDir: dataDir}
	img := a.uploadImage(t)
	server := httptest.NewServer(a.handler)
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-r.started
		cancel()
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/api/images/"+img.ID+"/ndvi",
		// Spaces after the JSON: a handler that stops at the end of the JSON
		// has not read the body to its end.
		strings.NewReader(ndviBody(bands34, parcel)+strings.Repeat(" ", 50<<10)))
	if err != nil {
		t.Fatal(err)
	}
	if res, err := server.Client().Do(req); err == nil {
		res.Body.Close()
		t.Fatalf("status = %d, want a cancelled request", res.StatusCode)
	}
	if err := <-r.ended; err != context.Canceled {
		t.Errorf("the calculation ended with %v, want context.Canceled", err)
	}
}
