// Package raster reads GeoTIFF metadata and makes pictures with the GDAL tools.
package raster

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// firstQuoted finds the first quoted text in a WKT. WKT writes a quote inside
// the text as two quotes.
var firstQuoted = regexp.MustCompile(`"((?:[^"]|"")*)"`)

// describe says what the metadata means for the viewer.
func describe(meta gdal.Info) domain.Info {
	info := domain.Info{Width: meta.Size.Width, Height: meta.Size.Height}

	for _, b := range meta.Bands {
		info.Bands = append(info.Bands, domain.Band{
			Name: b.Description, ColorInterp: b.ColorInterp, DataType: string(b.Type), NoData: b.NoData,
		})
	}

	wkt, gcpWKT := meta.WKT, meta.ControlWKT
	info.CRS = crsName(wkt)
	if info.CRS != nil && meta.EPSG != nil {
		crs := fmt.Sprintf("%s (EPSG:%d)", *info.CRS, *meta.EPSG)
		info.CRS = &crs
	}
	if info.CRS == nil {
		info.CRS = crsName(gcpWKT)
	}

	if gt := meta.GeoTransform; gt != nil {
		info.PixelSize = &[2]float64{math.Hypot(gt[1], gt[4]), math.Hypot(gt[2], gt[5])}
	}

	// The order of these cases is the order in the design: the first match counts.
	switch {
	case info.PixelSize != nil && wkt != "" && !isLocal(wkt):
		info.Source = domain.SourceGeotransform
	case meta.ControlPoints > 0 && gcpWKT != "" && !isLocal(gcpWKT):
		info.Source = domain.SourceControlPoints
		info.CRS = crsName(gcpWKT) // the main CRS does not place the image
	case wkt == "" && gcpWKT == "":
		info.Reason = domain.ReasonNoCRS
	case isLocal(wkt) || isLocal(gcpWKT):
		info.Reason = domain.ReasonLocalCRS
	default:
		info.Reason = domain.ReasonNoPosition
	}

	return info
}

// crsName is the name of the CRS in a WKT, or nil when there is none.
func crsName(wkt string) *string {
	m := firstQuoted.FindStringSubmatch(wkt)
	if m == nil {
		return nil
	}
	return &m[1]
}

// inDegrees says that a CRS is geographic or geodetic, and not projected. Its
// positions are angles, or metres when it is geocentric. The CRS can be inside a
// compound or bound CRS. A projected CRS has a CRS in degrees inside.
func inDegrees(wkt string) bool {
	has := func(keywords ...string) bool {
		return slices.ContainsFunc(keywords, func(k string) bool { return strings.Contains(wkt, k+"[") })
	}
	return has("GEOGCRS", "GEODCRS", "GEOGCS") && !has("PROJCRS", "PROJCS")
}

// isLocal says that a CRS has no relation to the earth.
func isLocal(wkt string) bool {
	return strings.HasPrefix(wkt, "ENGCRS") || strings.HasPrefix(wkt, "LOCAL_CS")
}
