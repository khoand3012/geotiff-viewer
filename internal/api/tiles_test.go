package api

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/raster"
)

const (
	cacheForever = "private, max-age=31536000, immutable"
)

// uploadFile uploads one file of testdata and returns its record.
func (a app) uploadFile(t *testing.T, name string) domain.Image {
	t.Helper()
	return domain.Image(decode[imageAnswer](t, a.upload(t, name, readFile(t, testdata(name))), http.StatusCreated))
}

// checkPrepared checks that the folder of an image holds one "map" folder and
// no unfinished one, or neither when want is false.
func (a app) checkPrepared(t *testing.T, id string, want bool) {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(a.dataDir, "images", id, "map*"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, path := range found {
		names = append(names, filepath.Base(path))
	}
	var wanted []string
	if want {
		wanted = []string{"map"}
	}
	if !slices.Equal(names, wanted) {
		t.Errorf("map folders = %v, want %v", names, wanted)
	}
}

func TestMap(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	path := "/api/images/" + img.ID + "/map"

	t.Run("placed", func(t *testing.T) {
		got := decode[map[string]any](t, a.get(path), http.StatusOK)
		var keys []string
		for key := range got {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		want := []string{"approximate", "crs", "extent", "max_zoom", "min_zoom", "placed", "source", "tiles"}
		if !slices.Equal(keys, want) {
			t.Errorf("keys = %v, want %v", keys, want)
		}
		if got["placed"] != true || got["approximate"] != false || got["source"] != "geotransform" {
			t.Errorf("answer = %v, want placed, not approximate, from the geotransform", got)
		}
		if tiles := "/api/images/" + img.ID + "/tiles/{z}/{x}/{y}?v=1"; got["tiles"] != tiles {
			t.Errorf("tiles = %v, want %q", got["tiles"], tiles)
		}
	})

	t.Run("not placed", func(t *testing.T) {
		other := a.uploadFile(t, "scene_a_no_crs.tif")
		got := decode[map[string]any](t, a.get("/api/images/"+other.ID+"/map"), http.StatusOK)
		if len(got) != 2 || got["placed"] != false || got["reason"] != "no_crs" {
			t.Errorf("answer = %v, want only placed false and reason no_crs", got)
		}
	})

	t.Run("no map folder", func(t *testing.T) {
		first := a.get(path)
		if err := os.RemoveAll(filepath.Join(a.dataDir, "images", img.ID, "map")); err != nil {
			t.Fatal(err)
		}
		again := a.get(path)
		if again.Code != http.StatusOK || again.Body.String() != first.Body.String() {
			t.Errorf("answer = %d %s, want 200 %s", again.Code, again.Body, first.Body)
		}
		a.checkPrepared(t, img.ID, true)
	})

	t.Run("not found", func(t *testing.T) {
		hidden := a.uploadFile(t, "scene_c_utm.tif")
		if rec := a.delete("/api/images/" + hidden.ID); rec.Code != http.StatusNoContent {
			t.Fatalf("delete = %d", rec.Code)
		}
		for _, id := range []string{"nope", hidden.ID} {
			checkError(t, a.get("/api/images/"+id+"/map"), http.StatusNotFound, "Image not found.")
		}
	})
}

func TestMapAtTheSameTime(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)

	var answers [10]*httptest.ResponseRecorder
	var wg sync.WaitGroup
	for i := range answers {
		wg.Go(func() { answers[i] = a.get("/api/images/" + img.ID + "/map") })
	}
	wg.Wait()

	for i, rec := range answers {
		if rec.Code != http.StatusOK || rec.Body.String() != answers[0].Body.String() {
			t.Errorf("answer %d = %d %s, want 200 %s", i, rec.Code, rec.Body, answers[0].Body)
		}
	}
	a.checkPrepared(t, img.ID, true)
}

func TestMapCancelled(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	path := "/api/images/" + img.ID + "/map"
	logged := captureLog(t)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The unfinished folder shows that the preparation runs.
	work := filepath.Join(a.dataDir, "images", img.ID, "map-*")
	go func() {
		for ctx.Err() == nil {
			if found, _ := filepath.Glob(work); len(found) > 0 {
				cancel()
			}
			time.Sleep(time.Millisecond)
		}
	}()
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil))

	if ctx.Err() == nil {
		t.Fatal("the request was not cancelled")
	}
	if rec.Body.Len() != 0 || logged.Len() != 0 {
		t.Errorf("body = %q, log = %q, want nothing", rec.Body, logged)
	}
	a.checkPrepared(t, img.ID, false)

	if rec := a.get(path); rec.Code != http.StatusOK {
		t.Errorf("next request = %d %s, want 200", rec.Code, rec.Body)
	}
	a.checkPrepared(t, img.ID, true)
}

