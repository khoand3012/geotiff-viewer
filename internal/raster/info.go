// Package raster reads GeoTIFF metadata and makes pictures with the GDAL tools.
package raster

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"

	"geotiff-viewer/internal/domain"
)

// firstQuoted finds the first quoted text in a WKT. WKT writes a quote inside
// the text as two quotes.
var firstQuoted = regexp.MustCompile(`"((?:[^"]|"")*)"`)

// ParseInfo reads the output of "gdalinfo -json". It runs no command.
func ParseInfo(gdalJSON []byte) (domain.Info, error) {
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
		GCPs         struct {
			CoordinateSystem struct {
				WKT string `json:"wkt"`
			} `json:"coordinateSystem"`
			List []json.RawMessage `json:"gcpList"`
		} `json:"gcps"`
		STAC struct {
			EPSG *int `json:"proj:epsg"`
		} `json:"stac"`
	}
	if err := json.Unmarshal(gdalJSON, &doc); err != nil {
		return domain.Info{}, fmt.Errorf("read gdalinfo output: %w", err)
	}
	if len(doc.Size) != 2 {
		return domain.Info{}, errors.New("read gdalinfo output: no image size")
	}

	info := domain.Info{Width: doc.Size[0], Height: doc.Size[1]}

	for _, b := range doc.Bands {
		band := domain.Band{Name: b.Description, ColorInterp: b.ColorInterpretation, DataType: b.Type}
		if raw := bytes.TrimSpace(b.NoDataValue); len(raw) > 0 && string(raw) != "null" {
			// A number keeps the text GDAL wrote. A string such as "NaN" loses its quotes.
			text := string(raw)
			if raw[0] == '"' {
				if err := json.Unmarshal(raw, &text); err != nil {
					return domain.Info{}, fmt.Errorf("read gdalinfo output: NoData: %w", err)
				}
			}
			band.NoData = &text
		}
		info.Bands = append(info.Bands, band)
	}

	wkt, gcpWKT := doc.CoordinateSystem.WKT, doc.GCPs.CoordinateSystem.WKT
	info.CRS = crsName(wkt)
	if info.CRS != nil && doc.STAC.EPSG != nil {
		crs := fmt.Sprintf("%s (EPSG:%d)", *info.CRS, *doc.STAC.EPSG)
		info.CRS = &crs
	}
	if info.CRS == nil {
		info.CRS = crsName(gcpWKT)
	}

	if gt := doc.GeoTransform; len(gt) == 6 {
		info.PixelSize = &[2]float64{math.Hypot(gt[1], gt[4]), math.Hypot(gt[2], gt[5])}
	}

	// The order of these cases is the order in the design: the first match counts.
	switch {
	case info.PixelSize != nil && wkt != "" && !isLocal(wkt):
		info.Source = domain.SourceGeotransform
	case len(doc.GCPs.List) > 0 && gcpWKT != "" && !isLocal(gcpWKT):
		info.Source = domain.SourceControlPoints
		info.CRS = crsName(gcpWKT) // the main CRS does not place the image
	case wkt == "" && gcpWKT == "":
		info.Reason = domain.ReasonNoCRS
	case isLocal(wkt) || isLocal(gcpWKT):
		info.Reason = domain.ReasonLocalCRS
	default:
		info.Reason = domain.ReasonNoPosition
	}

	return info, nil
}

// crsName is the name of the CRS in a WKT, or nil when there is none.
func crsName(wkt string) *string {
	m := firstQuoted.FindStringSubmatch(wkt)
	if m == nil {
		return nil
	}
	return &m[1]
}

// isLocal says that a CRS has no relation to the earth.
func isLocal(wkt string) bool {
	return strings.HasPrefix(wkt, "ENGCRS") || strings.HasPrefix(wkt, "LOCAL_CS")
}
