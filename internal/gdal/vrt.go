package gdal

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var sourceFilename = regexp.MustCompile(`(?s)<SourceFilename[^>]*>.*?</SourceFilename>`)

// SetVRTSource makes every source of the VRT file point to source, a path
// relative to the file. So it is for a VRT that reads only one file.
func SetVRTSource(file, source string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if !sourceFilename.Match(data) {
		return fmt.Errorf("%s has no source", filepath.Base(file))
	}
	element := `<SourceFilename relativeToVRT="1">` + html.EscapeString(source) + `</SourceFilename>`
	return os.WriteFile(file, sourceFilename.ReplaceAllLiteral(data, []byte(element)), 0o644)
}

var (
	gcpList    = regexp.MustCompile(`<GCPList(\s[^=>]+="[^"]*")*\s*>`)
	projection = regexp.MustCompile(`\sProjection="[^"]*"`)
)

// SetVRTGCPProjection gives the control points of the VRT file the CRS crs,
// without a conversion. "gdal_translate -a_srs" does not do this: on a file with
// control points it sets only the CRS of the file.
func SetVRTGCPProjection(file string, crs CRS) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	at := gcpList.FindIndex(data)
	if at == nil {
		return fmt.Errorf("%s has no control points", filepath.Base(file))
	}
	rest := projection.ReplaceAllLiteral(data[at[0]+len("<GCPList"):at[1]], nil)
	tag := `<GCPList Projection="` + html.EscapeString(string(crs)) + `"` + string(rest)
	return os.WriteFile(file, slices.Concat(data[:at[0]], []byte(tag), data[at[1]:]), 0o644)
}

// positionElements are the parts of a VRT that say where the image is.
var positionElements = map[string]bool{"SRS": true, "GeoTransform": true, "GCPList": true}

// replacement takes the place of bytes that are not UTF-8.
var replacement = []byte("\uFFFD")

// CopyVRTPosition adds the position of the VRT file from to the VRT file to,
// which has none.
func CopyVRTPosition(from, to string) error {
	source, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	// GDAL copies metadata as it is, also text that is not UTF-8. The XML decoder
	// refuses that.
	_, elements, err := vrtParts(bytes.ToValidUTF8(source, replacement))
	if err != nil {
		return err
	}
	target, err := os.ReadFile(to)
	if err != nil {
		return err
	}
	target = bytes.ToValidUTF8(target, replacement)
	rootEnd, _, err := vrtParts(target)
	if err != nil {
		return err
	}
	joined := append(append(bytes.Clone(target[:rootEnd]), elements...), target[rootEnd:]...)
	return os.WriteFile(to, joined, 0o644)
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

var (
	statisticsItem = regexp.MustCompile(`\s*<MDI key="STATISTICS_[^"]*">[^<]*</MDI>`)
	firstBand      = regexp.MustCompile(`<VRTRasterBand\s[^>]*band="1"[^>]*>`)
	bandType       = regexp.MustCompile(`\sdataType="([^"]*)"`)
	noDataElement  = regexp.MustCompile(`\s*<NoDataValue>([^<]*)</NoDataValue>`)
)

// removeVRTStatistics takes the saved statistics out of the VRT file, so that
// GDAL reads the pixels.
func removeVRTStatistics(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return os.WriteFile(file, statisticsItem.ReplaceAllLiteral(data, nil), 0o644)
}

// reclassifyVRT makes the only band of the VRT file give NaN for its declared
// NoData value and for infinite values. The band has no NoData value of its own,
// so that GDAL leaves out both NaN and the masked pixels. It also removes the
// statistics of an earlier look.
func reclassifyVRT(file string) error {
	if err := removeVRTStatistics(file); err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	tag := firstBand.Find(data)
	if tag == nil {
		return fmt.Errorf("%s has no band", filepath.Base(file))
	}
	mapping := "-inf=nan; inf=nan; "
	if m := noDataElement.FindSubmatch(data); m != nil {
		v, err := strconv.ParseFloat(string(m[1]), 64)
		// NaN stays as it is, and the infinite values are in the mapping.
		if err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
			// The mapping needs the exact number of the pixels.
			if kind := bandType.FindSubmatch(tag); kind != nil && DataType(kind[1]) == Float32 {
				v = float64(float32(v))
			}
			mapping += formatFloat(v) + "=nan; "
		}
	}
	// Float64 holds the values of every type, also NaN. Without the transfer type
	// GDAL reads the source in the type of the band.
	changed := bandType.ReplaceAll(tag, []byte(` dataType="Float64"`))
	changed = append(bytes.TrimSuffix(changed, []byte(">")), ` subClass="VRTDerivedRasterBand">`+
		`<PixelFunctionType>reclassify</PixelFunctionType>`+
		`<PixelFunctionArguments mapping="`+mapping+`default=PASS_THROUGH"/>`+
		`<SourceTransferType>Float64</SourceTransferType>`...)
	data = bytes.Replace(data, tag, changed, 1)
	return os.WriteFile(file, noDataElement.ReplaceAll(data, nil), 0o644)
}

// vrtHasNoData reports whether the band of the VRT file declares a NoData value.
func vrtHasNoData(file string) (bool, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return false, err
	}
	return noDataElement.Match(data), nil
}

// LookupPoint says which output an input value gets. Between two points GDAL
// mixes linearly, and outside them it keeps the end.
type LookupPoint struct {
	In  float64
	Out uint8
}

var (
	bandTag    = regexp.MustCompile(`<VRTRasterBand\s(?:[^>]*\s)?band="([0-9]+)"[^>]*>`)
	vrtScale   = regexp.MustCompile(`<ScaleOffset>[^<]*</ScaleOffset>\s*<ScaleRatio>[^<]*</ScaleRatio>`)
	colorTable = regexp.MustCompile(`(?s)\s*<ColorTable\s*(/>|>.*?</ColorTable>)`)
)

// SetVRTLookup replaces the scale of the bands 1 to 3 of the VRT file, the
// picture bands, with a lookup table for each. A band without a scale is an
// error. So the VRT must be made with a scale that changes the values: GDAL
// writes none for a range such as 0-255 to 0-255.
//
// It also removes the colour table of a picture band: the values are colours
// now, and GeoTIFF cannot have a table in a picture of four bands.
func SetVRTLookup(file string, bands [3][]LookupPoint) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var out []byte
	done := 0 // the part of data that is in out
	changed := [3]bool{}
	for _, at := range bandTag.FindAllSubmatchIndex(data, -1) {
		number, err := strconv.Atoi(string(data[at[2]:at[3]]))
		if err != nil || number < 1 || number > len(bands) {
			continue
		}
		end := bytes.Index(data[at[1]:], []byte("</VRTRasterBand>"))
		if end < 0 {
			break
		}
		end += at[1]
		band := data[at[1]:end]
		if !vrtScale.Match(band) {
			continue
		}
		points := make([]string, len(bands[number-1]))
		for i, p := range bands[number-1] {
			points[i] = formatFloat(p.In) + ":" + strconv.Itoa(int(p.Out))
		}
		band = vrtScale.ReplaceAllLiteral(band, []byte("<LUT>"+strings.Join(points, ",")+"</LUT>"))
		out = append(append(out, data[done:at[1]]...), colorTable.ReplaceAllLiteral(band, nil)...)
		done = end
		changed[number-1] = true
	}
	for i, ok := range changed {
		if !ok {
			return fmt.Errorf("%s has no scale in band %d", filepath.Base(file), i+1)
		}
	}
	return os.WriteFile(file, append(out, data[done:]...), 0o644)
}
