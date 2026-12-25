package raster

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

var (
	ErrNotTIFF    = errors.New("not a readable TIFF file")
	ErrComplex    = errors.New("complex-number data is not supported")
	ErrUnreadable = errors.New("the image data cannot be read")
	ErrTimeout    = errors.New("GDAL took too long")
)

const (
	previewSide   = 2048
	thumbnailSide = 256
	lowFraction   = 0.02
	highFraction  = 0.98
	// displayFile holds how Render showed the image, for Region.
	displayFile = "display.json"
)

// display is the content of display.json.
type display struct {
	Bands [3]int         `json:"bands"`
	Scale [3]*[2]float64 `json:"scale"` // low and high value; nil when not stretched
}

// Renderer runs the GDAL tools. The steps and rules are in REQUIREMENTS
// section 6, "GDAL commands".
type Renderer struct {
	Timeout time.Duration // for each GDAL command
}

// Inspect reads the metadata of the TIFF file at src.
func (r Renderer) Inspect(ctx context.Context, src string) (Info, error) {
	out, err := r.run(ctx, true, "gdalinfo", "-json", "-if", "GTiff", src)
	if err != nil {
		return Info{}, markExit(err, ErrNotTIFF)
	}
	info, err := ParseInfo(out)
	if err != nil {
		return Info{}, err
	}
	for _, b := range info.Bands {
		if strings.HasPrefix(b.DataType, "C") {
			return Info{}, ErrComplex
		}
	}
	return info, nil
}

// Render writes preview.webp, thumbnail.webp and display.json in dir, and removes its
// temporary files. info must come from Inspect on the same file.
func (r Renderer) Render(ctx context.Context, src string, info Info, dir string) (Selection, error) {
	if len(info.Bands) == 0 {
		return Selection{}, fmt.Errorf("%w: no bands", ErrUnreadable)
	}
	sel := SelectBands(info.Bands)

	tmp, err := os.MkdirTemp(dir, "render-*")
	if err != nil {
		return Selection{}, err
	}
	defer os.RemoveAll(tmp)

	// The chosen bands and the mask, at the size of the preview.
	width, height := FitSize(info.Width, info.Height, previewSide)
	small := filepath.Join(tmp, "small.tif")
	args := []string{"-q", "-if", "GTiff", "-of", "GTiff", "-ot", "Float64"}
	for _, band := range sel.Bands {
		args = append(args, "-b", strconv.Itoa(band))
	}
	args = append(args, "-b", "mask,"+strconv.Itoa(sel.Bands[0]))
	if width != info.Width || height != info.Height {
		args = append(args, "-outsize", strconv.Itoa(width), strconv.Itoa(height))
	}
	if _, err := r.run(ctx, true, "gdal_translate", append(args, src, small)...); err != nil {
		return Selection{}, markExit(err, ErrUnreadable)
	}

	shown := display{Bands: sel.Bands}
	if !is8Bit(info.Bands, sel) {
		shown.Scale, err = r.stretch(ctx, small, filepath.Join(tmp, "small.raw"), width*height)
		if err != nil {
			return Selection{}, err
		}
	}
	args = append([]string{"-q", "-ot", "Byte"}, scaleArgs(shown.Scale)...)
	preview := filepath.Join(dir, "preview.webp")
	args = append(args, "-a_nodata", "none", "-colorinterp", "red,green,blue,alpha",
		"-of", "WEBP", "-co", "QUALITY=80", small, preview)
	if _, err := r.run(ctx, false, "gdal_translate", args...); err != nil {
		return Selection{}, err
	}

	args = []string{"-q", "-r", "average"}
	if w, h := FitSize(width, height, thumbnailSide); w != width || h != height {
		args = append(args, "-outsize", strconv.Itoa(w), strconv.Itoa(h))
	}
	args = append(args, "-of", "WEBP", "-co", "QUALITY=80", preview, filepath.Join(dir, "thumbnail.webp"))
	if _, err := r.run(ctx, false, "gdal_translate", args...); err != nil {
		return Selection{}, err
	}
	data, err := json.Marshal(shown)
	if err != nil {
		return Selection{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, displayFile), data, 0o644); err != nil {
		return Selection{}, err
	}
	return sel, nil
}

// stretch returns the values that stretch the three picture bands of small. An
// entry is nil when the band has no value to measure. It writes the raw values
// to raw. pixels is the number of pixels in one band.
func (r Renderer) stretch(ctx context.Context, small, raw string, pixels int) ([3]*[2]float64, error) {
	var scale [3]*[2]float64
	_, err := r.run(ctx, false, "gdal_translate", "-q", "-of", "ENVI", "-co", "INTERLEAVE=BSQ", small, raw)
	if err != nil {
		return scale, err
	}
	data, err := os.ReadFile(raw)
	if err != nil {
		return scale, err
	}
	// Three picture bands, then the mask.
	if len(data) != 4*pixels*8 {
		return scale, fmt.Errorf("raw file has %d bytes, want %d", len(data), 4*pixels*8)
	}
	values := make([]float64, 4*pixels)
	for i := range values {
		values[i] = math.Float64frombits(binary.LittleEndian.Uint64(data[i*8:]))
	}

	mask := values[3*pixels:]
	for band := range 3 {
		lo, hi, ok := Percentiles(values[band*pixels:(band+1)*pixels], mask, lowFraction, highFraction)
		if ok {
			scale[band] = &[2]float64{lo, hi}
		}
	}
	return scale, nil
}

// scaleArgs returns the -scale options of gdal_translate for the picture bands.
func scaleArgs(scale [3]*[2]float64) []string {
	var args []string
	for band, s := range scale {
		if s != nil {
			args = append(args, "-scale_"+strconv.Itoa(band+1),
				formatFloat(s[0]), formatFloat(s[1]), "0", "255")
		}
	}
	return args
}

// run runs one GDAL tool and returns its standard output. Only the exit code
// decides failure: GDAL can print errors and still succeed. readsUpload is true
// when the command opens the uploaded file.
func (r Renderer) run(ctx context.Context, readsUpload bool, tool string, args ...string) ([]byte, error) {
	limited, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()

	cmd := exec.CommandContext(limited, tool, args...)
	cmd.Env = append(os.Environ(), "GDAL_PAM_ENABLED=NO")
	if readsUpload {
		cmd.Env = append(cmd.Env, "GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR")
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	err := cmd.Run()
	switch {
	case err == nil:
		return stdout.Bytes(), nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.Is(limited.Err(), context.DeadlineExceeded):
		return nil, fmt.Errorf("%s: %w", tool, ErrTimeout)
	}
	return nil, fmt.Errorf("%s: %w: %s", tool, err, bytes.TrimSpace(stderr.Bytes()))
}

// markExit marks err with kind when the tool ran and reported failure. Other
// errors, such as a time limit or a missing tool, stay as they are.
func markExit(err, kind error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return fmt.Errorf("%w: %w", kind, err)
	}
	return err
}

// is8Bit reports whether every chosen band holds unsigned 8-bit values.
func is8Bit(bands []Band, sel Selection) bool {
	for _, band := range sel.Bands {
		if t := bands[band-1].DataType; t != "Byte" && t != "UInt8" {
			return false
		}
	}
	return true
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
