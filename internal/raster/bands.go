package raster

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// bandsFolder holds the numbers of each band, inside the folder of the image.
const bandsFolder = "bands"

// alphaBand is the colour interpretation of a band that says which pixels show.
const alphaBand = "Alpha"

// perDataset is the mask flag of a mask that the file has for all its bands.
const perDataset = "PER_DATASET"

// bandRecord has the fields of domain.BandNumbers. It is the content of
// bands/{band}.json.
type bandRecord struct {
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
	Mean   float64 `json:"mean"`
	StdDev float64 `json:"stddev"`
	Low    float64 `json:"low"`
	High   float64 `json:"high"`
	Codes  []int   `json:"codes"`
}

// SavedBandNumbers returns the numbers that BandNumbers saved in dir, and false
// when there are none. It runs no command.
func (r Renderer) SavedBandNumbers(dir string, band int) (_ domain.BandNumbers, ok bool, err error) {
	defer func() { err = domainError(err) }()
	data, err := os.ReadFile(bandFile(dir, band))
	if errors.Is(err, os.ErrNotExist) {
		return domain.BandNumbers{}, false, nil
	}
	if err != nil {
		return domain.BandNumbers{}, false, err
	}
	// A file that does not parse is made again, or it would fail for ever.
	var saved bandRecord
	if json.Unmarshal(data, &saved) != nil {
		return domain.BandNumbers{}, false, nil
	}
	return domain.BandNumbers(saved), true, nil
}

// bandFile is the file of the numbers of a band in the folder of the image.
func bandFile(dir string, band int) string {
	return filepath.Join(dir, bandsFolder, strconv.Itoa(band)+".json")
}

// BandNumbers returns the numbers of one band of the TIFF file at src. It saves
// them in dir, and reads them from there the next time. band must be a band of
// the file.
func (r Renderer) BandNumbers(ctx context.Context, src, dir string, band int) (_ domain.BandNumbers, err error) {
	defer func() { err = domainError(err) }()
	if saved, ok, err := r.SavedBandNumbers(dir, band); ok || err != nil {
		return saved, err
	}

	numbers, err := r.measure(ctx, src, dir, band)
	if err != nil {
		return domain.BandNumbers{}, err
	}
	data, err := json.Marshal(bandRecord(numbers))
	if err != nil {
		return domain.BandNumbers{}, err
	}
	file := bandFile(dir, band)
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return domain.BandNumbers{}, err
	}
	if err := writeFile(file, data); err != nil {
		return domain.BandNumbers{}, err
	}
	return numbers, nil
}

// BandValues returns the values of the small version of one band, sorted, without
// NoData, masked pixels, NaN and infinite values. It reads them as BandNumbers
// does, and saves nothing. band must be a band of the file.
func (r Renderer) BandValues(ctx context.Context, src, dir string, band int) (_ []float64, err error) {
	defer func() { err = domainError(err) }()
	meta, info, err := r.inspect(ctx, src)
	if err != nil {
		return nil, err
	}
	values, mask, err := r.smallBand(ctx, src, dir, info, meta.Bands[band-1], band, alphaFor(meta.Bands, band))
	if err != nil {
		return nil, err
	}
	kept := values[:0]
	for i, v := range values {
		if mask[i] != 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
			kept = append(kept, v)
		}
	}
	slices.Sort(kept)
	return kept, nil
}

