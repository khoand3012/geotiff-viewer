package domain

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// The NDVI of a parcel: the outline, the choice of the bands and the numbers.

// Point is a position in EPSG:3857, in metres.
type Point struct{ X, Y float64 }

// Outline is the edge of a parcel. It is open: the last corner is not the first
// one again.
type Outline []Point

const (
	// MostCorners is the most corners of an outline.
	MostCorners = 1000
	// MostNDVIPixels is the most pixels in the box around a parcel, to protect
	// the memory of the server.
	MostNDVIPixels = 4_000_000
)

var (
	ErrOutline       = errors.New("this is not an outline of a parcel")
	ErrCrosses       = errors.New("the outline crosses itself")
	ErrOutsideParcel = errors.New("the parcel is outside the image")
	ErrNDVIBand      = errors.New("this band cannot be used for NDVI")
	ErrNoNDVI        = errors.New("NDVI is not available for this image")
)

// TooLargeError: the box around the parcel has more than MostNDVIPixels.
type TooLargeError struct {
	Hectares int // the limit for this image
}

func (e TooLargeError) Error() string {
	return fmt.Sprintf("the parcel is larger than about %d hectares", e.Hectares)
}

// Check returns ErrOutline or ErrCrosses, or nil when the outline encloses one
// area. A shape that touches itself counts as one that crosses itself.
func (o Outline) Check() error {
	n := len(o)
	if n < 3 || n > MostCorners {
		return ErrOutline
	}
	flat := true // all corners are on one line
	for i, p := range o {
		// The negation is also true for NaN.
		if !(math.Abs(p.X) <= WorldHalf && math.Abs(p.Y) <= WorldHalf) || p == o[(i+1)%n] {
			return ErrOutline
		}
		flat = flat && side(o[0], o[1], p) == 0
	}
	if flat {
		return ErrOutline
	}
	for i := range n {
		a, b, c := o[i], o[(i+1)%n], o[(i+2)%n]
		// The next side goes back over this one.
		if side(a, b, c) == 0 && (a.X-b.X)*(c.X-b.X)+(a.Y-b.Y)*(c.Y-b.Y) > 0 {
			return ErrCrosses
		}
		// The sides that have no corner in common with this one. The last side
		// is next to the first.
		for j := i + 2; j < n && !(i == 0 && j == n-1); j++ {
			if meet(a, b, o[j], o[(j+1)%n]) {
				return ErrCrosses
			}
		}
	}
	return nil
}

// side says on which side of the line from a to b the point p is: -1, 0 or 1.
func side(a, b, p Point) int {
	cross := (b.X-a.X)*(p.Y-a.Y) - (b.Y-a.Y)*(p.X-a.X)
	switch {
	case cross > 0:
		return 1
	case cross < 0:
		return -1
	}
	return 0
}

// meet reports whether the lines a-b and c-d have a point in common.
func meet(a, b, c, d Point) bool {
	sc, sd, sa, sb := side(a, b, c), side(a, b, d), side(c, d, a), side(c, d, b)
	if sc*sd < 0 && sa*sb < 0 {
		return true
	}
	// within says that p, which is on the line of q and r, is between them.
	within := func(p, q, r Point) bool {
		return math.Min(q.X, r.X) <= p.X && p.X <= math.Max(q.X, r.X) &&
			math.Min(q.Y, r.Y) <= p.Y && p.Y <= math.Max(q.Y, r.Y)
	}
	return sc == 0 && within(c, a, b) || sd == 0 && within(d, a, b) ||
		sa == 0 && within(a, c, d) || sb == 0 && within(b, c, d)
}

// Reasons why an image has no NDVI, with ReasonNoPosition.
const (
	ReasonOneBand = "one_band"
	ReasonNoNIR   = "no_nir"
)

// NDVIChoice says which bands of an image can give its NDVI.
type NDVIChoice struct {
	Reason   string // empty: available
	Bands    []int  // that can be used, from 1
	Red, NIR int    // 0: the user must choose
	Confirm  bool   // the user must check Red and NIR
}

