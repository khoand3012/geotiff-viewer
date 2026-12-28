package raster

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"geotiff-viewer/internal/domain"
)

// The folder of PrepareMap, inside the folder of the image, and its files.
const (
	mapFolder = "map"
	mapFile   = "map.json"
	baseFile  = "base.vrt"
)

// standardOutput is the name that GDAL gives to its standard output.
const standardOutput = "/vsistdout/"

// mapRecord is the content of map.json. It has the fields of domain.Placement.
type mapRecord struct {
	Placed      bool       `json:"placed"`
	Reason      string     `json:"reason,omitempty"`
	CRS         string     `json:"crs,omitempty"`
	Source      string     `json:"source,omitempty"`
	Approximate bool       `json:"approximate,omitempty"`
	Extent      [4]float64 `json:"extent"` // west, south, east, north, cut at the world
	MinZoom     int        `json:"min_zoom"`
	MaxZoom     int        `json:"max_zoom"`
	Resolution  float64    `json:"resolution"` // metres on the map for one image pixel
	Levels      int        `json:"levels"`     // number of level-K.vrt files
}

// PrepareMap makes the folder "map" in dir and returns its map.json. When the
// folder is there, it only reads map.json. dir must hold the files of Render.
// An image that cannot be placed is not an error.
func (r Renderer) PrepareMap(ctx context.Context, src, dir string) (domain.Placement, error) {
	mapDir := filepath.Join(dir, mapFolder)
	data, err := os.ReadFile(filepath.Join(mapDir, mapFile))
	if err == nil {
		var p mapRecord
		if err := json.Unmarshal(data, &p); err != nil {
			return domain.Placement{}, fmt.Errorf("read %s: %w", mapFile, err)
		}
		return domain.Placement(p), nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return domain.Placement{}, err
	}

	info, err := r.Inspect(ctx, src)
	if err != nil {
		return domain.Placement{}, err
	}

	// The work is done in tmp, so that a failure leaves nothing behind.
	tmp, err := os.MkdirTemp(dir, "map-*")
	if err != nil {
		return domain.Placement{}, err
	}
	defer os.RemoveAll(tmp)

	p, err := r.position(ctx, src, tmp, info)
	if err != nil {
		return domain.Placement{}, err
	}
	if p.Placed {
		p.Levels, err = r.writeVRTs(ctx, src, dir, tmp, info)
		if err != nil {
			return domain.Placement{}, err
		}
	}

	data, err = json.Marshal(mapRecord(p))
	if err != nil {
		return domain.Placement{}, err
	}
	if err := os.WriteFile(filepath.Join(tmp, mapFile), data, 0o644); err != nil {
		return domain.Placement{}, err
	}
	if err := os.Rename(tmp, mapDir); err != nil {
		return domain.Placement{}, err
	}
	return p, nil
}

// position finds where the image is on the map, or why it cannot be placed. It
// writes temporary files in tmp and removes them. Levels is not set.
func (r Renderer) position(ctx context.Context, src, tmp string, info domain.Info) (domain.Placement, error) {
	if info.Reason != "" {
		return domain.Placement{Reason: info.Reason}, nil
	}

	var tps []string // the method for control points
	if info.Source == domain.SourceControlPoints {
		tps = []string{"-tps"}
	}
	// GDAL writes the VRT to its standard output, not to a file. So a full disk
	// is never the reason that the tool fails.
	warp := append([]string{"-q", "-of", "VRT", "-t_srs", "EPSG:3857"}, tps...)
	vrt, err := r.run(ctx, true, "gdalwarp", append(warp, src, standardOutput)...)
	if isExit(err) {
		return domain.Placement{Reason: domain.ReasonNotConvertible}, nil
	}
	if err != nil {
		return domain.Placement{}, err
	}
	grid := filepath.Join(tmp, "grid.vrt")
	defer os.Remove(grid)
	if err := os.WriteFile(grid, vrt, 0o600); err != nil {
		return domain.Placement{}, err
	}
	extent, resolution, err := r.gridExtent(ctx, grid)
	if err != nil {
		return domain.Placement{}, err
	}

	west, south, east, north := extent[0], extent[1], extent[2], extent[3]
	if south >= domain.WorldHalf || north <= -domain.WorldHalf {
		return domain.Placement{Reason: domain.ReasonOutsideMap}, nil
	}
	if east-west >= 0.25*2*domain.WorldHalf {
		pixel, ok, err := r.centrePixelWidth(ctx, src, info, tps)
		if err != nil {
			return domain.Placement{}, err
		}
		if !ok || resolution > 4*pixel {
			return domain.Placement{Reason: domain.ReasonCrosses180}, nil
		}
	}
	for i, v := range extent {
		extent[i] = math.Max(-domain.WorldHalf, math.Min(domain.WorldHalf, v))
	}

	p := domain.Placement{Placed: true, Source: info.Source, Extent: extent, Resolution: resolution}
	if info.CRS != nil {
		p.CRS = *info.CRS
	}
	p.MinZoom, p.MaxZoom = domain.ZoomRange(extent, resolution)

	// The same command, without the less exact methods.
	warp = append(warp, "-to", "ONLY_BEST=YES", "-to", "ALLOW_BALLPARK=NO")
	if _, err := r.run(ctx, true, "gdalwarp", append(warp, src, standardOutput)...); err != nil {
		if !isExit(err) {
			return domain.Placement{}, err
		}
		p.Approximate = true
	}
	return p, nil
}

