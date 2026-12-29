// Package gdal runs the GDAL command-line tools. It is the only package of the
// program that knows their names and options.
package gdal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Client runs the GDAL tools.
type Client struct {
	Timeout time.Duration // for each command; must be above 0, or each fails with ErrTimeout
	Trace   func(Command) // called before each command; can be nil
}

// Command is one start of a GDAL tool. Env has only the settings that we add.
type Command struct {
	Tool      string
	Args, Env []string
	Stdin     string
}

var (
	ErrTimeout = errors.New("time limit reached")
	// ErrFailed: the tool ran, and its exit code is not 0.
	ErrFailed = errors.New("GDAL reported a failure")
)

// Check returns an error that names the first tool that is not in the PATH.
func Check() error {
	for _, tool := range []string{"gdalinfo", "gdal_translate", "gdalwarp", "gdaltransform"} {
		if _, err := exec.LookPath(tool); err != nil {
			return err
		}
	}
	return nil
}

// Input is the file that a tool reads.
type Input struct {
	Path     string
	Upload   bool // a file from a user, or a VRT that reads one: do not read files next to it
	TIFFOnly bool // allow only the GeoTIFF driver; gdaltransform has no option for this
}

// args returns the options of the tools that can limit the driver.
func (in Input) args() []string {
	args := []string{"-q"}
	if in.TIFFOnly {
		args = append(args, "-if", "GTiff")
	}
	return args
}

// Format is the name of a GDAL driver that writes a file.
type Format string

const (
	WebP  Format = "WEBP"
	GTiff Format = "GTiff"
	VRT   Format = "VRT"
	ENVI  Format = "ENVI"
)

// DataType is the type of the values of a band.
type DataType string

const (
	Byte    DataType = "Byte"
	Float32 DataType = "Float32"
	Float64 DataType = "Float64"
)

// Whole reports whether the values are whole numbers.
func (t DataType) Whole() bool { return !t.Complex() && !strings.HasPrefix(string(t), "Float") }

// Complex reports whether a value has two parts, such as CInt16.
func (t DataType) Complex() bool { return strings.HasPrefix(string(t), "C") }

// Is8Bit reports whether the values are unsigned 8-bit.
func (t DataType) Is8Bit() bool { return t == Byte || t == "UInt8" }

// Resampling is how GDAL makes a new pixel from the pixels of the source.
type Resampling string

const (
	Nearest Resampling = "near"
	Average Resampling = "average"
)

// CRS is a coordinate reference system.
type CRS string

const WebMercator CRS = "EPSG:3857"

// Size is a number of pixels.
type Size struct{ Width, Height int }

// Window is an area of an image, in pixels.
type Window struct{ X, Y, Width, Height int }

// Range is the lowest and highest value of a band.
type Range struct{ Low, High float64 }

// run runs one GDAL tool and returns its standard output. Only the exit code
// decides failure: GDAL can print errors and still succeed.
func (c Client) run(ctx context.Context, in Input, stdin, tool string, args ...string) ([]byte, error) {
	limited, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	cmd := exec.CommandContext(limited, tool, args...)
	environ := os.Environ()
	cmd.Env = append(environ, "GDAL_PAM_ENABLED=NO")
	if in.Upload {
		cmd.Env = append(cmd.Env, "GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR")
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}

	if c.Trace != nil {
		// Copies, so that a later change of a slice does not change the record.
		c.Trace(Command{Tool: tool, Args: slices.Clone(args), Env: slices.Clone(cmd.Env[len(environ):]), Stdin: stdin})
	}

	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return stdout.Bytes(), nil
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case errors.Is(limited.Err(), context.DeadlineExceeded):
		return nil, fmt.Errorf("%s: %w", tool, ErrTimeout)
	case errors.As(err, &exit):
		return nil, fmt.Errorf("%s: %w: %w: %s", tool, ErrFailed, err, bytes.TrimSpace(stderr.Bytes()))
	}
	return nil, fmt.Errorf("%s: %w: %s", tool, err, bytes.TrimSpace(stderr.Bytes()))
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
