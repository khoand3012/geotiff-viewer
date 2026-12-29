package raster

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/gdal/gdaltest"
)

var update = flag.Bool("update", false, "write testdata/commands.golden")

// optionValues is the number of values of each option that the program uses.
var optionValues = map[string]int{
	"--config": 2, "-a_nodata": 1, "-a_srs": 1, "-a_ullr": 4, "-b": 1, "-co": 1, "-colorinterp": 1,
	"-dstalpha": 0, "-expand": 1, "-if": 1, "-json": 0, "-mask": 1, "-of": 1, "-oo": 1,
	"-ot": 1, "-output_xy": 0, "-outsize": 2, "-q": 0, "-r": 1,
	"-scale_1": 4, "-scale_2": 4, "-scale_3": 4, "-srcwin": 4, "-t_srs": 1,
	"-stats": 0, "-te": 4, "-to": 1, "-tps": 0, "-ts": 2,
	"-alt": 1, "-az": 1, "-et": 1, "-compute_edges": 0, "-dstnodata": 1, "-s": 1, "-z": 1,
}

var randomPart = regexp.MustCompile(`\b(render|map|region|band|stats|display|hillshade)-[0-9]+`)

// commandText writes one command in a form that does not change between runs.
// GDAL does not use the order of different options, so they are sorted. A
// repeated option keeps its order.
func commandText(t *testing.T, c gdal.Command, root string) string {
	t.Helper()
	clean := func(s string) string {
		s = strings.ReplaceAll(filepath.ToSlash(s), filepath.ToSlash(root), "<tmp>")
		return randomPart.ReplaceAllString(s, "$1-*")
	}
	var options [][]string
	var files []string
	for i := 0; i < len(c.Args); i++ {
		arg := c.Args[i]
		if !strings.HasPrefix(arg, "-") {
			files = append(files, arg)
			continue
		}
		n, known := optionValues[arg]
		if !known || i+n >= len(c.Args) {
			t.Fatalf("%s %v: option %s is not in optionValues, or has too few values", c.Tool, c.Args, arg)
		}
		options = append(options, c.Args[i:i+n+1])
		i += n
	}
	slices.SortStableFunc(options, func(a, b []string) int { return strings.Compare(a[0], b[0]) })

	text := c.Tool + "\n"
	for _, option := range options {
		text += "  " + clean(strings.Join(option, " ")) + "\n"
	}
	for _, file := range files {
		text += "  file " + clean(file) + "\n"
	}
	for _, env := range c.Env {
		text += "  env " + env + "\n"
	}
	if c.Stdin != "" {
		text += fmt.Sprintf("  stdin %q\n", c.Stdin)
	}
	return text
}

// recorder makes the folders of one case and writes the commands of its calls.
type recorder struct {
	t        *testing.T
	text     *strings.Builder
	root     string
	name     string
	commands []gdal.Command
	renderer Renderer
	// dir is the folder of the image, and src the original in it, as the server
	// stores them. out is for the files of Region and Tile.
	dir, src, out string
}

func newRecorder(t *testing.T, text *strings.Builder, root, name, src string) *recorder {
	t.Helper()
	r := &recorder{t: t, text: text, root: root, name: name}
	r.renderer = Renderer{Timeout: time.Minute, trace: func(c gdal.Command) {
		r.commands = append(r.commands, c)
	}}
	r.dir = filepath.Join(root, strings.ReplaceAll(name, " ", "-"), "image")
	r.out = filepath.Join(filepath.Dir(r.dir), "out")
	r.src = filepath.Join(r.dir, "original.tif")
	for _, dir := range []string{r.dir, r.out} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	copyFile(t, src, r.src)
	return r
}

// call runs one function and writes the block of its commands.
func (r *recorder) call(label string, f func() error) {
	r.t.Helper()
	r.commands = nil
	if err := f(); err != nil {
		r.t.Fatalf("%s: %s: %v", r.name, label, err)
	}
	fmt.Fprintf(r.text, "== %s: %s\n", r.name, label)
	for _, c := range r.commands {
		r.text.WriteString(commandText(r.t, c, r.root))
	}
}

// render records Inspect and Render.
func (r *recorder) render() {
	r.t.Helper()
	var info domain.Info
	r.call("Inspect", func() (err error) {
		info, err = r.renderer.Inspect(context.Background(), r.src)
		return err
	})
	r.call("Render", func() error {
		_, err := r.renderer.Render(context.Background(), r.src, info, r.dir)
		return err
	})
}

// setUp renders without a recording, for a case that starts at the map.
func (r *recorder) setUp() {
	r.t.Helper()
	info, err := testRenderer.Inspect(context.Background(), r.src)
	if err != nil {
		r.t.Fatal(err)
	}
	if _, err := testRenderer.Render(context.Background(), r.src, info, r.dir); err != nil {
		r.t.Fatal(err)
	}
}

