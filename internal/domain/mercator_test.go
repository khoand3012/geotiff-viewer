package domain

import "testing"

func TestTileBounds(t *testing.T) {
	const w = WorldHalf
	tests := []struct {
		z, x, y int
		want    [4]float64 // west, south, east, north
	}{
		{0, 0, 0, [4]float64{-w, -w, w, w}},
		{1, 0, 0, [4]float64{-w, 0, 0, w}}, // y 0 is in the north
		{1, 1, 1, [4]float64{0, -w, w, 0}},
	}
	for _, tt := range tests {
		if got := TileBounds(tt.z, tt.x, tt.y); got != tt.want {
			t.Errorf("TileBounds(%d, %d, %d) = %v, want %v", tt.z, tt.x, tt.y, got, tt.want)
		}
	}
}

func TestZoomRange(t *testing.T) {
	tests := []struct {
		name       string
		extent     [4]float64
		resolution float64
		min, max   int
	}{
		{"a scene", [4]float64{13467426.90, 1663470.92, 13472436.14, 1668511.26}, 10.371084, 12, 15},
		{"the whole world", [4]float64{-WorldHalf, -WorldHalf, WorldHalf, WorldHalf}, 76625.3, 0, 3},
		{"20 x 20 pixels", [4]float64{0, 0, 200, 200}, 10, 15, 15},
		{"36 x 18 pixels of the whole world", [4]float64{-WorldHalf, -WorldHalf / 2, WorldHalf, WorldHalf / 2}, 1113195, 0, 0},
		{"a wide image", [4]float64{0, 0, 40000, 200}, 10, 9, 15},
		{"a tall image", [4]float64{0, 0, 200, 40000}, 10, 9, 15},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			min, max := ZoomRange(tt.extent, tt.resolution)
			if min != tt.min || max != tt.max {
				t.Errorf("ZoomRange() = %d, %d, want %d, %d", min, max, tt.min, tt.max)
			}
		})
	}
}
