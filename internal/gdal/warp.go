package gdal

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// WarpOptions says how to put an image in another coordinate system.
type WarpOptions struct {
	Format        Format
	To            CRS
	ControlPoints bool        // place the image with its control points, not exactly on a plane
	Extent        *[4]float64 // west, south, east, north
	Size          *Size
	Alpha         bool // add a band that says where the image has no data
	Resampling    Resampling
	Quality       int  // of WebP; 0: not set
	Lossless      bool // WebP with the exact colours
	BestOnly      bool // fail when only a less exact method is there
	DataType      DataType
	NoData        *float64 // the value of the places without data
	PixelSpace    bool     // keep the pixels: neither side has a position
	Compress      bool     // lossless, for GeoTIFF
	// Exact converts each position. Else GDAL may miss it by 0.125 pixel to save
	// time, differently for each extent.
	Exact bool
	// Cutline is a GeoJSON file: outside its outline, the alpha band is 0.
	Cutline string
}

// ErrInvalidCutline: GDAL does not accept the outline of WarpOptions.Cutline.
var ErrInvalidCutline = errors.New("GDAL does not accept the cutline")

// standardOutput is the name that GDAL gives to its standard output.
const standardOutput = "/vsistdout/"

// Warp writes the image of in to the file dst, in another coordinate system.
func (c Client) Warp(ctx context.Context, in Input, dst string, o WarpOptions) error {
	_, err := c.warp(ctx, in, dst, o)
	return err
}

// WarpVRT is Warp to a VRT, which it returns. It sets the format itself. GDAL
// writes the VRT to its standard output, not to a file. So a full disk is never
// a failure of GDAL.
func (c Client) WarpVRT(ctx context.Context, in Input, o WarpOptions) ([]byte, error) {
	o.Format = VRT
	return c.warp(ctx, in, standardOutput, o)
}

func (c Client) warp(ctx context.Context, in Input, dst string, o WarpOptions) ([]byte, error) {
	args := in.args()
	if o.Format != "" {
		args = append(args, "-of", string(o.Format))
	}
	if o.DataType != "" {
		args = append(args, "-ot", string(o.DataType))
	}
	if o.NoData != nil {
		args = append(args, "-dstnodata", formatFloat(*o.NoData))
	}
	if o.PixelSpace {
		args = append(args, "-to", "SRC_METHOD=NO_GEOTRANSFORM", "-to", "DST_METHOD=NO_GEOTRANSFORM")
	}
	if o.Exact {
		args = append(args, "-et", "0")
	}
	if o.Cutline != "" {
		args = append(args, "-cutline", o.Cutline)
	}
	if o.To != "" {
		args = append(args, "-t_srs", string(o.To))
	}
	if e := o.Extent; e != nil {
		args = append(args, "-te", formatFloat(e[0]), formatFloat(e[1]), formatFloat(e[2]), formatFloat(e[3]))
	}
	if o.Size != nil {
		args = append(args, "-ts", strconv.Itoa(o.Size.Width), strconv.Itoa(o.Size.Height))
	}
	if o.Alpha {
		args = append(args, "-dstalpha")
	}
	if o.Resampling != "" {
		args = append(args, "-r", string(o.Resampling))
	}
	if o.Quality != 0 {
		args = append(args, "-co", "QUALITY="+strconv.Itoa(o.Quality))
	}
	if o.Lossless {
		args = append(args, "-co", "LOSSLESS=YES")
	}
	if o.Compress {
		args = append(args, "-co", "COMPRESS=DEFLATE")
	}
	if o.ControlPoints {
		args = append(args, "-tps")
	}
	if o.BestOnly {
		args = append(args, "-to", "ONLY_BEST=YES", "-to", "ALLOW_BALLPARK=NO")
	}
	out, err := c.run(ctx, in, "", "gdalwarp", append(args, in.Path, dst)...)
	// Only the message tells this refusal from other failures.
	if o.Cutline != "" && errors.Is(err, ErrFailed) &&
		strings.Contains(err.Error(), "ERROR 1: Cutline polygon is invalid:") {
		err = fmt.Errorf("%w: %w", ErrInvalidCutline, err)
	}
	return out, err
}
