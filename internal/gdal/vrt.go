package gdal

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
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
