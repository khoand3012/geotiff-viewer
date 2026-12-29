// Package domain has the types, the errors and the calculations of the viewer.
// It runs no command, and knows nothing about HTTP, the database or files.
package domain

import (
	"errors"
	"time"
)

var (
	// ErrNotFound means that there is no image with the given ID.
	ErrNotFound   = errors.New("image not found")
	ErrNotTIFF    = errors.New("not a readable TIFF file")
	ErrComplex    = errors.New("complex-number data is not supported")
	ErrUnreadable = errors.New("the image data cannot be read")
	ErrTimeout    = errors.New("GDAL took too long")
	// ErrNoValues means that every pixel of a band is NoData, masked, NaN or
	// infinite.
	ErrNoValues = errors.New("the band has no values")
)

// The pictures that rendering writes into the folder of an image.
const (
	PreviewFile   = "preview.webp"
	ThumbnailFile = "thumbnail.webp"
)

// Image is the record of one uploaded image.
type Image struct {
	ID           string
	OriginalName string
	UploadedAt   time.Time // UTC
	FileSize     int64
	Width        int
	Height       int
	BandCount    int
	BandNames    []string // empty slice when no band has a name
	DataType     string
	NoData       *string
	CRS          *string
	PixelSize    *[2]float64
	BandsAssumed bool
}

// Band is one band of an image.
type Band struct {
	Name        string  // "" when the file has none
	ColorInterp string  // as GDAL writes it: "Red", "Gray", "Undefined"
	DataType    string  // as GDAL writes it: "Byte", "UInt16", "CInt16"
	NoData      *string // text, because GDAL can write "NaN"; nil when not declared
}

// Values of Info.Source.
const (
	SourceGeotransform  = "geotransform"
	SourceControlPoints = "control_points"
)

// Values of Info.Reason and Placement.Reason.
const (
	ReasonNoCRS          = "no_crs"
	ReasonLocalCRS       = "local_crs"
	ReasonNoPosition     = "no_position"
	ReasonNotConvertible = "not_convertible"
	ReasonOutsideMap     = "outside_map"
	ReasonCrosses180     = "crosses_180"
)

// Info is the metadata of an image.
type Info struct {
	Width, Height int
	Bands         []Band
	// CRS is a name such as "WGS 84 / UTM zone 51N (EPSG:32651)", nil when none.
	// With Source control_points it is the CRS of the control points.
	CRS       *string
	PixelSize *[2]float64 // width, height, both positive; nil when no geotransform

	// Exactly one of the next two is not empty.
	Source string // how the file places the image
	Reason string // why the file does not place it
}

// Window is an area of the original image, in its pixels.
type Window struct{ X, Y, Width, Height int }

// Placement says where an image is on the map, or why it cannot be placed.
type Placement struct {
	Placed bool
	// Reason says why the image cannot be placed. A placed image can have
	// no_crs, local_crs or no_position: its place is not a real one.
	Reason      string
	CRS         string
	Source      string
	Approximate bool
	Extent      [4]float64 // west, south, east, north, cut at the world
	MinZoom     int
	MaxZoom     int
	Resolution  float64 // metres on the map for one image pixel
	Levels      int     // number of reduced versions that are prepared
}
