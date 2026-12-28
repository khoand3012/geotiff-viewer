package api

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/raster"
	"geotiff-viewer/internal/store"
)

const msgOutside = "The area is not inside the image."

// uploadImage uploads the 480 x 480 test file and returns its record.
func (a app) uploadImage(t *testing.T) domain.Image {
	t.Helper()
	source := readFile(t, testdata("multispectral_4band.tif"))
	return domain.Image(decode[imageAnswer](t, a.upload(t, "multispectral_4band.tif", source), http.StatusCreated))
}

// tempFolder makes a new, empty folder the temporary folder of the system.
func tempFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(name, dir)
	}
	return dir
}

func checkEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("temporary folder holds %v, want nothing", entries)
	}
}

// captureLog collects the log until the test ends.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(old) })
	return &buf
}

func TestRegion(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	tmp := tempFolder(t)

	rec := a.get("/api/images/" + img.ID + "/region?x=10&y=20&width=100&height=50")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("region = %d %q %s, want 200 image/webp", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
	}
	checkEmpty(t, tmp)

	path := filepath.Join(t.TempDir(), "region.webp")
	if err := os.WriteFile(path, rec.Body.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("gdalinfo", "-json", path).Output()
	if err != nil {
		t.Fatalf("gdalinfo: %v", err)
	}
	info, err := raster.ParseInfo(out)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 100 || info.Height != 50 {
		t.Errorf("size = %d x %d, want 100 x 50", info.Width, info.Height)
	}

	// The area can touch the right and bottom edges.
	rec = a.get("/api/images/" + img.ID + "/region?x=380&y=430&width=100&height=50")
	if rec.Code != http.StatusOK {
		t.Errorf("area at the edge = %d %s, want 200", rec.Code, rec.Body)
	}
}

func TestRegionOutsideTheImage(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)

	tests := []struct{ name, query string }{
		{"no values", ""},
		{"no x", "y=0&width=10&height=10"},
		{"no y", "x=0&width=10&height=10"},
		{"no width", "x=0&y=0&height=10"},
		{"no height", "x=0&y=0&width=10"},
		{"empty value", "x=&y=0&width=10&height=10"},
		{"text", "x=a&y=0&width=10&height=10"},
		{"decimal", "x=0&y=0&width=10.5&height=10"},
		{"negative x", "x=-1&y=0&width=10&height=10"},
		{"negative y", "x=0&y=-1&width=10&height=10"},
		{"width 0", "x=0&y=0&width=0&height=10"},
		{"height 0", "x=0&y=0&width=10&height=0"},
		{"negative width", "x=10&y=0&width=-5&height=10"},
		{"one over the width", "x=381&y=0&width=100&height=10"},
		{"one over the height", "x=0&y=431&width=10&height=50"},
		{"x sum overflows", "x=9223372036854775807&y=0&width=10&height=10"},
		{"width sum overflows", "x=1&y=0&width=9223372036854775807&height=10"},
		{"y sum overflows", "x=0&y=9223372036854775807&width=10&height=10"},
		{"height sum overflows", "x=0&y=1&width=10&height=9223372036854775807"},
		{"number too large to read", "x=0&y=0&width=99999999999999999999&height=10"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkError(t, a.get("/api/images/"+img.ID+"/region?"+tt.query), http.StatusBadRequest, msgOutside)
		})
	}
}

func TestRegionNotFound(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	if rec := a.delete("/api/images/" + img.ID); rec.Code != http.StatusNoContent {
		t.Fatalf("delete = %d", rec.Code)
	}
	for _, id := range []string{"nope", img.ID} {
		checkError(t, a.get("/api/images/"+id+"/region?x=0&y=0&width=10&height=10"),
			http.StatusNotFound, "Image not found.")
	}
}

func TestRegionFailures(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	path := "/api/images/" + img.ID + "/region?x=0&y=0&width=480&height=480"

	// getCancelled serves one request with a context that the browser can end.
	getCancelled := func(ctx context.Context) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil))
		return rec
	}

	t.Run("cancelled before the start", func(t *testing.T) {
		logged := captureLog(t)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		getCancelled(ctx)
		if logged.Len() != 0 {
			t.Errorf("log = %q, want nothing", logged)
		}
	})

	t.Run("cancelled while GDAL runs", func(t *testing.T) {
		tmp := tempFolder(t)
		logged := captureLog(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		// The temporary folder of the request appears just before GDAL starts.
		go func() {
			for ctx.Err() == nil {
				if found, _ := filepath.Glob(filepath.Join(tmp, "region-*")); len(found) > 0 {
					cancel()
				}
				time.Sleep(time.Millisecond)
			}
		}()
		rec := getCancelled(ctx)
		if ctx.Err() == nil {
			t.Fatal("the request was not cancelled")
		}
		if rec.Body.Len() != 0 || logged.Len() != 0 {
			t.Errorf("body = %q, log = %q, want nothing", rec.Body, logged)
		}
		checkEmpty(t, tmp)
	})

	t.Run("time limit", func(t *testing.T) {
		st, err := store.Open(filepath.Join(t.TempDir(), "viewer.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		if err := st.Insert(context.Background(), img); err != nil {
			t.Fatal(err)
		}
		slow := New(st, raster.Renderer{Timeout: time.Nanosecond}, Config{DataDir: a.dataDir})
		tmp := tempFolder(t)
		captureLog(t)
		rec := httptest.NewRecorder()
		slow.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		checkError(t, rec, http.StatusInternalServerError, "The image took too long to process.")
		checkEmpty(t, tmp)
	})

	t.Run("no display.json", func(t *testing.T) {
		if err := os.Remove(filepath.Join(a.dataDir, "images", img.ID, "display.json")); err != nil {
			t.Fatal(err)
		}
		tmp := tempFolder(t)
		captureLog(t)
		checkError(t, a.get(path), http.StatusInternalServerError, "Something went wrong. Please try again.")
		checkEmpty(t, tmp)
	})
}
