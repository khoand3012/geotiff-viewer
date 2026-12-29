package api

import (
	"bytes"
	"encoding/json"
	"io"
	"io/fs"
	"maps"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal/gdaltest"
	"geotiff-viewer/internal/raster"
	"geotiff-viewer/internal/service"
	"geotiff-viewer/internal/store"
)

// app is one handler with its own database and data folder.
type app struct {
	handler http.Handler
	root    string // holds only the data folder, to see files that escape it
	dataDir string
}

// newAPI connects the parts in the same way as cmd/server.
func newAPI(st *store.Store, r raster.Renderer, dataDir string, maxFileBytes int64) http.Handler {
	svc := service.New(st, r, service.Config{DataDir: dataDir, MaxFileBytes: maxFileBytes})
	return New(svc, Config{MaxFileBytes: maxFileBytes})
}

func newApp(t *testing.T, maxFileBytes int64) app {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "viewer.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { st.Close() })
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	handler := newAPI(st, raster.Renderer{Timeout: time.Minute}, dataDir, maxFileBytes)
	return app{handler: handler, root: root, dataDir: dataDir}
}

func testdata(name string) string {
	return filepath.Join("..", "..", "testdata", name)
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// form returns a multipart body with one file field, and its content type.
func form(t *testing.T, field, name string, content []byte) ([]byte, string) {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile(field, name)
	if err != nil {
		t.Fatal(err)
	}
	part.Write(content)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return body.Bytes(), w.FormDataContentType()
}

// post sends body to the upload route. A recorder is used, not a connection,
// so that an early answer cannot be lost.
func (a app) post(body io.Reader, contentType string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/api/images", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, req)
	return rec
}

func (a app) upload(t *testing.T, name string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := form(t, "file", name, content)
	return a.post(bytes.NewReader(body), contentType)
}

func (a app) get(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// decode checks the status and the content type, and reads the JSON body.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder, status int) T {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, status, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %s: %v", rec.Body, err)
	}
	return v
}

func checkError(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	body := decode[map[string]string](t, rec, status)
	if len(body) != 1 || body["error"] != message {
		t.Errorf("body = %v, want error %q", body, message)
	}
}

