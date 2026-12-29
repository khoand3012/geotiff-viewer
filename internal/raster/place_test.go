package raster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal/gdaltest"
)

// place renders src into a new folder, copies src there as original.tif, as the
// server stores it, and prepares the image for the map.
func place(t *testing.T, src string) (domain.Placement, string) {
	t.Helper()
	_, dir := render(t, src)
	original := filepath.Join(dir, "original.tif")
	copyFile(t, src, original)
	p, err := testRenderer.PrepareMap(context.Background(), original, dir)
	if err != nil {
		t.Fatalf("PrepareMap() error: %v", err)
	}
	return p, dir
}

func copyFile(t *testing.T, src, dst string) {
	t.Helper()
	in, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		t.Fatal(err)
	}
}

// located makes a file at a place from scene_a_no_crs.tif, which is 400 x 400.
// ullr is "west north east south".
func located(t *testing.T, crs, ullr string) string {
	t.Helper()
	var options []string
	if crs != "" {
		options = append(options, "-a_srs", crs)
	}
	if ullr != "" {
		options = append(options, append([]string{"-a_ullr"}, strings.Fields(ullr)...)...)
	}
	return translate(t, "scene_a_no_crs.tif", options...)
}

// controlPoints makes a file that is placed by five control points.
func controlPoints(t *testing.T) string {
	t.Helper()
	options := []string{"-a_srs", "EPSG:4326"}
	for _, p := range []string{"0 0 120 15", "400 0 121 15", "0 400 120 14", "400 400 121 14", "200 200 120.5 14.5"} {
		options = append(options, append([]string{"-gcp"}, strings.Fields(p)...)...)
	}
	return translate(t, "scene_a_no_crs.tif", options...)
}

