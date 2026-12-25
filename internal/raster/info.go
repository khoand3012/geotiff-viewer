// Package raster reads GeoTIFF metadata and makes pictures with the GDAL tools.
package raster

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
)

// Band is one band of an image.
type Band struct {
	Name        string  // "" when the file has none
	ColorInterp string  // as GDAL writes it: "Red", "Gray", "Undefined"
	DataType    string  // as GDAL writes it: "Byte", "UInt16", "CInt16"
	NoData      *string // text, because GDAL can write "NaN"; nil when not declared
}

// Info is the metadata of an image.
type Info struct {
	Width, Height int
	Bands         []Band
	CRS           *string     // "WGS 84 / UTM zone 51N (EPSG:32651)"; nil when none
	PixelSize     *[2]float64 // width, height, both positive; nil when no geotransform
}

// firstQuoted finds the first quoted text in a WKT. WKT writes a quote inside
// the text as two quotes.
var firstQuoted = regexp.MustCompile(`"((?:[^"]|"")*)"`)

// ParseInfo reads the output of "gdalinfo -json". It runs no command.
func ParseInfo(gdalJSON []byte) (Info, error) {
	var doc struct {
		Size  []int `json:"size"`
		Bands []struct {
			Description         string          `json:"description"`
			ColorInterpretation string          `json:"colorInterpretation"`
			Type                string          `json:"type"`
			NoDataValue         json.RawMessage `json:"noDataValue"`
		} `json:"bands"`
		CoordinateSystem struct {
			WKT string `json:"wkt"`
		} `json:"coordinateSystem"`
		GeoTransform []float64 `json:"geoTransform"`
		STAC         struct {
			EPSG *int `json:"proj:epsg"`
		} `json:"stac"`
	}
	if err := json.Unmarshal(gdalJSON, &doc); err != nil {
		return Info{}, fmt.Errorf("read gdalinfo output: %w", err)
	}
	if len(doc.Size) != 2 {
		return Info{}, errors.New("read gdalinfo output: no image size")
	}

	info := Info{Width: doc.Size[0], Height: doc.Size[1]}

	for _, b := range doc.Bands {
		band := Band{Name: b.Description, ColorInterp: b.ColorInterpretation, DataType: b.Type}
		if raw := bytes.TrimSpace(b.NoDataValue); len(raw) > 0 && string(raw) != "null" {
			// A number keeps the text GDAL wrote. A string such as "NaN" loses its quotes.
			text := string(raw)
			if raw[0] == '"' {
				if err := json.Unmarshal(raw, &text); err != nil {
					return Info{}, fmt.Errorf("read gdalinfo output: NoData: %w", err)
				}
			}
			band.NoData = &text
		}
		info.Bands = append(info.Bands, band)
	}

	if m := firstQuoted.FindStringSubmatch(doc.CoordinateSystem.WKT); m != nil {
		crs := m[1]
		if doc.STAC.EPSG != nil {
			crs = fmt.Sprintf("%s (EPSG:%d)", crs, *doc.STAC.EPSG)
		}
		info.CRS = &crs
	}

	if gt := doc.GeoTransform; len(gt) == 6 {
		info.PixelSize = &[2]float64{math.Hypot(gt[1], gt[4]), math.Hypot(gt[2], gt[5])}
	}

	return info, nil
}
