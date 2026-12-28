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

// checkLevels checks the size of each level file, and that base.vrt has the
// position of the original.
func checkLevels(t *testing.T, dir string, p domain.Placement) {
	t.Helper()
	original := filepath.Join(dir, "original.tif")
	size, upperLeft, lowerRight := corners(t, original)
	for k := range p.Levels {
		want := []int{int(math.Ceil(float64(size[0]) / math.Pow(2, float64(k)))),
			int(math.Ceil(float64(size[1]) / math.Pow(2, float64(k))))}
		got, _, _ := corners(t, filepath.Join(dir, "map", fmt.Sprintf("level-%d.vrt", k)))
		if !slices.Equal(got, want) {
			t.Errorf("size of level %d = %v, want %v", k, got, want)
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
	// Within one thousandth of the image.
	allowed := math.Abs(lowerRight[0]-upperLeft[0]) / 1000
	for _, c := range [][2]float64{{baseUL[0], upperLeft[0]}, {baseUL[1], upperLeft[1]},
		{baseLR[0], lowerRight[0]}, {baseLR[1], lowerRight[1]}} {
		if math.Abs(c[0]-c[1]) > allowed {
			t.Errorf("base.vrt corners %v %v, want %v %v", baseUL, baseLR, upperLeft, lowerRight)
			break
		}
	}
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
		{"no position at all", "", "", domain.ReasonNoCRS},
		{"a position without a CRS", "", "0 400 400 0", domain.ReasonNoCRS},
		{"a CRS without a position", "EPSG:32651", "", domain.ReasonNoPosition},
		{"local CRS", `LOCAL_CS["Site grid",UNIT["metre",1]]`, "0 400 400 0", domain.ReasonLocalCRS},
		{"north of the map", "EPSG:4326", "10 89 20 86", domain.ReasonOutsideMap},
		{"at the north pole", "EPSG:3413", "-300000 300000 300000 -300000", domain.ReasonOutsideMap},
		{"UTM across 180", "EPSG:32701", "100000 8200000 240000 8060000", domain.ReasonCrosses180},
		{"degrees across 180", "EPSG:4326", "179 -10 181 -12", domain.ReasonCrosses180},
		{"the world from 0 to 360", "EPSG:4326", "0 90 360 -90", domain.ReasonCrosses180},
		// GDAL cannot convert the image centre, at 105 degrees north.
		{"the centre north of the pole", "EPSG:4326", "-180 150 180 60", domain.ReasonCrosses180},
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
	if p, err := testRenderer.position(context.Background(), src, missing, info); err == nil {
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
	want := []string{"crs", "extent", "levels", "max_zoom", "min_zoom", "placed", "resolution", "source"}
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

	p, err := testRenderer.position(context.Background(), src, t.TempDir(), info)
	if err != nil {
		t.Fatalf("position() error: %v", err)
	}
	if p.Placed || p.Reason != domain.ReasonNotConvertible {
		t.Errorf("position() = %+v, want reason %q", p, domain.ReasonNotConvertible)
	}
}
