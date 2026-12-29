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
	DisplayRGB  DisplayType = "rgb"
	DisplayGrey DisplayType = "grey"
)

// Display holds the settings that the user chose for an image.
type Display struct {
	Type   DisplayType
	Bands  []int        // from 1: three for rgb, else one
	Ranges [][2]float64 // for each band; low may equal high
}

// ErrDisplay means that the settings are wrong, or do not fit the image.
var ErrDisplay = errors.New("the display settings are not valid")

// Check returns ErrDisplay when d is wrong for an image with these bands.
func (d Display) Check(bands []Band) error {
	count := 0
	switch d.Type {
	case DisplayRGB:
		count = 3
	case DisplayGrey:
		count = 1
	}
	if count == 0 || len(d.Bands) != count || len(d.Ranges) != count {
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
		// Without an exponent, whose "+" means a space in an address.
		q.WriteString("&min=" + strconv.FormatFloat(r[0], 'f', -1, 64))
		q.WriteString("&max=" + strconv.FormatFloat(r[1], 'f', -1, 64))
	}
	return q.String()
}

// Key is the name of the folder of d: 32 hex digits of the SHA-256 of Query.
func (d Display) Key() string {
	sum := sha256.Sum256([]byte(d.Query()))
	return hex.EncodeToString(sum[:16])
}