// corners returns the size and the corner coordinates that gdalinfo reports.
func corners(t *testing.T, path string) (size []int, upperLeft, lowerRight [2]float64) {
	t.Helper()
	var doc struct {
		Size    []int `json:"size"`
		Corners struct {
			UpperLeft  [2]float64 `json:"upperLeft"`
			LowerRight [2]float64 `json:"lowerRight"`
		} `json:"cornerCoordinates"`
	}
	if err := json.Unmarshal(gdaltest.Run(t, "gdalinfo", "-json", path), &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Size, doc.Corners.UpperLeft, doc.Corners.LowerRight
}

// checkLevels checks the size of each level file, and that the other levels and
// base.vrt have the position of level 0.
func checkLevels(t *testing.T, dir string, p domain.Placement) {
	t.Helper()
	original := filepath.Join(dir, "original.tif")
	size, _, _ := corners(t, original)
	// An original without a position has not the position of the map.
	_, upperLeft, lowerRight := corners(t, filepath.Join(dir, "map", "level-0.vrt"))
	// Within one thousandth of the image.
	allowed := math.Abs(lowerRight[0]-upperLeft[0]) / 1000
	samePosition := func(name string, gotUL, gotLR [2]float64) {
		t.Helper()
		for _, c := range [][2]float64{{gotUL[0], upperLeft[0]}, {gotUL[1], upperLeft[1]},
			{gotLR[0], lowerRight[0]}, {gotLR[1], lowerRight[1]}} {
			if math.Abs(c[0]-c[1]) > allowed {
				t.Errorf("%s corners %v %v, want %v %v", name, gotUL, gotLR, upperLeft, lowerRight)
				return
			}
		}
	}
	for k := range p.Levels {
		want := []int{int(math.Ceil(float64(size[0]) / math.Pow(2, float64(k)))),
			int(math.Ceil(float64(size[1]) / math.Pow(2, float64(k))))}
		name := fmt.Sprintf("level-%d.vrt", k)
		got, ul, lr := corners(t, filepath.Join(dir, "map", name))
		if !slices.Equal(got, want) {
			t.Errorf("size of level %d = %v, want %v", k, got, want)
		}
		if p.Source == domain.SourceGeotransform {
			samePosition(name, ul, lr)
		}
	}

	base := filepath.Join(dir, "map", "base.vrt")
	info, err := parseInfo(gdaltest.Run(t, "gdalinfo", "-json", base))
	if err != nil {
		t.Fatal(err)
	}
	if info.Source != p.Source {
		t.Errorf("base.vrt source = %q, want %q", info.Source, p.Source)
	}
	if p.Source != domain.SourceGeotransform {
		return
	}
	_, baseUL, baseLR := corners(t, base)
	samePosition(baseFile, baseUL, baseLR)
}

func TestPrepareMapPlaced(t *testing.T) {
	t.Parallel()

	t.Run("multispectral_4band.tif", func(t *testing.T) {
		t.Parallel()
		got, dir := place(t, testdata("multispectral_4band.tif"))
		if !got.Placed || got.Reason != "" || got.Source != domain.SourceGeotransform || got.Approximate ||
			got.CRS != "WGS 84 / UTM zone 51N (EPSG:32651)" ||
			got.MinZoom != 12 || got.MaxZoom != 15 || got.Levels != 1 {
			t.Errorf("PrepareMap() = %+v", got)
		}
		want := [4]float64{13467426.90, 1663470.92, 13472436.14, 1668511.26}
		for i := range want {
			if math.Abs(got.Extent[i]-want[i]) > 1 {
				t.Errorf("extent = %.2f, want %.2f", got.Extent, want)
				break
			}
		}
		checkLevels(t, dir, got)
	})

	t.Run("9000 x 9000 pixels", func(t *testing.T) {
		t.Parallel()
		src := translate(t, "multispectral_4band.tif", "-outsize", "9000", "9000",
			"-co", "COMPRESS=DEFLATE", "-co", "TILED=YES")
		got, dir := place(t, src)
		if !got.Placed || got.Levels != 3 {
			t.Errorf("PrepareMap() = %+v, want placed with 3 levels", got)
		}
		checkLevels(t, dir, got)
	})

	t.Run("control points", func(t *testing.T) {
		t.Parallel()
		got, dir := place(t, controlPoints(t))
		if !got.Placed || got.Source != domain.SourceControlPoints || got.CRS != "WGS 84" {
			t.Errorf("PrepareMap() = %+v, want placed by control points", got)
		}
		checkLevels(t, dir, got)
	})

	t.Run("the whole world", func(t *testing.T) {
		t.Parallel()
		got, _ := place(t, located(t, "EPSG:4326", "-180 90 180 -90"))
		if !got.Placed || math.Abs(got.Extent[0]+domain.WorldHalf) > 1 || math.Abs(got.Extent[2]-domain.WorldHalf) > 1 {
			t.Errorf("PrepareMap() = %+v, want placed from edge to edge", got)
		}
		for _, v := range got.Extent {
			if math.Abs(v) > domain.WorldHalf {
				t.Errorf("extent = %v, want it cut at the world", got.Extent)
			}
		}
	})

	// Wide images with good extents, which the check for 180 must let through.
	for _, ullr := range []string{"0 80 360 -80", "-180 90 180 0", "-90 89 90 60", "-75 84 -10 59"} {
		t.Run("degrees "+ullr, func(t *testing.T) {
			t.Parallel()
			got, _ := place(t, located(t, "EPSG:4326", ullr))
			if !got.Placed {
				t.Errorf("PrepareMap() = %+v, want placed", got)
			}
		})
	}

	t.Run("no grid files", func(t *testing.T) {
		t.Parallel()
		src := located(t, "EPSG:26714", "500000 4300000 540000 4260000")
		if gdaltest.Succeeds("gdalwarp", "-q", "-of", "VRT", "-t_srs", "EPSG:3857",
			"-to", "ONLY_BEST=YES", "-to", "ALLOW_BALLPARK=NO", src, filepath.Join(t.TempDir(), "strict.vrt")) {
			t.Skip("this computer has the grid files for NAD27")
		}
		got, _ := place(t, src)
		if !got.Placed || !got.Approximate {
			t.Errorf("PrepareMap() = %+v, want placed and approximate", got)
		}
	})
}

func TestPrepareMapNotPlaced(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, crs, ullr string
		reason          string
	}{
		// Pixel numbers as degrees give a shape without meaning.
		{"a CRS in degrees without a position", "EPSG:4326", "", domain.ReasonNoPosition},
		{"north of the map", "EPSG:4326", "10 89 20 86", domain.ReasonOutsideMap},
		{"at the north pole", "EPSG:3413", "-300000 300000 300000 -300000", domain.ReasonOutsideMap},
		{"UTM across 180", "EPSG:32701", "100000 8200000 240000 8060000", domain.ReasonCrosses180},
		{"degrees across 180", "EPSG:4326", "179 -10 181 -12", domain.ReasonCrosses180},
		{"the world from 0 to 360", "EPSG:4326", "0 90 360 -90", domain.ReasonCrosses180},
		// GDAL cannot convert the image centre, at 105 degrees north.
		{"the centre north of the pole", "EPSG:4326", "-180 150 180 60", domain.ReasonCrosses180},
		// Without a real position, the numbers can be beyond the edges of the world,
		// as Gauss-Krueger numbers are.
		{"no CRS, east of the map", "", "30000000 400 30000400 0", domain.ReasonNoCRS},
		{"no CRS, west of the map", "", "-30000400 400 -30000000 0", domain.ReasonNoCRS},
		{"on the moon", "IAU_2015:30100", "10 20 20 10", domain.ReasonNotConvertible},
		{"geocentric CRS", "EPSG:4978", "0 400 400 0", domain.ReasonNotConvertible},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, dir := place(t, located(t, tt.crs, tt.ullr))
			if want := (domain.Placement{Reason: tt.reason}); got != want {
				t.Errorf("PrepareMap() = %+v, want %+v", got, want)
			}
			if names := fileNames(t, filepath.Join(dir, "map")); !slices.Equal(names, []string{"map.json"}) {
				t.Errorf("files in map = %v, want only map.json", names)
			}
		})
	}
}

