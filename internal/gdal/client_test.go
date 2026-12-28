package gdal_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal"
)

func testdata(name string) string {
	return filepath.Join("..", "..", "testdata", name)
}

// record returns the command that call makes. No tool runs, because the context
// is cancelled.
func record(t *testing.T, call func(context.Context, gdal.Client) error) gdal.Command {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var commands []gdal.Command
	client := gdal.Client{Timeout: time.Minute, Trace: func(c gdal.Command) { commands = append(commands, c) }}
	if err := call(ctx, client); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if len(commands) != 1 {
		t.Fatalf("%d commands, want 1", len(commands))
	}
	return commands[0]
}

func checkArgs(t *testing.T, c gdal.Command, tool, want string) {
	t.Helper()
	if got := strings.Join(c.Args, " "); c.Tool != tool || got != want {
		t.Errorf("command = %s %s\nwant      %s %s", c.Tool, got, tool, want)
	}
}

func TestInputEnv(t *testing.T) {
	tests := []struct {
		name string
		in   gdal.Input
		env  []string
	}{
		{"own file", gdal.Input{Path: "a.tif"}, []string{"GDAL_PAM_ENABLED=NO"}},
		{"upload", gdal.Input{Path: "a.tif", Upload: true},
			[]string{"GDAL_PAM_ENABLED=NO", "GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := record(t, func(ctx context.Context, client gdal.Client) error {
				_, err := client.Info(ctx, tt.in)
				return err
			})
			if !reflect.DeepEqual(c.Env, tt.env) || c.Stdin != "" {
				t.Errorf("env %q, stdin %q, want %q and none", c.Env, c.Stdin, tt.env)
			}
		})
	}
}

func TestTraceGetsCopy(t *testing.T) {
	var first gdal.Command
	client := gdal.Client{Timeout: time.Minute, Trace: func(c gdal.Command) {
		first = c
		c.Args[0], c.Env[0] = "changed", "changed"
	}}
	// The change must not reach the tool.
	if _, err := client.Info(context.Background(), gdal.Input{Path: testdata("scene_a_no_crs.tif")}); err != nil {
		t.Fatalf("Info() error: %v", err)
	}
	if first.Tool != "gdalinfo" {
		t.Errorf("tool = %q", first.Tool)
	}
}

func TestErrors(t *testing.T) {
	ctx := context.Background()
	image := gdal.Input{Path: testdata("scene_a_no_crs.tif")}

	t.Run("time limit", func(t *testing.T) {
		_, err := gdal.Client{Timeout: time.Nanosecond}.Info(ctx, image)
		if !errors.Is(err, gdal.ErrTimeout) || errors.Is(err, gdal.ErrFailed) || !strings.Contains(err.Error(), "gdalinfo") {
			t.Errorf("error = %v, want ErrTimeout with the tool", err)
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		// The context counts, also when the time limit has passed too.
		_, err := gdal.Client{Timeout: time.Nanosecond}.Info(cancelled, image)
		if !errors.Is(err, context.Canceled) || errors.Is(err, gdal.ErrFailed) || errors.Is(err, gdal.ErrTimeout) {
			t.Errorf("error = %v, want context.Canceled only", err)
		}
	})
	t.Run("failed", func(t *testing.T) {
		_, err := gdal.Client{Timeout: time.Minute}.Info(ctx, gdal.Input{Path: "client_test.go"})
		if !errors.Is(err, gdal.ErrFailed) || errors.Is(err, gdal.ErrTimeout) {
			t.Fatalf("error = %v, want ErrFailed", err)
		}
		for _, text := range []string{"gdalinfo", "exit status 1", "not recognized"} {
			if !strings.Contains(err.Error(), text) {
				t.Errorf("error = %q, want %q in it", err, text)
			}
		}
	})
	t.Run("no tool", func(t *testing.T) {
		t.Setenv("PATH", "")
		_, err := gdal.Client{Timeout: time.Minute}.Info(ctx, image)
		if err == nil || errors.Is(err, gdal.ErrFailed) || errors.Is(err, gdal.ErrTimeout) {
			t.Errorf("error = %v, want an error that is not ErrFailed or ErrTimeout", err)
		}
		if err := gdal.Check(); err == nil || !strings.Contains(err.Error(), "gdalinfo") {
			t.Errorf("Check() = %v, want an error that names gdalinfo", err)
		}
	})
}

func TestCheck(t *testing.T) {
	if err := gdal.Check(); err != nil {
		t.Errorf("Check() = %v", err)
	}
}

func TestDataType(t *testing.T) {
	tests := []struct {
		t             gdal.DataType
		complex, is8b bool
	}{
		{gdal.Byte, false, true},
		{"UInt8", false, true},
		{"Int8", false, false},
		{gdal.Float64, false, false},
		{"CInt16", true, false},
		{"CFloat32", true, false},
		{"", false, false},
	}
	for _, tt := range tests {
		if tt.t.Complex() != tt.complex || tt.t.Is8Bit() != tt.is8b {
			t.Errorf("%q: Complex() %v, Is8Bit() %v", tt.t, tt.t.Complex(), tt.t.Is8Bit())
		}
	}
}
