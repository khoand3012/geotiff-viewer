package raster

import (
	"math"
	"testing"
)

func TestFitSize(t *testing.T) {
	tests := []struct {
		width, height, longest int
		wantW, wantH           int
	}{
		{10980, 10980, 2048, 2048, 2048},
		{1000, 4000, 2048, 512, 2048},
		{480, 480, 2048, 480, 480},
		{10000, 1, 2048, 2048, 1},
	}
	for _, tt := range tests {
		w, h := FitSize(tt.width, tt.height, tt.longest)
		if w != tt.wantW || h != tt.wantH {
			t.Errorf("FitSize(%d, %d, %d) = %d, %d, want %d, %d",
				tt.width, tt.height, tt.longest, w, h, tt.wantW, tt.wantH)
		}
	}
}

func TestPercentiles(t *testing.T) {
	values := []float64{0, 10, 20, 30, 40, 50}
	mask := []float64{0, 255, 255, 255, 255, 255}

	lo, hi, ok := Percentiles(values, mask, 0, 1)
	if lo != 10 || hi != 50 || !ok {
		t.Errorf("Percentiles() = %v, %v, %v, want 10, 50, true", lo, hi, ok)
	}

	if _, _, ok := Percentiles(values, make([]float64, 6), 0.02, 0.98); ok {
		t.Error("Percentiles() with every value masked: ok = true, want false")
	}
}

// NaN and infinite values cannot be a brightness limit: GDAL refuses them.
func TestPercentilesSkipsNonFinite(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	values := []float64{nan, 20, inf, 10, -inf, 30}
	mask := []float64{255, 255, 255, 255, 255, 255}

	lo, hi, ok := Percentiles(values, mask, 0, 1)
	if lo != 10 || hi != 30 || !ok {
		t.Errorf("Percentiles() = %v, %v, %v, want 10, 30, true", lo, hi, ok)
	}

	if _, _, ok := Percentiles([]float64{nan, inf, -inf}, mask[:3], 0, 1); ok {
		t.Error("Percentiles() without a finite value: ok = true, want false")
	}
}