// folders returns the names in images/. A missing images/ is empty.
func (a app) folders(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(a.dataDir, "images"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func (a app) checkNothingSaved(t *testing.T) {
	t.Helper()
	rec := a.get("/api/images")
	if rec.Code != http.StatusOK || rec.Body.String() != "[]\n" {
		t.Errorf("list = %d %s, want 200 []", rec.Code, rec.Body)
	}
	if names := a.folders(t); len(names) != 0 {
		t.Errorf("folders in images/ = %v, want none", names)
	}
}

func TestUploadAndRead(t *testing.T) {
	a := newApp(t, 500_000_000)
	source := readFile(t, testdata("multispectral_4band.tif"))

	img := decode[imageAnswer](t, a.upload(t, "multispectral_4band.tif", source), http.StatusCreated)
	if img.OriginalName != "multispectral_4band.tif" || img.Width != 480 || img.BandCount != 4 || img.BandsAssumed {
		t.Errorf("image = %+v, want multispectral_4band.tif, width 480, 4 bands, bands not assumed", img)
	}
	if img.FileSize != int64(len(source)) {
		t.Errorf("file_size = %d, want %d", img.FileSize, len(source))
	}

	list := decode[[]imageAnswer](t, a.get("/api/images"), http.StatusOK)
	if len(list) != 1 || list[0].ID != img.ID {
		t.Errorf("list = %+v, want the uploaded image only", list)
	}
	one := decode[imageAnswer](t, a.get("/api/images/"+img.ID), http.StatusOK)
	if one.ID != img.ID || !one.UploadedAt.Equal(img.UploadedAt) {
		t.Errorf("image = %+v, want %+v", one, img)
	}

	for _, picture := range []string{"thumbnail", "preview"} {
		rec := a.get("/api/images/" + img.ID + "/" + picture)
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/webp" {
			t.Errorf("%s: %d %q, want 200 image/webp", picture, rec.Code, rec.Header().Get("Content-Type"))
		}
		want := readFile(t, filepath.Join(a.dataDir, "images", img.ID, picture+".webp"))
		if !bytes.Equal(rec.Body.Bytes(), want) {
			t.Errorf("%s: body is not the saved picture", picture)
		}
	}

	saved := readFile(t, filepath.Join(a.dataDir, "images", img.ID, "original.tif"))
	if !bytes.Equal(saved, source) {
		t.Error("original.tif differs from the source")
	}
}

func TestUploadSameFileTwice(t *testing.T) {
	a := newApp(t, 500_000_000)
	source := readFile(t, testdata("scene_c_utm.tif"))

	first := decode[map[string]any](t, a.upload(t, "scene.tif", source), http.StatusCreated)
	second := decode[map[string]any](t, a.upload(t, "scene.tif", source), http.StatusCreated)
	if first["id"] == second["id"] {
		t.Errorf("both ids are %v", first["id"])
	}
	// This file has no band names. The JSON must hold a list, not null.
	if names, ok := first["band_names"].([]any); !ok || len(names) != 0 {
		t.Errorf("band_names = %#v, want an empty list", first["band_names"])
	}
	list := decode[[]imageAnswer](t, a.get("/api/images"), http.StatusOK)
	if len(list) != 2 {
		t.Errorf("list has %d items, want 2", len(list))
	}
}

// damagedFile returns a TIFF whose header is good and whose pixel data is not.
func damagedFile(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "damaged.tif")
	gdaltest.Run(t, "gdal_translate", "-co", "COMPRESS=DEFLATE", testdata("multispectral_4band.tif"), path)
	data := readFile(t, path)
	middle := len(data) / 2
	if len(data) < middle+4000 {
		t.Fatalf("file has %d bytes, too small to damage", len(data))
	}
	copy(data[middle:], bytes.Repeat([]byte{0xFF}, 4000))
	return data
}

func TestUploadRejected(t *testing.T) {
	const unreadable = "This file is not a readable GeoTIFF or TIFF."
	const tooLarge = "The file is too large. The limit is 1000 bytes."
	const noFile = "Choose a file to upload."

	tests := []struct {
		name    string
		max     int64
		field   string
		file    string
		content []byte
		status  int
		message string
	}{
		{"text file", 500_000_000, "file", "notes.tif", []byte("this is not an image"), 422, unreadable},
		{"damaged pixels", 500_000_000, "file", "damaged.tif", damagedFile(t), 422,
			"The image data in this file is damaged and cannot be read."},
		{"file over the limit", 1000, "file", "big.tif", make([]byte, 1001), 413, tooLarge},
		{"body over the limit", 1000, "file", "big.tif", make([]byte, 2<<20), 413, tooLarge},
		{"no file field", 500_000_000, "other", "scene.tif", []byte("text"), 400, noFile},
		{"no file chosen", 500_000_000, "file", "", nil, 400, noFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newApp(t, tt.max)
			body, contentType := form(t, tt.field, tt.file, tt.content)
			checkError(t, a.post(bytes.NewReader(body), contentType), tt.status, tt.message)
			a.checkNothingSaved(t)
		})
	}
}

func TestUploadExactLimit(t *testing.T) {
	source := readFile(t, testdata("scene_c_utm.tif"))
	a := newApp(t, int64(len(source)))
	decode[imageAnswer](t, a.upload(t, "scene.tif", source), http.StatusCreated)
}

// brokenReader returns data, then io.ErrUnexpectedEOF.
type brokenReader struct{ data io.Reader }

func (r brokenReader) Read(p []byte) (int, error) {
	n, err := r.data.Read(p)
	if err == io.EOF {
		err = io.ErrUnexpectedEOF
	}
	return n, err
}