// localCRS has no relation to the earth.
const localCRS = `LOCAL_CS["site",UNIT["metre",1]]`

// sitePoints gives an image of 400 x 400 pixels control points at its corners:
// 2.5 units for each pixel, from 1000, 5000 to the east and south.
func sitePoints() []string {
	var options []string
	for _, p := range []string{"0 0 1000 5000", "400 0 2000 5000", "0 400 1000 4000", "400 400 2000 4000"} {
		options = append(options, append([]string{"-gcp"}, strings.Fields(p)...)...)
	}
	return options
}

// The extents are those of QGIS 3.44.17 in a project in EPSG:3857.
func TestPrepareMapUnreferenced(t *testing.T) {
	t.Parallel()
	noCRS := func(name string, options ...string) func(t *testing.T) string {
		return func(t *testing.T) string {
			return translate(t, name, append([]string{"-a_srs", "none"}, options...)...)
		}
	}
	utm := [4]float64{290110, 1632900, 292110, 1634900}
	tests := []struct {
		name    string
		src     func(t *testing.T) string
		reason  string
		source  string
		crs     string
		extent  [4]float64 // west, south, east, north
		allowed float64
	}{
		{"no CRS, no position", func(t *testing.T) string { return testdata("scene_a_no_crs.tif") },
			domain.ReasonNoCRS, domain.SourceGeotransform, "", [4]float64{0, -400, 400, 0}, 1},
		{"no CRS, in metres", noCRS("scene_c_utm.tif"),
			domain.ReasonNoCRS, domain.SourceGeotransform, "", utm, 1},
		{"no CRS, in degrees", noCRS("scene_b_nodata.tif"),
			domain.ReasonNoCRS, domain.SourceGeotransform, "", [4]float64{120.95, 14.81, 120.99, 14.85}, 0.0001},
		{"local CRS", func(t *testing.T) string { return translate(t, "scene_c_utm.tif", "-a_srs", localCRS) },
			domain.ReasonLocalCRS, domain.SourceGeotransform, "site", utm, 1},
		{"a CRS without a position", func(t *testing.T) string { return located(t, "EPSG:32651", "") },
			domain.ReasonNoPosition, domain.SourceGeotransform, "WGS 84 / UTM zone 51N (EPSG:32651)",
			[4]float64{13192612.68, -401.61, 13193011.61, 0}, 1},
		{"no CRS, control points", func(t *testing.T) string {
			return translate(t, "scene_a_no_crs.tif", sitePoints()...)
		}, domain.ReasonNoCRS, domain.SourceControlPoints, "", [4]float64{1000, 4000, 2000, 5000}, 1},
		{"local CRS, control points", func(t *testing.T) string {
			return translate(t, "scene_a_no_crs.tif", append([]string{"-a_srs", localCRS}, sitePoints()...)...)
		}, domain.ReasonLocalCRS, domain.SourceControlPoints, "site", [4]float64{1000, 4000, 2000, 5000}, 1},
		{"no CRS, rotated", func(t *testing.T) string {
			return translate(t, "scene_a_no_crs.tif", append([]string{"-a_gt"}, strings.Fields("1000 4 1 5000 1 -4")...)...)
		}, domain.ReasonNoCRS, domain.SourceGeotransform, "", [4]float64{1000, 3400.29, 2999.71, 5400}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, dir := place(t, tt.src(t))
			if !got.Placed || got.Reason != tt.reason || got.Source != tt.source || got.CRS != tt.crs {
				t.Fatalf("PrepareMap() = %+v, want placed, reason %q, source %q, CRS %q", got, tt.reason, tt.source, tt.crs)
			}
			for i := range tt.extent {
				if math.Abs(got.Extent[i]-tt.extent[i]) > tt.allowed {
					t.Errorf("extent = %.4f, want %.4f", got.Extent, tt.extent)
					break
				}
			}
			if tt.allowed < 1 && got.MaxZoom != 32 {
				t.Errorf("MaxZoom = %d, want 32", got.MaxZoom)
			}
			checkLevels(t, dir, got)
		})
	}

	for _, tt := range []struct {
		name string
		src  func(t *testing.T) string
	}{
		{"wider than the preview", func(t *testing.T) string {
			return translate(t, "scene_a_no_crs.tif", "-outsize", "5000", "1000")
		}},
		{"colour table", func(t *testing.T) string { return classMap(t, "-outsize", "5000", "2500") }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, dir := place(t, tt.src(t))
			if !got.Placed || got.Reason != domain.ReasonNoCRS || got.Levels != 2 {
				t.Fatalf("PrepareMap() = %+v, want placed, reason no_crs, 2 levels", got)
			}
			checkLevels(t, dir, got)
		})
	}
}

