package domain

import (
	"encoding/hex"
	"math"
	"slices"
	"sort"
	"strings"
)

// The colours of each ramp, from low to high. viridis, magma and cividis are
// from Matplotlib, RdBu and BrBG from ColorBrewer (Apache License 2.0).
// web/src/image/sidebar/ramps.ts has a copy, which a test compares with this.
var ramps = map[string]string{
	"grey":    "#000000 #ffffff",
	"viridis": "#440154 #48186a #472d7b #424086 #3b528b #33638d #2c728e #26828e #21918c #1f9f88 #27ad81 #3dbc74 #5cc863 #81d34d #aadc32 #d5e21a #fde725",
	"magma":   "#000004 #0a0822 #1d1147 #36106b #51127c #6a1c81 #832681 #9c2e7f #b73779 #cf4070 #e55064 #f4695c #fb8761 #fea571 #fec287 #fde0a1 #fcfdbf",
	"cividis": "#00224e #002e6a #1a386f #32436d #434e6c #535a6d #61656f #6f7073 #7d7c78 #8b8778 #9a9376 #aaa073 #bbad6d #ccba64 #ddc858 #efd748 #fee838",
	"RdBu":    "#b2182b #d6604d #f4a582 #fddbc7 #f7f7f7 #d1e5f0 #92c5de #4393c3 #2166ac",
	"BrBG":    "#8c510a #bf812d #dfc27d #f6e8c3 #f5f5f5 #c7eae5 #80cdc1 #35978f #01665e",
}

// The numbers of classes that the user can choose. Equal quantiles are joined,
// so a display can have fewer.
const (
	minClasses = 3
	maxClasses = 9
)

// ClassMode says where the limits of classes are.
type ClassMode string

const (
	ClassesEqual    ClassMode = "equal"    // classes of the same width
	ClassesQuantile ClassMode = "quantile" // classes with as many values each
)

// ClassRequest asks for classes whose limits are not calculated yet.
type ClassRequest struct {
	Count int
	Mode  ClassMode
}

// Check returns ErrDisplay when c is wrong.
func (c ClassRequest) Check() error {
	if c.Count < minClasses || c.Count > maxClasses || (c.Mode != ClassesEqual && c.Mode != ClassesQuantile) {
		return ErrDisplay
	}
	return nil
}

// InClasses returns the ramp display d with the limits of c. sorted holds the
// valid values of the band; only quantiles use it. With fewer than 2 classes
// the range becomes one value, so that the band is drawn in the middle colour.
// d and c must pass their checks.
func (d Display) InClasses(c ClassRequest, sorted []float64) Display {
	low, high := d.Ranges[0][0], d.Ranges[0][1]
	one := high
	if c.Mode == ClassesQuantile {
		from, _ := slices.BinarySearch(sorted, low)
		sorted = sorted[from:]
		sorted = sorted[:sort.Search(len(sorted), func(i int) bool { return sorted[i] > high })]
		d.Limits = QuantileLimits(sorted, c.Count)
		if one = low; len(sorted) > 0 {
			one = sorted[len(sorted)-1]
		}
	} else {
		d.Limits = EqualLimits(low, high, c.Count)
	}
	if d.Limits == nil {
		d.Ranges = [][2]float64{{one, one}}
	}
	return d
}

// EqualLimits returns the limits of n classes of the same width from low to
// high: fewer when there are not enough numbers between them.
func EqualLimits(low, high float64, n int) []float64 {
	var limits []float64
	for i := 1; i < n; i++ {
		v := low + float64(i)*(high-low)/float64(n)
		if v < high && (len(limits) == 0 || v > limits[len(limits)-1]) {
			limits = append(limits, v)
		}
	}
	return limits
}