func TestUploadCancelled(t *testing.T) {
	a := newApp(t, 500_000_000)
	body, contentType := form(t, "file", "scene.tif", readFile(t, testdata("scene_c_utm.tif")))

	rec := a.post(brokenReader{bytes.NewReader(body[:len(body)/2])}, contentType)

	if rec.Code == http.StatusCreated {
		t.Errorf("status = %d, want an error", rec.Code)
	}
	a.checkNothingSaved(t)
}

func TestUploadNameIsNotAPath(t *testing.T) {
	a := newApp(t, 500_000_000)
	source := readFile(t, testdata("scene_c_utm.tif"))

	img := decode[imageAnswer](t, a.upload(t, "../../<b>año.tif", source), http.StatusCreated)

	if img.OriginalName != "<b>año.tif" {
		t.Errorf("original_name = %q, want %q", img.OriginalName, "<b>año.tif")
	}
	var got []string
	err := filepath.WalkDir(a.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(a.root, path)
		got = append(got, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	folder := "data/images/" + img.ID
	want := []string{".", "data", "data/images", folder,
		folder + "/display.json", folder + "/original.tif",
		folder + "/preview.webp", folder + "/thumbnail.webp"}
	if !slices.Equal(got, want) {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestUnknownImage(t *testing.T) {
	a := newApp(t, 500_000_000)
	tests := []struct{ path, message string }{
		{"/api/images/nope", "Image not found."},
		{"/api/images/nope/thumbnail", "Image not found."},
		{"/api/images/nope/preview", "Image not found."},
		{"/api/nope", "Not found."},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			checkError(t, a.get(tt.path), http.StatusNotFound, tt.message)
		})
	}
}

func (a app) delete(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, path, nil))
	return rec
}

func TestDeleteImage(t *testing.T) {
	a := newApp(t, 500_000_000)
	source := readFile(t, testdata("scene_c_utm.tif"))
	first := decode[imageAnswer](t, a.upload(t, "first.tif", source), http.StatusCreated)
	second := decode[imageAnswer](t, a.upload(t, "second.tif", source), http.StatusCreated)

	rec := a.delete("/api/images/" + first.ID)
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("delete = %d %q, want 204 with no body", rec.Code, rec.Body)
	}

	list := decode[[]imageAnswer](t, a.get("/api/images"), http.StatusOK)
	if len(list) != 1 || list[0].ID != second.ID {
		t.Errorf("list = %+v, want the second image only", list)
	}
	for _, suffix := range []string{"", "/thumbnail", "/preview"} {
		checkError(t, a.get("/api/images/"+first.ID+suffix), http.StatusNotFound, "Image not found.")
	}
	for _, name := range []string{"original.tif", "preview.webp", "thumbnail.webp"} {
		if _, err := os.Stat(filepath.Join(a.dataDir, "images", first.ID, name)); err != nil {
			t.Errorf("file of the hidden image: %v", err)
		}
	}
	checkError(t, a.delete("/api/images/"+first.ID), http.StatusNotFound, "Image not found.")
	checkError(t, a.delete("/api/images/nope"), http.StatusNotFound, "Image not found.")
}

