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
	// DisplayHillshade shows elevation as light and shadow.
	DisplayHillshade DisplayType = "hillshade"
)

// maxCode is the largest code that the page, whose numbers are float64, holds
// exactly. The smallest is -maxCode.
const maxCode = 1 << 53

// Light is the light of a hillshade.
type Light struct {
	Azimuth      float64 // where it comes from, in degrees from north
	Altitude     float64 // above the horizon, in degrees
	Exaggeration float64 // of the elevation
}

// check reports whether the three numbers can be used. NaN fails each of them.
func (l Light) check() bool {
	return l.Azimuth >= 0 && l.Azimuth <= 360 && l.Altitude >= 0 && l.Altitude <= 90 &&
		l.Exaggeration >= 0.1 && l.Exaggeration <= 100
}

// CodeColor is the colour of one code of a band.
type CodeColor struct {
	Code  int
	Color [3]uint8
}

// Display holds the settings that the user chose for an image.
type Display struct {
	Type   DisplayType
	Bands  []int        // from 1: three for rgb, else one
	Ranges [][2]float64 // for each band; low may equal high; none for codes and hillshade

	// Only for ramp.
	Ramp    string    // a name of ramps
	Reverse bool      // the ramp from high to low
	Limits  []float64 // between the classes, rising; none: a smooth ramp

	// Only for codes.
	Colors []CodeColor // rising by code, each code once

	// Only for hillshade.
	Light Light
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
	case DisplayCodes, DisplayHillshade:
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
		for _, c := range d.Colors {
			if c.Code > maxCode || c.Code < -maxCode {
				return ErrDisplay
			}
		}
	} else if len(d.Colors) > 0 {
		return ErrDisplay
	}
	if d.Type == DisplayHillshade {
		if !d.Light.check() {
			return ErrDisplay
		}
	} else if d.Light != (Light{}) {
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
	q := d.files()
	if d.Type != DisplayHillshade {
		return q
	}
	// Adding 0 makes -0 the same as 0.
	return q + "&azimuth=" + number(d.Light.Azimuth+0) + "&altitude=" + number(d.Light.Altitude+0) +
		"&z=" + number(d.Light.Exaggeration)
}

// files is the part of Query that says what the files of d hold. The files of a
// hillshade do not depend on the light.
func (d Display) files() string {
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

// Key is the name of the folder of d: 32 hex digits of the SHA-256 of Query,
// without the light.
func (d Display) Key() string {
	sum := sha256.Sum256([]byte(d.files()))
	return hex.EncodeToString(sum[:16])
}

// number writes v for an address: without an exponent, whose "+" means a space
// there.
func number(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