// ChooseNDVIBands chooses the red and near infrared bands. It looks at the
// bands only, not at the position of the image.
func ChooseNDVIBands(bands []Band) NDVIChoice {
	if len(bands) == 1 {
		return NDVIChoice{Reason: ReasonOneBand}
	}
	var usable []int
	first := map[string]int{} // the first usable band of each label
	named := false
	for i, b := range bands {
		if b.ColorInterp == "Alpha" || b.ColorInterp == "Palette" {
			continue
		}
		usable = append(usable, i+1)
		name := strings.TrimSpace(b.Name)
		label := name
		if name == "" {
			label = b.ColorInterp
		}
		named = named || name != ""
		if label = strings.ToLower(label); first[label] == 0 {
			first[label] = i + 1
		}
	}
	red, nir := first["red"], first["nir"]
	if red != 0 && nir != 0 {
		return NDVIChoice{Bands: usable, Red: red, NIR: nir}
	}
	colour := first["green"] != 0 || first["blue"] != 0 || red != 0
	if len(usable) < 2 || len(usable) == 3 && red != 0 && first["green"] != 0 && first["blue"] != 0 {
		return NDVIChoice{Reason: ReasonNoNIR}
	}
	choice := NDVIChoice{Bands: usable, Confirm: true}
	switch {
	case named || colour:
		choice.Red = red
	case len(usable) >= 4:
		// The usual order: blue, green, red, near infrared.
		choice.Red, choice.NIR = usable[2], usable[3]
	}
	return choice
}

// NDVIResult has the numbers of the pixels inside an outline.
type NDVIResult struct {
	Mean, Min, Max, StdDev float64 // only when Valid > 0
	Pixels, Valid          int     // inside the outline, and those with data
	// Classes counts the valid pixels below 0, below 0.2, below 0.5 and above.
	Classes [4]int
	// Picture shows where each class is. It is nil when Valid is 0, and when
	// the window cannot be placed on the map, such as near the 180 degree line.
	// A pointer, so that results can be compared.
	Picture *NDVIPicture
}

// NDVIColors are the colours of the four classes, in the order of Classes. The
// picture and the key of the page both get them, so that they cannot differ.
var NDVIColors = [4]string{"#2563eb", "#d6a15c", "#c7e34b", "#15803d"}

// NDVIPicture is a picture of the classes on the map.
type NDVIPicture struct {
	PNG    []byte
	Extent [4]float64 // west, south, east, north in EPSG:3857
}

// NDVI calculates the numbers of the pixels where inside is above 0. A pixel
// has data when both masks are above 0 and both values are finite and not
// negative, with a sum above 0. StdDev is that of the population.
//
// The second result has one byte for each pixel: 0 outside or without data,
// else 1 to 4 for its class in Classes. It does not set Picture.
func NDVI(red, nir, redMask, nirMask, inside []float64) (NDVIResult, []byte) {
	var out NDVIResult
	classes := make([]byte, len(inside))
	var squares float64 // of the distances from the mean, by Welford
	for i := range inside {
		if !(inside[i] > 0) {
			continue
		}
		out.Pixels++
		r, n := red[i], nir[i]
		sum := r + n
		if !(redMask[i] > 0 && nirMask[i] > 0 && r >= 0 && n >= 0 && sum > 0 && !math.IsInf(sum, 1)) {
			continue
		}
		v := (n - r) / sum
		if out.Valid == 0 {
			out.Min, out.Max = v, v
		}
		out.Valid++
		out.Min, out.Max = math.Min(out.Min, v), math.Max(out.Max, v)
		delta := v - out.Mean
		out.Mean += delta / float64(out.Valid)
		squares += delta * (v - out.Mean)
		class := 3
		switch {
		case v < 0:
			class = 0
		case v < 0.2:
			class = 1
		case v < 0.5:
			class = 2
		}
		out.Classes[class]++
		classes[i] = byte(class + 1)
	}
	if out.Valid > 0 {
		out.StdDev = math.Sqrt(squares / float64(out.Valid))
	}
	return out, classes
}
