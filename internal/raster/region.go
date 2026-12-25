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

	args := []string{"-q", "-if", "GTiff", "-ot", "Byte"}
	for _, band := range d.Bands {
		args = append(args, "-b", strconv.Itoa(band))
	}
	args = append(args, "-b", "mask,"+strconv.Itoa(d.Bands[0]))
	args = append(args, scaleArgs(d.Scale)...)
	args = append(args, "-srcwin", strconv.Itoa(win.X), strconv.Itoa(win.Y),
		strconv.Itoa(win.Width), strconv.Itoa(win.Height))
	if w, h := FitSize(win.Width, win.Height, previewSide); w != win.Width || h != win.Height {
		args = append(args, "-outsize", strconv.Itoa(w), strconv.Itoa(h))
	}
	args = append(args, "-a_nodata", "none", "-colorinterp", "red,green,blue,alpha",
		"-of", "WEBP", "-co", "QUALITY=80", src, dst)
	_, err = r.run(ctx, true, "gdal_translate", args...)
	return err
}
