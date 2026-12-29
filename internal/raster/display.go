package raster

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// The small picture of a display, for zoomed-out tiles. preview.webp has the
// automatic colours.
const pictureFile = "picture.tif"

// PrepareDisplay makes the folder displays/{key} of d in dir. When the folder
// is there, it does nothing. dir must hold the files of Render, the image must
// be placed, and d must pass Check. The display has the position of the map.
func (r Renderer) PrepareDisplay(ctx context.Context, src, dir string, _ domain.Placement, d domain.Display) (err error) {
	defer func() { err = domainError(err) }()
	folder := displayFolder(dir, d)
	if _, err := os.Stat(folder); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	meta, info, err := r.inspect(ctx, src)
	if err != nil {
		return err
	}
	mask, err := maskBand(dir, meta, d.Bands[0])
	if err != nil {
		return err
	}

	// The work is done in tmp, so that a failure leaves nothing behind. It is as
	// deep as folder, so that the paths to the image are right in both.
	parent := filepath.Dir(folder)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(parent, "display-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	original, err := relativePath(folder, src)
	if err != nil {
		return err
	}
	// Scale from 0-1 only makes the element that the lookup table replaces. A
	// hillshade has other options, below.
	options := gdal.TranslateOptions{
		Scale: ranges([3]*[2]float64{{0, 1}, {0, 1}, {0, 1}}),
		// The small copies of a file can be averages: codes that are in no pixel.
		// The VRT files keep this for the tiles.
		NoOverviews: d.Type == domain.DisplayCodes,
	}
	for c := range 3 {
		band := d.Bands[min(c, len(d.Bands)-1)]
		options.Bands = append(options.Bands, gdal.Band{Number: band})
	}
	options.Bands = append(options.Bands, gdal.Band{Number: mask, Mask: true})
	// Nothing changes the files of a hillshade after GDAL made them.
	var setTable func(file string) error
	if d.Type == domain.DisplayHillshade {
		// The elevation as it is, with its mask.
		options = gdal.TranslateOptions{
			DataType: gdal.Float32, Bands: []gdal.Band{{Number: d.Bands[0]}},
			Mask: &gdal.Band{Number: mask, Mask: true}, Gray: true,
		}
	} else {
		table := lookupPoints(d.Lookup())
		setTable = func(file string) error { return gdal.SetVRTLookup(file, table) }
	}

	how := placingOf(meta, info)
	_, err = r.writeLevels(ctx, tmp, info, how,
		func(_ int, size *gdal.Size) (gdal.Input, string, gdal.TranslateOptions, error) {
			level := options
			level.Size = size
			return upload(src), original, level, nil
		}, setTable)
	if err != nil {
		return err
	}

	// The small picture, from a level of its size.
	small := filepath.Join(tmp, "small.vrt")
	width, height := domain.FitSize(info.Width, info.Height, previewSide)
	level := options
	if width != info.Width || height != info.Height {
		level.Size = &gdal.Size{Width: width, Height: height}
	}
	if err := r.writeLevel(ctx, upload(src), small, original, level); err != nil {
		return err
	}
	picture := filepath.Join(tmp, pictureFile)
	if err := r.writePicture(ctx, small, picture, d, setTable); err != nil {
		return err
	}
	// Nothing needs the file any more, so it can stay when it cannot be removed.
	_ = os.Remove(small)
	if err := r.writeBase(ctx, src, info, how, picture, pictureFile, tmp); err != nil {
		return err
	}
	return renameRetry(ctx, tmp, folder, os.Rename)
}

// writePicture writes the small picture of d, without a position, from the VRT
// file small.
func (r Renderer) writePicture(ctx context.Context, small, picture string, d domain.Display,
	setTable func(file string) error) error {
	in := gdal.Input{Path: small, Upload: true}
	if d.Type == domain.DisplayHillshade {
		// Only gdalwarp puts NoData in the masked places. A GeoTIFF without a
		// position cannot keep NoData as gdal_translate writes it.
		noData := noElevation
		return r.gdal().Warp(ctx, in, picture, gdal.WarpOptions{
			Format: gdal.GTiff, DataType: gdal.Float32, NoData: &noData, PixelSpace: true, Compress: true,
		})
	}
	if err := setTable(small); err != nil {
		return err
	}
	return r.gdal().Translate(ctx, in, picture,
		gdal.TranslateOptions{Format: gdal.GTiff, Compress: true, NoPosition: true})
}

// renameWaits are the pauses before a refused rename is tried again.
var renameWaits = []time.Duration{20, 50, 100, 200, 400, 800}

// renameRetry renames a folder that was just written. Windows can refuse that
// for a short time, for example while a virus scanner reads a new file.
func renameRetry(ctx context.Context, from, to string, rename func(from, to string) error) error {
	err := rename(from, to)
	for _, wait := range renameWaits {
		if !errors.Is(err, os.ErrPermission) {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait * time.Millisecond):
		}
		err = rename(from, to)
	}
	return err
}

// DisplayTile is Tile for the display d, which PrepareDisplay made in dir.
func (r Renderer) DisplayTile(ctx context.Context, dir string, p domain.Placement, d domain.Display,
	z, x, y int, dst string) (err error) {
	defer func() { err = domainError(err) }()
	if d.Type == domain.DisplayHillshade {
		return r.hillshadeTile(ctx, displayFolder(dir, d), p, d.Light, z, x, y, dst)
	}
	return r.tile(ctx, displayFolder(dir, d), p, z, x, y, dst,
		len(d.Limits) > 0 || d.Type == domain.DisplayCodes)
}

// displayFolder is the folder of d in the folder of the image.
func displayFolder(dir string, d domain.Display) string {
	return filepath.Join(dir, domain.DisplaysFolder, d.Key())
}

// maskBand returns the band whose mask a display takes: its first band, as the
// automatic picture takes that of its first. The alpha band has no mask of its
// own, so it gets the mask of the automatic picture.
func maskBand(dir string, meta gdal.Info, first int) (int, error) {
	if meta.Bands[first-1].ColorInterp != alphaBand {
		return first, nil
	}
	data, err := os.ReadFile(filepath.Join(dir, displayFile))
	if err != nil {
		return 0, err
	}
	var automatic display
	if err := json.Unmarshal(data, &automatic); err != nil {
		return 0, fmt.Errorf("read %s: %w", displayFile, err)
	}
	return automatic.Bands[0], nil
}

// lookupPoints returns the lookup tables as GDAL takes them.
func lookupPoints(entries [3][]domain.LookupEntry) [3][]gdal.LookupPoint {
	var out [3][]gdal.LookupPoint
	for c, band := range entries {
		for _, e := range band {
			out[c] = append(out[c], gdal.LookupPoint{In: e.Value, Out: e.Out})
		}
	}
	return out
}
