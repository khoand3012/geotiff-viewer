package raster

import "testing"

func TestSelectBands(t *testing.T) {
	// named and tagged build bands that have only names or only colour tags.
	named := func(names ...string) []Band {
		bands := make([]Band, len(names))
		for i, n := range names {
			bands[i] = Band{Name: n, ColorInterp: "Undefined"}
		}
		return bands
	}
	tagged := func(tags ...string) []Band {
		bands := make([]Band, len(tags))
		for i, c := range tags {
			bands[i] = Band{ColorInterp: c}
		}
		return bands
	}
	namedAndTagged := named("blue", "green", "red")
	for i, c := range []string{"Red", "Green", "Blue"} {
		namedAndTagged[i].ColorInterp = c
	}

	tests := []struct {
		name  string
		bands []Band
		want  Selection
	}{
		{"names", named("blue", "green", "red", "nir"), Selection{[3]int{3, 2, 1}, false}},
		{"names ignore case and spaces", named("Blue", " GREEN ", "Red"), Selection{[3]int{3, 2, 1}, false}},
		{"names win over tags", namedAndTagged, Selection{[3]int{3, 2, 1}, false}},
		{"tags", tagged("Blue", "Green", "Red"), Selection{[3]int{3, 2, 1}, false}},
		{"neither", tagged("Gray", "Undefined", "Undefined", "Undefined"), Selection{[3]int{1, 2, 3}, true}},
		{"one band", tagged("Gray"), Selection{[3]int{1, 1, 1}, false}},
		{"two bands", tagged("Gray", "Undefined"), Selection{[3]int{1, 1, 1}, false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SelectBands(tt.bands); got != tt.want {
				t.Errorf("SelectBands() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
