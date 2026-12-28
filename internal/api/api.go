// Package api serves the HTTP API under /api/.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/raster"
	"geotiff-viewer/internal/store"
)

// Config holds the settings of the API.
type Config struct {
	DataDir      string // holds images/{id}/
	MaxFileBytes int64
}

// The files in the folder of one image.
const (
	originalFile = "original.tif"
)

const (
	msgImageNotFound = "Image not found."
	msgNotFound      = "Not found."
	msgInternal      = "Something went wrong. Please try again."
)

type handler struct {
	store    *store.Store
	renderer raster.Renderer
	cfg      Config
	locks    sync.Map      // image id to the lock of its preparation
	jobs     chan struct{} // one place for each tile command that runs
}

// New returns the handler of the API. It serves /api/ only.
func New(st *store.Store, r raster.Renderer, cfg Config) http.Handler {
	h := newHandler(st, r, cfg)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/images", h.upload)
	mux.HandleFunc("GET /api/images", h.list)
	mux.HandleFunc("GET /api/images/{id}", h.details)
	mux.HandleFunc("DELETE /api/images/{id}", h.hide)
	mux.HandleFunc("GET /api/images/{id}/thumbnail", h.picture(domain.ThumbnailFile))
	mux.HandleFunc("GET /api/images/{id}/preview", h.picture(domain.PreviewFile))
	mux.HandleFunc("GET /api/images/{id}/region", h.region)
	mux.HandleFunc("GET /api/images/{id}/map", h.mapInfo)
	mux.HandleFunc("GET /api/images/{id}/tiles/{z}/{x}/{y}", h.tile)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, msgNotFound)
	})
	return mux
}

func newHandler(st *store.Store, r raster.Renderer, cfg Config) *handler {
	return &handler{store: st, renderer: r, cfg: cfg,
		jobs: make(chan struct{}, min(maxJobs, runtime.NumCPU()))}
}

// imageAnswer is the JSON of one image. It has the fields of domain.Image.
type imageAnswer struct {
	ID           string      `json:"id"`
	OriginalName string      `json:"original_name"`
	UploadedAt   time.Time   `json:"uploaded_at"`
	FileSize     int64       `json:"file_size"`
	Width        int         `json:"width"`
	Height       int         `json:"height"`
	BandCount    int         `json:"band_count"`
	BandNames    []string    `json:"band_names"`
	DataType     string      `json:"data_type"`
	NoData       *string     `json:"nodata"`
	CRS          *string     `json:"crs"`
	PixelSize    *[2]float64 `json:"pixel_size"`
	BandsAssumed bool        `json:"bands_assumed"`
}

// imageDir is the folder of one image. id must be an id that the server made.
func (h *handler) imageDir(id string) string {
	return filepath.Join(h.cfg.DataDir, "images", id)
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	images, err := h.store.List(r.Context())
	if err != nil {
		internalError(w, err)
		return
	}
	answers := make([]imageAnswer, len(images)) // never nil, so that JSON has a list
	for i, img := range images {
		answers[i] = imageAnswer(img)
	}
	writeJSON(w, http.StatusOK, answers)
}

// find looks up the id of the request. When it returns false, it has already
// written the error response.
func (h *handler) find(w http.ResponseWriter, r *http.Request) (domain.Image, bool) {
	img, err := h.store.Get(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, context.Canceled):
		// The browser cancelled the request. That is not an error.
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, msgImageNotFound)
	case err != nil:
		internalError(w, err)
	default:
		return img, true
	}
	return domain.Image{}, false
}

func (h *handler) details(w http.ResponseWriter, r *http.Request) {
	if img, ok := h.find(w, r); ok {
		writeJSON(w, http.StatusOK, imageAnswer(img))
	}
}

// hide removes an image from the list. It deletes no files.
func (h *handler) hide(w http.ResponseWriter, r *http.Request) {
	err := h.store.Hide(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, msgImageNotFound)
	case err != nil:
		internalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// picture serves one of the WebP files of an image.
func (h *handler) picture(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		img, ok := h.find(w, r)
		if !ok {
			return
		}
		// The path comes from the stored id, never from the request.
		file, err := os.Open(filepath.Join(h.imageDir(img.ID), name))
		if err != nil {
			internalError(w, err)
			return
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil {
			internalError(w, err)
			return
		}
		w.Header().Set("Content-Type", "image/webp")
		http.ServeContent(w, r, name, info.ModTime(), file)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// internalError logs the details and tells the user nothing about them.
func internalError(w http.ResponseWriter, err error) {
	log.Printf("api: %v", err)
	writeError(w, http.StatusInternalServerError, msgInternal)
}
