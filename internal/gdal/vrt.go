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
