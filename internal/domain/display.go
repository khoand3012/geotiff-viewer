package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"strconv"
	"strings"
)

// DisplaysFolder holds one folder for each display, inside the folder of the
// image. The name of each is Display.Key.
const DisplaysFolder = "displays"

// DisplayType is how the values of an image become colours.
type DisplayType string

const (
	DisplayRGB   DisplayType = "rgb"
	DisplayGrey  DisplayType = "grey"
	DisplayRamp  DisplayType = "ramp"
	DisplayCodes DisplayType = "codes"
)

// CodeColor is the colour of one code of a band.
type CodeColor struct {
	Code  int
	Color [3]uint8
}

// Display holds the settings that the user chose for an image.
type Display struct {
	Type   DisplayType
	Bands  []int        // from 1: three for rgb, else one
	Ranges [][2]float64 // for each band; low may equal high; none for codes

	// Only for ramp.
	Ramp    string    // a name of ramps
	Reverse bool      // the ramp from high to low
	Limits  []float64 // between the classes, rising; none: a smooth ramp

	// Only for codes.
	Colors []CodeColor // rising by code, each code once
}

// ErrDisplay means that the settings are wrong, or do not fit the image.
var ErrDisplay = errors.New("the display settings are not valid")

// Check returns ErrDisplay when d is wrong for an image with these bands.
func (d Display) Check(bands []Band) error {
	count, ranges := 0, 0
	switch d.Type {
	case DisplayRGB:
		count, ranges = 3, 3
	case DisplayGrey, DisplayRamp:
		count, ranges = 1, 1
	case DisplayCodes:
		count = 1
	}
	if count == 0 || len(d.Bands) != count || len(d.Ranges) != ranges {
		return ErrDisplay
	}
	for _, band := range d.Bands {
		if band < 1 || band > len(bands) {
			return ErrDisplay
		}
	}
	for _, r := range d.Ranges {
		// NaN is not equal to itself, so it fails the first comparison.
		if !(r[0] <= r[1]) || math.IsInf(r[0], 0) || math.IsInf(r[1], 0) {
			return ErrDisplay
		}
	}
	if d.Type == DisplayCodes {
		if len(d.Colors) == 0 || len(d.Colors) > MostCodes {
			return ErrDisplay
		}
		for i := 1; i < len(d.Colors); i++ {
			if d.Colors[i].Code <= d.Colors[i-1].Code {
				return ErrDisplay
			}
		}
	} else if len(d.Colors) > 0 {
		return ErrDisplay
	}
	if d.Type != DisplayRamp {
		if d.Ramp != "" || d.Reverse || len(d.Limits) > 0 {
			return ErrDisplay
		}
		return nil
	}
	if _, ok := ramps[d.Ramp]; !ok || len(d.Limits) >= maxClasses {
		return ErrDisplay
	}
	for i, limit := range d.Limits {
		if math.IsNaN(limit) || math.IsInf(limit, 0) || (i > 0 && !(limit > d.Limits[i-1])) {
			return ErrDisplay
		}
	}
	return nil
}

// Query is the only text form of d, as it stands in the address of a tile.
func (d Display) Query() string {
	var q strings.Builder
	q.WriteString("type=" + string(d.Type))
	for _, band := range d.Bands {
		q.WriteString("&band=" + strconv.Itoa(band))
	}
	for _, r := range d.Ranges {
		q.WriteString("&min=" + number(r[0]))
		q.WriteString("&max=" + number(r[1]))
	}
	if d.Ramp != "" {
		q.WriteString("&ramp=" + d.Ramp)
	}
	if d.Reverse {
		q.WriteString("&reverse=1")
	}
	for i, limit := range d.Limits {
		separator := ","
		if i == 0 {
			separator = "&limits="
		}
		q.WriteString(separator + number(limit))
	}
	for _, c := range d.Colors {
		q.WriteString("&color=" + strconv.Itoa(c.Code) + ":" + hex.EncodeToString(c.Color[:]))
	}
	return q.String()
}

// Key is the name of the folder of d: 32 hex digits of the SHA-256 of Query.
func (d Display) Key() string {
	sum := sha256.Sum256([]byte(d.Query()))
	return hex.EncodeToString(sum[:16])
}

// number writes v for an address: without an exponent, whose "+" means a space
// there.
func number(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
