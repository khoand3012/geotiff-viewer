package raster

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/gdal"
)

// Region writes the area win of the TIFF file at src to dst as a WebP file, with
// the bands and brightness that Render saved in dir. The longest side is at
// most 2048 pixels, and the area is never enlarged. win must be inside the image.
func (r Renderer) Region(ctx context.Context, src, dir string, win domain.Window, dst string) (err error) {
	defer func() { err = domainError(err) }()
	data, err := os.ReadFile(filepath.Join(dir, displayFile))
	if err != nil {
		return err
	}
	var d display
	if err := json.Unmarshal(data, &d); err != nil {
		return fmt.Errorf("read %s: %w", displayFile, err)
	}

	window := gdal.Window(win)
	cut := &window
	var size *gdal.Size
	if w, h := domain.FitSize(win.Width, win.Height, previewSide); w != win.Width || h != win.Height {
		size = &gdal.Size{Width: w, Height: h}
	}

	bands := d.Bands
	if d.Palette {
		tmp, err := os.MkdirTemp(filepath.Dir(dst), "region-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		// A GeoTIFF too, so upload(src) below keeps the same settings for it.
		colours := filepath.Join(tmp, "expanded.tif")
		options := expanded(gdal.GTiff, d.Bands[0])
		options.Window, options.Size = cut, size
		if err := r.gdal().Translate(ctx, upload(src), colours, options); err != nil {
			return err
		}
		// The area is already cut, and in colour.
		src, cut, size, bands = colours, nil, nil, expandedBands
	}

	return r.gdal().Translate(ctx, upload(src), dst, gdal.TranslateOptions{
		Format: gdal.WebP, DataType: gdal.Byte, Bands: pictureBands(bands), Scale: ranges(d.Scale),
		Window: cut, Size: size, RemoveNoData: true, RGBA: true, Quality: webpQuality,
	})
}