// oldFolder renders src and gives it the map folder of an older version.
func oldFolder(t *testing.T, src, content string) (original, dir string) {
	t.Helper()
	_, dir = render(t, src)
	original = filepath.Join(dir, "original.tif")
	copyFile(t, src, original)
	if err := os.Mkdir(filepath.Join(dir, "map"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "map", "map.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return original, dir
}

func TestPrepareMapOldFolder(t *testing.T) {
	t.Parallel()

	// Older versions did not place these images.
	for _, tt := range []struct {
		reason string
		src    func(t *testing.T) string
	}{
		{domain.ReasonNoCRS, func(t *testing.T) string { return testdata("scene_a_no_crs.tif") }},
		{domain.ReasonLocalCRS, func(t *testing.T) string {
			return located(t, `LOCAL_CS["site",UNIT["metre",1]]`, "0 400 400 0")
		}},
		{domain.ReasonNoPosition, func(t *testing.T) string { return located(t, "EPSG:32651", "") }},
	} {
		t.Run("again for "+tt.reason, func(t *testing.T) {
			t.Parallel()
			original, dir := oldFolder(t, tt.src(t), `{"placed":false,"reason":"`+tt.reason+`"}`)
			got, err := testRenderer.PrepareMap(context.Background(), original, dir)
			if err != nil || !got.Placed || got.Reason != tt.reason {
				t.Fatalf("PrepareMap() = %+v, %v, want placed", got, err)
			}
			want := []string{"base.vrt", "level-0.vrt", "map.json"}
			if names := fileNames(t, filepath.Join(dir, "map")); !slices.Equal(names, want) {
				t.Errorf("files in map = %v, want %v", names, want)
			}
			if names := fileNames(t, dir); slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, "map-") }) {
				t.Errorf("entries in dir = %v, want no temporary folder", names)
			}
			// The new answer is kept. No command can run with this time limit.
			again, err := Renderer{Timeout: time.Nanosecond}.PrepareMap(context.Background(), original, dir)
			if err != nil || again != got {
				t.Errorf("second PrepareMap() = %+v, %v, want %+v", again, err, got)
			}
		})
	}

	for _, content := range []string{
		`{"version":2,"placed":false,"reason":"no_crs"}`,
		`{"version":2,"placed":false,"reason":"local_crs"}`,
		`{"version":2,"placed":false,"reason":"no_position"}`,
		`{"placed":false,"reason":"not_convertible"}`,
		`{"placed":false,"reason":"outside_map"}`,
		`{"placed":false,"reason":"crosses_180"}`,
	} {
		t.Run("kept "+content, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "map"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "map", "map.json"), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			// No command can run with this time limit.
			got, err := Renderer{Timeout: time.Nanosecond}.PrepareMap(context.Background(), "unused.tif", dir)
			if err != nil || got.Placed || got.Reason == "" {
				t.Errorf("PrepareMap() = %+v, %v, want the saved answer", got, err)
			}
		})
	}

	t.Run("the second preparation fails", func(t *testing.T) {
		t.Parallel()
		const content = `{"placed":false,"reason":"no_crs"}`
		original, dir := oldFolder(t, testdata("scene_a_no_crs.tif"), content)
		// base.vrt cannot be made, after the other files are there.
		if err := os.Remove(filepath.Join(dir, "preview.webp")); err != nil {
			t.Fatal(err)
		}
		before := fileNames(t, dir)
		if p, err := testRenderer.PrepareMap(context.Background(), original, dir); err == nil {
			t.Errorf("PrepareMap() = %+v, want an error", p)
		}
		if after := fileNames(t, dir); !slices.Equal(after, before) {
			t.Errorf("entries in dir = %v, want %v", after, before)
		}
		if data, err := os.ReadFile(filepath.Join(dir, "map", "map.json")); err != nil || string(data) != content {
			t.Errorf("map.json = %s, %v, want %s", data, err, content)
		}
	})
}

