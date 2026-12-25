package api

import (
	"net/http"
	"path"
	"strconv"
	"strings"
)

const (
	indexFile = "index.html"
	assetsDir = "/assets"
)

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
		// A missing file of the build is an error, not a page address.
		if name == assetsDir || strings.HasPrefix(name, assetsDir+"/") {
			if !serveAsset(w, r, files, name) {
				http.NotFound(w, r)
			}
			return
		}
		// index.html names the files of the newest build, so the browser must
		// ask each time if it changed.
		cache := http.Header{"Cache-Control": {"no-cache"}}
		if !serveFile(w, r, files, name, cache) && !serveFile(w, r, files, "/"+indexFile, cache) {
			http.NotFound(w, r)
		}
	})
}

// serveAsset serves a file of the build. Its name changes with its content, so
// the browser can keep it. The build puts a gzip copy next to the larger files.
func serveAsset(w http.ResponseWriter, r *http.Request, files http.Dir, name string) bool {
	header := http.Header{
		"Cache-Control": {"public, max-age=31536000, immutable"},
		"Vary":          {"Accept-Encoding"},
	}
	if acceptsGzip(r) {
		packed := header.Clone()
		packed.Set("Content-Encoding", "gzip")
		if serveFile(w, r, files, name+".gz", packed) {
			return true
		}
	}
	return serveFile(w, r, files, name, header)
}

func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		coding, params, _ := strings.Cut(part, ";")
		if !strings.EqualFold(strings.TrimSpace(coding), "gzip") {
			continue
		}
		weight, found := strings.CutPrefix(strings.TrimSpace(params), "q=")
		if !found {
			return true
		}
		q, err := strconv.ParseFloat(weight, 64)
		return err == nil && q > 0
	}
	return false
}

// serveFile writes the file called name, with the given headers, and reports
// whether it did. It serves no folders, so that no list of files is shown.
func serveFile(w http.ResponseWriter, r *http.Request, files http.Dir, name string, header http.Header) bool {
	file, err := files.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	for key, values := range header {
		w.Header()[key] = values
	}
	// The content type comes from the name without ".gz".
	contentName := info.Name()
	if header.Get("Content-Encoding") == "gzip" {
		contentName = strings.TrimSuffix(contentName, ".gz")
	}
	http.ServeContent(w, r, contentName, info.ModTime(), file)
	return true
}
