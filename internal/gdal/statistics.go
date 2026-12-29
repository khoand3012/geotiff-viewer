package gdal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
)

// Statistics are the numbers of all pixels of one band.
type Statistics struct{ Min, Max, Mean, StdDev float64 }

// Statistics returns the numbers of one band of in. NoData, masked pixels, NaN
// and infinite values are left out. When alpha is not 0, that band is the mask in
// place of the mask of the band. ok is false when no value is left.
func (c Client) Statistics(ctx context.Context, in Input, band, alpha int) (s Statistics, ok bool, err error) {
	// Next to the input, so that the VRT names it relative to itself.
	tmp, err := os.MkdirTemp(filepath.Dir(in.Path), "stats-*")
	if err != nil {
		return Statistics{}, false, err
	}
	defer os.RemoveAll(tmp)

	// A VRT of one band, so that the other bands are not read. It keeps the
	// declared NoData, which reclassifyVRT needs.
	vrt := filepath.Join(tmp, "band.vrt")
	mask := Band{Number: band, Mask: true}
	if alpha != 0 {
		mask = Band{Number: alpha}
	}
	err = c.Translate(ctx, in, vrt, TranslateOptions{
		Format: VRT, Bands: []Band{{Number: band}}, Mask: &mask,
	})
	if err != nil {
		return Statistics{}, false, err
	}
	// The file can hold numbers of its own, which GDAL would give back.
	if err := removeVRTStatistics(vrt); err != nil {
		return Statistics{}, false, err
	}
	own := Input{Path: vrt, Upload: in.Upload}
	// For most types GDAL uses only one of the mask and NoData, so a band with
	// NoData is reclassified at once. So is a band with an alpha mask: GDAL reads
	// a plain VRT through to the source, and does not see that mask. GDAL also
	// counts infinite values, and can find no value in an almost empty band. Other
	// bands are reclassified, and read a second time, only in these two cases.
	declared, err := vrtHasNoData(vrt)
	if err != nil {
		return Statistics{}, false, err
	}
	atOnce := declared || alpha != 0
	if atOnce {
		if err := reclassifyVRT(vrt); err != nil {
			return Statistics{}, false, err
		}
	}
	s, ok, finite, err := c.statistics(ctx, own)
	if err != nil {
		return s, ok, err
	}
	if !atOnce && (!ok || !finite) {
		if err := reclassifyVRT(vrt); err != nil {
			return Statistics{}, false, err
		}
		s, ok, finite, err = c.statistics(ctx, own)
	}
	if err == nil && ok && !finite {
		return Statistics{}, false, errors.New("gdalinfo: the statistics are not finite numbers")
	}
	return s, ok, err
}

// statistics runs gdalinfo on a file with one band. ok is false when GDAL found
// no value. finite is false when a number is infinite or NaN; s is then empty.
func (c Client) statistics(ctx context.Context, in Input) (s Statistics, ok, finite bool, err error) {
	out, err := c.run(ctx, in, "", "gdalinfo", "-json", "-stats", in.Path)
	if err != nil {
		return Statistics{}, false, false, err
	}
	var doc struct {
		Bands []struct {
			Metadata map[string]json.RawMessage `json:"metadata"`
		} `json:"bands"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		return Statistics{}, false, false, fmt.Errorf("read gdalinfo output: %w", err)
	}
	if len(doc.Bands) == 0 {
		return Statistics{}, false, false, errors.New("read gdalinfo output: no band")
	}
	// The fields of the band are rounded to 3 decimals. The metadata is not.
	items := map[string]string{}
	if raw := doc.Bands[0].Metadata[""]; raw != nil {
		if err := json.Unmarshal(raw, &items); err != nil {
			return Statistics{}, false, false, fmt.Errorf("read gdalinfo output: metadata: %w", err)
		}
	}
	// Without a value GDAL succeeds and leaves the numbers out.
	if _, ok := items["STATISTICS_MINIMUM"]; !ok {
		return Statistics{}, false, false, nil
	}
	var values [4]float64
	for i, name := range []string{"MINIMUM", "MAXIMUM", "MEAN", "STDDEV"} {
		// On Windows GDAL writes NaN as "-nan(ind)", which does not parse.
		v, err := strconv.ParseFloat(items["STATISTICS_"+name], 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return Statistics{}, true, false, nil
		}
		values[i] = v
	}
	return Statistics{Min: values[0], Max: values[1], Mean: values[2], StdDev: values[3]}, true, true, nil
}
