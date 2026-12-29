package raster

import (
	"slices"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// The colours of codes 1 and 9, and of "Other".
var codeColours = [][3]byte{{0x1b, 0x9e, 0x77}, {0xd9, 0x5f, 0x02}, {0xcc, 0xcc, 0xcc}}

func codesDisplay(codes ...int) domain.Display {
	d := domain.Display{Type: domain.DisplayCodes, Bands: []int{1}}
	for i, code := range codes {
		d.Colors = append(d.Colors, domain.CodeColor{Code: code, Color: codeColours[i]})
	}
	return d
}

// Averaged overviews hold codes that no pixel has, here 5. No tile may show them.
func TestDisplayCodesAveragedOverviews(t *testing.T) {
	t.Parallel()
	const width, height = 5000, 1000
	values := make([]uint8, width*height)
	for i := range values {
		// Single pixels, so that every reduced pixel would be a mixture.
		values[i] = 1 + 8*uint8((i%width+i/width)%2)
	}
	src, _ := bandImage(t, width, [][]uint8{values}, append(utm(width, height), "-co", "TILED=YES")...)
	gdaltest.Run(t, "gdaladdo", "-q", "-r", "average", src, "2", "4", "8")
	d := codesDisplay(1, 9)
	p, dir := showOn(t, src, d)

	for _, file := range []string{"level-0.vrt", "level-1.vrt", "base.vrt"} {
		z := zoomFor(t, p, file)
		path, _, _ := displayAt(t, dir, p, d, z, width/2, height/2)
		found := opaqueColours(t, path)
		if len(found) == 0 {
			t.Errorf("%s: no opaque pixel", file)
		}
		for _, c := range found {
			if !slices.Contains(codeColours[:2], c) {
				t.Errorf("%s: a pixel has the colour %v of no code of the file", file, c)
				break
			}
		}
	}
}

// Negative codes, a code that is not in the list, and NoData.
func TestDisplayCodesOther(t *testing.T) {
	t.Parallel()
	const width, height = 1000, 200
	src, _ := bandImage(t, width, [][]float32{stripes(width, height, -3, -2, 4, 0, -9999)},
		append(utm(width, height), "-a_nodata", "-9999")...)
	d := codesDisplay(-3, -2)
	p, dir := showOn(t, src, d)
	for _, file := range []string{"level-0.vrt", "base.vrt"} {
		z := zoomFor(t, p, file)
		for i, want := range []int{0, 1, 2, 2, -1} {
			x := (float64(i) + 0.5) * width / 5
			path, col, row := displayAt(t, dir, p, d, z, x, height/2)
			got := pixel(t, path, col, row)
			if want < 0 {
				checkColour(t, path, col, row, nil)
				continue
			}
			c := codeColours[want]
			if len(got) < 3 || !slices.Equal(got[:3], []int{int(c[0]), int(c[1]), int(c[2])}) {
				t.Errorf("%s: stripe %d = %v, want %v", file, i, got, c)
			}
		}
	}
}

// Masked pixels stay transparent.
func TestDisplayCodesMask(t *testing.T) {
	t.Parallel()
	const side = 400
	values := halves[uint8](side, side, 1, 9)
	hidden := halves[uint8](side, side, 0, 255)
	for name, options := range map[string][]string{
		"internal mask": maskOption, "alpha band": {"-colorinterp", "gray,alpha"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			src, _ := bandImage(t, side, [][]uint8{values, hidden}, append(utm(side, side), options...)...)
			d := codesDisplay(1, 9)
			p, dir := showOn(t, src, d)
			for _, file := range []string{"level-0.vrt", "base.vrt"} {
				z := zoomFor(t, p, file)
				path, col, row := displayAt(t, dir, p, d, z, side/4, side/2)
				checkColour(t, path, col, row, nil)
				path, col, row = displayAt(t, dir, p, d, z, 3*side/4, side/2)
				checkColour(t, path, col, row, []int{0xd9, 0x5f, 0x02})
			}
		})
	}
}