func TestDownload(t *testing.T) {
	a := newApp(t, 500_000_000)
	source := readFile(t, testdata("scene_c_utm.tif"))
	upload := func(t *testing.T, name string) string {
		t.Helper()
		img := decode[imageAnswer](t, a.upload(t, name, source), http.StatusCreated)
		return "/api/images/" + img.ID + "/file"
	}

	for _, name := range []string{"scene.tif", "Ảnh vệ tinh.tif", `a"b;c.tif`} {
		t.Run(name, func(t *testing.T) {
			rec := a.get(upload(t, name))
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/tiff" {
				t.Fatalf("download = %d %q, want 200 image/tiff", rec.Code, rec.Header().Get("Content-Type"))
			}
			if !bytes.Equal(rec.Body.Bytes(), source) {
				t.Error("body differs from the uploaded file")
			}
			header := rec.Header().Get("Content-Disposition")
			kind, params, err := mime.ParseMediaType(header)
			if err != nil || kind != "attachment" || params["filename"] != name {
				t.Errorf("Content-Disposition = %q (%v), want attachment with %q", header, err, name)
			}
		})
	}

	t.Run("range", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, upload(t, "scene.tif"), nil)
		req.Header.Set("Range", "bytes=0-3")
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusPartialContent || !bytes.Equal(rec.Body.Bytes(), source[:4]) {
			t.Errorf("range = %d %q, want 206 %q", rec.Code, rec.Body, source[:4])
		}
	})

	// The page asks this before it opens "Save as".
	head := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, path, nil))
		return rec
	}

	t.Run("head", func(t *testing.T) {
		rec := head(upload(t, "scene.tif"))
		if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
			t.Errorf("HEAD = %d with %d bytes, want 200 with none", rec.Code, rec.Body.Len())
		}
	})

	t.Run("file gone", func(t *testing.T) {
		path := upload(t, "gone.tif")
		id := strings.TrimSuffix(strings.TrimPrefix(path, "/api/images/"), "/file")
		if err := os.Remove(filepath.Join(a.dataDir, "images", id, "original.tif")); err != nil {
			t.Fatal(err)
		}
		rec := a.get(path)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", rec.Code)
		}
		if got := rec.Header().Get("Content-Disposition"); got != "" {
			t.Errorf("Content-Disposition = %q, want none", got)
		}
	})

	t.Run("not found", func(t *testing.T) {
		hidden := upload(t, "hidden.tif")
		if rec := a.delete(strings.TrimSuffix(hidden, "/file")); rec.Code != http.StatusNoContent {
			t.Fatalf("delete = %d", rec.Code)
		}
		for _, path := range []string{"/api/images/nope/file", hidden} {
			if rec := head(path); rec.Code != http.StatusNotFound {
				t.Errorf("HEAD %s = %d, want 404", path, rec.Code)
			}
			rec := a.get(path)
			checkError(t, rec, http.StatusNotFound, "Image not found.")
			if got := rec.Header().Get("Content-Disposition"); got != "" {
				t.Errorf("%s: Content-Disposition = %q, want none", path, got)
			}
		}
	})
}

// The web pages read these names.
func TestImageJSON(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	got := decode[map[string]any](t, a.get("/api/images/"+img.ID), http.StatusOK)
	want := []string{"band_count", "band_names", "bands_assumed", "crs", "data_type", "file_size", "height",
		"id", "nodata", "original_name", "pixel_size", "uploaded_at", "width"}
	if keys := slices.Sorted(maps.Keys(got)); !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
}

// The web page reads these names to show the basemap and to check the size of
// a file.
func TestConfig(t *testing.T) {
	svc := service.New(nil, raster.Renderer{}, service.Config{})
	for name, cfg := range map[string]Config{
		"set": {BasemapURL: "https://tiles.test/{z}/{x}/{y}.png", BasemapAttribution: "© Test",
			BasemapVectorURL: "https://tiles.test/style", MaxFileBytes: 12_000_000},
		"empty": {},
	} {
		t.Run(name, func(t *testing.T) {
			a := app{handler: New(svc, cfg)}
			got := decode[map[string]any](t, a.get("/api/config"), http.StatusOK)
			want := map[string]any{"basemap_url": cfg.BasemapURL, "basemap_attribution": cfg.BasemapAttribution,
				"basemap_vector_url": cfg.BasemapVectorURL, "max_file_bytes": float64(cfg.MaxFileBytes)} // a JSON number
			if !maps.Equal(got, want) {
				t.Errorf("config = %q, want %q", got, want)
			}
		})
	}
}
