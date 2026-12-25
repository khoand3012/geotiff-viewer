package raster

import (
	"math"
	"slices"
)

// FitSize returns the size of an image reduced so that its longest side is at
// most longest. It never enlarges, and no side is less than 1.
func FitSize(width, height, longest int) (int, int) {
	side := max(width, height)
	if side <= longest {
		return width, height
	}
	scale := func(n int) int {
		return max(1, int(math.Round(float64(n)*float64(longest)/float64(side))))
	}
	return scale(width), scale(height)
}

// Percentiles returns the values at the low and high fractions (0 to 1) of the
// sorted values. It skips values where mask is 0, and NaN and infinite values.
// ok is false when no value is left.
func Percentiles(values, mask []float64, low, high float64) (lo, hi float64, ok bool) {
	kept := make([]float64, 0, len(values))
	for i, v := range values {
		if mask[i] != 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
			kept = append(kept, v)
		}
	}
	if len(kept) == 0 {
		return 0, 0, false
	}
	slices.Sort(kept)
	at := func(p float64) float64 { return kept[int(math.Floor(p*float64(len(kept)-1)))] }
	return at(low), at(high), true
}
