package domain

// middle is the brightness of a band with only one value.
const middle = 128

// LookupEntry says which output a value gets. Between two entries the output is
// mixed linearly, and outside them it stays at the end.
type LookupEntry struct {
	Value float64
	Out   uint8
}

// Lookup returns the entries for red, green and blue. d must pass Check.
func (d Display) Lookup() [3][]LookupEntry {
	if d.Type == DisplayRamp {
		return d.rampLookup()
	}
	var out [3][]LookupEntry
	for c := range out {
		// A display with one band has one range, for all three colours.
		out[c] = brightness(d.Ranges[min(c, len(d.Ranges)-1)])
	}
	return out
}

// brightness spreads a range from black to white.
func brightness(r [2]float64) []LookupEntry {
	if r[0] == r[1] {
		return []LookupEntry{{Value: r[0], Out: middle}}
	}
	return []LookupEntry{{Value: r[0], Out: 0}, {Value: r[1], Out: 255}}
}

// LegendEntry is one value of a legend and its colour, "#rrggbb".
type LegendEntry struct {
	Value   float64
	Color   string
	Highest bool // the highest class, which has no upper limit and so no Value
}

// Legend says which colour a value has on the map.
type Legend struct {
	Kind    string
	Entries []LegendEntry
}

// Legend returns the legend of d, or nil for a display that has none. d must
// pass Check.
func (d Display) Legend() *Legend {
	if d.Type == DisplayRamp {
		return d.rampLegend()
	}
	if d.Type != DisplayGrey {
		return nil
	}
	low, high := d.Ranges[0][0], d.Ranges[0][1]
	entries := []LegendEntry{{Value: low, Color: "#000000"}, {Value: high, Color: "#ffffff"}}
	if low == high {
		entries = []LegendEntry{{Value: low, Color: "#808080"}}
	}
	// Grey is a ramp from black to white.
	return &Legend{Kind: "ramp", Entries: entries}
}
