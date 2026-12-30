package raster

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

const (
	previewSide   = 2048
	thumbnailSide = 256
	lowFraction   = 0.02
	highFraction  = 0.98
	webpQuality   = 80
	// displayFile holds how Render showed the image, for Region.
	displayFile = "display.json"
)

// display is the content of display.json.
type display struct {
	Bands [3]int         `json:"bands"`
	Scale [3]*[2]float64 `json:"scale"` // low and high value; nil when not stretched
	// Palette: the colours come from the colour table of the first band.
	Palette bool `json:"palette,omitempty"`
}

// Renderer runs the GDAL tools. The steps and rules are in
// docs/GEO-1/GEO-1-geotiff-viewer-design.md, "GDAL commands".
type Renderer struct {
	Timeout time.Duration // for each GDAL command

	trace func(gdal.Command) // for tests, to record each command; nil records nothing
}

func (r Renderer) gdal() gdal.Client {
	return gdal.Client{Timeout: r.Timeout, Trace: r.trace}
}

// upload is the input for the uploaded file, which must be a GeoTIFF.
func upload(path string) gdal.Input {
	return gdal.Input{Path: path, Upload: true, TIFFOnly: true}
}

// domainError adds domain.ErrTimeout to a time limit of GDAL, because the API
// looks for it. Every exported function of Renderer passes its error through
// here.
func domainError(err error) error {
	if errors.Is(err, gdal.ErrTimeout) && !errors.Is(err, domain.ErrTimeout) {
		return fmt.Errorf("%w: %w", domain.ErrTimeout, err)
	}
	return err
}

// markFailure marks err with kind when the tool ran and reported failure. Other
// errors, such as a time limit or a missing tool, stay as they are.
func markFailure(err, kind error) error {
	if errors.Is(err, gdal.ErrFailed) {
		return fmt.Errorf("%w: %w", kind, err)
	}
	return err
}

// Inspect reads the metadata of the TIFF file at src.
func (r Renderer) Inspect(ctx context.Context, src string) (_ domain.Info, err error) {
	defer func() { err = domainError(err) }()
	_, info, err := r.inspect(ctx, src)
	return info, err
}

// inspect is Inspect, with the metadata as GDAL gives it.
func (r Renderer) inspect(ctx context.Context, src string) (gdal.Info, domain.Info, error) {
	meta, err := r.gdal().Info(ctx, upload(src))
	if err != nil {
		return gdal.Info{}, domain.Info{}, markFailure(err, domain.ErrNotTIFF)
	}
	for _, b := range meta.Bands {
		if b.Type.Complex() {
			return gdal.Info{}, domain.Info{}, domain.ErrComplex
		}
	}
	return meta, describe(meta), nil
}

// Render writes preview.webp, thumbnail.webp and display.json in dir, and removes its
// temporary files. info must come from Inspect on the same file.
func (r Renderer) Render(ctx context.Context, src string, info domain.Info, dir string) (_ domain.Selection, err error) {
	defer func() { err = domainError(err) }()
	if len(info.Bands) == 0 {
		return domain.Selection{}, fmt.Errorf("%w: no bands", domain.ErrUnreadable)
	}
	sel := domain.SelectBands(info.Bands)
	shown := display{Bands: sel.Bands, Palette: hasPalette(info.Bands)}

	tmp, err := os.MkdirTemp(dir, "render-*")
	if err != nil {
		return domain.Selection{}, err
	}
	defer os.RemoveAll(tmp)

	// The picture bands and the mask, at the size of the preview.
	width, height := domain.FitSize(info.Width, info.Height, previewSide)
	small := filepath.Join(tmp, "small.tif")
	options := gdal.TranslateOptions{Format: gdal.GTiff, DataType: gdal.Float64, Bands: pictureBands(sel.Bands)}
	if shown.Palette {
		options = expanded(gdal.GTiff, sel.Bands[0])
	}
	if width != info.Width || height != info.Height {
		options.Size = &gdal.Size{Width: width, Height: height}
	}
	if err := r.gdal().Translate(ctx, upload(src), small, options); err != nil {
		return domain.Selection{}, markFailure(err, domain.ErrUnreadable)
	}

	if !shown.Palette && !is8Bit(info.Bands, sel) {
		shown.Scale, err = r.stretch(ctx, small, filepath.Join(tmp, "small.raw"), width*height)
		if err != nil {
			return domain.Selection{}, err
		}
	}
	options = gdal.TranslateOptions{
		Format: gdal.WebP, DataType: gdal.Byte, Scale: ranges(shown.Scale),
		RemoveNoData: true, RGBA: true, Quality: webpQuality,
	}
	if shown.Palette {
		options.Bands = pictureBands(expandedBands)
	}
	preview := filepath.Join(dir, domain.PreviewFile)
	if err := r.gdal().Translate(ctx, gdal.Input{Path: small}, preview, options); err != nil {
		return domain.Selection{}, err
	}

	options = gdal.TranslateOptions{Format: gdal.WebP, Resampling: gdal.Average, Quality: webpQuality}
	if w, h := domain.FitSize(width, height, thumbnailSide); w != width || h != height {
		options.Size = &gdal.Size{Width: w, Height: h}
	}
	thumbnail := filepath.Join(dir, domain.ThumbnailFile)
	if err := r.gdal().Translate(ctx, gdal.Input{Path: preview}, thumbnail, options); err != nil {
		return domain.Selection{}, err
	}
	data, err := json.Marshal(shown)
	if err != nil {
		return domain.Selection{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, displayFile), data, 0o644); err != nil {
		return domain.Selection{}, err
	}
	return sel, nil
}

