package domain_test

import (
	"errors"
	"math"
	"reflect"
	"regexp"
	"testing"

	"geotiff-viewer/internal/domain"
)

func grey(band int, low, high float64) domain.Display {
	return domain.Display{Type: domain.DisplayGrey, Bands: []int{band}, Ranges: [][2]float64{{low, high}}}
}

var rgb = domain.Display{Type: domain.DisplayRGB, Bands: []int{4, 3, 2},
	Ranges: [][2]float64{{1, 2}, {3.5, 4}, {-5, 6e21}}}

func TestDisplayCheck(t *testing.T) {
	bands := make([]domain.Band, 4)
	for _, d := range []domain.Display{grey(1, 0, 255), grey(4, 7, 7), grey(1, -10, 10), rgb} {
		if err := d.Check(bands); err != nil {
			t.Errorf("Check(%+v) error: %v", d, err)
		}
	}

	two := rgb
	two.Bands, two.Ranges = rgb.Bands[:2], rgb.Ranges[:2]
	oneRange := rgb
	oneRange.Ranges = rgb.Ranges[:1]
	nan, inf := math.NaN(), math.Inf(1)
	tests := []struct {
		name string
		d    domain.Display
	}{
		{"unknown type", domain.Display{Type: "heat", Bands: []int{1}, Ranges: [][2]float64{{0, 1}}}},
		{"no type", domain.Display{}},
		{"2 bands for rgb", two},
		{"1 range for rgb", oneRange},
		{"3 bands for grey", domain.Display{Type: domain.DisplayGrey, Bands: rgb.Bands, Ranges: rgb.Ranges}},
		{"band 0", grey(0, 0, 1)},
		{"a band that the image does not have", grey(5, 0, 1)},
		{"no band", domain.Display{Type: domain.DisplayGrey, Ranges: [][2]float64{{0, 1}}}},
		{"no range", domain.Display{Type: domain.DisplayGrey, Bands: []int{1}}},
		{"low above high", grey(1, 2, 1)},
		{"low NaN", grey(1, nan, 1)},
		{"high NaN", grey(1, 0, nan)},
		{"low infinite", grey(1, -inf, 1)},
		{"high infinite", grey(1, 0, inf)},
	}
	for _, tt := range tests {
		if err := tt.d.Check(bands); !errors.Is(err, domain.ErrDisplay) {
			t.Errorf("%s: Check() error = %v, want ErrDisplay", tt.name, err)
		}
	}
}

func TestDisplayQuery(t *testing.T) {
	tests := []struct {
		d    domain.Display
		want string
	}{
		{grey(1, 80, 716), "type=grey&band=1&min=80&max=716"},
		{grey(2, -0.25, 95.1), "type=grey&band=2&min=-0.25&max=95.1"},
		// No "+" of an exponent: in an address it is a space.
		{rgb, "type=rgb&band=4&band=3&band=2&min=1&max=2&min=3.5&max=4&min=-5&max=6000000000000000000000"},
	}
	for _, tt := range tests {
		if got := tt.d.Query(); got != tt.want {
			t.Errorf("Query() = %q, want %q", got, tt.want)
		}
	}
}

func TestDisplayKey(t *testing.T) {
	// The first 32 hex digits of the SHA-256 of "type=grey&band=1&min=80&max=716".
	key := grey(1, 80, 716).Key()
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(key) || key != grey(1, 80, 716).Key() {
		t.Errorf("Key() = %q", key)
	}
	if key == grey(1, 80, 717).Key() {
		t.Error("two displays have one key")
	}
}

func TestDisplayLookup(t *testing.T) {
	ramp := func(low, high float64) []domain.LookupEntry {
		return []domain.LookupEntry{{Value: low, Out: 0}, {Value: high, Out: 255}}
	}
	want := [3][]domain.LookupEntry{ramp(80, 716), ramp(80, 716), ramp(80, 716)}
	if got := grey(1, 80, 716).Lookup(); !reflect.DeepEqual(got, want) {
		t.Errorf("Lookup() = %v, want %v", got, want)
	}

	one := []domain.LookupEntry{{Value: 7, Out: 128}}
	if got := grey(1, 7, 7).Lookup(); !reflect.DeepEqual(got, [3][]domain.LookupEntry{one, one, one}) {
		t.Errorf("Lookup() of one value = %v", got)
	}

	want = [3][]domain.LookupEntry{ramp(1, 2), ramp(3.5, 4), ramp(-5, 6e21)}
	if got := rgb.Lookup(); !reflect.DeepEqual(got, want) {
		t.Errorf("Lookup() of rgb = %v, want %v", got, want)
	}
}

func TestDisplayLegend(t *testing.T) {
	want := &domain.Legend{Kind: "grey", Entries: []domain.LegendEntry{
		{Value: 80, Color: "#000000"}, {Value: 716, Color: "#ffffff"},
	}}
	if got := grey(1, 80, 716).Legend(); !reflect.DeepEqual(got, want) {
		t.Errorf("Legend() = %+v, want %+v", got, want)
	}
	// One value has one colour, as on the map.
	want = &domain.Legend{Kind: "grey", Entries: []domain.LegendEntry{{Value: 7, Color: "#808080"}}}
	if got := grey(1, 7, 7).Legend(); !reflect.DeepEqual(got, want) {
		t.Errorf("Legend() of one value = %+v, want %+v", got, want)
	}
	if got := rgb.Legend(); got != nil {
		t.Errorf("Legend() of rgb = %+v, want none", got)
	}
}
