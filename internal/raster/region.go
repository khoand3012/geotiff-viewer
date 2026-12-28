package raster

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// Window is an area of the original image, in its pixels.
type Window struct{ X, Y, Width, Height int }

// Region writes the area win of the TIFF file at src to dst as a WebP file, with
// the bands and brightness that Render saved in dir. The longest side is at
// most 2048 pixels, and the area is never enlarged. win must be inside the image.
func (r Renderer) Region(ctx context.Context, src, dir string, win Window, dst string) error {
	data, err := os.ReadFile(filepath.Join(dir, displayFile))
	if err != nil {
		return err
	}
	var d display
	if err := json.Unmarshal(data, &d); err != nil {
		return fmt.Errorf("read %s: %w", displayFile, err)
	}

	cut := []string{"-srcwin", strconv.Itoa(win.X), strconv.Itoa(win.Y),
		strconv.Itoa(win.Width), strconv.Itoa(win.Height)}
	if w, h := FitSize(win.Width, win.Height, previewSide); w != win.Width || h != win.Height {
		cut = append(cut, "-outsize", strconv.Itoa(w), strconv.Itoa(h))
	}

	bands := d.Bands
	if d.Palette {
		tmp, err := os.MkdirTemp(filepath.Dir(dst), "region-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		expanded := filepath.Join(tmp, "expanded.tif")
		args := append(expandArgs("GTiff", d.Bands[0]), cut...)
		if _, err := r.run(ctx, true, "gdal_translate", append(args, src, expanded)...); err != nil {
			return err
		}
		// The area is already cut, and in colour.
		src, cut, bands = expanded, nil, expandedBands
	}

	args := append([]string{"-q", "-if", "GTiff", "-ot", "Byte"}, bandArgs(bands)...)
	args = append(args, scaleArgs(d.Scale)...)
	args = append(args, cut...)
	args = append(args, "-a_nodata", "none", "-colorinterp", "red,green,blue,alpha",
		"-of", "WEBP", "-co", "QUALITY=80", src, dst)
	_, err = r.run(ctx, true, "gdal_translate", args...)
	return err
}
