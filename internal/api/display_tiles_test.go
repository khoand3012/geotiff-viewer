package api

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"geotiff-viewer/internal/domain"
)

const msgWrongDisplay = "These display settings are not valid."

// tileOfCentre returns the address path "z/x/y" of a tile that the image has.
func (a app) tileOfCentre(t *testing.T, img domain.Image) string {
	t.Helper()
	m := decode[mapAnswer](t, a.get("/api/images/"+img.ID+"/map"), http.StatusOK)
	side := domain.TileSize * domain.PixelWidth(m.MaxZoom)
	x := int(math.Floor(((m.Extent[0]+m.Extent[2])/2 + domain.WorldHalf) / side))
	y := int(math.Floor((domain.WorldHalf - (m.Extent[1]+m.Extent[3])/2) / side))
	return fmt.Sprintf("%d/%d/%d", m.MaxZoom, x, y)
}

func TestDisplay(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	base := "/api/images/" + img.ID
	tiles := base + `/tiles/{z}/{x}/{y}?v=1\u0026`

	for _, tt := range []struct{ name, query, want string }{
		// The order of the parameters does not matter; the answer has one order.
		{"grey", "max=716&band=1&type=grey&min=80.0",
			`{"tiles":"` + tiles + `type=grey\u0026band=1\u0026min=80\u0026max=716",` +
				`"legend":{"kind":"ramp","entries":[{"value":80,"color":"#000000"},{"value":716,"color":"#ffffff"}]}}`},
		{"rgb", "type=rgb&band=3&min=0&max=1000&band=2&min=10&max=2000&band=1&min=20&max=3000",
			`{"tiles":"` + tiles + `type=rgb\u0026band=3\u0026band=2\u0026band=1\u0026min=0\u0026max=1000` +
				`\u0026min=10\u0026max=2000\u0026min=20\u0026max=3000","legend":null}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := a.get(base + "/display?" + tt.query)
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" ||
				rec.Body.String() != tt.want+"\n" {
				t.Errorf("answer = %d %s\nwant %s", rec.Code, rec.Body, tt.want)
			}
		})
	}

	at := a.tileOfCentre(t, img)
	tile := base + "/tiles/" + at

	t.Run("tiles", func(t *testing.T) {
		automatic := a.get(tile + "?v=1")
		if automatic.Code != http.StatusOK || automatic.Header().Get("Cache-Control") != cacheForever {
			t.Fatalf("automatic tile = %d %q", automatic.Code, automatic.Header().Get("Cache-Control"))
		}
		answer := decode[map[string]any](t, a.get(base+"/display?type=grey&band=4&min=0&max=3000"), http.StatusOK)
		address := strings.Replace(answer["tiles"].(string), "{z}/{x}/{y}", at, 1)
		for range 2 {
			rec := a.get(address)
			if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/webp" ||
				rec.Header().Get("Cache-Control") != cacheForever {
				t.Fatalf("tile = %d %v: %s", rec.Code, rec.Header(), rec.Body)
			}
			if rec.Body.String() == automatic.Body.String() {
				t.Error("the tile of the display is the automatic tile")
			}
			// The second tile makes the display again.
			if err := os.RemoveAll(filepath.Join(a.dataDir, "images", img.ID, "displays")); err != nil {
				t.Fatal(err)
			}
		}
	})

	t.Run("wrong settings", func(t *testing.T) {
		const good = "type=grey&band=1&min=0&max=10"
		for _, query := range []string{
			"",
			"band=1&min=0&max=10",
			"type=heat&band=1&min=0&max=10",
			"type=rgb&band=1&min=0&max=10",
			"type=grey&min=0&max=10",
			"type=grey&band=1&max=10",
			"type=grey&band=1&min=0",
			"type=grey&band=0&min=0&max=10",
			"type=grey&band=5&min=0&max=10",
			"type=grey&band=x&min=0&max=10",
			"type=grey&band=1.5&min=0&max=10",
			"type=grey&band=1&min=x&max=10",
			"type=grey&band=1&min=&max=10",
			"type=grey&band=1&min=11&max=10",
			"type=grey&band=1&min=NaN&max=10",
			"type=grey&band=1&min=-Inf&max=10",
			"type=grey&band=1&min=0&max=Infinity",
			"type=grey&band=1&min=0&max=1e999",
			// A "+" that is not encoded is a space.
			"type=grey&band=1&min=0&max=1e+06",
			good + "&ramp=viridis",
			good + "&extra",
			good + "&type=grey",
			good + "&band=1",
			good + "&min=0",
			good + "&max=10",
			good + "&a=%zz",
			good + ";a=1",
		} {
			checkError(t, a.get(base+"/display?"+query), http.StatusBadRequest, msgWrongDisplay)
			// A tile without settings is the automatic one.
			if query != "" {
				checkError(t, a.get(tile+"?v=1&"+query), http.StatusBadRequest, msgWrongDisplay)
			}
		}
	})

	t.Run("no such tile", func(t *testing.T) {
		const good = "?v=1&type=grey&band=1&min=0&max=10"
		checkError(t, a.get(base+"/tiles/x/0/0"+good), http.StatusBadRequest, "This map tile does not exist.")
		checkError(t, a.get(base+"/tiles/99/0/0"+good), http.StatusBadRequest, "This map tile does not exist.")
	})

	t.Run("not on the map", func(t *testing.T) {
		other := a.uploadNotPlaced(t)
		path := "/api/images/" + other.ID
		checkError(t, a.get(path+"/display?type=grey&band=1&min=0&max=10"), http.StatusNotFound, "Not found.")
		checkError(t, a.get(path+"/tiles/1/0/0?v=1&type=grey&band=1&min=0&max=10"),
			http.StatusNotFound, "This map tile does not exist.")
	})

	t.Run("image not found", func(t *testing.T) {
		if rec := a.delete(base); rec.Code != http.StatusNoContent {
			t.Fatalf("delete = %d", rec.Code)
		}
		for _, id := range []string{"nope", img.ID} {
			path := "/api/images/" + id
			checkError(t, a.get(path+"/display?type=grey&band=1&min=0&max=10"), http.StatusNotFound, "Image not found.")
			checkError(t, a.get(path+"/tiles/1/0/0?v=1&type=heat"), http.StatusNotFound, "Image not found.")
		}
	})
}

func TestDisplayRamp(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	base := "/api/images/" + img.ID
	tile := base + "/tiles/" + a.tileOfCentre(t, img)
	const prefix = "type=ramp&band=1&min=0&max=3000&ramp="
	get := func(t *testing.T, query string) displayAnswer {
		t.Helper()
		return decode[displayAnswer](t, a.get(base+"/display?"+query), http.StatusOK)
	}
	address := func(query string) string { return tileAddress(img.ID) + "&" + query }

	t.Run("smooth", func(t *testing.T) {
		got := get(t, "reverse=1&ramp=RdBu&max=3000&min=0&band=1&type=ramp")
		if got.Tiles != address(prefix+"RdBu&reverse=1") || got.Legend == nil || got.Legend.Kind != "ramp" ||
			len(got.Legend.Entries) != 9 || *got.Legend.Entries[0].Value != 0 || got.Legend.Entries[0].Color != "#2166ac" {
			t.Errorf("answer = %+v", got)
		}
		rec := a.get(tile + "?v=1&" + prefix + "RdBu&reverse=1")
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/webp" {
			t.Errorf("tile = %d %s", rec.Code, rec.Body)
		}
	})

	t.Run("equal intervals", func(t *testing.T) {
		rec := a.get(base + "/display?" + prefix + "grey&classes=3&mode=equal")
		want := `{"tiles":"` + base + `/tiles/{z}/{x}/{y}?v=1\u0026type=ramp\u0026band=1\u0026min=0\u0026max=3000` +
			`\u0026ramp=grey\u0026limits=1000,2000","legend":{"kind":"classes","entries":[` +
			`{"value":1000,"color":"#000000"},{"value":2000,"color":"#808080"},{"value":null,"color":"#ffffff"}]}}`
		if rec.Code != http.StatusOK || rec.Body.String() != want+"\n" {
			t.Errorf("answer = %d %s\nwant %s", rec.Code, rec.Body, want)
		}
	})

	// The limits are in the address, so it gives the same picture for ever.
	t.Run("quantiles", func(t *testing.T) {
		got := get(t, prefix+"viridis&classes=5&mode=quantile")
		query := strings.TrimPrefix(got.Tiles, tileAddress(img.ID)+"&")
		if !strings.HasPrefix(query, prefix+"viridis&limits=") || strings.Contains(query, "classes") ||
			strings.Count(query, ",") != 3 || len(got.Legend.Entries) != 5 || got.Legend.Entries[4].Value != nil {
			t.Fatalf("answer = %+v", got)
		}
		if again := get(t, query); !reflect.DeepEqual(again, got) {
			t.Errorf("the address gives %+v, want %+v", again, got)
		}
		if rec := a.get(tile + "?v=1&" + query); rec.Code != http.StatusOK {
			t.Errorf("tile = %d %s", rec.Code, rec.Body)
		}
	})

	t.Run("one value has no classes", func(t *testing.T) {
		got := get(t, "type=ramp&band=1&min=7&max=7&ramp=viridis&classes=5&mode=equal")
		if got.Tiles != address("type=ramp&band=1&min=7&max=7&ramp=viridis") || got.Legend.Kind != "ramp" ||
			len(got.Legend.Entries) != 1 || got.Legend.Entries[0].Color != "#21918c" {
			t.Errorf("answer = %+v", got)
		}
	})

	t.Run("wrong settings", func(t *testing.T) {
		const good = prefix + "viridis"
		for _, query := range []string{
			prefix + "rainbow",
			prefix,
			"type=ramp&band=1&min=0&max=3000",
			good + "&ramp=magma",
			good + "&reverse=0",
			good + "&reverse=",
			good + "&reverse=1&reverse=1",
			good + "&limits=",
			good + "&limits=2,1",
			good + "&limits=1,1",
			good + "&limits=1,,2",
			good + "&limits=NaN",
			good + "&limits=1,2,3,4,5,6,7,8,9",
			good + "&limits=1&limits=2",
			good + "&classes=5",
			good + "&mode=equal",
			good + "&classes=2&mode=equal",
			good + "&classes=10&mode=equal",
			good + "&classes=x&mode=equal",
			good + "&classes=5&mode=jenks",
			good + "&classes=5&classes=5&mode=equal",
			good + "&classes=5&mode=equal&mode=equal",
			good + "&classes=5&mode=equal&limits=1",
			"type=grey&band=1&min=0&max=3000&classes=5&mode=equal",
			"type=grey&band=1&min=0&max=3000&limits=1",
			"type=grey&band=1&min=0&max=3000&reverse=1",
		} {
			checkError(t, a.get(base+"/display?"+query), http.StatusBadRequest, msgWrongDisplay)
			checkError(t, a.get(tile+"?v=1&"+query), http.StatusBadRequest, msgWrongDisplay)
		}
		// Classes are only for /display: a tile has the limits themselves.
		checkError(t, a.get(tile+"?v=1&"+good+"&classes=5&mode=equal"), http.StatusBadRequest, msgWrongDisplay)
	})

	t.Run("not on the map", func(t *testing.T) {
		other := a.uploadNotPlaced(t)
		checkError(t, a.get("/api/images/"+other.ID+"/display?"+prefix+"viridis&classes=5&mode=quantile"),
			http.StatusNotFound, "Not found.")
	})
}