// Pixel numbers as degrees give a shape without meaning. A small image would
// fit on the map, and is not drawn either.
func TestPrepareMapDegreesWithoutPosition(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ crs, width, height string }{
		{"EPSG:4326", "80", "80"},
		{"EPSG:4326", "300", "80"},
		{"EPSG:4326+5773", "80", "80"}, // with a height system
	} {
		t.Run(tt.crs+" "+tt.width+"x"+tt.height, func(t *testing.T) {
			t.Parallel()
			got, _ := place(t, translate(t, "scene_a_no_crs.tif", "-a_srs", tt.crs, "-outsize", tt.width, tt.height))
			if want := (domain.Placement{Reason: domain.ReasonNoPosition}); got != want {
				t.Errorf("PrepareMap() = %+v, want %+v", got, want)
			}
		})
	}

	// A projected CRS with a height system is in metres.
	t.Run("EPSG:32651+5773", func(t *testing.T) {
		t.Parallel()
		got, _ := place(t, located(t, "EPSG:32651+5773", ""))
		if !got.Placed || got.Reason != domain.ReasonNoPosition {
			t.Errorf("PrepareMap() = %+v, want placed, reason no_position", got)
		}
	})
}

// cancelledInWork is a context that is cancelled from the moment PrepareMap
// has made its temporary folder in dir. A command that starts then is stopped.
type cancelledInWork struct {
	context.Context
	dir string
}

func (c cancelledInWork) Err() error {
	if found, _ := filepath.Glob(filepath.Join(c.dir, "map-*")); len(found) > 0 {
		return context.Canceled
	}
	return nil
}

func (c cancelledInWork) Done() <-chan struct{} {
	if c.Err() == nil {
		return nil
	}
	done := make(chan struct{})
	close(done)
	return done
}

// folderContent returns the content of every file in dir, without the folders.
func folderContent(t *testing.T, dir string) map[string]string {
	t.Helper()
	content := map[string]string{}
	for _, name := range fileNames(t, dir) {
		if name == "map" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		content[name] = string(data)
	}
	return content
}

