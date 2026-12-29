package api

import (
	"net/http"
	"net/url"
	"strconv"

	"geotiff-viewer/internal/domain"
)

// tileVersion changes when the drawing rules change, so that browsers do not
// reuse old tiles.
const tileVersion = "1"

// mapAnswer is the answer of /map for an image that can be placed.
type mapAnswer struct {
	Placed      bool       `json:"placed"`
	Reason      string     `json:"reason,omitempty"` // why the place is not a real one
	CRS         *string    `json:"crs"`
	Source      string     `json:"source"`
	Approximate bool       `json:"approximate"`
	Extent      [4]float64 `json:"extent"`
	MinZoom     int        `json:"min_zoom"`
	MaxZoom     int        `json:"max_zoom"`
	Tiles       string     `json:"tiles"`
}

// notPlacedAnswer is the answer of /map for an image that cannot be placed.
type notPlacedAnswer struct {
	Placed bool   `json:"placed"`
	Reason string `json:"reason"`
}

// mapInfo says where an image is on the map.
func (h *handler) mapInfo(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	p, err := h.service.Map(r.Context(), img)
	if err != nil {
		failure(w, err)
		return
	}
	if !p.Placed {
		writeJSON(w, http.StatusOK, notPlacedAnswer{Reason: p.Reason})
		return
	}
	var crs *string // null when the file has none
	if p.CRS != "" {
		crs = &p.CRS
	}
	writeJSON(w, http.StatusOK, mapAnswer{
		Placed:      true,
		Reason:      p.Reason,
		CRS:         crs,
		Source:      p.Source,
		Approximate: p.Approximate,
		Extent:      p.Extent,
		MinZoom:     p.MinZoom,
		MaxZoom:     p.MaxZoom,
		Tiles:       tileAddress(img.ID),
	})
}

// tileAddress is the address of the automatic tiles of an image. The settings of
// a display follow it.
func tileAddress(id string) string {
	return "/api/images/" + id + "/tiles/{z}/{x}/{y}?v=" + tileVersion
}

// tile serves one map tile of an image.
func (h *handler) tile(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	// Atoi also rejects a number that does not fit in an int.
	z, errZ := strconv.Atoi(r.PathValue("z"))
	x, errX := strconv.Atoi(r.PathValue("x"))
	y, errY := strconv.Atoi(r.PathValue("y"))
	if errZ != nil || errX != nil || errY != nil {
		writeError(w, http.StatusBadRequest, msgNoTile)
		return
	}
	// A tile with more than the version in its address has display settings.
	query, errQuery := url.ParseQuery(r.URL.RawQuery)
	query.Del("v")
	var data []byte
	var err error
	if errQuery == nil && len(query) == 0 {
		data, err = h.service.Tile(r.Context(), img, z, x, y)
	} else {
		var d domain.Display
		if d, ok = parseDisplay(query); errQuery != nil || !ok {
			writeError(w, http.StatusBadRequest, msgDisplay)
			return
		}
		data, err = h.service.DisplayTile(r.Context(), img, d, z, x, y)
	}
	if err != nil {
		failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	// An error here means that the browser is gone.
	_, _ = w.Write(data)
}
