package gdal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// Info is the metadata of an image.
type Info struct {
	Size          Size
	Bands         []BandInfo
	WKT           string // empty without a CRS
	EPSG          *int
	GeoTransform  *[6]float64
	ControlPoints int    // how many
	ControlWKT    string // the CRS of the control points
}

// BandInfo is the metadata of one band.
type BandInfo struct {
	Description, ColorInterp string
	Type                     DataType
	NoData                   *string
	// MaskFlags say what the mask of the band is, as GDAL writes them. There are
	// none when every pixel shows, or only NoData hides some.
	MaskFlags []string
}

// Info reads the metadata of an image.
func (c Client) Info(ctx context.Context, in Input) (Info, error) {
	args := []string{"-json"}
	if in.TIFFOnly {
		args = append(args, "-if", "GTiff")
	}
	out, err := c.run(ctx, in, "", "gdalinfo", append(args, in.Path)...)
	if err != nil {
		return Info{}, err
	}
	return ParseInfo(out)
}

// ParseInfo reads the output of "gdalinfo -json". It runs no command.
func ParseInfo(data []byte) (Info, error) {
	var doc struct {
		Size  []int `json:"size"`
		Bands []struct {
			Description         string          `json:"description"`
			ColorInterpretation string          `json:"colorInterpretation"`
			Type                DataType        `json:"type"`
			NoDataValue         json.RawMessage `json:"noDataValue"`
			Mask                struct {
				Flags []string `json:"flags"`
			} `json:"mask"`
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
	if err := json.Unmarshal(data, &doc); err != nil {
		return Info{}, fmt.Errorf("read gdalinfo output: %w", err)
	}
	if len(doc.Size) != 2 {
		return Info{}, errors.New("read gdalinfo output: no image size")
	}

	info := Info{
		Size:          Size{Width: doc.Size[0], Height: doc.Size[1]},
		WKT:           doc.CoordinateSystem.WKT,
		EPSG:          doc.STAC.EPSG,
		ControlPoints: len(doc.GCPs.List),
		ControlWKT:    doc.GCPs.CoordinateSystem.WKT,
	}
	if len(doc.GeoTransform) == 6 {
		info.GeoTransform = (*[6]float64)(doc.GeoTransform)
	}
	for _, b := range doc.Bands {
		band := BandInfo{
			Description: b.Description, ColorInterp: b.ColorInterpretation, Type: b.Type,
			MaskFlags: b.Mask.Flags,
		}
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
	return info, nil
}
