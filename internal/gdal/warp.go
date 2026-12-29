package gdal

import (
	"context"
	"strconv"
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
}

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
	if o.ControlPoints {
		args = append(args, "-tps")
	}
	if o.BestOnly {
		args = append(args, "-to", "ONLY_BEST=YES", "-to", "ALLOW_BALLPARK=NO")
	}
	return c.run(ctx, in, "", "gdalwarp", append(args, in.Path, dst)...)
}
