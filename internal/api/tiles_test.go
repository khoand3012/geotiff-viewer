package api

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal/gdaltest"
)

const (
	cacheForever = "private, max-age=31536000, immutable"
)

// uploadFile uploads one file of testdata and returns its record.
func (a app) uploadFile(t *testing.T, name string) domain.Image {
	t.Helper()
	return domain.Image(decode[imageAnswer](t, a.upload(t, name, readFile(t, testdata(name))), http.StatusCreated))
}

// uploadNotPlaced uploads a file that cannot be placed: it crosses the 180°
// line.
func (a app) uploadNotPlaced(t *testing.T) domain.Image {
	t.Helper()
	path := filepath.Join(t.TempDir(), "crosses_180.tif")
	gdaltest.Run(t, "gdal_translate", "-a_srs", "EPSG:4326", "-a_ullr", "179", "-10", "181", "-12",
		testdata("scene_a_no_crs.tif"), path)
	return domain.Image(decode[imageAnswer](t, a.upload(t, "crosses_180.tif", readFile(t, path)), http.StatusCreated))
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

	t.Run("without a CRS", func(t *testing.T) {
		other := a.uploadFile(t, "scene_a_no_crs.tif")
		got := decode[map[string]any](t, a.get("/api/images/"+other.ID+"/map"), http.StatusOK)
		if got["placed"] != true || got["reason"] != "no_crs" {
			t.Errorf("answer = %v, want placed, reason no_crs", got)
		}
		if crs, ok := got["crs"]; !ok || crs != nil {
			t.Errorf("answer = %v, want crs null", got)
		}
		if tiles := "/api/images/" + other.ID + "/tiles/{z}/{x}/{y}?v=1"; got["tiles"] != tiles {
			t.Errorf("tiles = %v, want %q", got["tiles"], tiles)
		}
	})

	t.Run("not placed", func(t *testing.T) {
		other := a.uploadNotPlaced(t)
		got := decode[map[string]any](t, a.get("/api/images/"+other.ID+"/map"), http.StatusOK)
		if len(got) != 2 || got["placed"] != false || got["reason"] != "crosses_180" {
			t.Errorf("answer = %v, want only placed false and reason crosses_180", got)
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
	// Uploaded here: making the file must not use the folder that get checks.
	notPlaced := a.uploadNotPlaced(t)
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
		info := gdaltest.Info(t, path)
		if info.Size.Width != 512 || info.Size.Height != 512 {
			t.Errorf("size = %d x %d, want 512 x 512", info.Size.Width, info.Size.Height)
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
			checkNoTile(t, "/api/images/"+img.ID+"/tiles/"+tile, http.StatusBadRequest, "This map tile does not exist.")
		}
	})

	t.Run("beside the image", func(t *testing.T) {
		checkNoTile(t, fmt.Sprintf("/api/images/%s/tiles/%d/0/0", img.ID, place.MaxZoom),
			http.StatusNotFound, "This map tile does not exist.")
	})

	t.Run("not placed", func(t *testing.T) {
		for _, tile := range []string{"0/0/0", "14/1/1"} {
			checkNoTile(t, "/api/images/"+notPlaced.ID+"/tiles/"+tile, http.StatusNotFound, "This map tile does not exist.")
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
		if err := os.Remove(filepath.Join(a.dataDir, "images", img.ID, "original.tif")); err != nil {
			t.Fatal(err)
		}
		captureLog(t)
		checkNoTile(t, touching, http.StatusInternalServerError, "Something went wrong. Please try again.")
	})
}

// The image is looked up before the other values are read.
func TestUnknownImageFirst(t *testing.T) {
	a := newApp(t, 500_000_000)
	for _, rest := range []string{"tiles/a/b/c", "region?x=-1"} {
		checkError(t, a.get("/api/images/nope/"+rest), http.StatusNotFound, "Image not found.")
	}
}
