package raster

import (
	"context"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// The shade of flat land under a light of 45 degrees.
const flatShade = 181

var northWest = domain.Light{Azimuth: 315, Altitude: 45, Exaggeration: 1}

func hillshadeDisplay(light domain.Light) domain.Display {
	return domain.Display{Type: domain.DisplayHillshade, Bands: []int{1}, Light: light}
}

// elevation returns the values of an image, row by row.
func elevation(width, rows int, height func(col, row int) float64) []float32 {
	values := make([]float32, width*rows)
	for i := range values {
		values[i] = float32(height(i%width, i/width))
	}
	return values
}

// checkShade checks that each opaque pixel of the tile has about the shade want,
// and that there is one.
func checkShade(t *testing.T, path string, want, allowed int) {
	t.Helper()
	found := opaqueColours(t, path)
	if len(found) == 0 {
		t.Errorf("%s: no opaque pixel", filepath.Base(path))
	}
	for _, c := range found {
		if d := int(c[0]) - want; max(d, -d) > allowed || c[1] != c[0] || c[2] != c[0] {
			t.Errorf("%s: a pixel has the colour %v, want grey %d", filepath.Base(path), c, want)
			return
		}
	}
}

// centreShade is the shade in the middle of a hillshade of the image.
func centreShade(t *testing.T, height func(col, row int) float64) int {
	t.Helper()
	const side = 400
	src, _ := bandImage(t, side, [][]float32{elevation(side, side, height)}, utm(side, side)...)
	d := hillshadeDisplay(northWest)
	p, dir := showOn(t, src, d)
	path, col, row := displayAt(t, dir, p, d, zoomFor(t, p, "level-0.vrt"), side/2, side/2)
	return pixel(t, path, col, row)[0]
}

func TestHillshadeSlopes(t *testing.T) {
	t.Parallel()
	// 3 m for each pixel of 10 m, to the south and to the east.
	toNorthWest := centreShade(t, func(col, row int) float64 { return 3 * float64(col+row) })
	toSouthEast := centreShade(t, func(col, row int) float64 { return 3 * float64(800-col-row) })
	if toNorthWest < flatShade+20 || toSouthEast > flatShade-20 {
		t.Errorf("shade = %d for a fall to the north-west and %d to the south-east, want above and below %d",
			toNorthWest, toSouthEast, flatShade)
	}
}

// Flat land, and masked places that stay transparent. Their elevation is far from
// the others, so a mixture with it would change the shade beside them.
func TestHillshadeTransparent(t *testing.T) {
	t.Parallel()
	const side = 400
	land := halves[uint16](side, side, 9000, 100)
	hidden := halves[uint16](side, side, 0, 65535)
	nan := float32(math.NaN())
	floats := elevation(side, side, func(col, _ int) float64 { return 100 })
	for i := range floats {
		if i%side < side/2 {
			floats[i] = nan
		}
	}
	full := halves[uint16](side, side, 100, 100)
	tests := []struct {
		name  string
		src   func(t *testing.T) string
		right bool // only the right half is opaque
	}{
		{"flat", imageOf([][]uint16{full}), false},
		{"internal mask", imageOf([][]uint16{land, hidden}, maskOption...), true},
		{"alpha band", imageOf([][]uint16{land, hidden}, "-colorinterp", "gray,alpha"), true},
		{"NoData", imageOf([][]uint16{land}, "-a_nodata", "9000"), true},
		{"NaN as NoData", imageOf([][]float32{floats}, "-a_nodata", "nan"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := hillshadeDisplay(northWest)
			p, dir := showOn(t, tt.src(t), d)
			for _, file := range []string{"level-0.vrt", "base.vrt"} {
				z := zoomFor(t, p, file)
				path, col, row := displayAt(t, dir, p, d, z, 3*side/4, side/2)
				checkColour(t, path, col, row, []int{flatShade, flatShade, flatShade})
				checkShade(t, path, flatShade, 3)
				if tt.right {
					path, col, row = displayAt(t, dir, p, d, z, side/4, side/2)
					checkColour(t, path, col, row, nil)
				}
			}
		})
	}
}

func imageOf[T uint16 | float32](bands [][]T, options ...string) func(t *testing.T) string {
	return func(t *testing.T) string {
		src, _ := bandImage(t, 400, bands, slices.Concat(utm(400, 400), options)...)
		return src
	}
}

// The alpha band can be chosen as elevation: the app cannot know what it holds.
func TestHillshadeOfAlphaBand(t *testing.T) {
	t.Parallel()
	const side = 400
	src, _ := bandImage(t, side, [][]uint16{halves[uint16](side, side, 100, 100), halves[uint16](side, side, 0, 65535)},
		append(utm(side, side), "-colorinterp", "gray,alpha")...)
	d := hillshadeDisplay(northWest)
	d.Bands = []int{2}
	p, dir := showOn(t, src, d)
	path, col, row := displayAt(t, dir, p, d, zoomFor(t, p, "level-0.vrt"), 3*side/4, side/2)
	checkColour(t, path, col, row, []int{flatShade, flatShade, flatShade})
}

// The light and shadow of one tile and of one large picture differ by at most 1,
// also at the borders between tiles.
func TestHillshadeNoTileBorders(t *testing.T) {
	t.Parallel()
	// Wide enough for a level-1.vrt.
	const width, height = 5000, 1200
	src, _ := bandImage(t, width, [][]float32{terrain(width, height)}, utm(width, height)...)
	checkTileBorders(t, src, "level-0.vrt", "level-1.vrt", "base.vrt")
}

func TestHillshadeNoTileBordersControlPoints(t *testing.T) {
	t.Parallel()
	const side = 1000
	// A net that is bent, so that the thin plate spline is not a plane.
	options := []string{"-a_srs", "EPSG:4326"}
	for row := range 3 {
		for col := range 3 {
			bend := 0.002 * float64((col*row)%3)
			options = append(options, "-gcp", strconv.Itoa(col*side/2), strconv.Itoa(row*side/2),
				fmt.Sprint(120+0.05*float64(col)+bend), fmt.Sprint(15-0.05*float64(row)+bend))
		}
	}
	src, _ := bandImage(t, side, [][]float32{terrain(side, side)}, options...)
	checkTileBorders(t, src, "level-0.vrt", "base.vrt")
}

// terrain has hills and small bumps, so that a shifted or mixed value shows.
func terrain(width, height int) []float32 {
	return elevation(width, height, func(col, row int) float64 {
		x, y := float64(col), float64(row)
		return 300*math.Sin(x/170)*math.Cos(y/230) + 40*math.Sin(x/23+y/31) + 4*math.Sin(x/3)*math.Sin(y/4)
	})
}

// checkTileBorders compares four tiles of the zooms that read each file with one
// large hillshade, whose positions are exact.
func checkTileBorders(t *testing.T, src string, files ...string) {
	t.Helper()
	light := domain.Light{Azimuth: 315, Altitude: 45, Exaggeration: 3}
	d := hillshadeDisplay(light)
	p, dir := showOn(t, src, d)
	ctx := context.Background()
	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			z := zoomFor(t, p, file)
			// Four tiles around the middle of the image, or those that hold it.
			step := domain.TileSize * domain.PixelWidth(z)
			x := max(0, int(math.Round(((p.Extent[0]+p.Extent[2])/2+domain.WorldHalf)/step))-1)
			y := max(0, int(math.Round((domain.WorldHalf-(p.Extent[1]+p.Extent[3])/2)/step))-1)

			// One picture of the four tiles, with the same margin.
			const large = 2*domain.TileSize + 2
			first, last := domain.TileBounds(z, x, y), domain.TileBounds(z, x+1, y+1)
			m := domain.PixelWidth(z)
			extent := [4]float64{first[0] - m, last[1] - m, last[2] + m, first[3] + m}
			_, resampling := tileSource(p, z)
			if resampling == gdal.Nearest {
				resampling = gdal.Bilinear
			}
			tmp := t.TempDir()
			dem, shade := filepath.Join(tmp, "dem.tif"), filepath.Join(tmp, "shade.tif")
			noData := -99999.0
			err := testRenderer.gdal().Warp(ctx, gdal.Input{Path: filepath.Join(displayFolder(dir, d), file), Upload: true},
				dem, gdal.WarpOptions{Format: gdal.GTiff, DataType: gdal.Float32, NoData: &noData, To: gdal.WebMercator,
					Extent: &extent, Size: &gdal.Size{Width: large, Height: large}, Resampling: resampling, Exact: true,
					ControlPoints: p.Source == domain.SourceControlPoints})
			if err != nil {
				t.Fatal(err)
			}
			err = testRenderer.gdal().Hillshade(ctx, gdal.Input{Path: dem}, shade, gdal.HillshadeOptions{
				Azimuth: 315, Altitude: 45, Exaggeration: 3, Scale: domain.LatitudeFactor(p.Extent)})
			if err != nil {
				t.Fatal(err)
			}
			want := rawPixels(t, shade)

			worst, over, seen := 0, 0, 0
			for ty := range 2 {
				for tx := range 2 {
					tile, err := testRenderer.shade(ctx, displayFolder(dir, d), p, light, z, x+tx, y+ty, t.TempDir())
					if err != nil {
						t.Fatal(err)
					}
					got := rawPixels(t, tile)
					for row := 1; row <= domain.TileSize; row++ {
						for col := 1; col <= domain.TileSize; col++ {
							a := int(got[row*(domain.TileSize+2)+col])
							b := int(want[(ty*domain.TileSize+row)*large+tx*domain.TileSize+col])
							if a != 0 {
								seen++
							}
							worst = max(worst, a-b, b-a)
							if a-b > 1 || b-a > 1 {
								over++
							}
						}
					}
				}
			}
			t.Logf("zoom %d: largest difference %d, %d of %d pixels with data differ by more than 1", z, worst, over, seen)
			if seen == 0 || worst > 1 {
				t.Errorf("zoom %d: largest difference %d in %d pixels, %d with data; want at most 1", z, worst, over, seen)
			}
		})
	}
}

