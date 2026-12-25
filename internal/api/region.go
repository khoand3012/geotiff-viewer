package api

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"geotiff-viewer/internal/raster"
)

const msgOutsideImage = "The area is not inside the image."

// region serves one area of the original image as a WebP file.
func (h *handler) region(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	win, ok := parseWindow(r.URL.Query(), img.Width, img.Height)
	if !ok {
		writeError(w, http.StatusBadRequest, msgOutsideImage)
		return
	}

	// The picture is made in the temporary folder of the system, never in the
	// data folder.
	tmp, err := os.MkdirTemp("", "region-*")
	if err != nil {
		internalError(w, err)
		return
	}
	defer os.RemoveAll(tmp)

	dir := h.imageDir(img.ID)
	dst := filepath.Join(tmp, "region.webp")
	if err := h.renderer.Region(r.Context(), filepath.Join(dir, originalFile), dir, win, dst); err != nil {
		h.regionError(w, err)
		return
	}
	// Closed before the folder is removed, which Windows needs.
	file, err := os.Open(dst)
	if err != nil {
		internalError(w, err)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "image/webp")
	http.ServeContent(w, r, "", time.Time{}, file)
}

// parseWindow reads x, y, width and height, and reports whether they give an
// area inside an image of the given size.
func parseWindow(query url.Values, width, height int) (raster.Window, bool) {
	var values [4]int
	for i, name := range []string{"x", "y", "width", "height"} {
		v, err := strconv.Atoi(query.Get(name))
		if err != nil {
			return raster.Window{}, false
		}
		values[i] = v
	}
	win := raster.Window{X: values[0], Y: values[1], Width: values[2], Height: values[3]}
	// Subtract, because a sum of two large numbers can overflow.
	ok := win.X >= 0 && win.Y >= 0 && win.Width >= 1 && win.Height >= 1 &&
		win.Width <= width-win.X && win.Height <= height-win.Y
	return win, ok
}

// regionError writes the response for a failed region.
func (h *handler) regionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, context.Canceled):
		// The browser cancelled the request, so nobody waits for an answer.
	case errors.Is(err, raster.ErrTimeout):
		h.uploadError(w, err) // the same log line and message as an upload
	default:
		internalError(w, err)
	}
}
