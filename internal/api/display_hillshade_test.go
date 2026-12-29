package api

import (
	"net/http"
	"testing"
)

func TestDisplayHillshade(t *testing.T) {
	a := newApp(t, 500_000_000)
	img := a.uploadImage(t)
	base := "/api/images/" + img.ID
	tile := base + "/tiles/" + a.tileOfCentre(t, img)

	// One display has one address: 45.0 is 45.
	t.Run("answer", func(t *testing.T) {
		rec := a.get(base + "/display?z=1.0&altitude=45.0&azimuth=315&band=1&type=hillshade")
		want := `{"tiles":"` + base + `/tiles/{z}/{x}/{y}?v=1\u0026type=hillshade\u0026band=1` +
			`\u0026azimuth=315\u0026altitude=45\u0026z=1","legend":null}`
		if rec.Code != http.StatusOK || rec.Body.String() != want+"\n" {
			t.Errorf("answer = %d %s\nwant %s", rec.Code, rec.Body, want)
		}
		for _, light := range []string{"azimuth=315&altitude=45&z=1", "azimuth=90&altitude=30&z=2.5"} {
			got := a.get(tile + "?v=1&type=hillshade&band=1&" + light)
			if got.Code != http.StatusOK || got.Header().Get("Content-Type") != "image/webp" {
				t.Errorf("tile with %s = %d %s", light, got.Code, got.Body)
			}
		}
	})

	t.Run("wrong settings", func(t *testing.T) {
		const light = "&azimuth=315&altitude=45&z=1"
		for _, query := range []string{
			"type=hillshade&band=1",
			"type=hillshade&band=1&altitude=45&z=1",
			"type=hillshade&band=1&azimuth=315&z=1",
			"type=hillshade&band=1&azimuth=315&altitude=45",
			"type=hillshade" + light,
			"type=hillshade&band=9" + light,
			"type=hillshade&band=1&band=1" + light,
			"type=hillshade&band=1" + light + "&z=1",
			"type=hillshade&band=1&azimuth=&altitude=45&z=1",
			"type=hillshade&band=1&azimuth=x&altitude=45&z=1",
			"type=hillshade&band=1&azimuth=361&altitude=45&z=1",
			"type=hillshade&band=1&azimuth=315&altitude=91&z=1",
			"type=hillshade&band=1&azimuth=315&altitude=45&z=0.05",
			"type=hillshade&band=1&azimuth=315&altitude=45&z=101",
			"type=hillshade&band=1&azimuth=315&altitude=45&z=NaN",
			"type=hillshade&band=1&min=0&max=10" + light,
			"type=hillshade&band=1&ramp=viridis" + light,
			"type=hillshade&band=1&classes=3&mode=equal" + light,
			"type=grey&band=1&min=0&max=10" + light,
			"type=grey&band=1&min=0&max=10&azimuth=0",
		} {
			checkError(t, a.get(base+"/display?"+query), http.StatusBadRequest, msgWrongDisplay)
			checkError(t, a.get(tile+"?v=1&"+query), http.StatusBadRequest, msgWrongDisplay)
		}
	})
}