// tileOf is the address of the tile that has the centre of the extent.
func tileOf(id string, z int, extent [4]float64) string {
	side := domain.TileBounds(z, 0, 0)[2] - domain.TileBounds(z, 0, 0)[0]
	world := domain.TileBounds(0, 0, 0)
	x := int(math.Floor(((extent[0]+extent[2])/2 - world[0]) / side))
	y := int(math.Floor((world[3] - (extent[1]+extent[3])/2) / side))
	return fmt.Sprintf("/api/images/%s/tiles/%d/%d/%d", id, z, x, y)
}

func TestTiles(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	// The same file again, to know the place without a call of /map for img.
	twin := a.uploadImage(t)
	place := decode[mapAnswer](t, a.get("/api/images/"+twin.ID+"/map"), http.StatusOK)
	touching := tileOf(img.ID, place.MinZoom, place.Extent)
	tmp := tempFolder(t)

	get := func(t *testing.T, path string) *httptest.ResponseRecorder {
		t.Helper()
		rec := a.get(path)
		checkEmpty(t, tmp)
		return rec
	}
	checkNoTile := func(t *testing.T, path string, status int, message string) {
		t.Helper()
		rec := get(t, path)
		checkError(t, rec, status, message)
		if got := rec.Header().Get("Cache-Control"); got != "" {
			t.Errorf("%s: Cache-Control = %q, want none", path, got)
		}
	}

	t.Run("tile", func(t *testing.T) {
		rec := get(t, touching+"?v=1")
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/webp" {
			t.Fatalf("tile = %d %q %s, want 200 image/webp", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
		}
		if got := rec.Header().Get("Cache-Control"); got != cacheForever {
			t.Errorf("Cache-Control = %q, want %q", got, cacheForever)
		}
		path := filepath.Join(t.TempDir(), "tile.webp")
		if err := os.WriteFile(path, rec.Body.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("gdalinfo", "-json", path).Output()
		if err != nil {
			t.Fatalf("gdalinfo: %v", err)
		}
		info, err := raster.ParseInfo(out)
		if err != nil {
			t.Fatal(err)
		}
		if info.Width != 512 || info.Height != 512 {
			t.Errorf("size = %d x %d, want 512 x 512", info.Width, info.Height)
		}
	})

	t.Run("bad values", func(t *testing.T) {
		z, below, above := place.MinZoom, place.MinZoom-1, place.MaxZoom+1
		if below < 0 {
			t.Fatalf("min_zoom = %d, want above 0", place.MinZoom)
		}
		const huge = "99999999999999999999"
		side := 1 << z
		for _, tile := range []string{
			"a/0/0", "1.5/0/0", "-1/0/0", huge + "/0/0",
			fmt.Sprintf("%d/0/0", below), fmt.Sprintf("%d/0/0", above),
			fmt.Sprintf("%d/a/0", z), fmt.Sprintf("%d/0/1.5", z),
			fmt.Sprintf("%d/-1/0", z), fmt.Sprintf("%d/0/-1", z),
			fmt.Sprintf("%d/%d/0", z, side), fmt.Sprintf("%d/0/%d", z, side),
			fmt.Sprintf("%d/%s/0", z, huge), fmt.Sprintf("%d/0/%s", z, huge),
		} {
			checkNoTile(t, "/api/images/"+img.ID+"/tiles/"+tile, http.StatusBadRequest, msgNoTile)
		}
	})

	t.Run("beside the image", func(t *testing.T) {
		checkNoTile(t, fmt.Sprintf("/api/images/%s/tiles/%d/0/0", img.ID, place.MaxZoom),
			http.StatusNotFound, msgNoTile)
	})

	t.Run("not placed", func(t *testing.T) {
		other := a.uploadFile(t, "scene_a_no_crs.tif")
		for _, tile := range []string{"0/0/0", "14/1/1"} {
			checkNoTile(t, "/api/images/"+other.ID+"/tiles/"+tile, http.StatusNotFound, msgNoTile)
		}
	})

	t.Run("image not found", func(t *testing.T) {
		if rec := a.delete("/api/images/" + twin.ID); rec.Code != http.StatusNoContent {
			t.Fatalf("delete = %d", rec.Code)
		}
		for _, id := range []string{"nope", twin.ID} {
			checkNoTile(t, tileOf(id, place.MinZoom, place.Extent), http.StatusNotFound, "Image not found.")
		}
	})

	t.Run("original removed", func(t *testing.T) {
		if err := os.Remove(filepath.Join(a.dataDir, "images", img.ID, originalFile)); err != nil {
			t.Fatal(err)
		}
		captureLog(t)
		checkNoTile(t, touching, http.StatusInternalServerError, "Something went wrong. Please try again.")
	})
}

// Tiles that only share an edge or a corner with the extent do not touch it.
func TestOverlap(t *testing.T) {
	extent := [4]float64{0, 0, 10, 10}
	tests := []struct {
		name string
		tile [4]float64
		want bool
	}{
		{"inside", [4]float64{2, 2, 3, 3}, true},
		{"around", [4]float64{-5, -5, 15, 15}, true},
		{"one corner inside", [4]float64{9, 9, 19, 19}, true},
		{"west edge", [4]float64{-10, 0, 0, 10}, false},
		{"east edge", [4]float64{10, 0, 20, 10}, false},
		{"south edge", [4]float64{0, -10, 10, 0}, false},
		{"north edge", [4]float64{0, 10, 10, 20}, false},
		{"corner", [4]float64{10, 10, 20, 20}, false},
		{"apart", [4]float64{30, 30, 40, 40}, false},
	}
	for _, tt := range tests {
		if got := overlap(tt.tile, extent); got != tt.want {
			t.Errorf("%s: overlap = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// waitsUntilCancelled calls wait with a context that ends while it waits, and
// checks that it returns the error of the context.
func waitsUntilCancelled(t *testing.T, wait func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- wait(ctx) }()
	select {
	case err := <-done:
		t.Fatalf("returned %v, want to wait", err)
	case <-time.After(50 * time.Millisecond):
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting after the cancel")
	}
}

func TestTileLimit(t *testing.T) {
	h := newHandler(nil, raster.Renderer{Timeout: time.Minute}, Config{})
	if want := min(8, runtime.NumCPU()); cap(h.jobs) != want {
		t.Fatalf("places = %d, want %d", cap(h.jobs), want)
	}
	makeTile := func(ctx context.Context) error {
		_, err := h.makeTile(ctx, t.TempDir(), domain.Placement{Resolution: 1}, 0, 0, 0)
		return err
	}

	// A failed tile gives its place back.
	for range cap(h.jobs) + 1 {
		if err := makeTile(context.Background()); err == nil || !strings.Contains(err.Error(), "gdalwarp") {
			t.Fatalf("error = %v, want a failed gdalwarp", err)
		}
	}
	if len(h.jobs) != 0 {
		t.Fatalf("%d places are still taken, want 0", len(h.jobs))
	}

	for range cap(h.jobs) {
		h.jobs <- struct{}{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := makeTile(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	waitsUntilCancelled(t, makeTile)
	if len(h.jobs) != cap(h.jobs) {
		t.Errorf("%d places are taken, want all %d", len(h.jobs), cap(h.jobs))
	}
}

// A request that waits for the preparation of another one can be cancelled.
func TestMapWaitCancelled(t *testing.T) {
	h := newHandler(nil, raster.Renderer{Timeout: time.Minute}, Config{DataDir: t.TempDir()})
	h.lock("one") <- struct{}{}
	waitsUntilCancelled(t, func(ctx context.Context) error {
		_, err := h.prepare(ctx, "one")
		return err
	})
}
