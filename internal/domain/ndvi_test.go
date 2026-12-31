package domain

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

// circle returns an outline with n corners.
func circle(n int) Outline {
	o := make(Outline, n)
	for i := range o {
		a := 2 * math.Pi * float64(i) / float64(n)
		o[i] = Point{1000 * math.Cos(a), 1000 * math.Sin(a)}
	}
	return o
}

func TestOutlineCheck(t *testing.T) {
	const w = WorldHalf
	square := Outline{{0, 0}, {10, 0}, {10, 10}, {0, 10}}
	tests := []struct {
		name string
		o    Outline
		want error
	}{
		{"a square", square, nil},
		{"the other direction", Outline{{0, 10}, {10, 10}, {10, 0}, {0, 0}}, nil},
		{"a concave shape", Outline{{0, 0}, {10, 0}, {10, 10}, {5, 2}, {0, 10}}, nil},
		{"a corner on a straight side", Outline{{0, 0}, {5, 0}, {10, 0}, {10, 10}}, nil},
		{"the edge of the world", Outline{{-w, -w}, {w, -w}, {w, w}}, nil},
		{"most corners", circle(1000), nil},
		{"no corners", nil, ErrOutline},
		{"2 corners", Outline{{0, 0}, {10, 0}}, ErrOutline},
		{"1001 corners", circle(1001), ErrOutline},
		{"NaN", Outline{{0, 0}, {10, 0}, {10, math.NaN()}}, ErrOutline},
		{"infinite", Outline{{0, 0}, {10, 0}, {math.Inf(1), 10}}, ErrOutline},
		{"outside the world, x", Outline{{0, 0}, {w + 1, 0}, {10, 10}}, ErrOutline},
		{"outside the world, y", Outline{{0, 0}, {10, 0}, {10, -w - 1}}, ErrOutline},
		{"a line without an area", Outline{{0, 0}, {5, 5}, {10, 10}}, ErrOutline},
		{"one point", Outline{{1, 1}, {1, 1}, {1, 1}}, ErrOutline},
		{"the first corner again at the end", append(square[:4:4], square[0]), ErrOutline},
		{"a corner twice", Outline{{0, 0}, {10, 0}, {10, 0}, {10, 10}}, ErrOutline},
		{"a bow tie", Outline{{0, 0}, {10, 10}, {10, 0}, {0, 10}}, ErrCrosses},
		{"a corner on another side", Outline{{0, 0}, {10, 0}, {10, 10}, {5, 0}, {0, 10}}, ErrCrosses},
		{"two corners at one place", Outline{{0, 0}, {10, 0}, {5, 5}, {10, 10}, {0, 10}, {5, 5}}, ErrCrosses},
		{"a side back over the one before", Outline{{0, 0}, {10, 0}, {5, 0}, {5, 10}}, ErrCrosses},
		{"two sides on one line", Outline{{0, 0}, {10, 0}, {10, 5}, {8, 0}, {2, 0}, {0, 5}}, ErrCrosses},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.o.Check(); !errors.Is(err, tt.want) {
				t.Errorf("Check() = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestChooseNDVIBands(t *testing.T) {
	// bands makes one band for each label: "name/Tag", where each can be empty.
	bands := func(labels ...string) []Band {
		out := make([]Band, len(labels))
		for i, l := range labels {
			name, tag, _ := strings.Cut(l, "/")
			if tag == "" {
				tag = "Undefined"
			}
			out[i] = Band{Name: name, ColorInterp: tag}
		}
		return out
	}
	tests := []struct {
		name  string
		bands []Band
		want  NDVIChoice
	}{
		{"one band", bands("/Gray"), NDVIChoice{Reason: ReasonOneBand}},
		{"one band named nir", bands("nir"), NDVIChoice{Reason: ReasonOneBand}},

		{"names red and nir", bands("blue", "green", "red", "nir"),
			NDVIChoice{Bands: []int{1, 2, 3, 4}, Red: 3, NIR: 4}},
		{"names in any order and case", bands(" NIR ", "Red"), NDVIChoice{Bands: []int{1, 2}, Red: 2, NIR: 1}},
		{"NIR as a colour tag", bands("/Red", "/Green", "/Blue", "/NIR"),
			NDVIChoice{Bands: []int{1, 2, 3, 4}, Red: 1, NIR: 4}},
		{"a name wins over a colour tag", bands("nir/Red", "red/Blue"), NDVIChoice{Bands: []int{1, 2}, Red: 2, NIR: 1}},

		{"red, green, blue", bands("/Red", "/Green", "/Blue"), NDVIChoice{Reason: ReasonNoNIR}},
		{"named blue, green, red", bands("blue", "green", "red"), NDVIChoice{Reason: ReasonNoNIR}},
		{"red, green, blue, alpha", bands("/Red", "/Green", "/Blue", "/Alpha"), NDVIChoice{Reason: ReasonNoNIR}},
		{"grey and alpha", bands("/Gray", "/Alpha"), NDVIChoice{Reason: ReasonNoNIR}},
		{"a colour table and one band", bands("/Palette", "/Undefined"), NDVIChoice{Reason: ReasonNoNIR}},

		{"two bands, not marked", bands("/Gray", ""), NDVIChoice{Bands: []int{1, 2}, Confirm: true}},
		{"three bands, not marked", bands("/Gray", "", ""), NDVIChoice{Bands: []int{1, 2, 3}, Confirm: true}},
		{"four bands, not marked", bands("/Gray", "", "", ""),
			NDVIChoice{Bands: []int{1, 2, 3, 4}, Red: 3, NIR: 4, Confirm: true}},
		{"six bands, not marked", bands("", "", "", "", "", ""),
			NDVIChoice{Bands: []int{1, 2, 3, 4, 5, 6}, Red: 3, NIR: 4, Confirm: true}},
		{"alpha first is not filled in", bands("/Alpha", "", "", "", ""),
			NDVIChoice{Bands: []int{2, 3, 4, 5}, Red: 4, NIR: 5, Confirm: true}},
		{"alpha and a colour table are not listed", bands("", "", "nir/Alpha", "", "red/Palette", ""),
			NDVIChoice{Bands: []int{1, 2, 4, 6}, Red: 4, NIR: 6, Confirm: true}},

		{"red is marked, no nir", bands("/Red", "/Green", "/Blue", "/Undefined"),
			NDVIChoice{Bands: []int{1, 2, 3, 4}, Red: 1, Confirm: true}},
		{"only blue is marked", bands("/Blue", "", "", ""), NDVIChoice{Bands: []int{1, 2, 3, 4}, Confirm: true}},
		{"names such as B04", bands("B02", "B03", "B04", "B08"),
			NDVIChoice{Bands: []int{1, 2, 3, 4}, Confirm: true}},
		{"nir without red", bands("", "", "", "nir"), NDVIChoice{Bands: []int{1, 2, 3, 4}, Confirm: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ChooseNDVIBands(tt.bands); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ChooseNDVIBands() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestNDVI(t *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	type pixel struct{ red, nir, redMask, nirMask, inside float64 }
	in := func(red, nir float64) pixel { return pixel{red, nir, 255, 255, 255} }
	tests := []struct {
		name   string
		pixels []pixel
		want   NDVIResult
	}{
		{"numbers", []pixel{in(1, 3), in(3, 1)}, NDVIResult{Mean: 0, Min: -0.5, Max: 0.5, StdDev: 0.5,
			Pixels: 2, Valid: 2, Classes: [4]int{1, 0, 0, 1}}},
		// NDVI exactly 0, 0.2 and 0.5 belong to the class above the limit.
		{"limit 0", []pixel{in(5, 5)}, NDVIResult{Pixels: 1, Valid: 1, Classes: [4]int{0, 1, 0, 0}}},
		{"limit 0.2", []pixel{in(4, 6)}, NDVIResult{Mean: 0.2, Min: 0.2, Max: 0.2,
			Pixels: 1, Valid: 1, Classes: [4]int{0, 0, 1, 0}}},
		{"limit 0.5", []pixel{in(1, 3)}, NDVIResult{Mean: 0.5, Min: 0.5, Max: 0.5,
			Pixels: 1, Valid: 1, Classes: [4]int{0, 0, 0, 1}}},
		{"masks", []pixel{{1, 3, 0, 255, 255}, {1, 3, 255, 0, 255}, {1, 3, 1, 1, 1}},
			NDVIResult{Mean: 0.5, Min: 0.5, Max: 0.5, Pixels: 3, Valid: 1, Classes: [4]int{0, 0, 0, 1}}},
		{"no numbers", []pixel{in(nan, 3), in(1, nan), in(inf, 3), in(1, inf), in(-inf, 1)},
			NDVIResult{Pixels: 5}},
		{"negative and 0 + 0", []pixel{in(-1, 3), in(3, -1), in(0, 0)}, NDVIResult{Pixels: 3}},
		{"one value of 0", []pixel{in(0, 3)}, NDVIResult{Mean: 1, Min: 1, Max: 1,
			Pixels: 1, Valid: 1, Classes: [4]int{0, 0, 0, 1}}},
		{"not inside", []pixel{{1, 3, 255, 255, 0}, {0, 0, 0, 0, 0}}, NDVIResult{}},
		{"nothing", nil, NDVIResult{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var values [5][]float64
			for _, p := range tt.pixels {
				for i, v := range []float64{p.red, p.nir, p.redMask, p.nirMask, p.inside} {
					values[i] = append(values[i], v)
				}
			}
			got, _ := NDVI(values[0], values[1], values[2], values[3], values[4])
			if got != tt.want {
				t.Errorf("NDVI() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// The second result has one byte for each pixel: 0 for none, 1 to 4 for the class.
func TestNDVIClassOfEachPixel(t *testing.T) {
	type pixel struct {
		red, nir, redMask, inside float64
		want                      byte
	}
	in := func(red, nir float64, want byte) pixel { return pixel{red, nir, 255, 255, want} }
	pixels := []pixel{
		in(3, 1, 1),          // below 0
		in(5, 5, 2),          // 0
		in(41, 59, 2),        // 0.18
		in(4, 6, 3),          // 0.2
		in(11, 29, 3),        // 0.45
		in(1, 3, 4),          // 0.5
		in(0, 3, 4),          // 1
		in(0, 0, 0),          // no data
		in(math.NaN(), 3, 0), // no data
		{1, 3, 0, 255, 0},    // masked
		{1, 3, 255, 0, 0},    // outside
		in(1, 3, 4),          // after the ones without a class
	}
	var values [5][]float64
	var want []byte
	for _, p := range pixels {
		for i, v := range []float64{p.red, p.nir, p.redMask, 255, p.inside} {
			values[i] = append(values[i], v)
		}
		want = append(want, p.want)
	}
	got, classes := NDVI(values[0], values[1], values[2], values[3], values[4])
	if !reflect.DeepEqual(classes, want) {
		t.Errorf("classes of the pixels = %v, want %v", classes, want)
	}
	var counts [5]int
	for _, c := range classes {
		counts[c]++
	}
	if got.Classes != [4]int(counts[1:]) || got.Valid != 8 {
		t.Errorf("NDVI() = %+v, the bytes count %v", got, counts)
	}
}
