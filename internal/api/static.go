package api

import (
	"net/http"
	"path"
	"strings"
)

const indexFile = "index.html"

// WithStatic sends requests under /api/ to apiHandler and serves the built
// React files in webDir for all other requests. The React app reads the address
// itself, so every page address returns index.html. webDir may be missing; the
// pages then return 404.
func WithStatic(apiHandler http.Handler, webDir string) http.Handler {
	files := http.Dir(webDir) // refuses names that leave webDir
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			apiHandler.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "Method not allowed.", http.StatusMethodNotAllowed)
			return
		}
		name := path.Clean("/" + r.URL.Path)
		if serveFile(w, r, files, name) {
			return
		}
		// A missing file of the build is an error, not a page address.
		if name == "/assets" || strings.HasPrefix(name, "/assets/") ||
			!serveFile(w, r, files, "/"+indexFile) {
			http.NotFound(w, r)
		}
	})
}

// serveFile writes the file called name and reports whether it did. It serves
// no folders, so that no list of files is shown.
func serveFile(w http.ResponseWriter, r *http.Request, files http.Dir, name string) bool {
	file, err := files.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
	return true
}