// gridExtent reads the extent and the pixel width of a warped VRT, which has
// north at the top.
func (r Renderer) gridExtent(ctx context.Context, grid string) (extent [4]float64, resolution float64, err error) {
	out, err := r.run(ctx, true, "gdalinfo", "-json", grid)
	if err != nil {
		return extent, 0, err
	}
	var doc struct {
		Size         []int     `json:"size"`
		GeoTransform []float64 `json:"geoTransform"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return extent, 0, fmt.Errorf("read gdalinfo output: %w", err)
	}
	gt := doc.GeoTransform
	if len(doc.Size) != 2 || len(gt) != 6 {
		return extent, 0, errors.New("read gdalinfo output: no size or geotransform")
	}
	extent = [4]float64{gt[0], gt[3] + gt[5]*float64(doc.Size[1]), gt[0] + gt[1]*float64(doc.Size[0]), gt[3]}
	return extent, gt[1], nil
}

// centrePixelWidth is the distance on the map between the image centre and the
// point one pixel to its right. ok is false when GDAL cannot convert them.
func (r Renderer) centrePixelWidth(ctx context.Context, src string, info domain.Info, tps []string) (width float64, ok bool, err error) {
	x, y := float64(info.Width)/2, float64(info.Height)/2
	points := fmt.Sprintf("%g %g\n%g %g\n", x, y, x+1, y)
	args := append([]string{"-t_srs", "EPSG:3857", "-output_xy"}, tps...)
	out, err := r.runInput(ctx, strings.NewReader(points), true, "gdaltransform", append(args, src)...)
	if err != nil {
		return 0, false, err
	}
	fields := strings.Fields(string(out))
	if len(fields) != 4 {
		return 0, false, nil
	}
	var v [4]float64
	for i, field := range fields {
		v[i], err = strconv.ParseFloat(field, 64)
		if err != nil || math.IsNaN(v[i]) || math.IsInf(v[i], 0) {
			return 0, false, nil
		}
	}
	// The short way around the world: the two points can be on two sides of the
	// 180 degree line, at the two edges of the map.
	return math.Hypot(math.Remainder(v[2]-v[0], 2*domain.WorldHalf), v[3]-v[1]), true, nil
}

// writeVRTs writes the level files and base.vrt in tmp, which becomes the map
// folder. It returns the number of levels.
func (r Renderer) writeVRTs(ctx context.Context, src, dir, tmp string, info domain.Info) (int, error) {
	data, err := os.ReadFile(filepath.Join(dir, displayFile))
	if err != nil {
		return 0, err
	}
	var d display
	if err := json.Unmarshal(data, &d); err != nil {
		return 0, fmt.Errorf("read %s: %w", displayFile, err)
	}

	// The paths from the map folder, so that the data folder can be moved.
	mapDir := filepath.Join(dir, mapFolder)
	original, err := relativePath(mapDir, src)
	if err != nil {
		return 0, err
	}
	preview := filepath.Join(dir, domain.PreviewFile)
	fromMap, err := relativePath(mapDir, preview)
	if err != nil {
		return 0, err
	}

	levels := 0
	for k := 0; ; k++ {
		width, height := levelSide(info.Width, k), levelSide(info.Height, k)
		if k > 0 && max(width, height) <= previewSide {
			break
		}
		var size []string
		if k > 0 {
			size = []string{"-outsize", strconv.Itoa(width), strconv.Itoa(height)}
		}

		level := filepath.Join(tmp, fmt.Sprintf("level-%d.vrt", k))
		var args []string
		source := original // what level points to
		from := src
		if d.Palette {
			source = fmt.Sprintf("expanded-%d.vrt", k)
			from = filepath.Join(tmp, source)
			expand := append(expandArgs("VRT", d.Bands[0]), size...)
			if _, err := r.run(ctx, true, "gdal_translate", append(expand, src, from)...); err != nil {
				return 0, err
			}
			if err := setSource(from, original); err != nil {
				return 0, err
			}
			args = append([]string{"-q", "-of", "VRT", "-ot", "Byte"}, bandArgs(expandedBands)...)
		} else {
			args = append([]string{"-q", "-if", "GTiff", "-of", "VRT", "-ot", "Byte"}, bandArgs(d.Bands)...)
			args = append(args, scaleArgs(d.Scale)...)
			args = append(args, size...)
		}
		args = append(args, "-a_nodata", "none", "-colorinterp", "red,green,blue,alpha", from, level)
		if _, err := r.run(ctx, true, "gdal_translate", args...); err != nil {
			return 0, err
		}
		if err := setSource(level, source); err != nil {
			return 0, err
		}
		levels++
	}

	return levels, r.writeBase(ctx, src, info, preview, fromMap, tmp)
}

// positionElements are the parts of a VRT that say where the image is.
var positionElements = map[string]bool{"SRS": true, "GeoTransform": true, "GCPList": true}

// replacement takes the place of bytes that are not UTF-8.
var replacement = []byte("\uFFFD")

// writeBase writes base.vrt in tmp: the preview with the position of src.
func (r Renderer) writeBase(ctx context.Context, src string, info domain.Info, preview, fromMap, tmp string) error {
	base := filepath.Join(tmp, baseFile)
	if _, err := r.run(ctx, false, "gdal_translate", "-q", "-of", "VRT", preview, base); err != nil {
		return err
	}
	// GDAL adapts the position numbers to the size of the preview.
	width, height := domain.FitSize(info.Width, info.Height, previewSide)
	position := filepath.Join(tmp, "position.vrt")
	defer os.Remove(position)
	_, err := r.run(ctx, true, "gdal_translate", "-q", "-if", "GTiff", "-of", "VRT",
		"-outsize", strconv.Itoa(width), strconv.Itoa(height), src, position)
	if err != nil {
		return err
	}

	from, err := os.ReadFile(position)
	if err != nil {
		return err
	}
	// GDAL copies metadata as it is, also text that is not UTF-8. The XML decoder
	// refuses that.
	_, elements, err := vrtParts(bytes.ToValidUTF8(from, replacement))
	if err != nil {
		return err
	}
	to, err := os.ReadFile(base)
	if err != nil {
		return err
	}
	to = bytes.ToValidUTF8(to, replacement)
	rootEnd, _, err := vrtParts(to)
	if err != nil {
		return err
	}
	joined := append(append(bytes.Clone(to[:rootEnd]), elements...), to[rootEnd:]...)
	if err := os.WriteFile(base, joined, 0o644); err != nil {
		return err
	}
	return setSource(base, fromMap)
}

// vrtParts returns the offset after the opening tag of the root, and the text of
// the position elements that are direct children of the root.
func vrtParts(vrt []byte) (rootEnd int64, elements []byte, err error) {
	decoder := xml.NewDecoder(bytes.NewReader(vrt))
	for {
		start := decoder.InputOffset()
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) && rootEnd > 0 {
			return rootEnd, elements, nil
		}
		if err != nil {
			return 0, nil, fmt.Errorf("read VRT: %w", err)
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if rootEnd == 0 {
			rootEnd = decoder.InputOffset()
			continue
		}
		// Skip also reads the children, so the next element is a child of the root.
		if err := decoder.Skip(); err != nil {
			return 0, nil, fmt.Errorf("read VRT: %w", err)
		}
		if positionElements[element.Name.Local] {
			elements = append(elements, '\n')
			elements = append(elements, vrt[start:decoder.InputOffset()]...)
		}
	}
}

var sourceFilename = regexp.MustCompile(`(?s)<SourceFilename[^>]*>.*?</SourceFilename>`)

// setSource makes every source of a VRT point to path, relative to the VRT.
// Each VRT of PrepareMap reads only one file.
func setSource(vrt, path string) error {
	data, err := os.ReadFile(vrt)
	if err != nil {
		return err
	}
	if !sourceFilename.Match(data) {
		return fmt.Errorf("%s has no source", filepath.Base(vrt))
	}
	element := `<SourceFilename relativeToVRT="1">` + html.EscapeString(path) + `</SourceFilename>`
	return os.WriteFile(vrt, sourceFilename.ReplaceAllLiteral(data, []byte(element)), 0o644)
}

// relativePath is the path from the folder dir to the file, with "/".
func relativePath(dir, file string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if file, err = filepath.Abs(file); err != nil {
		return "", err
	}
	rel, err := filepath.Rel(dir, file)
	return filepath.ToSlash(rel), err
}

// levelSide is a side of level k: side / 2^k, rounded up.
func levelSide(side, k int) int {
	return (side + 1<<k - 1) >> k
}

// isExit says that a tool ran and reported failure.
func isExit(err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit)
}