func (r *recorder) prepareMap() (p domain.Placement) {
	r.t.Helper()
	r.call("PrepareMap", func() (err error) {
		p, err = r.renderer.PrepareMap(context.Background(), r.src, r.dir)
		return err
	})
	return p
}

func (r *recorder) region(label string, win domain.Window) {
	r.t.Helper()
	r.call("Region, "+label, func() error {
		return r.renderer.Region(context.Background(), r.src, r.dir, win, filepath.Join(r.out, "region.webp"))
	})
}

// tile records the tile at zoom z that has the centre of the image.
func (r *recorder) tile(label string, p domain.Placement, z int) {
	r.t.Helper()
	side := domain.TileSize * domain.PixelWidth(z)
	x := int(math.Floor(((p.Extent[0]+p.Extent[2])/2 + domain.WorldHalf) / side))
	y := int(math.Floor((domain.WorldHalf - (p.Extent[1]+p.Extent[3])/2) / side))
	r.call("Tile, "+label, func() error {
		return r.renderer.Tile(context.Background(), r.dir, p, z, x, y, filepath.Join(r.out, fmt.Sprintf("tile-%d.webp", z)))
	})
}

// emptyBand makes a 3-band Float32 file whose second band has no value to
// measure, so that only the other two bands are stretched. Their values have long
// fractions, so that the recording sees how a number is written.
func emptyBand(t *testing.T) string {
	t.Helper()
	const side = 100
	values := make([]float32, 3*side*side)
	for i := range values {
		values[i] = float32(i%side) / 7
		if i/(side*side) == 1 {
			values[i] = float32(math.NaN())
		}
	}
	var data bytes.Buffer
	if err := binary.Write(&data, binary.LittleEndian, values); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	raw, src := filepath.Join(dir, "image.raw"), filepath.Join(dir, "image.tif")
	header := "ENVI\nsamples = 100\nlines = 100\nbands = 3\nheader offset = 0\n" +
		"data type = 4\ninterleave = bsq\nbyte order = 0\n"
	for path, content := range map[string][]byte{raw: data.Bytes(), filepath.Join(dir, "image.hdr"): []byte(header)} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gdaltest.Run(t, "gdal_translate", "-q", raw, src)
	return src
}

