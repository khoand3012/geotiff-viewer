package domain_test

import (
	"errors"
	"math"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"geotiff-viewer/internal/domain"
)

func ramp(name string, low, high float64, limits ...float64) domain.Display {
	return domain.Display{Type: domain.DisplayRamp, Bands: []int{1}, Ranges: [][2]float64{{low, high}},
		Ramp: name, Limits: limits}
}

func reversed(d domain.Display) domain.Display {
	d.Reverse = true
	return d
}

func TestEqualLimits(t *testing.T) {
	for _, tt := range []struct {
		low, high float64
		n         int
		want      []float64
	}{
		{0, 100, 4, []float64{25, 50, 75}},
		{-90, 90, 3, []float64{-30, 30}},
		// One value has one class.
		{7, 7, 5, nil},
		// No two equal limits, and none at the top: only two numbers fit.
		{1, math.Nextafter(1, 2), 9, []float64{1}},
	} {
		if got := domain.EqualLimits(tt.low, tt.high, tt.n); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("EqualLimits(%v, %v, %d) = %v, want %v", tt.low, tt.high, tt.n, got, tt.want)
		}
	}
}

func TestQuantileLimits(t *testing.T) {
	hundred := make([]float64, 100)
	for i := range hundred {
		hundred[i] = float64(i + 1)
	}
	for _, tt := range []struct {
		name   string
		sorted []float64
		n      int
		want   []float64
	}{
		// 25 values in each class: a limit belongs to the lower class.
		{"1 to 100", hundred, 4, []float64{25, 50, 75}},
		{"equal neighbours are joined", []float64{1, 1, 1, 1, 1, 1, 2, 3}, 4, []float64{1}},
		{"no class above the largest value", []float64{1, 2, 9, 9, 9, 9, 9, 9}, 4, []float64{2}},
		{"one value", []float64{7, 7, 7}, 5, nil},
		{"no value", nil, 5, nil},
		{"fewer values than classes", []float64{1, 2}, 5, []float64{1}},
		// A mask: no limit is left, and the values below the highest get a class.
		{"mostly the highest value", []float64{0, 1, 1, 1, 1, 1, 1, 1, 1, 1}, 3, []float64{0}},
		{"mostly the highest, more below", []float64{-3, 2, 5, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9}, 3, []float64{5}},
	} {
		if got := domain.QuantileLimits(tt.sorted, tt.n); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: QuantileLimits() = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestRampCheck(t *testing.T) {
	bands := make([]domain.Band, 2)
	eight := []float64{1, 2, 3, 4, 5, 6, 7, 8}
	for _, name := range []string{"grey", "viridis", "magma", "cividis", "RdBu", "BrBG"} {
		for _, d := range []domain.Display{ramp(name, 0, 10), reversed(ramp(name, 7, 7)), ramp(name, 0, 10, eight...)} {
			if err := d.Check(bands); err != nil {
				t.Errorf("Check(%+v) error: %v", d, err)
			}
		}
	}
	rampOfGrey, reverseOfGrey, limitsOfGrey := grey(1, 0, 1), grey(1, 0, 1), grey(1, 0, 1)
	rampOfGrey.Ramp, reverseOfGrey.Reverse, limitsOfGrey.Limits = "viridis", true, []float64{0.5}
	twoBands := ramp("viridis", 0, 1)
	twoBands.Bands, twoBands.Ranges = []int{1, 2}, [][2]float64{{0, 1}, {0, 1}}
	for name, d := range map[string]domain.Display{
		"no ramp":          ramp("", 0, 1),
		"unknown ramp":     ramp("rainbow", 0, 1),
		"two bands":        twoBands,
		"9 limits":         ramp("viridis", 0, 10, append(eight, 9)...),
		"equal limits":     ramp("viridis", 0, 10, 3, 3),
		"falling limits":   ramp("viridis", 0, 10, 5, 3),
		"NaN limit":        ramp("viridis", 0, 10, math.NaN()),
		"infinite limit":   ramp("viridis", 0, 10, 1, math.Inf(1)),
		"a ramp for grey":  rampOfGrey,
		"reverse for grey": reverseOfGrey,
		"limits for grey":  limitsOfGrey,
	} {
		if err := d.Check(bands); !errors.Is(err, domain.ErrDisplay) {
			t.Errorf("%s: Check() error = %v, want ErrDisplay", name, err)
		}
	}
}

func TestRampQuery(t *testing.T) {
	for _, tt := range []struct {
		d    domain.Display
		want string
	}{
		{ramp("viridis", 80, 716), "type=ramp&band=1&min=80&max=716&ramp=viridis"},
		{reversed(ramp("RdBu", -90, 90, -30, 0.5, 6e21)),
			"type=ramp&band=1&min=-90&max=90&ramp=RdBu&reverse=1&limits=-30,0.5,6000000000000000000000"},
	} {
		if got := tt.d.Query(); got != tt.want {
			t.Errorf("Query() = %q, want %q", got, tt.want)
		}
	}
}

// channels returns the entries of the three colours from values and colours.
func channels(values []float64, colours ...[3]uint8) (want [3][]domain.LookupEntry) {
	for i, v := range values {
		for c := range want {
			want[c] = append(want[c], domain.LookupEntry{Value: v, Out: colours[i][c]})
		}
	}
	return want
}

func TestRampLookup(t *testing.T) {
	// The first and the last stop of viridis, and its middle one.
	first, last, centre := [3]uint8{0x44, 0x01, 0x54}, [3]uint8{0xfd, 0xe7, 0x25}, [3]uint8{0x21, 0x91, 0x8c}

	smooth := ramp("viridis", 0, 16).Lookup()
	for c := range smooth {
		if len(smooth[c]) != 17 || smooth[c][0] != (domain.LookupEntry{Value: 0, Out: first[c]}) ||
			smooth[c][8] != (domain.LookupEntry{Value: 8, Out: centre[c]}) ||
			smooth[c][16] != (domain.LookupEntry{Value: 16, Out: last[c]}) {
			t.Errorf("Lookup() of colour %d = %v", c, smooth[c])
		}
	}
	back := reversed(ramp("viridis", 0, 16)).Lookup()
	for c := range back {
		if back[c][0].Out != last[c] || back[c][16].Out != first[c] || back[c][0].Value != 0 {
			t.Errorf("reversed Lookup() of colour %d = %v", c, back[c])
		}
	}
	if got, want := ramp("viridis", 7, 7).Lookup(), channels([]float64{7}, centre); !reflect.DeepEqual(got, want) {
		t.Errorf("Lookup() of one value = %v, want %v", got, want)
	}

	// Three classes have the ramp at 0, 1/2 and 1. Each limit has two entries.
	up := func(v float64) float64 { return math.Nextafter(v, math.Inf(1)) }
	got := ramp("viridis", 0, 1000, 300, 500).Lookup()
	want := channels([]float64{300, up(300), 500, up(500)}, first, centre, centre, last)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Lookup() of classes = %v, want %v", got, want)
	}
}

func TestRampLegend(t *testing.T) {
	legend := ramp("grey", 80, 716).Legend()
	want := &domain.Legend{Kind: "ramp", Entries: []domain.LegendEntry{
		{Value: 80, Color: "#000000"}, {Value: 716, Color: "#ffffff"},
	}}
	if !reflect.DeepEqual(legend, want) {
		t.Errorf("Legend() of grey = %+v, want %+v", legend, want)
	}
	// One entry for each stop.
	legend = ramp("RdBu", 0, 8).Legend()
	if legend.Kind != "ramp" || len(legend.Entries) != 9 ||
		legend.Entries[0] != (domain.LegendEntry{Value: 0, Color: "#b2182b"}) ||
		legend.Entries[4] != (domain.LegendEntry{Value: 4, Color: "#f7f7f7"}) ||
		legend.Entries[8] != (domain.LegendEntry{Value: 8, Color: "#2166ac"}) {
		t.Errorf("Legend() of RdBu = %+v", legend)
	}
	want = &domain.Legend{Kind: "ramp", Entries: []domain.LegendEntry{{Value: 7, Color: "#f5f5f5"}}}
	if got := ramp("BrBG", 7, 7).Legend(); !reflect.DeepEqual(got, want) {
		t.Errorf("Legend() of one value = %+v, want %+v", got, want)
	}
	// The colours of n classes are the ramp at i / (n - 1): here 0, 1/3, 2/3, 1.
	want = &domain.Legend{Kind: "classes", Entries: []domain.LegendEntry{
		{Value: 25, Color: "#000000"}, {Value: 50, Color: "#555555"}, {Value: 75, Color: "#aaaaaa"},
		{Color: "#ffffff", Highest: true},
	}}
	if got := ramp("grey", 0, 100, 25, 50, 75).Legend(); !reflect.DeepEqual(got, want) {
		t.Errorf("Legend() of classes = %+v, want %+v", got, want)
	}
	got := reversed(ramp("grey", 0, 100, 50)).Legend()
	if got.Entries[0].Color != "#ffffff" || got.Entries[1].Color != "#000000" {
		t.Errorf("reversed Legend() = %+v", got)
	}
}

func TestClassRequest(t *testing.T) {
	for _, c := range []domain.ClassRequest{{Count: 3, Mode: domain.ClassesEqual}, {Count: 9, Mode: domain.ClassesQuantile}} {
		if err := c.Check(); err != nil {
			t.Errorf("Check(%+v) error: %v", c, err)
		}
	}
	for _, c := range []domain.ClassRequest{{Count: 2, Mode: domain.ClassesEqual}, {Count: 10, Mode: domain.ClassesEqual},
		{Count: 5}, {Count: 5, Mode: "jenks"}} {
		if err := c.Check(); !errors.Is(err, domain.ErrDisplay) {
			t.Errorf("Check(%+v) error = %v, want ErrDisplay", c, err)
		}
	}
}

func TestInClasses(t *testing.T) {
	// The valid values of a band. Only those from 1 to 100 count for 1 to 100.
	values := []float64{-50}
	for i := range 100 {
		values = append(values, float64(i+1))
	}
	values = append(values, 1000, 2000)
	quantile := domain.ClassRequest{Count: 4, Mode: domain.ClassesQuantile}
	equal := domain.ClassRequest{Count: 4, Mode: domain.ClassesEqual}
	for _, tt := range []struct {
		name   string
		d      domain.Display
		c      domain.ClassRequest
		values []float64
		want   domain.Display
	}{
		{"quantiles", ramp("viridis", 1, 100), quantile, values, ramp("viridis", 1, 100, 25, 50, 75)},
		{"equal intervals", ramp("viridis", 0, 100), equal, nil, ramp("viridis", 0, 100, 25, 50, 75)},
		// Fewer than 2 classes: the range becomes the one value, so that the band
		// gets the middle colour.
		{"one value", ramp("viridis", 7, 7), equal, nil, ramp("viridis", 7, 7)},
		{"all values equal", ramp("viridis", 0, 10), quantile, []float64{5, 5, 5}, ramp("viridis", 5, 5)},
		{"no value in the range", ramp("viridis", 3000, 4000), quantile, values, ramp("viridis", 3000, 3000)},
	} {
		if got := tt.d.InClasses(tt.c, tt.values); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: InClasses() = %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

// The ramps of the plan: every stop of each.
func TestRampStops(t *testing.T) {
	for name, stops := range map[string]string{
		"grey":    "#000000 #ffffff",
		"viridis": "#440154 #48186a #472d7b #424086 #3b528b #33638d #2c728e #26828e #21918c #1f9f88 #27ad81 #3dbc74 #5cc863 #81d34d #aadc32 #d5e21a #fde725",
		"magma":   "#000004 #0a0822 #1d1147 #36106b #51127c #6a1c81 #832681 #9c2e7f #b73779 #cf4070 #e55064 #f4695c #fb8761 #fea571 #fec287 #fde0a1 #fcfdbf",
		"cividis": "#00224e #002e6a #1a386f #32436d #434e6c #535a6d #61656f #6f7073 #7d7c78 #8b8778 #9a9376 #aaa073 #bbad6d #ccba64 #ddc858 #efd748 #fee838",
		"RdBu":    "#b2182b #d6604d #f4a582 #fddbc7 #f7f7f7 #d1e5f0 #92c5de #4393c3 #2166ac",
		"BrBG":    "#8c510a #bf812d #dfc27d #f6e8c3 #f5f5f5 #c7eae5 #80cdc1 #35978f #01665e",
	} {
		d := domain.Display{Type: domain.DisplayRamp, Bands: []int{1}, Ranges: [][2]float64{{0, 1}}, Ramp: name}
		var got []string
		for _, e := range d.Legend().Entries {
			got = append(got, e.Color)
		}
		if strings.Join(got, " ") != stops {
			t.Errorf("%s = %v, want %s", name, got, stops)
		}
	}
}

// The page has a copy of the table, for the strip in the choice of the ramp.
func TestRampsOfThePage(t *testing.T) {
	source, err := os.ReadFile("../../web/src/image/sidebar/ramps.ts")
	if err != nil {
		t.Fatal(err)
	}
	page := map[string]string{}
	for _, m := range regexp.MustCompile(`(\w+): '([#0-9a-f ]+)',`).FindAllStringSubmatch(string(source), -1) {
		page[m[1]] = m[2]
	}
	if !reflect.DeepEqual(page, domain.Ramps) {
		t.Errorf("ramps.ts = %v, want %v", page, domain.Ramps)
	}
}
