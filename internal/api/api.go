// Package api serves the HTTP API under /api/.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"mime"
	"net/http"
	"os"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/service"
)

const (
	msgImageNotFound = "Image not found."
	msgNotFound      = "Not found."
	msgInternal      = "Something went wrong. Please try again."
	msgOutsideImage  = "The area is not inside the image."
	msgNoTile        = "This map tile does not exist."
	msgTimeout       = "The image took too long to process."
	msgNoValues      = "This band has no values."
	msgDisplay       = "These display settings are not valid."
	msgParcel        = "This parcel is not valid."
	msgCrosses       = "The outline crosses itself. Draw it again."
	msgTooLarge      = "This parcel is too large. The limit for this image is about %d hectares."
	msgOutsideParcel = "This parcel is outside the image."
	msgNDVIBand      = "This band cannot be used for NDVI."
	msgNoNDVI        = "NDVI is not available for this image."
)

// Config holds the settings of the API.
type Config struct {
	MaxFileBytes       int64  // the limit of the service for one file
	BasemapURL         string // tile address of the basemap; empty means no basemap
	BasemapAttribution string // credit for the basemap, may contain HTML
	BasemapVectorURL   string // style address of the vector basemap; empty means none
}

type handler struct {
	service      *service.Service
	maxFileBytes int64
}

// New returns the handler of the API. It serves /api/ only.
func New(svc *service.Service, cfg Config) http.Handler {
	h := &handler{service: svc, maxFileBytes: cfg.MaxFileBytes}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/config", config(cfg))
	mux.HandleFunc("POST /api/images", h.upload)
	mux.HandleFunc("GET /api/images", h.list)
	mux.HandleFunc("GET /api/images/{id}", h.details)
	mux.HandleFunc("DELETE /api/images/{id}", h.hide)
	mux.HandleFunc("GET /api/images/{id}/thumbnail", h.picture(svc.Thumbnail))
	mux.HandleFunc("GET /api/images/{id}/preview", h.picture(svc.Preview))
	mux.HandleFunc("GET /api/images/{id}/file", h.download)
	mux.HandleFunc("GET /api/images/{id}/region", h.region)
	mux.HandleFunc("GET /api/images/{id}/map", h.mapInfo)
	mux.HandleFunc("GET /api/images/{id}/bands/{band}", h.band)
	mux.HandleFunc("GET /api/images/{id}/display", h.display)
	mux.HandleFunc("GET /api/images/{id}/tiles/{z}/{x}/{y}", h.tile)
	mux.HandleFunc("GET /api/images/{id}/ndvi", h.ndviChoice)
	mux.HandleFunc("POST /api/images/{id}/ndvi", h.ndvi)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, msgNotFound)
	})
	return mux
}

// config answers with the settings that the web page needs.
func config(cfg Config) http.HandlerFunc {
	answer := map[string]any{
		"basemap_url":         cfg.BasemapURL,
		"basemap_attribution": cfg.BasemapAttribution,
		"basemap_vector_url":  cfg.BasemapVectorURL,
		"max_file_bytes":      cfg.MaxFileBytes,
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, answer)
	}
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

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	images, err := h.service.List(r.Context())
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
	img, err := h.service.Get(r.Context(), r.PathValue("id"))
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
	err := h.service.Hide(r.Context(), r.PathValue("id"))
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, msgImageNotFound)
	case err != nil:
		internalError(w, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// picture serves one of the WebP files of an image, which open opens.
func (h *handler) picture(open func(domain.Image) (*os.File, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if img, ok := h.find(w, r); ok {
			sendImageFile(w, r, img, open, http.Header{"Content-Type": {"image/webp"}})
		}
	}
}

// download sends the original file, to be saved under the name that it had.
func (h *handler) download(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	// FormatMediaType encodes a name that cannot stand in a header as it is.
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": img.OriginalName})
	sendImageFile(w, r, img, h.service.Original, http.Header{
		"Content-Type":        {"image/tiff"},
		"Content-Disposition": {disposition},
	})
}

// sendImageFile sends a file of an image in parts, and answers ranges. header is
// set only when the file is open, so that the 500 of a file that cannot be read
// does not have it. The 416 and 412 answers of ServeContent still have the
// Content-Disposition of a download.
func sendImageFile(w http.ResponseWriter, r *http.Request, img domain.Image,
	open func(domain.Image) (*os.File, error), header http.Header) {
	file, err := open(img)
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
	maps.Copy(w.Header(), header)
	http.ServeContent(w, r, "", info.ModTime(), file)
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

// failure writes the response for an error of the service about one image.
func failure(w http.ResponseWriter, err error) {
	var tooLarge domain.TooLargeError
	switch {
	case errors.Is(err, context.Canceled):
		// The browser cancelled the request, so nobody waits for an answer.
	case errors.Is(err, service.ErrOutsideImage):
		writeError(w, http.StatusBadRequest, msgOutsideImage)
	case errors.Is(err, service.ErrInvalidTile):
		writeError(w, http.StatusBadRequest, msgNoTile)
	case errors.Is(err, domain.ErrDisplay):
		writeError(w, http.StatusBadRequest, msgDisplay)
	case errors.Is(err, service.ErrNoBand), errors.Is(err, service.ErrNotOnMap):
		writeError(w, http.StatusNotFound, msgNotFound)
	case errors.Is(err, domain.ErrNoValues):
		writeError(w, http.StatusUnprocessableEntity, msgNoValues)
	case errors.Is(err, service.ErrNoTile):
		writeError(w, http.StatusNotFound, msgNoTile)
	case errors.Is(err, domain.ErrOutline):
		writeError(w, http.StatusBadRequest, msgParcel)
	case errors.Is(err, domain.ErrCrosses):
		writeError(w, http.StatusBadRequest, msgCrosses)
	case errors.As(err, &tooLarge):
		writeError(w, http.StatusBadRequest, fmt.Sprintf(msgTooLarge, tooLarge.Hectares))
	case errors.Is(err, domain.ErrOutsideParcel):
		writeError(w, http.StatusBadRequest, msgOutsideParcel)
	case errors.Is(err, domain.ErrNDVIBand):
		writeError(w, http.StatusBadRequest, msgNDVIBand)
	case errors.Is(err, domain.ErrNoNDVI):
		writeError(w, http.StatusUnprocessableEntity, msgNoNDVI)
	case errors.Is(err, domain.ErrTimeout):
		log.Printf("api: %v", err)
		writeError(w, http.StatusInternalServerError, msgTimeout)
	default:
		internalError(w, err)
	}
}
