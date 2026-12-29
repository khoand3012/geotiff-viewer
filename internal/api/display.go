package api

import (
	"net/http"
	"net/url"
	"strconv"

	"geotiff-viewer/internal/domain"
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

// displayAnswer says what to draw for a display.
type displayAnswer struct {
	Tiles  string        `json:"tiles"`
	Legend *legendAnswer `json:"legend"` // null for a display without one
}

// legendAnswer and legendEntry have the fields of the legend of domain.
type legendAnswer struct {
	Kind    string        `json:"kind"`
	Entries []legendEntry `json:"entries"`
}

type legendEntry struct {
	Value float64 `json:"value"`
	Color string  `json:"color"`
}

// display makes a display of an image, and says where its tiles are.
func (h *handler) display(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	d, ok := parseDisplay(query)
	if err != nil || !ok {
		writeError(w, http.StatusBadRequest, msgDisplay)
		return
	}
	if err := h.service.Display(r.Context(), img, d); err != nil {
		failure(w, err)
		return
	}
	answer := displayAnswer{Tiles: tileAddress(img.ID) + "&" + d.Query()}
	if legend := d.Legend(); legend != nil {
		answer.Legend = &legendAnswer{Kind: legend.Kind}
		for _, e := range legend.Entries {
			answer.Legend.Entries = append(answer.Legend.Entries, legendEntry(e))
		}
	}
	writeJSON(w, http.StatusOK, answer)
}

// parseDisplay reads the settings of a display, for /display and for tiles. It
// reports false for a parameter that is unknown, is no number or is given too
// often. domain.Display.Check says whether the settings fit together.
func parseDisplay(query url.Values) (domain.Display, bool) {
	var d domain.Display
	for name := range query {
		switch name {
		case "type", "band", "min", "max":
		default:
			return d, false
		}
	}
	lows, highs := query["min"], query["max"]
	if len(query["type"]) != 1 || len(lows) != len(highs) {
		return d, false
	}
	d.Type = domain.DisplayType(query.Get("type"))
	for _, text := range query["band"] {
		band, err := strconv.Atoi(text)
		if err != nil {
			return d, false
		}
		d.Bands = append(d.Bands, band)
	}
	for i := range lows {
		// Also NaN and infinite values parse; Check refuses them.
		low, errLow := strconv.ParseFloat(lows[i], 64)
		high, errHigh := strconv.ParseFloat(highs[i], 64)
		if errLow != nil || errHigh != nil {
			return d, false
		}
		d.Ranges = append(d.Ranges, [2]float64{low, high})
	}
	return d, true
}
