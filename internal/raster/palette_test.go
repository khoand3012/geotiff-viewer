package raster

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// classMap makes a 600 x 300 TIFF with a colour table. From left to right it has
// three equal parts, with the values 0 (black), 1 (white) and 2 (red).
func classMap(t *testing.T, options ...string) string {
	t.Helper()
	const width, height = 600, 300
	var row []byte
	for value := range 3 {
		row = append(row, bytes.Repeat([]byte{byte(value)}, width/3)...)
	}
	pgm := append(fmt.Appendf(nil, "P5\n%d %d\n255\n", width, height), bytes.Repeat(row, height)...)
	vrt := fmt.Sprintf(`<VRTDataset rasterXSize="%d" rasterYSize="%d">
  <VRTRasterBand dataType="Byte" band="1">
    <ColorInterp>Palette</ColorInterp>
    <ColorTable>
      <Entry c1="0" c2="0" c3="0" c4="255"/>
      <Entry c1="255" c2="255" c3="255" c4="255"/>
      <Entry c1="255" c2="0" c3="0" c4="255"/>
    </ColorTable>
    <SimpleSource>
      <SourceFilename relativeToVRT="1">classes.pgm</SourceFilename>
      <SourceBand>1</SourceBand>
    </SimpleSource>
  </VRTRasterBand>
</VRTDataset>`, width, height)

	dir := t.TempDir()
	for name, content := range map[string][]byte{"classes.pgm": pgm, "classes.vrt": []byte(vrt)} {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	src := filepath.Join(dir, "classes.tif")
	gdaltest.Run(t, "gdal_translate", append(options, filepath.Join(dir, "classes.vrt"), src)...)
	return src
}

// checkColour allows the small loss of WebP. A want of nil means transparent.
// WebP has no alpha band when every pixel is opaque.
func checkColour(t *testing.T, path string, x, y int, want []int) {
	t.Helper()
	const allowed = 5
	got := pixel(t, path, x, y)
	if want == nil {
		if len(got) != 4 || got[3] != 0 {
			t.Errorf("%s pixel (%d,%d) = %v, want alpha 0", filepath.Base(path), x, y, got)
		}
		return
	}
	ok := len(got) == 3 || (len(got) == 4 && got[3] == 255)
	for i := 0; ok && i < 3; i++ {
		ok = max(got[i]-want[i], want[i]-got[i]) <= allowed
	}
	if !ok {
		t.Errorf("%s pixel (%d,%d) = %v, want %v and opaque", filepath.Base(path), x, y, got, want)
	}
}

func TestColourTable(t *testing.T) {
	black, white, red := []int{0, 0, 0}, []int{255, 255, 255}, []int{255, 0, 0}

	tests := []struct {
		name    string
		options []string
		left    []int // colour of the value 0; nil means transparent
	}{
		{"8-bit", nil, black},
		{"16-bit", []string{"-ot", "UInt16"}, black},
		{"NoData", []string{"-a_nodata", "0"}, nil},
		{"internal mask", []string{"--config", "GDAL_TIFF_INTERNAL_MASK", "YES", "-mask", "1"}, nil},
		{"wider than the preview", []string{"-outsize", "3000", "1500"}, black},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := classMap(t, tt.options...)
			_, dir := render(t, src)
			size := pictureInfo(t, src)
			// The whole image, and only its white and red parts.
			whole := region(t, src, dir, domain.Window{X: 0, Y: 0, Width: size.Width, Height: size.Height})
			part := region(t, src, dir, domain.Window{X: size.Width / 3, Y: 0, Width: size.Width / 3 * 2, Height: size.Height})

			for _, path := range []string{
				filepath.Join(dir, "preview.webp"), filepath.Join(dir, "thumbnail.webp"), whole,
			} {
				picture := pictureInfo(t, path)
				w, y := picture.Width, picture.Height/2
				checkColour(t, path, w/6, y, tt.left)
				checkColour(t, path, w/2, y, white)
				checkColour(t, path, w*5/6, y, red)
			}
			picture := pictureInfo(t, part)
			checkColour(t, part, picture.Width/4, picture.Height/2, white)
			checkColour(t, part, picture.Width*3/4, picture.Height/2, red)
		})
	}
}