func TestPrepareMapFolder(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		src   func(t *testing.T) string
		files []string
	}{
		{"RGB", func(t *testing.T) string { return testdata("multispectral_4band.tif") },
			[]string{"base.vrt", "level-0.vrt", "map.json"}},
		{"colour table", func(t *testing.T) string {
			return classMap(t, "-outsize", "6000", "3000", "-a_srs", "EPSG:32651",
				"-a_ullr", "500000", "1700000", "530000", "1685000")
		}, []string{"base.vrt", "expanded-0.vrt", "expanded-1.vrt", "level-0.vrt", "level-1.vrt", "map.json"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			src := tt.src(t)
			_, dir := render(t, src)
			original := filepath.Join(dir, "original.tif")
			copyFile(t, src, original)
			before := folderContent(t, dir)

			first, err := testRenderer.PrepareMap(context.Background(), original, dir)
			if err != nil {
				t.Fatalf("PrepareMap() error: %v", err)
			}
			if !reflect.DeepEqual(folderContent(t, dir), before) {
				t.Error("the other files in dir changed")
			}
			if names := fileNames(t, dir); len(names) != len(before)+1 {
				t.Errorf("entries in dir = %v, want the old files and map", names)
			}
			mapDir := filepath.Join(dir, "map")
			if names := fileNames(t, mapDir); !slices.Equal(names, tt.files) {
				t.Errorf("files in map = %v, want %v", names, tt.files)
			}

			// No command can run with this time limit.
			second, err := Renderer{Timeout: time.Nanosecond}.PrepareMap(context.Background(), original, dir)
			if err != nil || second != first {
				t.Errorf("second PrepareMap() = %+v, %v, want %+v", second, err, first)
			}

			for _, name := range tt.files {
				data, err := os.ReadFile(filepath.Join(mapDir, name))
				if err != nil {
					t.Fatal(err)
				}
				for _, path := range []string{dir, filepath.ToSlash(dir)} {
					if bytes.Contains(data, []byte(path)) {
						t.Errorf("%s contains the path of dir", name)
					}
				}
			}

			moved := dir + "-moved"
			if err := os.Rename(dir, moved); err != nil {
				t.Fatal(err)
			}
			for _, name := range tt.files {
				if strings.HasSuffix(name, ".vrt") {
					gdaltest.Run(t, "gdalinfo", "-checksum", filepath.Join(moved, "map", name))
				}
			}
		})
	}

	t.Run("cancelled request", func(t *testing.T) {
		t.Parallel()
		src := testdata("multispectral_4band.tif")
		_, dir := render(t, src)
		before := fileNames(t, dir)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := testRenderer.PrepareMap(ctx, src, dir); err == nil {
			t.Error("PrepareMap() error = nil, want an error")
		}
		if after := fileNames(t, dir); !slices.Equal(after, before) {
			t.Errorf("files in dir = %v, want %v", after, before)
		}
	})

	t.Run("cancelled during the work", func(t *testing.T) {
		t.Parallel()
		src := testdata("multispectral_4band.tif")
		_, dir := render(t, src)
		before := fileNames(t, dir)
		ctx := cancelledInWork{context.Background(), dir}
		if p, err := testRenderer.PrepareMap(ctx, src, dir); !errors.Is(err, context.Canceled) {
			t.Errorf("PrepareMap() = %+v, %v, want context.Canceled", p, err)
		}
		// No map folder, so no saved reason, and no temporary folder.
		if after := fileNames(t, dir); !slices.Equal(after, before) {
			t.Errorf("files in dir = %v, want %v", after, before)
		}
	})

	t.Run("a command fails", func(t *testing.T) {
		t.Parallel()
		src := testdata("multispectral_4band.tif")
		_, dir := render(t, src)
		// base.vrt cannot be made, after the other files are there.
		if err := os.Remove(filepath.Join(dir, "preview.webp")); err != nil {
			t.Fatal(err)
		}
		before := fileNames(t, dir)
		if _, err := testRenderer.PrepareMap(context.Background(), src, dir); err == nil {
			t.Error("PrepareMap() error = nil, want an error")
		}
		if after := fileNames(t, dir); !slices.Equal(after, before) {
			t.Errorf("files in dir = %v, want %v", after, before)
		}
	})
}

