package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testIndex  = "<!doctype html><title>viewer</title>"
	testScript = "console.log('viewer')"
)

// webFolder returns a folder like web/dist, with index.html and assets/app.js.
func webFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"index.html":                      testIndex,
		filepath.Join("assets", "app.js"): testScript,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestWithStatic(t *testing.T) {
	h := WithStatic(newApp(t, 1<<20).handler, webFolder(t))

	for _, tc := range []struct {
		path        string
		status      int
		contentType string // the start of the header
		body        string // the whole body, or "" when not checked
	}{
		{"/", http.StatusOK, "text/html", testIndex},
		{"/images/abc", http.StatusOK, "text/html", testIndex},
		{"/assets/app.js", http.StatusOK, "text/javascript", testScript},
		{"/assets/missing.js", http.StatusNotFound, "", ""},
		// A folder shows no list of its files.
		{"/assets/", http.StatusNotFound, "", ""},
		{"/assets", http.StatusNotFound, "", ""},
		{"/api/nope", http.StatusNotFound, "application/json", `{"error":"Not found."}` + "\n"},
	} {
		rec := app{handler: h}.get(tc.path)
		if rec.Code != tc.status {
			t.Errorf("GET %s: status = %d, want %d", tc.path, rec.Code, tc.status)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, tc.contentType) {
			t.Errorf("GET %s: Content-Type = %q, want %q", tc.path, got, tc.contentType)
		}
		if tc.body != "" && rec.Body.String() != tc.body {
			t.Errorf("GET %s: body = %q, want %q", tc.path, rec.Body, tc.body)
		}
		if strings.Contains(rec.Body.String(), "app.js\"") {
			t.Errorf("GET %s: the answer lists files: %q", tc.path, rec.Body)
		}
	}
}

// Before the React app is built, the API must still work.
func TestWithStaticWithoutWebFolder(t *testing.T) {
	a := app{handler: WithStatic(newApp(t, 1<<20).handler, filepath.Join(t.TempDir(), "web", "dist"))}

	for _, path := range []string{"/", "/images/abc"} {
		if rec := a.get(path); rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status = %d, want 404", path, rec.Code)
		}
	}
	if rec := a.get("/api/images"); rec.Code != http.StatusOK {
		t.Errorf("GET /api/images: status = %d, want 200", rec.Code)
	}
}

// The names of the files in assets change with their content, so browsers can
// keep them. index.html names them, so browsers must always ask for it.
func TestWithStaticCacheAndCompression(t *testing.T) {
	dir := webFolder(t)
	const packed = "gzip data"
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js.gz"), []byte(packed), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "small.js"), []byte(testScript), 0o644); err != nil {
		t.Fatal(err)
	}
	h := WithStatic(newApp(t, 1<<20).handler, dir)

	const forever = "public, max-age=31536000, immutable"
	for _, tc := range []struct {
		path, accept string
		status       int
		cache        string
		encoding     string
		body         string // "" when not checked
	}{
		{"/", "gzip", http.StatusOK, "no-cache", "", testIndex},
		{"/images/abc", "gzip", http.StatusOK, "no-cache", "", testIndex},
		{"/assets/app.js", "gzip, deflate, br", http.StatusOK, forever, "gzip", packed},
		{"/assets/app.js", "", http.StatusOK, forever, "", testScript},
		{"/assets/app.js", "br, gzip;q=0", http.StatusOK, forever, "", testScript},
		// Without a compressed copy, the file itself.
		{"/assets/small.js", "gzip", http.StatusOK, forever, "", testScript},
		{"/assets/missing.js", "gzip", http.StatusNotFound, "", "", ""},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Header.Set("Accept-Encoding", tc.accept)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		name := "GET " + tc.path + " (" + tc.accept + ")"
		if rec.Code != tc.status {
			t.Errorf("%s: status = %d, want %d", name, rec.Code, tc.status)
		}
		if got := rec.Header().Get("Cache-Control"); got != tc.cache {
			t.Errorf("%s: Cache-Control = %q, want %q", name, got, tc.cache)
		}
		if got := rec.Header().Get("Content-Encoding"); got != tc.encoding {
			t.Errorf("%s: Content-Encoding = %q, want %q", name, got, tc.encoding)
		}
		if tc.body != "" && rec.Body.String() != tc.body {
			t.Errorf("%s: body = %q, want %q", name, rec.Body, tc.body)
		}
		if tc.status == http.StatusOK && strings.HasPrefix(tc.path, "/assets/") {
			if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/javascript") {
				t.Errorf("%s: Content-Type = %q, want text/javascript", name, got)
			}
			if got := rec.Header().Get("Vary"); got != "Accept-Encoding" {
				t.Errorf("%s: Vary = %q, want Accept-Encoding", name, got)
			}
		}
	}
}
