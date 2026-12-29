package api

import (
	"cmp"
	"encoding/hex"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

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
	Value *float64 `json:"value"` // null for the highest class
	Color string   `json:"color"`
}

// display makes a display of an image, and says where its tiles are.
func (h *handler) display(w http.ResponseWriter, r *http.Request) {
	img, ok := h.find(w, r)
	if !ok {
		return
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	classes, okClasses := takeClasses(query)
	d, ok := parseDisplay(query)
	if err != nil || !okClasses || !ok {
		writeError(w, http.StatusBadRequest, msgDisplay)
		return
	}
	if classes != nil {
		if d, err = h.service.Classes(r.Context(), img, d, *classes); err != nil {
			failure(w, err)
			return
		}
	}
	if err := h.service.Display(r.Context(), img, d); err != nil {
		failure(w, err)
		return
	}
	answer := displayAnswer{Tiles: tileAddress(img.ID) + "&" + d.Query()}
	if legend := d.Legend(); legend != nil {
		answer.Legend = &legendAnswer{Kind: legend.Kind}
		for _, e := range legend.Entries {
			entry := legendEntry{Color: e.Color}
			if !e.Highest {
				entry.Value = &e.Value
			}
			answer.Legend.Entries = append(answer.Legend.Entries, entry)
		}
	}
	writeJSON(w, http.StatusOK, answer)
}

// takeClasses takes classes and mode out of query: only /display has them, and
// the address of a tile has the limits. It returns nil when neither is there, and
// false when they are wrong.
func takeClasses(query url.Values) (*domain.ClassRequest, bool) {
	counts, modes := query["classes"], query["mode"]
	query.Del("classes")
	query.Del("mode")
	if len(counts) == 0 && len(modes) == 0 {
		return nil, true
	}
	if len(counts) != 1 || len(modes) != 1 {
		return nil, false
	}
	count, err := strconv.Atoi(counts[0])
	return &domain.ClassRequest{Count: count, Mode: domain.ClassMode(modes[0])}, err == nil
}

// parseDisplay reads the settings of a display, for /display and for tiles. It
// reports false for a parameter that is unknown, is no number or is given too
// often. domain.Display.Check says whether the settings fit together.
func parseDisplay(query url.Values) (domain.Display, bool) {
	var d domain.Display
	for name := range query {
		switch name {
		case "type", "band", "min", "max", "color":
		case "ramp", "reverse", "limits", "azimuth", "altitude", "z":
			// Once, and with a value.
			if len(query[name]) != 1 || query.Get(name) == "" {
				return d, false
			}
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
	// A hillshade has all three, and no other type has one. A missing number
	// must not count as 0.
	want := 0
	if d.Type == domain.DisplayHillshade {
		want = 3
	}
	given := 0
	for name, to := range map[string]*float64{
		"azimuth": &d.Light.Azimuth, "altitude": &d.Light.Altitude, "z": &d.Light.Exaggeration,
	} {
		if !query.Has(name) {
			continue
		}
		v, err := strconv.ParseFloat(query.Get(name), 64)
		if err != nil {
			return d, false
		}
		*to = v
		given++
	}
	if given != want {
		return d, false
	}
	d.Ramp = query.Get("ramp")
	if query.Has("reverse") {
		if query.Get("reverse") != "1" {
			return d, false
		}
		d.Reverse = true
	}
	if query.Has("limits") {
		for _, text := range strings.Split(query.Get("limits"), ",") {
			limit, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return d, false
			}
			d.Limits = append(d.Limits, limit)
		}
	}
	for _, text := range query["color"] {
		c, ok := parseColour(text)
		if !ok {
			return d, false
		}
		d.Colors = append(d.Colors, c)
	}
	// The order of the parameters does not matter. A code that is given twice
	// stays twice, and Check refuses it.
	slices.SortFunc(d.Colors, func(a, b domain.CodeColor) int { return cmp.Compare(a.Code, b.Code) })
	return d, true
}

// parseColour reads "code:rrggbb".
func parseColour(text string) (domain.CodeColor, bool) {
	var c domain.CodeColor
	code, digits, _ := strings.Cut(text, ":")
	number, err := strconv.Atoi(code)
	rgb, errColour := hex.DecodeString(digits)
	if err != nil || errColour != nil || len(rgb) != len(c.Color) {
		return c, false
	}
	c.Code = number
	copy(c.Color[:], rgb)
	return c, true
}
