package api

import (
	"net/http"
	"strconv"
)

// bandAnswer has the fields of domain.BandNumbers.
type bandAnswer struct {
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
	Mean   float64 `json:"mean"`
	StdDev float64 `json:"stddev"`
	Low    float64 `json:"low"`
	High   float64 `json:"high"`
	Codes  []int   `json:"codes"`
}

// band says the numbers of one band of an image.
func (h *handler) band(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	band, err := strconv.Atoi(r.PathValue("band"))
	if err != nil {
		writeError(w, http.StatusNotFound, msgNotFound)
		return
	}
	numbers, err := h.service.BandNumbers(r.Context(), img, band)
	if err != nil {
		failure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bandAnswer(numbers))
}