// measure calculates the numbers of one band.
func (r Renderer) measure(ctx context.Context, src, dir string, band int) (domain.BandNumbers, error) {
	meta, info, err := r.inspect(ctx, src)
	if err != nil {
		return domain.BandNumbers{}, err
	}
	// The small version comes first: it fails on damaged data, and the
	// statistics do not.
	alpha := alphaFor(meta.Bands, band)
	values, mask, err := r.smallBand(ctx, src, dir, info, meta.Bands[band-1], band, alpha)
	if err != nil {
		return domain.BandNumbers{}, err
	}
	all, ok, err := r.gdal().Statistics(ctx, upload(src), band, alpha)
	if err != nil {
		return domain.BandNumbers{}, markFailure(err, domain.ErrUnreadable)
	}
	low, high, some := domain.Percentiles(values, mask, lowFraction, highFraction)
	if !ok {
		if some {
			return domain.BandNumbers{}, fmt.Errorf("%w: no statistics for a band with values", domain.ErrUnreadable)
		}
		return domain.BandNumbers{}, domain.ErrNoValues
	}
	if !some {
		// The small version of a large image can miss every value.
		low, high = all.Min, all.Max
	}
	return domain.BandNumbers{
		Min: all.Min, Max: all.Max, Mean: all.Mean, StdDev: all.StdDev,
		Low: low, High: high, Codes: domain.Codes(values, mask, domain.MostCodes),
	}, nil
}

// alphaFor returns the alpha band to use as the mask of the band, or 0 to keep
// the mask of the band. GDAL's own mask does not always have the alpha: with
// NoData, it holds only the NoData. A mask of the whole file stays: it is an
// internal mask, or already the alpha.
func alphaFor(bands []gdal.BandInfo, band int) int {
	if bands[band-1].ColorInterp == alphaBand || slices.Contains(bands[band-1].MaskFlags, perDataset) {
		return 0
	}
	return 1 + slices.IndexFunc(bands, func(b gdal.BandInfo) bool { return b.ColorInterp == alphaBand })
}

// smallBand returns the values and the mask of the small version of one band.
// The mask is the alpha band when alpha is not 0, else the mask of the band. It
// is 0 also for the declared NoData value, which those masks do not always have.
func (r Renderer) smallBand(ctx context.Context, src, dir string, info domain.Info, meta gdal.BandInfo,
	band, alpha int) (values, mask []float64, err error) {
	tmp, err := os.MkdirTemp(dir, "band-*")
	if err != nil {
		return nil, nil, err
	}
	defer os.RemoveAll(tmp)

	width, height := domain.FitSize(info.Width, info.Height, previewSide)
	maskBand := gdal.Band{Number: band, Mask: true}
	if alpha != 0 {
		maskBand = gdal.Band{Number: alpha}
	}
	small := filepath.Join(tmp, "small.tif")
	options := gdal.TranslateOptions{
		Format: gdal.GTiff, DataType: gdal.Float64, Bands: []gdal.Band{{Number: band}, maskBand},
		// The small copies of a file can be averages: values that are in no pixel,
		// also for the codes of a band with fractions as its type.
		NoOverviews: true,
	}
	if width != info.Width || height != info.Height {
		options.Size = &gdal.Size{Width: width, Height: height}
	}
	if err := r.gdal().Translate(ctx, upload(src), small, options); err != nil {
		return nil, nil, markFailure(err, domain.ErrUnreadable)
	}
	pixels := width * height
	both, err := r.readValues(ctx, small, filepath.Join(tmp, "small.raw"), 2*pixels)
	if err != nil {
		return nil, nil, err
	}
	values, mask = both[:pixels], both[pixels:]
	// Only an alpha above 0 counts.
	for i, v := range mask {
		if v < 0 {
			mask[i] = 0
		}
	}
	skipNoData(values, mask, meta)
	return values, mask, nil
}

// skipNoData sets the mask to 0 where a value is the declared NoData value.
func skipNoData(values, mask []float64, band gdal.BandInfo) {
	if band.NoData == nil {
		return
	}
	noData, err := strconv.ParseFloat(*band.NoData, 64)
	if err != nil {
		return
	}
	for i, v := range values {
		// GDAL writes the value of a Float32 band with more digits than it has.
		if v == noData || (band.Type == gdal.Float32 && float32(v) == float32(noData)) {
			mask[i] = 0
		}
	}
}

// writeFile writes data under a temporary name and renames it, so that a reader
// never sees a part of the file.
func writeFile(path string, data []byte) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(path), "new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails after the rename
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
