package domain_test

import (
	"errors"
	"reflect"
	"testing"

	"geotiff-viewer/internal/domain"
)

var (
	red, green, blue = [3]uint8{255, 0, 0}, [3]uint8{0, 255, 0}, [3]uint8{0, 0, 255}
	other            = [3]uint8{0xcc, 0xcc, 0xcc} // the grey of "Other"
)

func codes(colors ...domain.CodeColor) domain.Display {
	return domain.Display{Type: domain.DisplayCodes, Bands: []int{1}, Colors: colors}
}

func codeColours(count int) []domain.CodeColor {
	out := make([]domain.CodeColor, count)
	for i := range out {
		out[i] = domain.CodeColor{Code: i, Color: red}
	}
	return out
}

// outputs gives the colour of a value, as GDAL reads a lookup table.
func outputs(table [3][]domain.LookupEntry, value float64) (out [3]uint8) {
	for c, entries := range table {
		out[c] = entries[0].Out
		for i, e := range entries {
			if value >= e.Value {
				out[c] = e.Out
				if i+1 < len(entries) && value > e.Value {
					next := entries[i+1]
					t := (value - e.Value) / (next.Value - e.Value)
					out[c] = uint8(float64(e.Out) + t*(float64(next.Out)-float64(e.Out)) + 0.5)
				}
			}
		}
	}
	return out
}

func TestCodesLookup(t *testing.T) {
	table := codes(domain.CodeColor{Code: 1, Color: red}, domain.CodeColor{Code: 2, Color: green},
		domain.CodeColor{Code: 6, Color: blue}).Lookup()
	for value, want := range map[float64][3]uint8{
		1: red, 2: green, 4: other, 6: blue, 0: other, 3: other, 5: other, 7: other, -100: other, 1000: other,
	} {
		if got := outputs(table, value); got != want {
			t.Errorf("colour of %v = %v, want %v", value, got, want)
		}
	}
	// Neighbours share the entry between them.
	for c, entries := range table {
		var values []float64
		for _, e := range entries {
			values = append(values, e.Value)
		}
		want := []float64{0.5, 0.51, 1.49, 1.5, 1.51, 2.49, 2.5, 5.5, 5.51, 6.49, 6.5}
		if !reflect.DeepEqual(values, want) {
			t.Errorf("values of band %d = %v, want %v", c, values, want)
		}
	}
}

func TestCodesCheck(t *testing.T) {
	bands := make([]domain.Band, 1)
	for _, d := range []domain.Display{
		codes(domain.CodeColor{Code: -5, Color: red}, domain.CodeColor{Code: 0, Color: red}),
		codes(codeColours(256)...),
		// The largest codes that a number of the page holds exactly.
		codes(domain.CodeColor{Code: -(1 << 53), Color: red}, domain.CodeColor{Code: 1 << 53, Color: red}),
	} {
		if err := d.Check(bands); err != nil {
			t.Errorf("Check() of %d codes error: %v", len(d.Colors), err)
		}
	}
	one := domain.CodeColor{Code: 1, Color: red}
	ranged, ramped, limited, reversed := codes(one), codes(one), codes(one), codes(one)
	ranged.Ranges = [][2]float64{{0, 1}}
	ramped.Ramp = "viridis"
	limited.Limits = []float64{1}
	reversed.Reverse = true
	two := codes(one)
	two.Bands = []int{1, 1}
	greyWithColours := grey(1, 0, 1)
	greyWithColours.Colors = []domain.CodeColor{one}
	for name, d := range map[string]domain.Display{
		"no code": codes(), "257 codes": codes(codeColours(257)...),
		"a code twice":    codes(one, one),
		"not rising":      codes(domain.CodeColor{Code: 2}, one),
		"a range":         ranged,
		"a ramp":          ramped,
		"limits":          limited,
		"reverse":         reversed,
		"two bands":       two,
		"grey with codes": greyWithColours,
		"above 2^53":      codes(domain.CodeColor{Code: 1<<53 + 1}),
		"below -2^53":     codes(domain.CodeColor{Code: -(1 << 53) - 1}),
	} {
		if err := d.Check(bands); !errors.Is(err, domain.ErrDisplay) {
			t.Errorf("%s: Check() error = %v, want ErrDisplay", name, err)
		}
	}
}

func TestCodesQueryAndLegend(t *testing.T) {
	d := codes(domain.CodeColor{Code: -2, Color: [3]uint8{0x44, 0x01, 0x54}}, domain.CodeColor{Code: 7, Color: blue})
	if got, want := d.Query(), "type=codes&band=1&color=-2:440154&color=7:0000ff"; got != want {
		t.Errorf("Query() = %q, want %q", got, want)
	}
	want := &domain.Legend{Kind: "codes", Entries: []domain.LegendEntry{
		{Value: -2, Color: "#440154"}, {Value: 7, Color: "#0000ff"}, {Color: "#cccccc", Highest: true},
	}}
	if got := d.Legend(); !reflect.DeepEqual(got, want) {
		t.Errorf("Legend() = %+v, want %+v", got, want)
	}
}
