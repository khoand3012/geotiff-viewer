package api

import (
	"net/http"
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
