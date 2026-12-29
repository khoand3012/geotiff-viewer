package domain_test

import (
	"errors"
	"math"
	"testing"

	"geotiff-viewer/internal/domain"
)

func hillshade(azimuth, altitude, exaggeration float64) domain.Display {
	return domain.Display{Type: domain.DisplayHillshade, Bands: []int{1},
		Light: domain.Light{Azimuth: azimuth, Altitude: altitude, Exaggeration: exaggeration}}
}

func TestLatitudeFactor(t *testing.T) {
	// 60 degrees north or south in Web Mercator metres.
	sixty := domain.WorldHalf / math.Pi * math.Log(2+math.Sqrt(3))
	for _, tt := range []struct {
		extent [4]float64
		want   float64
	}{
		{[4]float64{0, -1000, 10, 1000}, 1},
		{[4]float64{0, sixty - 500, 10, sixty + 500}, 0.5},
		{[4]float64{0, -sixty - 500, 10, -sixty + 500}, 0.5},
	} {
		if got := domain.LatitudeFactor(tt.extent); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("LatitudeFactor(%v) = %v, want %v", tt.extent, got, tt.want)
		}
	}
}

func TestHillshadeCheck(t *testing.T) {
	bands := make([]domain.Band, 2)
	for _, d := range []domain.Display{hillshade(315, 45, 1), hillshade(0, 0, 0.1), hillshade(360, 90, 100)} {
		if err := d.Check(bands); err != nil {
			t.Errorf("Check(%+v) error: %v", d.Light, err)
		}
	}
	ranged, ramped, limited, two, third := hillshade(315, 45, 1), hillshade(315, 45, 1), hillshade(315, 45, 1),
		hillshade(315, 45, 1), hillshade(315, 45, 1)
	ranged.Ranges = [][2]float64{{0, 1}}
	ramped.Ramp = "viridis"
	limited.Limits = []float64{1}
	two.Bands = []int{1, 2}
	third.Bands = []int{3}
	lit := grey(1, 0, 1)
	lit.Light.Altitude = 45
	nan, inf := math.NaN(), math.Inf(1)
	for name, d := range map[string]domain.Display{
		"azimuth below 0": hillshade(-1, 45, 1), "azimuth above 360": hillshade(360.5, 45, 1),
		"altitude below 0": hillshade(0, -0.5, 1), "altitude above 90": hillshade(0, 91, 1),
		"no exaggeration": hillshade(0, 45, 0), "exaggeration below 0.1": hillshade(0, 45, 0.09),
		"exaggeration above 100": hillshade(0, 45, 101),
		"NaN azimuth":            hillshade(nan, 45, 1), "NaN altitude": hillshade(0, nan, 1),
		"NaN exaggeration": hillshade(0, 45, nan), "infinite exaggeration": hillshade(0, 45, inf),
		"a range": ranged, "a ramp": ramped, "limits": limited, "two bands": two,
		"a band that the image does not have": third, "grey with a light": lit,
	} {
		if err := d.Check(bands); !errors.Is(err, domain.ErrDisplay) {
			t.Errorf("%s: Check() error = %v, want ErrDisplay", name, err)
		}
	}
}

// One display has one address, and the light does not change its files.
func TestHillshadeAddress(t *testing.T) {
	d := hillshade(315, 45, 1)
	if got, want := d.Query(), "type=hillshade&band=1&azimuth=315&altitude=45&z=1"; got != want {
		t.Errorf("Query() = %q, want %q", got, want)
	}
	negative := hillshade(math.Copysign(0, -1), math.Copysign(0, -1), 2.50)
	if got, want := negative.Query(), "type=hillshade&band=1&azimuth=0&altitude=0&z=2.5"; got != want {
		t.Errorf("Query() = %q, want %q", got, want)
	}
	if d.Key() != negative.Key() {
		t.Errorf("Key() of two lights = %q and %q, want one folder", d.Key(), negative.Key())
	}
	other := hillshade(315, 45, 1)
	other.Bands = []int{2}
	if d.Key() == other.Key() || d.Key() == grey(1, 0, 1).Key() {
		t.Errorf("Key() does not tell the band or the type")
	}
	if legend := d.Legend(); legend != nil {
		t.Errorf("Legend() = %+v, want none", legend)
	}
}
