package api

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"geotiff-viewer/internal/raster"
)

const msgNoTile = "This map tile does not exist."

const (
	// maxJobs is the most tile commands at the same time.
	maxJobs = 8
	// tileVersion changes when the drawing rules change, so that browsers do
	// not reuse old tiles.
	tileVersion = "1"
)

// mapAnswer is the answer of /map for an image that can be placed.
type mapAnswer struct {
	Placed      bool       `json:"placed"`
	CRS         string     `json:"crs"`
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
	p, err := h.prepare(r.Context(), img.ID)
	if err != nil {
		h.regionError(w, err)
		return
	}
	if !p.Placed {
		writeJSON(w, http.StatusOK, notPlacedAnswer{Reason: p.Reason})
		return
	}
	writeJSON(w, http.StatusOK, mapAnswer{
		Placed:      true,
		CRS:         p.CRS,
		Source:      p.Source,
		Approximate: p.Approximate,
		Extent:      p.Extent,
		MinZoom:     p.MinZoom,
		MaxZoom:     p.MaxZoom,
		Tiles:       "/api/images/" + img.ID + "/tiles/{z}/{x}/{y}?v=" + tileVersion,
	})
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
	p, err := h.prepare(r.Context(), img.ID)
	if err != nil {
		h.regionError(w, err)
		return
	}
	if !p.Placed {
		writeError(w, http.StatusNotFound, msgNoTile)
		return
	}
	// The grid has 2^z tiles in each direction. A shift cannot overflow.
	if z < p.MinZoom || z > p.MaxZoom || x < 0 || y < 0 || x>>z != 0 || y>>z != 0 {
		writeError(w, http.StatusBadRequest, msgNoTile)
		return
	}
	if !overlap(raster.TileBounds(z, x, y), p.Extent) {
		writeError(w, http.StatusNotFound, msgNoTile)
		return
	}
	data, err := h.makeTile(r.Context(), h.imageDir(img.ID), p, z, x, y)
	if err != nil {
		h.regionError(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	// An error here means that the browser is gone.
	_, _ = w.Write(data)
}

// overlap reports whether two areas share more than an edge or a corner. Both
// are west, south, east, north.
func overlap(a, b [4]float64) bool {
	return a[0] < b[2] && a[2] > b[0] && a[1] < b[3] && a[3] > b[1]
}

// prepare runs raster.PrepareMap for one image. Only one request at a time does
// this for the same image.
func (h *handler) prepare(ctx context.Context, id string) (raster.Placement, error) {
	lock := h.lock(id)
	if err := take(ctx, lock); err != nil {
		return raster.Placement{}, err
	}
	defer func() { <-lock }()
	dir := h.imageDir(id)
	return h.renderer.PrepareMap(ctx, filepath.Join(dir, originalFile), dir)
}

// lock is the lock of one image: a channel with one place. Unlike a mutex, a
// request can stop waiting for it.
func (h *handler) lock(id string) chan struct{} {
	lock, _ := h.locks.LoadOrStore(id, make(chan struct{}, 1))
	return lock.(chan struct{})
}

// makeTile returns one tile as a WebP file. It waits for a place of the job
// limit, and gives it back before the tile is sent.
func (h *handler) makeTile(ctx context.Context, dir string, p raster.Placement, z, x, y int) ([]byte, error) {
	if err := take(ctx, h.jobs); err != nil {
		return nil, err
	}
	defer func() { <-h.jobs }()

	// The tile is made in the temporary folder of the system.
	tmp, err := os.MkdirTemp("", "tile-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	dst := filepath.Join(tmp, "tile.webp")
	if err := h.renderer.Tile(ctx, dir, p, z, x, y, dst); err != nil {
		return nil, err
	}
	return os.ReadFile(dst)
}

// take takes one of the places, and waits until one is free or ctx ends.
func take(ctx context.Context, places chan struct{}) error {
	select {
	case places <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