func TestHillshadeControlPoints(t *testing.T) {
	t.Parallel()
	d := hillshadeDisplay(northWest)
	p, dir := showOn(t, controlPoints(t), d)
	for _, file := range []string{"level-0.vrt", "base.vrt"} {
		z := zoomFor(t, p, file)
		side := domain.TileSize * domain.PixelWidth(z)
		x := int(math.Floor(((p.Extent[0]+p.Extent[2])/2 + domain.WorldHalf) / side))
		y := int(math.Floor((domain.WorldHalf - (p.Extent[1]+p.Extent[3])/2) / side))
		path := filepath.Join(t.TempDir(), "tile.webp")
		if err := testRenderer.DisplayTile(context.Background(), dir, p, d, z, x, y, path); err != nil {
			t.Fatalf("%s: DisplayTile() error: %v", file, err)
		}
		if len(opaqueColours(t, path)) == 0 {
			t.Errorf("%s: no opaque pixel", file)
		}
	}
}

// The files of a tile are removed, also when a command fails.
func TestHillshadeTemporaryFiles(t *testing.T) {
	t.Parallel()
	const side = 400
	src, _ := bandImage(t, side, [][]float32{elevation(side, side, func(col, _ int) float64 { return float64(col) })},
		utm(side, side)...)
	d := hillshadeDisplay(northWest)
	p, dir := showOn(t, src, d)
	z := p.MaxZoom
	mx, my := (p.Extent[0]+p.Extent[2])/2, (p.Extent[1]+p.Extent[3])/2
	step := domain.TileSize * domain.PixelWidth(z)
	x, y := int(math.Floor((mx+domain.WorldHalf)/step)), int(math.Floor((domain.WorldHalf-my)/step))
	// 0 makes no command late; 1 to 3 each of the commands of a tile.
	for late := range 4 {
		r, count := lateCommand(late)
		out := t.TempDir()
		err := r.DisplayTile(context.Background(), dir, p, d, z, x, y, filepath.Join(out, "tile.webp"))
		if late == 0 {
			if err != nil || *count != 3 {
				t.Fatalf("DisplayTile() = %v after %d commands, want 3", err, *count)
			}
		} else {
			checkKinds(t, err, domain.ErrTimeout)
		}
		for _, name := range fileNames(t, out) {
			if name != "tile.webp" {
				t.Errorf("command %d late: %s is left", late, name)
			}
		}
	}
}