// TestCommands compares every GDAL command of the program with a recording, so
// that a change of the code cannot change a command without notice. After a
// change that is meant, write the file again with -update.
func TestCommands(t *testing.T) {
	var text strings.Builder
	root := t.TempDir()
	record := func(name, src string) *recorder {
		return newRecorder(t, &text, root, name, src)
	}

	r := record("picture bands", translate(t, "multispectral_4band.tif",
		"-outsize", "5000", "1000", "-co", "COMPRESS=DEFLATE"))
	r.render()
	p := r.prepareMap()
	r.region("reduced", domain.Window{X: 10, Y: 20, Width: 3000, Height: 900})
	r.region("not reduced", domain.Window{X: 10, Y: 20, Width: 400, Height: 300})
	r.tile("from a level", p, p.MaxZoom)
	r.tile("from the base", p, p.MinZoom)

	r = record("8-bit colour", translate(t, "multispectral_4band.tif", "-ot", "Byte"))
	r.render()
	r.region("not reduced", domain.Window{X: 10, Y: 20, Width: 100, Height: 80})

	r = record("colour table", classMap(t, "-outsize", "5000", "2500", "-a_srs", "EPSG:32651",
		"-a_ullr", "500000", "1700000", "530000", "1685000"))
	r.render()
	r.prepareMap()
	r.region("reduced", domain.Window{X: 10, Y: 20, Width: 3000, Height: 900})
	r.region("not reduced", domain.Window{X: 10, Y: 20, Width: 400, Height: 300})

	r = record("control points", controlPoints(t))
	r.setUp()
	p = r.prepareMap()
	r.tile("from a level", p, p.MaxZoom)
	// MinZoom still reads level 0 for this small image.
	r.tile("from the base", p, p.MinZoom-1)

	// Odd sides, so that the points for gdaltransform have fractions.
	r = record("wide", translate(t, "scene_a_no_crs.tif", "-outsize", "401", "399",
		"-a_srs", "EPSG:4326", "-a_ullr", "-180", "90", "180", "-90"))
	r.setUp()
	r.prepareMap()

	r = record("wide control points", translate(t, "scene_a_no_crs.tif", "-a_srs", "EPSG:4326",
		"-gcp", "0", "0", "-60", "40", "-gcp", "400", "0", "60", "40",
		"-gcp", "0", "400", "-60", "-40", "-gcp", "400", "400", "60", "-40",
		"-gcp", "200", "200", "0", "0"))
	r.setUp()
	r.prepareMap()

	r = record("no CRS", testdata("scene_a_no_crs.tif"))
	r.setUp()
	r.prepareMap()

	// No thumbnail size: the preview is already small enough.
	r = record("small", translate(t, "scene_c_utm.tif", "-outsize", "200", "200"))
	r.render()

	r = record("band without values", emptyBand(t))
	r.render()

	// No size for the expanded colours: the image is not larger than the preview.
	r = record("small colour table", classMap(t))
	r.render()

	r = record("colour table with control points", classMap(t, "-a_srs", "EPSG:4326",
		"-gcp", "0", "0", "120", "15", "-gcp", "600", "0", "121", "15",
		"-gcp", "0", "300", "120", "14.5", "-gcp", "600", "300", "121", "14.5",
		"-gcp", "300", "150", "120.5", "14.75"))
	r.setUp()
	p = r.prepareMap()
	r.tile("from a level", p, p.MaxZoom)

	// The numbers of a band: whole numbers, and infinite values.
	bandNumbers := func(r *recorder) {
		r.t.Helper()
		r.call("BandNumbers", func() error {
			_, err := r.renderer.BandNumbers(context.Background(), r.src, r.dir, 1)
			return err
		})
	}
	bandNumbers(record("numbers of a large band", translate(t, "scene_c_utm.tif", "-outsize", "3000", "100")))
	inf := float32(math.Inf(1))
	src, _ := bandImage(t, 4, [][]float32{{1, inf, 2, 3}})
	bandNumbers(record("numbers of a band with infinite values", src))
	// With NoData the alpha band is the mask: GDAL's own mask then holds no alpha.
	src, _ = bandImage(t, 4, [][]uint16{{1, 100, 2, 3}, {255, 0, 255, 255}}, "-colorinterp", "gray,alpha",
		"-a_nodata", "9")
	bandNumbers(record("numbers of a band with an alpha band", src))

	// A display: its level files, its small picture, and a tile of each.
	shown := func(name, src string, d domain.Display) {
		t.Helper()
		r := record(name, src)
		r.setUp()
		p, err := testRenderer.PrepareMap(context.Background(), r.src, r.dir)
		if err != nil {
			t.Fatal(err)
		}
		r.call("PrepareDisplay", func() error {
			return r.renderer.PrepareDisplay(context.Background(), r.src, r.dir, p, d)
		})
		for _, at := range []struct {
			label string
			z     int
		}{{"from a level", p.MaxZoom}, {"from the base", zoomFor(t, p, baseFile)}} {
			side := domain.TileSize * domain.PixelWidth(at.z)
			x := int(math.Floor(((p.Extent[0]+p.Extent[2])/2 + domain.WorldHalf) / side))
			y := int(math.Floor((domain.WorldHalf - (p.Extent[1]+p.Extent[3])/2) / side))
			r.call("DisplayTile, "+at.label, func() error {
				return r.renderer.DisplayTile(context.Background(), r.dir, p, d, at.z, x, y,
					filepath.Join(r.out, fmt.Sprintf("tile-%d.webp", at.z)))
			})
		}
	}
	shown("display of three bands", translate(t, "multispectral_4band.tif",
		"-outsize", "5000", "1000", "-co", "COMPRESS=DEFLATE"),
		rgbDisplay([3]int{4, 3, 2}, [2]float64{0, 255}, [2]float64{80.5, 716}, [2]float64{7, 7}))
	shown("display of a colour table with control points", classMap(t, "-a_srs", "EPSG:4326",
		"-gcp", "0", "0", "120", "15", "-gcp", "600", "0", "121", "15",
		"-gcp", "0", "300", "120", "14.5", "-gcp", "600", "300", "121", "14.5",
		"-gcp", "300", "150", "120.5", "14.75"), greyDisplay(1, 0, 2))
	shown("display of classes", testdata("scene_c_utm.tif"), rampDisplay("viridis", 0, 255, 100, 200))
	shown("display of codes", testdata("scene_c_utm.tif"), codesDisplay(1, 9))
	shown("display of hillshade", testdata("scene_c_utm.tif"),
		hillshadeDisplay(domain.Light{Azimuth: 315, Altitude: 45, Exaggeration: 2.5}))
	// Without a real place, the latitude does not count.
	shown("display of hillshade without a place", testdata("scene_a_no_crs.tif"), hillshadeDisplay(northWest))

	got := text.String()
	golden := filepath.Join("testdata", "commands.golden")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	// Git can give the file CRLF line ends on Windows.
	want := strings.ReplaceAll(string(data), "\r\n", "\n")
	if got == want {
		return
	}
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(want, "\n")
	block := ""
	for i := range max(len(gotLines), len(wantLines)) {
		g, w := "", ""
		if i < len(gotLines) {
			g = gotLines[i]
		}
		if i < len(wantLines) {
			w = wantLines[i]
		}
		if strings.HasPrefix(w, "== ") {
			block = w
		}
		if g != w {
			t.Fatalf("the commands changed at line %d of %s (%s)\ngot:  %q\nwant: %q", i+1, golden, block, g, w)
		}
	}
}
