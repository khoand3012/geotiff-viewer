package api

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDisplayCodes(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	base := "/api/images/" + img.ID
	tile := base + "/tiles/" + a.tileOfCentre(t, img)

	// Any order; the answer has the codes in rising order.
	t.Run("answer", func(t *testing.T) {
		rec := a.get(base + "/display?type=codes&color=5:D95F02&band=1&color=-3:1b9e77")
		want := `{"tiles":"` + base + `/tiles/{z}/{x}/{y}?v=1\u0026type=codes\u0026band=1` +
			`\u0026color=-3:1b9e77\u0026color=5:d95f02","legend":{"kind":"codes","entries":[` +
			`{"value":-3,"color":"#1b9e77"},{"value":5,"color":"#d95f02"},{"value":null,"color":"#cccccc"}]}}`
		if rec.Code != http.StatusOK || rec.Body.String() != want+"\n" {
			t.Errorf("answer = %d %s\nwant %s", rec.Code, rec.Body, want)
		}
		got := a.get(tile + "?v=1&type=codes&band=1&color=-3:1b9e77&color=5:d95f02")
		if got.Code != http.StatusOK || got.Header().Get("Content-Type") != "image/webp" {
			t.Errorf("tile = %d %s", got.Code, got.Body)
		}
	})

	t.Run("wrong settings", func(t *testing.T) {
		const good = "type=codes&band=1&color=1:440154"
		var many strings.Builder
		for code := range 257 {
			fmt.Fprintf(&many, "&color=%d:440154", code)
		}
		for _, query := range []string{
			"type=codes&band=1",
			"type=codes&color=1:440154",
			"type=codes&band=1" + many.String(),
			good + "&color=1:000000",
			good + "&min=0&max=10",
			good + "&ramp=viridis",
			good + "&limits=1",
			"type=codes&band=1&color=1",
			"type=codes&band=1&color=1:",
			"type=codes&band=1&color=:440154",
			"type=codes&band=1&color=1.5:440154",
			"type=codes&band=1&color=x:440154",
			"type=codes&band=1&color=1:44015",
			"type=codes&band=1&color=1:4401544",
			"type=codes&band=1&color=1:44015g",
			"type=codes&band=1&color=1:%2344015",
			"type=grey&band=1&min=0&max=10&color=1:440154",
			"type=codes&band=1&color=1:440154&classes=3&mode=equal",
		} {
			checkError(t, a.get(base+"/display?"+query), http.StatusBadRequest, msgWrongDisplay)
		}
	})

	// The longest address, about 4 kB, through a real server.
	t.Run("256 colours", func(t *testing.T) {
		server := httptest.NewServer(a.handler)
		defer server.Close()
		var query strings.Builder
		query.WriteString("type=codes&band=1")
		for i := range 256 {
			// As the page sends it: ":" written as %3A.
			fmt.Fprintf(&query, "&color=%d%%3A%06x", i-1_000_000, i*999)
		}
		fetch := func(address string) (int, string) {
			t.Helper()
			res, err := http.Get(server.URL + address)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			return res.StatusCode, string(body)
		}
		status, body := fetch(base + "/display?" + query.String())
		if status != http.StatusOK || strings.Count(body, `"color"`) != 257 {
			t.Fatalf("display = %d %.200s", status, body)
		}
		if status, body := fetch(tile + "?v=1&" + query.String()); status != http.StatusOK {
			t.Errorf("tile = %d %.200s", status, body)
		}
	})
}
