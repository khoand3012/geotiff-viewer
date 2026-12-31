package api

import (
	"encoding/json"
	"io"
	"net/http"

	"geotiff-viewer/internal/domain"
)

// mostParcelBytes is far above the size of an outline with the most corners.
const mostParcelBytes = 100 << 10

// ndviChoiceAnswer is the JSON of domain.NDVIChoice.
type ndviChoiceAnswer struct {
	Available bool    `json:"available"`
	Reason    *string `json:"reason"`
	Bands     []int   `json:"bands"`
	Red       *int    `json:"red"`
	NIR       *int    `json:"nir"`
	Confirm   bool    `json:"confirm"`
}

// ndviAnswer is the JSON of domain.NDVIResult.
type ndviAnswer struct {
	Mean    *float64 `json:"mean"`
	Min     *float64 `json:"min"`
	Max     *float64 `json:"max"`
	StdDev  *float64 `json:"stddev"`
	Pixels  int      `json:"pixels"`
	Valid   int      `json:"valid"`
	Classes [4]int   `json:"classes"`
	// Picture is null when no pixel has data, or when the parcel cannot be
	// placed on the map, such as near the 180 degree line.
	Picture *ndviPicture `json:"picture"`
}

// ndviPicture is the JSON of domain.NDVIPicture, with its colours.
type ndviPicture struct {
	PNG    []byte     `json:"png"` // JSON writes it as base64
	Extent [4]float64 `json:"extent"`
	Colors [4]string  `json:"colors"`
}

// nonZero is nil for the zero value, which JSON gets as null.
func nonZero[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}

// ndviChoice says which bands of an image can give its NDVI.
func (h *handler) ndviChoice(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	choice, err := h.service.NDVIChoice(r.Context(), img)
	if err != nil {
		failure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ndviChoiceAnswer{
		Available: choice.Reason == "", Reason: nonZero(choice.Reason),
		Bands: append([]int{}, choice.Bands...), // never nil, so that JSON has a list
		Red:   nonZero(choice.Red), NIR: nonZero(choice.NIR), Confirm: choice.Confirm,
	})
}

// ndvi calculates the numbers of a parcel of an image. It saves nothing.
func (h *handler) ndvi(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	red, nir, outline, ok := readParcel(w, r)
	if !ok {
		writeError(w, http.StatusBadRequest, msgParcel)
		return
	}
	result, err := h.service.NDVI(r.Context(), img, red, nir, outline)
	if err != nil {
		failure(w, err)
		return
	}
	answer := ndviAnswer{Pixels: result.Pixels, Valid: result.Valid, Classes: result.Classes}
	if result.Valid > 0 {
		answer.Mean, answer.Min = &result.Mean, &result.Min
		answer.Max, answer.StdDev = &result.Max, &result.StdDev
	}
	if p := result.Picture; p != nil {
		answer.Picture = &ndviPicture{PNG: p.PNG, Extent: p.Extent, Colors: domain.NDVIColors}
	}
	writeJSON(w, http.StatusOK, answer)
}

// readParcel reads the body of a request for NDVI. It reads to the end: only
// then does Go notice that the browser closed the connection, and end the
// context of the request.
func readParcel(w http.ResponseWriter, r *http.Request) (red, nir int, o domain.Outline, ok bool) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, mostParcelBytes))
	if err != nil {
		return 0, 0, nil, false
	}
	var body struct {
		Red     int          `json:"red"`
		NIR     int          `json:"nir"`
		Outline [][]*float64 `json:"outline"` // pointers, so that null is not 0
	}
	if json.Unmarshal(data, &body) != nil {
		return 0, 0, nil, false
	}
	for _, p := range body.Outline {
		if len(p) != 2 || p[0] == nil || p[1] == nil {
			return 0, 0, nil, false
		}
		o = append(o, domain.Point{X: *p[0], Y: *p[1]})
	}
	return body.Red, body.NIR, o, true
}
