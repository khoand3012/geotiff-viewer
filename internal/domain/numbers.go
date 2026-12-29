package domain

import (
	"maps"
	"math"
	"slices"
)

// MostCodes is the largest number of different values that still are codes.
const MostCodes = 256

// wholeLimit is 2^53. A larger float64 cannot hold every whole number.
const wholeLimit = 1 << 53

// Codes returns the different values of a band, sorted. It skips values where
// mask is 0, and NaN and infinite values. It returns nil when the band has no
// codes: no value is left, a value is not a whole number, or there are more
// than most different values.
func Codes(values, mask []float64, most int) []int {
	seen := map[int]bool{}
	for i, v := range values {
		if mask[i] == 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			continue
		}
		if v != math.Trunc(v) || math.Abs(v) > wholeLimit {
			return nil
		}
		seen[int(v)] = true
		if len(seen) > most {
			return nil
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// BandNumbers are the numbers of one band.
type BandNumbers struct {
	Min, Max, Mean, StdDev float64 // of all pixels
	Low, High              float64 // 2nd and 98th percentile, of the small version
	Codes                  []int   // sorted; nil when the band has no codes
}
