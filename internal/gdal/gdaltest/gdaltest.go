// Package gdaltest runs GDAL for tests, so that they check our pictures without
// the code under test. Only tests import it.
package gdaltest

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"geotiff-viewer/internal/gdal"
)

// Run runs a GDAL tool and returns its standard output.
func Run(t testing.TB, tool string, args ...string) []byte {
	t.Helper()
	return run(t, nil, tool, args...)
}

// Succeeds runs a GDAL tool and tells whether it worked, for a test that
// depends on what GDAL can do on this computer.
func Succeeds(tool string, args ...string) bool {
	return command(tool, args...).Run() == nil
}

// Info returns the metadata of an image.
func Info(t testing.TB, path string) gdal.Info {
	t.Helper()
	info, err := gdal.ParseInfo(Run(t, "gdalinfo", "-json", path))
	if err != nil {
		t.Fatalf("gdalinfo %s: %v", path, err)
	}
	return info
}

// Transform converts one point to EPSG:3857 with gdaltransform. The arguments
// say from what.
func Transform(t testing.TB, x, y float64, args ...string) (float64, float64) {
	t.Helper()
	args = append([]string{"-t_srs", "EPSG:3857", "-output_xy"}, args...)
	out := run(t, strings.NewReader(fmt.Sprintf("%v %v\n", x, y)), "gdaltransform", args...)
	var mx, my float64
	if _, err := fmt.Sscan(string(out), &mx, &my); err != nil {
		t.Fatalf("gdaltransform %v: %q: %v", args, out, err)
	}
	return mx, my
}

func run(t testing.TB, stdin io.Reader, tool string, args ...string) []byte {
	t.Helper()
	cmd := command(tool, args...)
	var stderr bytes.Buffer
	cmd.Stdin, cmd.Stderr = stdin, &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", tool, args, err, stderr.String())
	}
	return out
}

func command(tool string, args ...string) *exec.Cmd {
	cmd := exec.Command(tool, args...)
	cmd.Env = append(os.Environ(), "GDAL_PAM_ENABLED=NO")
	return cmd
}