// QuantileLimits returns the limits of n classes with as many of the sorted
// values each. Equal limits are joined, and a limit with no value above it is
// left out, so there can be fewer classes. When that leaves none but the values
// differ, the only limit is the largest value below the highest.
func QuantileLimits(sorted []float64, n int) []float64 {
	var limits []float64
	for i := 1; i < n && len(sorted) > 0; i++ {
		// The last value of the class: a limit belongs to the lower class.
		v := sorted[(i*len(sorted)+n-1)/n-1]
		if v < sorted[len(sorted)-1] && (len(limits) == 0 || v > limits[len(limits)-1]) {
			limits = append(limits, v)
		}
	}
	// A band that is mostly its highest value, such as a mask, would have one
	// colour.
	if len(limits) == 0 && len(sorted) > 0 {
		if first, _ := slices.BinarySearch(sorted, sorted[len(sorted)-1]); first > 0 {
			limits = []float64{sorted[first-1]}
		}
	}
	return limits
}

type colour [3]uint8

// hexColour writes c as "#rrggbb".
func hexColour(c colour) string { return "#" + hex.EncodeToString(c[:]) }

// stops returns the colours of the ramp of d, in its direction.
func (d Display) stops() []colour {
	texts := strings.Fields(ramps[d.Ramp])
	stops := make([]colour, len(texts))
	for i, text := range texts {
		// The table is ours, and a test compares it with the design.
		_, _ = hex.Decode(stops[i][:], []byte(text[1:]))
	}
	if d.Reverse {
		slices.Reverse(stops)
	}
	return stops
}

// colourAt returns the colour at t, 0 to 1, mixed from the two nearest stops.
func colourAt(stops []colour, t float64) colour {
	at := t * float64(len(stops)-1)
	i := min(int(at), len(stops)-2)
	var out colour
	for c := range out {
		a, b := float64(stops[i][c]), float64(stops[i+1][c])
		out[c] = uint8(math.Round(a + (b-a)*(at-float64(i))))
	}
	return out
}

type rampPoint struct {
	value  float64
	colour colour
}

// points returns the values of a smooth ramp and their colours: one for each
// stop, or the middle colour for one value.
func (d Display) points() []rampPoint {
	low, high := d.Ranges[0][0], d.Ranges[0][1]
	stops := d.stops()
	if low == high {
		return []rampPoint{{low, colourAt(stops, 0.5)}}
	}
	points := make([]rampPoint, len(stops))
	for i, c := range stops {
		t := float64(i) / float64(len(stops)-1)
		// Not low + t*(high-low): the difference of two large numbers is infinite.
		points[i] = rampPoint{low*(1-t) + high*t, c}
	}
	return points
}

// classColours returns the colour of each class.
func (d Display) classColours() []colour {
	stops := d.stops()
	colours := make([]colour, len(d.Limits)+1)
	for i := range colours {
		colours[i] = colourAt(stops, float64(i)/float64(len(d.Limits)))
	}
	return colours
}

func (d Display) rampLookup() (out [3][]LookupEntry) {
	add := func(value float64, c colour) {
		for i := range out {
			out[i] = append(out[i], LookupEntry{Value: value, Out: c[i]})
		}
	}
	if len(d.Limits) == 0 {
		for _, p := range d.points() {
			add(p.value, p.colour)
		}
		return out
	}
	colours := d.classColours()
	for i, limit := range d.Limits {
		// No number is between the two, so no value gets a colour between them.
		add(limit, colours[i])
		add(math.Nextafter(limit, math.Inf(1)), colours[i+1])
	}
	return out
}

func (d Display) rampLegend() *Legend {
	entry := func(value float64, c colour) LegendEntry {
		return LegendEntry{Value: value, Color: hexColour(c)}
	}
	if len(d.Limits) == 0 {
		legend := &Legend{Kind: "ramp"}
		for _, p := range d.points() {
			legend.Entries = append(legend.Entries, entry(p.value, p.colour))
		}
		return legend
	}
	legend := &Legend{Kind: "classes"}
	for i, c := range d.classColours() {
		e := entry(0, c)
		if i < len(d.Limits) {
			e.Value = d.Limits[i]
		} else {
			e.Highest = true
		}
		legend.Entries = append(legend.Entries, e)
	}
	return legend
}