// GDAL copies the metadata of a file into its VRT files as it is. Old programs
// write text that is not UTF-8.
func TestPrepareMapMetadataNotUTF8(t *testing.T) {
	t.Parallel()
	const software = "caf\xe9" // Latin-1
	vrt := filepath.Join(t.TempDir(), "in.vrt")
	source, err := filepath.Abs(testdata("scene_c_utm.tif"))
	if err != nil {
		t.Fatal(err)
	}
	gdaltest.Run(t, "gdal_translate", "-of", "VRT", "-mo", "TIFFTAG_SOFTWARE=marker", source, vrt)
	data, err := os.ReadFile(vrt)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(vrt, bytes.Replace(data, []byte("marker"), []byte(software), 1), 0o600); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "latin1.tif")
	gdaltest.Run(t, "gdal_translate", vrt, src)
	if data, err = os.ReadFile(src); err != nil || !bytes.Contains(data, []byte(software)) {
		t.Fatalf("the test file does not have the Latin-1 text (error: %v)", err)
	}

	p, dir := place(t, src)
	if !p.Placed {
		t.Errorf("PrepareMap() = %+v, want placed", p)
	}
	checkLevels(t, dir, p)
}

// Only a CRS that cannot be converted is a reason. A full disk, for example, is
// an error, so that it is not saved as the answer.
func TestPositionCannotWrite(t *testing.T) {
	t.Parallel()
	src := testdata("scene_c_utm.tif")
	info, err := testRenderer.Inspect(context.Background(), src)
	if err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	if p, err := testRenderer.position(context.Background(), src, missing, info, placing{source: info.Source}); err == nil {
		t.Errorf("position() = %+v, want an error", p)
	}
}

// The data folder of an older version must stay readable.
func TestMapFileFormat(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "map"), 0o755); err != nil {
		t.Fatal(err)
	}
	const content = `{"placed":true,"crs":"WGS 84","source":"geotransform","approximate":true,` +
		`"extent":[1,2,3,4],"min_zoom":5,"max_zoom":6,"resolution":7.5,"levels":2}`
	if err := os.WriteFile(filepath.Join(dir, "map", "map.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	// No command can run with this time limit.
	got, err := Renderer{Timeout: time.Nanosecond}.PrepareMap(context.Background(), "unused.tif", dir)
	want := domain.Placement{Placed: true, CRS: "WGS 84", Source: "geotransform", Approximate: true,
		Extent: [4]float64{1, 2, 3, 4}, MinZoom: 5, MaxZoom: 6, Resolution: 7.5, Levels: 2}
	if err != nil || got != want {
		t.Errorf("PrepareMap() = %+v, %v, want %+v", got, err, want)
	}
}

// PrepareMap writes the same names that it reads.
func TestMapFileKeys(t *testing.T) {
	t.Parallel()
	_, dir := place(t, testdata("scene_c_utm.tif"))
	data, err := os.ReadFile(filepath.Join(dir, "map", "map.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	want := []string{"crs", "extent", "levels", "max_zoom", "min_zoom", "placed", "resolution", "source", "version"}
	if got := slices.Sorted(maps.Keys(doc)); !slices.Equal(got, want) {
		t.Errorf("keys = %v, want %v", got, want)
	}
}

// A file that another GDAL driver can read is not opened as an upload: the
// commands that find the position allow only GeoTIFF.
func TestPositionOpensOnlyGeoTIFF(t *testing.T) {
	tif := located(t, "EPSG:32651", "500000 1700000 506000 1697000")
	info, err := testRenderer.Inspect(context.Background(), tif)
	if err != nil {
		t.Fatal(err)
	}
	// A VRT that has the name of an upload.
	src := filepath.Join(t.TempDir(), "original.tif")
	gdaltest.Run(t, "gdal_translate", "-q", "-of", "VRT", tif, src)

	p, err := testRenderer.position(context.Background(), src, t.TempDir(), info, placing{source: info.Source})
	if err != nil {
		t.Fatalf("position() error: %v", err)
	}
	if p.Placed || p.Reason != domain.ReasonNotConvertible {
		t.Errorf("position() = %+v, want reason %q", p, domain.ReasonNotConvertible)
	}
}
