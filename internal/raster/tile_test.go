package raster

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// makeTile writes one tile into a new folder.
func makeTile(t *testing.T, dir string, p domain.Placement, z, x, y int) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "tile.webp")
	if err := testRenderer.Tile(context.Background(), dir, p, z, x, y, dst); err != nil {
		t.Fatalf("Tile(%d, %d, %d) error: %v", z, x, y, err)
	}
	return dst
}

// tileAt makes the tile at zoom z that has the map position (mx, my), and
// returns the pixel of that position in the tile.
func tileAt(t *testing.T, dir string, p domain.Placement, z int, mx, my float64) (path string, col, row int) {
	t.Helper()
	side := domain.TileSize * domain.PixelWidth(z)
	x := int(math.Floor((mx + domain.WorldHalf) / side))
	y := int(math.Floor((domain.WorldHalf - my) / side))
	bounds := domain.TileBounds(z, x, y)
	col = int((mx - bounds[0]) / domain.PixelWidth(z))
	row = int((bounds[3] - my) / domain.PixelWidth(z))
	return makeTile(t, dir, p, z, x, y), col, row
}

// checkSameColour compares the block at (col, row) of a tile with the block at
// (x, y) of the preview.
func checkSameColour(t *testing.T, tile string, col, row int, preview string, x, y int) {
	t.Helper()
	const allowed = 10
	got, want := blockColour(t, tile, col, row), blockColour(t, preview, x, y)
	t.Logf("tile %v, preview %v", got, want)
	for i := range 3 {
		if d := got[i] - want[i]; d < -allowed || d > allowed {
			t.Errorf("colour of the tile = %v, preview %v", got, want)
			return
		}
	}
}

// marker makes a black 400 x 400 image with a white 3 x 3 block, whose centre is
// pixel (100.5, 300.5). options give its position.
func marker(t *testing.T, options ...string) string {
	t.Helper()
	const side = 400
	pixels := make([]byte, side*side)
	for y := 299; y <= 301; y++ {
		for x := 99; x <= 101; x++ {
			pixels[y*side+x] = 255
		}
	}
	dir := t.TempDir()
	source, src := filepath.Join(dir, "marker.pgm"), filepath.Join(dir, "marker.tif")
	pgm := append(fmt.Appendf(nil, "P5\n%d %d\n255\n", side, side), pixels...)
	if err := os.WriteFile(source, pgm, 0o600); err != nil {
		t.Fatal(err)
	}
	gdaltest.Run(t, "gdal_translate", append(options, source, src)...)
	return src
}

// checkMarker makes the tile at MaxZoom that has (mx, my), and checks that the
// centre of its white pixels is at most allowed image pixels from there.
func checkMarker(t *testing.T, dir string, p domain.Placement, mx, my, allowed float64) {
	t.Helper()
	path, col, row := tileAt(t, dir, p, p.MaxZoom, mx, my)
	data := rawPixels(t, path) // one band after the other; the first is red
	var sumX, sumY, count int
	for i, v := range data[:domain.TileSize*domain.TileSize] {
		if v <= 127 {
			continue
		}
		x, y := i%domain.TileSize, i/domain.TileSize
		if x == 0 || y == 0 || x == domain.TileSize-1 || y == domain.TileSize-1 {
			t.Fatalf("the marker touches the edge of the tile at (%d,%d): move it", x, y)
		}
		sumX, sumY, count = sumX+x, sumY+y, count+1
	}
	if count == 0 {
		t.Fatalf("no white pixel in the tile, want the marker near (%d,%d)", col, row)
	}
	// The west and north edges of the tile.
	side := domain.TileSize * domain.PixelWidth(p.MaxZoom)
	west := math.Floor((mx+domain.WorldHalf)/side)*side - domain.WorldHalf
	north := domain.WorldHalf - math.Floor((domain.WorldHalf-my)/side)*side
	// The centre of a pixel is half a pixel after its corner.
	gotX := west + (float64(sumX)/float64(count)+0.5)*domain.PixelWidth(p.MaxZoom)
	gotY := north - (float64(sumY)/float64(count)+0.5)*domain.PixelWidth(p.MaxZoom)
	wrong := math.Hypot(gotX-mx, gotY-my) / p.Resolution
	t.Logf("zoom %d: the marker is %.3f image pixels from its place", p.MaxZoom, wrong)
	if wrong > allowed {
		t.Errorf("the marker is %.3f image pixels wrong, want at most %v", wrong, allowed)
	}
}

