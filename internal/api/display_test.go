package api

import (
	"net/http"
	"path/filepath"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// uploadBurnt uploads a small image whose pixels all hold one value.
func (a app) uploadBurnt(t *testing.T, options ...string) domain.Image {
	t.Helper()
	path := filepath.Join(t.TempDir(), "burnt.tif")
	gdaltest.Run(t, "gdal_create", append(append([]string{"-q", "-outsize", "20", "10", "-bands", "1"}, options...), path)...)
	return domain.Image(decode[imageAnswer](t, a.upload(t, "burnt.tif", readFile(t, path)), http.StatusCreated))
}

func TestBandNumbers(t *testing.T) {
	a := newApp(t, 500_000_000)
	codes := a.uploadBurnt(t, "-ot", "Byte", "-burn", "7")
	fraction := a.uploadBurnt(t, "-ot", "Float32", "-burn", "1.5")
	empty := a.uploadBurnt(t, "-ot", "Byte", "-burn", "0", "-a_nodata", "0")

	for _, tt := range []struct {
		name string
		img  domain.Image
		want string
	}{
		{"whole numbers", codes, `{"min":7,"max":7,"mean":7,"stddev":0,"low":7,"high":7,"codes":[7]}`},
		{"fraction", fraction, `{"min":1.5,"max":1.5,"mean":1.5,"stddev":0,"low":1.5,"high":1.5,"codes":null}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The second answer comes from the saved file.
			for range 2 {
				rec := a.get("/api/images/" + tt.img.ID + "/bands/1")
				if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" ||
					rec.Body.String() != tt.want+"\n" {
					t.Errorf("answer = %d %q %s, want 200 %s", rec.Code, rec.Header().Get("Content-Type"), rec.Body, tt.want)
				}
			}
		})
	}

	t.Run("no such band", func(t *testing.T) {
		for _, band := range []string{"0", "2", "99", "-1", "x", "1.5", "99999999999999999999"} {
			checkError(t, a.get("/api/images/"+codes.ID+"/bands/"+band), http.StatusNotFound, "Not found.")
		}
	})

	t.Run("no values", func(t *testing.T) {
		checkError(t, a.get("/api/images/"+empty.ID+"/bands/1"), http.StatusUnprocessableEntity, "This band has no values.")
	})

	t.Run("image not found", func(t *testing.T) {
		if rec := a.delete("/api/images/" + fraction.ID); rec.Code != http.StatusNoContent {
			t.Fatalf("delete = %d", rec.Code)
		}
		for _, id := range []string{"nope", fraction.ID} {
			checkError(t, a.get("/api/images/"+id+"/bands/1"), http.StatusNotFound, "Image not found.")
		}
	})
}
