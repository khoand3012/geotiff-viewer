package gdal_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"geotiff-viewer/internal/gdal"
)

// fakeStarted is the variable that turns this test program into a tool that
// runs long: it writes the named file and waits. So a test can end the context
// while a tool runs.
const fakeStarted = "FAKE_STARTED"

func TestMain(m *testing.M) {
	if started := os.Getenv(fakeStarted); started != "" {
		if err := os.WriteFile(started, nil, 0o600); err != nil {
			os.Exit(2)
		}
		time.Sleep(30 * time.Second) // it ends, also when nobody stops it
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fakeGDALInfo makes this test program the only gdalinfo in the PATH. It returns
// the file that appears when the tool runs.
func fakeGDALInfo(t *testing.T) (started string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gdalinfo"+filepath.Ext(self)), program, 0o755); err != nil {
		t.Fatal(err)
	}
	started = filepath.Join(dir, "started")
	t.Setenv("PATH", dir)
	t.Setenv(fakeStarted, started)
	return started
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestCancelWhileToolRuns(t *testing.T) {
	started := fakeGDALInfo(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := gdal.Client{Timeout: time.Minute}.Info(ctx, gdal.Input{Path: "a.tif"})
		result <- err
	}()
	for deadline := time.Now().Add(20 * time.Second); !exists(started); time.Sleep(10 * time.Millisecond) {
		select {
		case err := <-result:
			t.Fatalf("the tool ended before the cancel: %v", err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the tool did not start")
		}
	}
	cancel()
	err := <-result
	if !errors.Is(err, context.Canceled) || errors.Is(err, gdal.ErrFailed) || errors.Is(err, gdal.ErrTimeout) {
		t.Errorf("error = %v, want context.Canceled only", err)
	}
}

func TestTimeLimitWhileToolRuns(t *testing.T) {
	started := fakeGDALInfo(t)
	// On a busy computer the limit can pass before the tool starts. Then try
	// again with more time.
	for limit := 2 * time.Second; limit <= 16*time.Second; limit *= 2 {
		_, err := gdal.Client{Timeout: limit}.Info(context.Background(), gdal.Input{Path: "a.tif"})
		if !errors.Is(err, gdal.ErrTimeout) || errors.Is(err, gdal.ErrFailed) {
			t.Fatalf("error = %v, want ErrTimeout and not ErrFailed", err)
		}
		if exists(started) {
			return
		}
	}
	t.Fatal("the tool did not start")
}

// The request can be cancelled just after the time limit. It is still a
// cancelled request.
func TestCancelAfterTimeLimit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// A negative limit has passed at once, so the cancel in Trace comes after it.
	client := gdal.Client{Timeout: -time.Second, Trace: func(gdal.Command) { cancel() }}
	_, err := client.Info(ctx, gdal.Input{Path: testdata("scene_a_no_crs.tif")})
	if !errors.Is(err, context.Canceled) || errors.Is(err, gdal.ErrTimeout) || errors.Is(err, gdal.ErrFailed) {
		t.Errorf("error = %v, want context.Canceled only", err)
	}
}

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

// The other tools get the same settings as gdalinfo.
func TestInputEnvOfEachTool(t *testing.T) {
	tools := []struct {
		name string
		call func(context.Context, gdal.Client, gdal.Input) error
	}{
		{"Translate", func(ctx context.Context, c gdal.Client, in gdal.Input) error {
			return c.Translate(ctx, in, "dst", gdal.TranslateOptions{})
		}},
		{"Warp", func(ctx context.Context, c gdal.Client, in gdal.Input) error {
			return c.Warp(ctx, in, "dst", gdal.WarpOptions{})
		}},
		{"WarpVRT", func(ctx context.Context, c gdal.Client, in gdal.Input) error {
			_, err := c.WarpVRT(ctx, in, gdal.WarpOptions{})
			return err
		}},
		{"Hillshade", func(ctx context.Context, c gdal.Client, in gdal.Input) error {
			return c.Hillshade(ctx, in, "dst", gdal.HillshadeOptions{})
		}},
		{"Transform", func(ctx context.Context, c gdal.Client, in gdal.Input) error {
			_, err := c.Transform(ctx, in, nil, gdal.TransformOptions{})
			return err
		}},
	}
	for _, tool := range tools {
		for _, upload := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, upload %v", tool.name, upload), func(t *testing.T) {
				c := record(t, func(ctx context.Context, client gdal.Client) error {
					return tool.call(ctx, client, gdal.Input{Path: "a.tif", Upload: upload})
				})
				want := []string{"GDAL_PAM_ENABLED=NO"}
				if upload {
					want = append(want, "GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR")
				}
				if !reflect.DeepEqual(c.Env, want) {
					t.Errorf("env %q, want %q", c.Env, want)
				}
			})
		}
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

// Check names each tool that is missing, in turn.
func TestCheckEachTool(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for _, tool := range []string{"gdalinfo", "gdal_translate", "gdalwarp", "gdaltransform", "gdaldem"} {
		// The quotes keep "gdal" from matching a longer name.
		if err := gdal.Check(); err == nil || !strings.Contains(err.Error(), `"`+tool+`"`) {
			t.Errorf("Check() = %v, want an error that names %s", err, tool)
		}
		// Check only looks for the file, so it can be empty.
		if err := os.WriteFile(filepath.Join(dir, tool+filepath.Ext(self)), nil, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := gdal.Check(); err != nil {
		t.Errorf("Check() with all tools = %v", err)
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