func TestTilePosition(t *testing.T) {
	t.Parallel()
	upright := func(crs, ullr string) []string {
		return append([]string{"-a_srs", crs, "-a_ullr"}, strings.Fields(ullr)...)
	}
	tests := []struct {
		name    string
		options []string
	}{
		{"UTM 33N", upright("EPSG:32633", "600000 7000000 604000 6996000")},
		{"WGS 84", upright("EPSG:4326", "15 63.1 15.08 63.02")},
		{"Singapore SVY21", upright("EPSG:3414", "28000 34000 32000 30000")},
		{"Web Mercator", upright("EPSG:3857", "1600000 9000000 1604000 8996000")},
		{"rotated by 30 degrees", append([]string{"-a_srs", "EPSG:32633", "-a_gt"},
			strings.Fields("600000 8.660254 5 7000000 5 -8.660254")...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src := marker(t, tt.options...)
			p, dir := place(t, src)
			if !p.Placed {
				t.Fatalf("PrepareMap() = %+v, want placed", p)
			}
			mx, my := gdaltest.Transform(t, 100.5, 300.5, src)
			checkMarker(t, dir, p, mx, my, 0.5)
		})
	}
}

// A control point that is not on a regular grid must still be at its place. A
// method that only fits a plane through the points misses it.
func TestTileControlPoints(t *testing.T) {
	t.Parallel()
	// 10 m for each pixel. The last point is the marker, 200 m east of the
	// place that the four corners give.
	options := []string{"-a_srs", "EPSG:32633"}
	for _, gcp := range []string{"0 0 600000 7000000", "400 0 604000 7000000", "0 400 600000 6996000",
		"400 400 604000 6996000", "100.5 300.5 601205 6996995"} {
		options = append(options, append([]string{"-gcp"}, strings.Fields(gcp)...)...)
	}
	p, dir := place(t, marker(t, options...))
	if !p.Placed || p.Source != domain.SourceControlPoints {
		t.Fatalf("PrepareMap() = %+v, want placed by control points", p)
	}
	mx, my := gdaltest.Transform(t, 601205, 6996995, "-s_srs", "EPSG:32633")
	checkMarker(t, dir, p, mx, my, 1)
}

// checkTransparent checks that no pixel of a tile can be seen.
func checkTransparent(t *testing.T, path string) {
	t.Helper()
	data := rawPixels(t, path)
	if len(data) != 4*domain.TileSize*domain.TileSize {
		t.Fatalf("tile has %d values, want 4 bands", len(data))
	}
	if !bytes.Equal(data[3*domain.TileSize*domain.TileSize:], make([]byte, domain.TileSize*domain.TileSize)) {
		t.Error("some pixels are not transparent")
	}
}

