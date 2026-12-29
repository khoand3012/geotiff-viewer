package domain

// middle is the brightness of a band with only one value.
const middle = 128

// otherColour is the grey of a code that is not in the list.
var otherColour = colour{0xcc, 0xcc, 0xcc}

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
	if d.Type == DisplayCodes {
		return d.codesLookup()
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

// codesLookup gives each code its colour from code-0.49 to code+0.49, and all
// other values the grey of "Other".
func (d Display) codesLookup() (out [3][]LookupEntry) {
	add := func(value float64, c colour) {
		for i := range out {
			out[i] = append(out[i], LookupEntry{Value: value, Out: c[i]})
		}
	}
	for i, c := range d.Colors {
		code := float64(c.Code)
		// The entry before a code is the one after its neighbour.
		if i == 0 || c.Code-1 != d.Colors[i-1].Code {
			add(code-0.5, otherColour)
		}
		add(code-0.49, c.Color)
		add(code+0.49, c.Color)
		add(code+0.5, otherColour)
	}
	return out
}

// LegendEntry is one value of a legend and its colour, "#rrggbb".
type LegendEntry struct {
	Value   float64
	Color   string
	Highest bool // no Value: the highest class, without an upper limit, or "Other"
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
	if d.Type == DisplayCodes {
		legend := &Legend{Kind: "codes"}
		for _, c := range d.Colors {
			legend.Entries = append(legend.Entries, LegendEntry{Value: float64(c.Code), Color: hexColour(c.Color)})
		}
		legend.Entries = append(legend.Entries, LegendEntry{Color: hexColour(otherColour), Highest: true})
		return legend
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