// readValues returns the count values of small, band after band. small must hold
// Float64 values. It writes the raw values to raw.
func (r Renderer) readValues(ctx context.Context, small, raw string, count int) ([]float64, error) {
	err := r.gdal().Translate(ctx, gdal.Input{Path: small}, raw,
		gdal.TranslateOptions{Format: gdal.ENVI, BandAfterBand: true})
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(raw)
	if err != nil {
		return nil, err
	}
	if len(data) != count*8 {
		return nil, fmt.Errorf("raw file has %d bytes, want %d", len(data), count*8)
	}
	values := make([]float64, count)
	for i := range values {
		values[i] = math.Float64frombits(binary.LittleEndian.Uint64(data[i*8:]))
	}
	return values, nil
}

// stretch returns the values that stretch the three picture bands of small. An
// entry is nil when the band has no value to measure. It writes the raw values
// to raw. pixels is the number of pixels in one band.
func (r Renderer) stretch(ctx context.Context, small, raw string, pixels int) ([3]*[2]float64, error) {
	var scale [3]*[2]float64
	// Three picture bands, then the mask.
	values, err := r.readValues(ctx, small, raw, 4*pixels)
	if err != nil {
		return scale, err
	}

	mask := values[3*pixels:]
	for band := range 3 {
		lo, hi, ok := domain.Percentiles(values[band*pixels:(band+1)*pixels], mask, lowFraction, highFraction)
		if ok {
			scale[band] = &[2]float64{lo, hi}
		}
	}
	return scale, nil
}

// expandedBands are the picture bands of a file made with expanded.
var expandedBands = [3]int{1, 2, 3}

// expanded returns the options that turn the colour table of a band into red,
// green and blue bands, in a file of the format. The result keeps the mask.
func expanded(format gdal.Format, band int) gdal.TranslateOptions {
	return gdal.TranslateOptions{
		Format: format, Bands: []gdal.Band{{Number: band}}, ExpandRGB: true,
		Mask: &gdal.Band{Number: band, Mask: true}, RemoveNoData: true,
	}
}

// pictureBands chooses the picture bands and, as the last band, the mask.
func pictureBands(bands [3]int) []gdal.Band {
	var out []gdal.Band
	for _, band := range bands {
		out = append(out, gdal.Band{Number: band})
	}
	return append(out, gdal.Band{Number: bands[0], Mask: true})
}

// ranges returns the brightness of the picture bands as GDAL takes it.
func ranges(scale [3]*[2]float64) []*gdal.Range {
	out := make([]*gdal.Range, len(scale))
	for band, s := range scale {
		if s != nil {
			out[band] = &gdal.Range{Low: s[0], High: s[1]}
		}
	}
	return out
}

// hasPalette reports whether the picture is the first band, shown with its
// colour table. The table gives the colour of each value.
func hasPalette(bands []domain.Band) bool {
	return len(bands) < 3 && bands[0].ColorInterp == "Palette"
}

// is8Bit reports whether every chosen band holds unsigned 8-bit values.
func is8Bit(bands []domain.Band, sel domain.Selection) bool {
	for _, band := range sel.Bands {
		if !gdal.DataType(bands[band-1].DataType).Is8Bit() {
			return false
		}
	}
	return true
}
