package domain

import (
	"math"
	"slices"
	"testing"
)

// upTo returns the numbers 0 to n-1, and a mask that keeps them all.
func upTo(n int) (values, mask []float64) {
	for i := range n {
		values, mask = append(values, float64(i)), append(mask, 255)
	}
	return values, mask
}

func TestCodes(t *testing.T) {
	all := func(n int) []float64 {
		_, mask := upTo(n)
		return mask
	}
	most, mostMask := upTo(256)
	tooMany, tooManyMask := upTo(257)
	want := make([]int, 256)
	for i := range want {
		want[i] = i
	}

	tests := []struct {
		name         string
		values, mask []float64
		want         []int
	}{
		{"sorted without repeats", []float64{9, 1, 9, 5, 1}, all(5), []int{1, 5, 9}},
		{"negative codes", []float64{2, -3, 0, -3}, all(4), []int{-3, 0, 2}},
		{"mask 0 is skipped", []float64{1, 7, 2}, []float64{255, 0, 255}, []int{1, 2}},
		// A masked value does not decide what kind of band it is.
		{"masked fraction is skipped", []float64{1, 1.5}, []float64{255, 0}, []int{1}},
		{"NaN and infinite are skipped", []float64{math.NaN(), 4, math.Inf(1), math.Inf(-1)}, all(4), []int{4}},
		{"fraction", []float64{1, 1.5, 2}, all(3), nil},
		{"too large for a code", []float64{1e20}, all(1), nil},
		{"no value", []float64{1}, []float64{0}, nil},
		{"256 values", most, mostMask, want},
		{"257 values", tooMany, tooManyMask, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Codes(tt.values, tt.mask, 256)
			// nil and an empty list are not the same: the API answers null.
			if !slices.Equal(got, tt.want) || (got == nil) != (tt.want == nil) {
				t.Errorf("Codes() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