// The small picture of a hillshade has the elevation the same way up as the
// image.
func TestHillshadePictureOrientation(t *testing.T) {
	t.Parallel()
	const side = 400
	src, _ := bandImage(t, side, [][]uint16{topBottom(side, side, 100, 900)}, utm(side, side)...)
	d := hillshadeDisplay(northWest)
	_, dir := showOn(t, src, d)
	picture := filepath.Join(dir, "displays", d.Key(), "picture.tif")
	for _, at := range []struct{ row, want int }{{side / 4, 100}, {3 * side / 4, 900}} {
		if got := pixel(t, picture, side/2, at.row)[0]; got != at.want {
			t.Errorf("row %d of picture.tif = %d, want %d", at.row, got, at.want)
		}
	}
}

// topBottom is halves, but for the top and the bottom.
func topBottom(width, height int, top, bottom uint16) []uint16 {
	values := make([]uint16, width*height)
	for i := range values {
		values[i] = bottom
		if i/width < height/2 {
			values[i] = top
		}
	}
	return values
}

// A level above 0 and a small picture have fewer pixels than the image. Masked
// elevation must not mix into them there either.
func TestHillshadeTransparentReduced(t *testing.T) {
	t.Parallel()
	const width, height = 5000, 1000
	land := halves[uint16](width, height, 9000, 100)
	hidden := halves[uint16](width, height, 0, 65535)
	for _, tt := range []struct {
		name    string
		bands   [][]uint16
		options []string
	}{
		{"internal mask", [][]uint16{land, hidden}, maskOption},
		{"alpha band", [][]uint16{land, hidden}, []string{"-colorinterp", "gray,alpha"}},
		{"NoData", [][]uint16{land}, []string{"-a_nodata", "9000"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src, _ := bandImage(t, width, tt.bands, append(utm(width, height), tt.options...)...)
			d := hillshadeDisplay(northWest)
			p, dir := showOn(t, src, d)
			for _, file := range []string{"level-1.vrt", "base.vrt"} {
				z := zoomFor(t, p, file)
				path, col, row := displayAt(t, dir, p, d, z, 3*width/4, height/2)
				checkColour(t, path, col, row, []int{flatShade, flatShade, flatShade})
				checkShade(t, path, flatShade, 3)
				path, col, row = displayAt(t, dir, p, d, z, width/4, height/2)
				checkColour(t, path, col, row, nil)
			}
		})
	}
}
