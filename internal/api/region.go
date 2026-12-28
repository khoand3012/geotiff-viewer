package api

import (
	"bytes"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"geotiff-viewer/internal/domain"
)

// region serves one area of the original image as a WebP file.
func (h *handler) region(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	win, ok := parseWindow(r.URL.Query())
	if !ok {
		writeError(w, http.StatusBadRequest, msgOutsideImage)
		return
	}
	data, err := h.service.Region(r.Context(), img, win)
	if err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
}

// parseWindow reads x, y, width and height, and reports whether all four are
// whole numbers.
func parseWindow(query url.Values) (domain.Window, bool) {
	var values [4]int
	for i, name := range []string{"x", "y", "width", "height"} {
		v, err := strconv.Atoi(query.Get(name))
		if err != nil {
			return domain.Window{}, false
		}
		values[i] = v
	}
	return domain.Window{X: values[0], Y: values[1], Width: values[2], Height: values[3]}, true
}
