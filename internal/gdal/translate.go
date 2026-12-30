package gdal

import (
	"context"
	"strconv"
	"strings"
)

// Band is a band of the source, or its mask.
type Band struct {
	Number int
	Mask   bool // the mask of the band, not its values
}

func (b Band) String() string {
	if b.Mask {
		return "mask," + strconv.Itoa(b.Number)
	}
	return strconv.Itoa(b.Number)
}

// TranslateOptions says how the new file differs from the source. A zero field
// changes nothing.
type TranslateOptions struct {
	Format    Format
	DataType  DataType // empty: as the source
	Bands     []Band   // empty: all
	Scale     []*Range // for each band of the result, to 0-255; nil: not changed
	ExpandRGB bool     // the colour table becomes three bands
	// Mask is the mask of the result, as an internal mask of the file. -expand
	// cannot write the mask as a band.
	Mask          *Band
	Window        *Window
	Size          *Size
	AssignCRS     CRS         // the result has this CRS, without a conversion
	Corners       *[4]float64 // west, north, east, south: where the result is
	Resampling    Resampling
	NoOverviews   bool // read the full image, not its small copies: they can hold averages
	RemoveNoData  bool
	RGBA          bool // mark the four bands as red, green, blue and alpha
	Gray          bool // mark each band of Bands, at least one, as grey: a mask band would be read as alpha
	Quality       int  // of WebP; 0: not set
	BandAfterBand bool // the layout of a raw file, for ENVI
	Compress      bool // lossless, for GeoTIFF
	NoPosition    bool // a GeoTIFF that does not say where it is
}

// Translate writes the image of in to the file dst.
func (c Client) Translate(ctx context.Context, in Input, dst string, o TranslateOptions) error {
	args := in.args()
	if o.NoOverviews {
		args = append(args, "-oo", "OVERVIEW_LEVEL=NONE")
	}
	if o.Format != "" {
		args = append(args, "-of", string(o.Format))
	}
	if o.DataType != "" {
		args = append(args, "-ot", string(o.DataType))
	}
	if o.Mask != nil {
		args = append(args, "--config", "GDAL_TIFF_INTERNAL_MASK", "YES")
	}
	for _, b := range o.Bands {
		args = append(args, "-b", b.String())
	}
	if o.ExpandRGB {
		args = append(args, "-expand", "rgb")
	}
	if o.Mask != nil {
		args = append(args, "-mask", o.Mask.String())
	}
	if o.RemoveNoData {
		args = append(args, "-a_nodata", "none")
	}
	if o.Size != nil {
		args = append(args, "-outsize", strconv.Itoa(o.Size.Width), strconv.Itoa(o.Size.Height))
	}
	if w := o.Window; w != nil {
		args = append(args, "-srcwin", strconv.Itoa(w.X), strconv.Itoa(w.Y),
			strconv.Itoa(w.Width), strconv.Itoa(w.Height))
	}
	if o.AssignCRS != "" {
		args = append(args, "-a_srs", string(o.AssignCRS))
	}
	if c := o.Corners; c != nil {
		args = append(args, "-a_ullr", formatFloat(c[0]), formatFloat(c[1]), formatFloat(c[2]), formatFloat(c[3]))
	}
	if o.Resampling != "" {
		args = append(args, "-r", string(o.Resampling))
	}
	for band, s := range o.Scale {
		if s != nil {
			args = append(args, "-scale_"+strconv.Itoa(band+1), formatFloat(s.Low), formatFloat(s.High), "0", "255")
		}
	}
	if o.RGBA {
		args = append(args, "-colorinterp", "red,green,blue,alpha")
	}
	if o.Gray {
		args = append(args, "-colorinterp", "gray"+strings.Repeat(",gray", max(0, len(o.Bands)-1)))
	}
	if o.Quality != 0 {
		args = append(args, "-co", "QUALITY="+strconv.Itoa(o.Quality))
	}
	if o.BandAfterBand {
		args = append(args, "-co", "INTERLEAVE=BSQ")
	}
	if o.Compress {
		args = append(args, "-co", "COMPRESS=DEFLATE")
	}
	if o.NoPosition {
		args = append(args, "-co", "PROFILE=BASELINE")
	}
	_, err := c.run(ctx, in, "", "gdal_translate", append(args, in.Path, dst)...)
	return err
}