func TestTile(t *testing.T) {
	t.Parallel()

	t.Run("RGB", func(t *testing.T) {
		t.Parallel()
		src := testdata("multispectral_4band.tif")
		p, dir := place(t, src)

		mx, my := gdaltest.Transform(t, 2, 2, src)
		corner, col, row := tileAt(t, dir, p, p.MinZoom, mx, my)
		checkSize(t, corner, domain.TileSize, domain.TileSize)
		checkColour(t, corner, col, row, nil)

		mx, my = gdaltest.Transform(t, 240, 240, src)
		centre, col, row := tileAt(t, dir, p, p.MinZoom, mx, my)
		checkSameColour(t, centre, col, row, filepath.Join(dir, "preview.webp"), 240, 240)
	})

	// Every pixel is opaque, so preview.webp has 3 bands.
	t.Run("opaque image", func(t *testing.T) {
		t.Parallel()
		src := testdata("scene_c_utm.tif")
		p, dir := place(t, src)
		if n := len(pictureInfo(t, filepath.Join(dir, "preview.webp")).Bands); n != 3 {
			t.Fatalf("preview has %d bands, want 3", n)
		}
		if file, _ := tileSource(p, p.MinZoom-2); file != baseFile {
			t.Fatalf("zoom %d uses %s, want %s", p.MinZoom-2, file, baseFile)
		}
		for _, z := range []int{p.MinZoom, p.MinZoom - 2} {
			mx, my := gdaltest.Transform(t, -20, -20, src)
			outside, col, row := tileAt(t, dir, p, z, mx, my)
			checkColour(t, outside, col, row, nil)

			mx, my = gdaltest.Transform(t, 200, 200, src)
			inside, col, row := tileAt(t, dir, p, z, mx, my)
			if got := pixel(t, inside, col, row); len(got) == 4 && got[3] != 255 {
				t.Errorf("zoom %d: pixel inside = %v, want opaque", z, got)
			}
		}
	})

	colours := []struct {
		name    string
		options []string
		left    []int // colour of the value 0; nil means transparent
	}{
		{"colour table", nil, []int{0, 0, 0}},
		{"colour table with NoData", []string{"-a_nodata", "0"}, nil},
	}
	for _, tt := range colours {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			options := append([]string{"-a_srs", "EPSG:32651", "-a_ullr", "500000", "1700000", "506000", "1697000"},
				tt.options...)
			src := classMap(t, options...)
			p, dir := place(t, src)
			// The first zoom, from the closest one, that uses base.vrt.
			small := p.MaxZoom
			for file, _ := tileSource(p, small); file != baseFile; file, _ = tileSource(p, small) {
				small--
			}
			want := [][]int{tt.left, {255, 255, 255}, {255, 0, 0}}
			for _, z := range []int{p.MaxZoom, small} {
				for i, colour := range want {
					mx, my := gdaltest.Transform(t, float64(100+200*i), 150, src)
					path, col, row := tileAt(t, dir, p, z, mx, my)
					checkColour(t, path, col, row, colour)
				}
			}
		})
	}

	t.Run("9000 x 9000 pixels", func(t *testing.T) {
		t.Parallel()
		src := translate(t, "multispectral_4band.tif", "-outsize", "9000", "9000",
			"-co", "COMPRESS=DEFLATE", "-co", "TILED=YES")
		p, dir := place(t, src)
		mx, my := gdaltest.Transform(t, 4500, 4500, src)
		// The preview is 2048 x 2048, so this is the same point.
		preview, at := filepath.Join(dir, "preview.webp"), 4500*previewSide/9000
		// The first zoom, from the closest one, that uses level-1.vrt.
		middle := p.MaxZoom
		for file, _ := tileSource(p, middle); file != "level-1.vrt" && middle > p.MinZoom; file, _ = tileSource(p, middle) {
			middle--
		}
		for _, tt := range []struct {
			z    int
			file string
		}{{p.MinZoom, baseFile}, {middle, "level-1.vrt"}, {p.MaxZoom, "level-0.vrt"}} {
			if file, _ := tileSource(p, tt.z); file != tt.file {
				t.Errorf("zoom %d uses %s, want %s", tt.z, file, tt.file)
			}
			path, col, row := tileAt(t, dir, p, tt.z, mx, my)
			if got := pixel(t, path, col, row); len(got) == 4 && got[3] != 255 {
				t.Errorf("zoom %d: pixel at the centre = %v, want opaque", tt.z, got)
			}
			t.Logf("zoom %d, %s", tt.z, tt.file)
			checkSameColour(t, path, col, row, preview, at, at)
		}
	})

	// One pixel is one metre, from 0,0 to the east and south.
	t.Run("no position", func(t *testing.T) {
		t.Parallel()
		p, dir := place(t, testdata("scene_a_no_crs.tif"))
		if !p.Placed {
			t.Fatalf("PrepareMap() = %+v, want placed", p)
		}
		path, col, row := tileAt(t, dir, p, p.MaxZoom, 240, -240)
		checkSameColour(t, path, col, row, filepath.Join(dir, "preview.webp"), 240, 240)
	})

	// Degrees read as metres: the whole image is 4 cm wide.
	t.Run("degrees without a CRS", func(t *testing.T) {
		t.Parallel()
		p, dir := place(t, translate(t, "scene_b_nodata.tif", "-a_srs", "none"))
		if !p.Placed {
			t.Fatalf("PrepareMap() = %+v, want placed", p)
		}
		// The preview has the size of the image.
		mx, my := p.Extent[0]+240*p.Resolution, p.Extent[3]-240*p.Resolution
		path, col, row := tileAt(t, dir, p, 32, mx, my)
		if got := pixel(t, path, col, row); len(got) == 4 && got[3] != 255 {
			t.Errorf("pixel = %v, want opaque", got)
		}
		checkSameColour(t, path, col, row, filepath.Join(dir, "preview.webp"), 240, 240)
	})

	// The points of each level need the CRS of the map, or GDAL cannot warp it.
	// classMap has vertical thirds, and the second file a colour table.
	t.Run("local CRS, control points", func(t *testing.T) {
		t.Parallel()
		classes := classMap(t, "-outsize", "5000", "2500")
		src := filepath.Join(t.TempDir(), "local.tif")
		options := []string{"-a_srs", localCRS}
		for _, gcp := range []string{"0 0 1000 5000", "5000 0 6000 5000", "0 2500 1000 2500", "5000 2500 6000 2500"} {
			options = append(options, append([]string{"-gcp"}, strings.Fields(gcp)...)...)
		}
		gdaltest.Run(t, "gdal_translate", append(options, classes, src)...)
		p, dir := place(t, src)
		if !p.Placed || p.Source != domain.SourceControlPoints || p.Levels != 2 {
			t.Fatalf("PrepareMap() = %+v, want placed by control points with 2 levels", p)
		}
		used := map[string]bool{}
		for z := p.MaxZoom; z >= p.MinZoom; z-- {
			file, _ := tileSource(p, z)
			used[file] = true
			// The middle of the white and of the red third.
			for x, colour := range map[float64][]int{3500: {255, 255, 255}, 5000: {255, 0, 0}} {
				path, col, row := tileAt(t, dir, p, z, x, 3750)
				checkColour(t, path, col, row, colour)
			}
		}
		if !used["level-0.vrt"] || !used["level-1.vrt"] {
			t.Errorf("tiles used %v, want both levels", used)
		}
	})

	// Without a colour table, the level files read the upload itself.
	t.Run("local CRS, control points, no colour table", func(t *testing.T) {
		t.Parallel()
		src := translate(t, "scene_a_no_crs.tif", append([]string{"-a_srs", localCRS}, sitePoints()...)...)
		p, dir := place(t, src)
		if !p.Placed || p.Source != domain.SourceControlPoints {
			t.Fatalf("PrepareMap() = %+v, want placed by control points", p)
		}
		// Pixel (240, 240).
		path, col, row := tileAt(t, dir, p, p.MaxZoom, 1600, 4400)
		checkSameColour(t, path, col, row, filepath.Join(dir, "preview.webp"), 240, 240)
	})

	t.Run("far from the image", func(t *testing.T) {
		t.Parallel()
		p, dir := place(t, testdata("multispectral_4band.tif"))
		for _, z := range []int{p.MinZoom, p.MaxZoom} {
			checkTransparent(t, makeTile(t, dir, p, z, 0, 0))
		}
	})
}

func TestTileSource(t *testing.T) {
	t.Parallel()
	// One image pixel is as wide as a tile pixel at zoom 14.
	p := domain.Placement{Resolution: domain.PixelWidth(14), Levels: 3}
	tests := []struct {
		z          int
		file       string
		resampling gdal.Resampling
	}{
		{18, "level-0.vrt", "near"}, // tile pixels smaller than image pixels
		{14, "level-0.vrt", "near"},
		{13, "level-1.vrt", "near"},
		{12, "level-2.vrt", "near"},
		{11, "base.vrt", "average"}, // level 3 is not made
		{0, "base.vrt", "average"},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.z), func(t *testing.T) {
			t.Parallel()
			file, resampling := tileSource(p, tt.z)
			if file != tt.file || resampling != tt.resampling {
				t.Errorf("tileSource(%d) = %s, %s, want %s, %s", tt.z, file, resampling, tt.file, tt.resampling)
			}
		})
	}
}
