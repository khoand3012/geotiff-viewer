package raster

import "strings"

// Selection says which bands make the picture.
type Selection struct {
	Bands   [3]int // band numbers from 1, for red, green, blue. Grey repeats one number
	Assumed bool   // true: show "Band order assumed"
}

// SelectBands chooses the bands: by name, then by colour tag, then the first
// three. With fewer than three bands it shows the first band in grey.
func SelectBands(bands []Band) Selection {
	if len(bands) < 3 {
		return Selection{Bands: [3]int{1, 1, 1}}
	}
	if rgb, ok := findRGB(bands, func(b Band) string { return b.Name }); ok {
		return Selection{Bands: rgb}
	}
	if rgb, ok := findRGB(bands, func(b Band) string { return b.ColorInterp }); ok {
		return Selection{Bands: rgb}
	}
	return Selection{Bands: [3]int{1, 2, 3}, Assumed: true}
}

// findRGB returns the numbers of the first bands labelled red, green and blue.
// ok is false unless all three are present.
func findRGB(bands []Band, label func(Band) string) (rgb [3]int, ok bool) {
	for c, colour := range [3]string{"red", "green", "blue"} {
		for i, b := range bands {
			if strings.ToLower(strings.TrimSpace(label(b))) == colour {
				rgb[c] = i + 1
				break
			}
		}
		if rgb[c] == 0 {
			return rgb, false
		}
	}
	return rgb, true
}
