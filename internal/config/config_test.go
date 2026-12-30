package config

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

var names = []string{"ADDR", "DATA_DIR", "WEB_DIR", "BASEMAP_URL", "BASEMAP_ATTRIBUTION", "BASEMAP_VECTOR_URL", "MAX_FILE_MB", "GDAL_TIMEOUT", "POSTGRES_PASSWORD"}

var defaults = Config{
	Addr:       "127.0.0.1:8080",
	DataDir:    "data",
	WebDir:     "web/dist",
	BasemapURL: "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
	BasemapAttribution: `© <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">` +
		`OpenStreetMap</a> contributors`,
	BasemapVectorURL: "https://tiles.openfreemap.org/styles/liberty",
	MaxFileBytes:     5_000_000_000,
	GDALTimeout:      60 * time.Second,
	DatabasePassword: "testonly",
}

// clean removes the settings of the computer that runs the test. t.Setenv puts
// them back after the test. The database password has no default, so clean
// sets one.
func clean(t *testing.T) {
	t.Helper()
	for _, name := range names {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("POSTGRES_PASSWORD", "testonly")
}

func envFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func load(t *testing.T, path string) Config {
	t.Helper()
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	return cfg
}

func TestNoFileGivesDefaults(t *testing.T) {
	clean(t)
	if got := load(t, filepath.Join(t.TempDir(), ".env")); got != defaults {
		t.Errorf("Load() = %+v, want %+v", got, defaults)
	}
}

const full = `# a comment
ADDR=0.0.0.0:9000
DATA_DIR=D:/my data/new
WEB_DIR=pages
BASEMAP_URL=https://tiles.test/{z}/{x}/{y}.png
BASEMAP_ATTRIBUTION='© <a href="https://tiles.test/#a" target="_blank">Tiles $1</a>'
BASEMAP_VECTOR_URL=https://tiles.test/style
MAX_FILE_MB=12
GDAL_TIMEOUT=1m30s
POSTGRES_PASSWORD=testonly
`

var fromFull = Config{
	Addr:               "0.0.0.0:9000",
	DataDir:            "D:/my data/new",
	WebDir:             "pages",
	BasemapURL:         "https://tiles.test/{z}/{x}/{y}.png",
	BasemapAttribution: `© <a href="https://tiles.test/#a" target="_blank">Tiles $1</a>`,
	BasemapVectorURL:   "https://tiles.test/style",
	MaxFileBytes:       12_000_000,
	GDALTimeout:        90 * time.Second,
	DatabasePassword:   "testonly",
}

func TestFile(t *testing.T) {
	clean(t)
	// The password comes from the file too, so that no setting is a variable.
	if err := os.Unsetenv("POSTGRES_PASSWORD"); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"LF": full, "CRLF": strings.ReplaceAll(full, "\n", "\r\n"),
	} {
		if got := load(t, envFile(t, content)); got != fromFull {
			t.Errorf("%s: Load() = %+v, want %+v", name, got, fromFull)
		}
	}
	// The process environment is not changed.
	for _, name := range names {
		if value, set := os.LookupEnv(name); set {
			t.Errorf("%s = %q is now in the environment", name, value)
		}
	}
}

func TestRealVariableWins(t *testing.T) {
	clean(t)
	t.Setenv("ADDR", "127.0.0.1:1234")
	t.Setenv("MAX_FILE_MB", "3")
	want := fromFull
	want.Addr, want.MaxFileBytes = "127.0.0.1:1234", 3_000_000
	if got := load(t, envFile(t, full)); got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

// A wrong value in the file does not matter when a real variable replaces it.
func TestRealVariableReplacesWrongValue(t *testing.T) {
	clean(t)
	t.Setenv("MAX_FILE_MB", "3")
	if got := load(t, envFile(t, "MAX_FILE_MB=abc\n")); got.MaxFileBytes != 3_000_000 {
		t.Errorf("MaxFileBytes = %d, want 3000000", got.MaxFileBytes)
	}
}

func TestEmptyBasemap(t *testing.T) {
	want := defaults
	// The vector basemap is off too: its provider would also learn the location.
	want.BasemapURL, want.BasemapAttribution, want.BasemapVectorURL = "", "", ""
	t.Run("in the file", func(t *testing.T) {
		clean(t)
		if got := load(t, envFile(t, "BASEMAP_URL=\nBASEMAP_ATTRIBUTION=\n")); got != want {
			t.Errorf("Load() = %+v, want %+v", got, want)
		}
	})
	t.Run("last line without a line end", func(t *testing.T) {
		clean(t)
		if got := load(t, envFile(t, "BASEMAP_URL=")); got.BasemapURL != "" {
			t.Errorf("BasemapURL = %q, want empty", got.BasemapURL)
		}
	})
	t.Run("real variable", func(t *testing.T) {
		clean(t)
		t.Setenv("BASEMAP_URL", "")
		t.Setenv("BASEMAP_ATTRIBUTION", "")
		if got := load(t, envFile(t, full)); got.BasemapURL != "" || got.BasemapAttribution != "" || got.BasemapVectorURL != "" {
			t.Errorf("basemap = %q, %q, %q, want empty", got.BasemapURL, got.BasemapAttribution, got.BasemapVectorURL)
		}
	})
}

func TestNoVectorBasemap(t *testing.T) {
	clean(t)
	want := defaults
	want.BasemapVectorURL = ""
	if got := load(t, envFile(t, "BASEMAP_VECTOR_URL=\n")); got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestWrongValues(t *testing.T) {
	for _, tt := range []struct{ name, value string }{
		{"ADDR", ""},
		{"ADDR", "8080"},
		{"ADDR", "127.0.0.1"},
		{"ADDR", "127.0.0.1:"},
		{"ADDR", "127.0.0.1:abc"},
		{"ADDR", "127.0.0.1:70000"},
		{"DATA_DIR", ""},
		{"WEB_DIR", ""},
		{"MAX_FILE_MB", ""},
		{"MAX_FILE_MB", "abc"},
		{"MAX_FILE_MB", "0"},
		{"MAX_FILE_MB", "-5"},
		{"MAX_FILE_MB", "1.5"},
		{"MAX_FILE_MB", "5000MB"},
		{"MAX_FILE_MB", "9223372036854"},        // too large in bytes with the rest of a request
		{"MAX_FILE_MB", "99999999999999999999"}, // too large for a number
		{"GDAL_TIMEOUT", ""},
		{"GDAL_TIMEOUT", "60"},
		{"GDAL_TIMEOUT", "0s"},
		{"GDAL_TIMEOUT", "-1s"},
		{"GDAL_TIMEOUT", "soon"},
	} {
		for _, source := range []string{"file", "variable"} {
			t.Run(tt.name+"="+tt.value+" in the "+source, func(t *testing.T) {
				clean(t)
				path := envFile(t, tt.name+"="+tt.value+"\n")
				if source == "variable" {
					path = envFile(t, "")
					t.Setenv(tt.name, tt.value)
				}
				_, err := Load(path)
				if err == nil {
					t.Fatal("Load() error = nil")
				}
				if msg := err.Error(); !strings.HasPrefix(msg, tt.name+" ") || strings.Contains(msg, "\n") {
					t.Errorf("error = %q, want one line that starts with %s", msg, tt.name)
				}
			})
		}
	}
}

func TestDatabasePassword(t *testing.T) {
	// loadOnlyFile reads with the password only in the file, or without it anywhere.
	loadOnlyFile := func(t *testing.T, content string) (Config, error) {
		clean(t)
		if err := os.Unsetenv("POSTGRES_PASSWORD"); err != nil {
			t.Fatal(err)
		}
		return Load(envFile(t, content))
	}
	refused := func(t *testing.T, value string, err error) {
		t.Helper()
		if err == nil {
			t.Fatal("Load() error = nil")
		}
		msg := err.Error()
		if !strings.HasPrefix(msg, "POSTGRES_PASSWORD ") || strings.Contains(msg, "\n") {
			t.Errorf("error = %q, want one line that starts with POSTGRES_PASSWORD", msg)
		}
		if value != "" && strings.Contains(msg, value) {
			t.Errorf("error = %q shows the password", msg)
		}
	}

	t.Run("letters and digits", func(t *testing.T) {
		cfg, err := loadOnlyFile(t, "POSTGRES_PASSWORD=abcXYZ019\n")
		if err != nil || cfg.DatabasePassword != "abcXYZ019" {
			t.Errorf("DatabasePassword = %q, error = %v, want abcXYZ019", cfg.DatabasePassword, err)
		}
	})
	t.Run("missing", func(t *testing.T) {
		_, err := loadOnlyFile(t, "")
		refused(t, "", err)
	})
	// The line is as a user can write it, so that "$" and "'" stay.
	for _, tt := range []struct{ line, value string }{
		{"", ""},
		{"with space", "with space"},
		{"'a$b'", "a$b"},
		{"a'b", "a'b"},
		{"ü", "ü"},
	} {
		t.Run(tt.value+" in the file", func(t *testing.T) {
			_, err := loadOnlyFile(t, "POSTGRES_PASSWORD="+tt.line+"\n")
			refused(t, tt.value, err)
		})
		// Docker gives the app the password as a variable.
		t.Run(tt.value+" in the variable", func(t *testing.T) {
			clean(t)
			t.Setenv("POSTGRES_PASSWORD", tt.value)
			_, err := Load(envFile(t, ""))
			refused(t, tt.value, err)
		})
	}
}

func TestMessage(t *testing.T) {
	clean(t)
	_, err := Load(envFile(t, "MAX_FILE_MB=abc\n"))
	want := `MAX_FILE_MB must be a whole number above 0, but it is "abc".`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %s", err, want)
	}
}

func TestLargestFileSize(t *testing.T) {
	clean(t)
	got := load(t, envFile(t, "MAX_FILE_MB=9223372000000\n"))
	if got.MaxFileBytes != 9_223_372_000_000_000_000 {
		t.Errorf("MaxFileBytes = %d", got.MaxFileBytes)
	}
}

func TestFileThatCannotBeRead(t *testing.T) {
	long := strings.Repeat("# filler\n", 100)
	for name, path := range map[string]func(t *testing.T) string{
		"a folder":          func(t *testing.T) string { return t.TempDir() },
		"a wrong name":      func(t *testing.T) string { return envFile(t, "ADDR-X=1\n"+long) },
		"an open quote":     func(t *testing.T) string { return envFile(t, "DATA_DIR=\"data\n"+long) },
		"a line without =":  func(t *testing.T) string { return envFile(t, "ADDR=127.0.0.1:1\nMAX_FILE_MB 100") },
		"a byte order mark": func(t *testing.T) string { return envFile(t, "\ufeffADDR=127.0.0.1:1\n"+long) },
	} {
		t.Run(name, func(t *testing.T) {
			clean(t)
			file := path(t)
			_, err := Load(file)
			if err == nil {
				t.Fatal("Load() error = nil")
			}
			msg := err.Error()
			if !strings.Contains(msg, file) || strings.Contains(msg, "\n") || strings.Contains(msg, "filler") {
				t.Errorf("error = %q, want one short line with the file name", msg)
			}
		})
	}
}

// Windows PowerShell 5.1 can write such files.
func TestFileWithByteOrderMark(t *testing.T) {
	for name, content := range map[string]string{
		"UTF-8":  "\ufeffADDR=127.0.0.1:1\n",
		"UTF-16": "\xff\xfeA\x00=\x001\x00",
	} {
		t.Run(name, func(t *testing.T) {
			clean(t)
			path := envFile(t, content)
			_, err := Load(path)
			want := "Cannot read " + path + ": it starts with a byte order mark. Save it as UTF-8 without BOM."
			if err == nil || err.Error() != want {
				t.Errorf("error = %v, want %s", err, want)
			}
		})
	}
}

// A typing mistake must not give the default without a word.
func TestUnknownName(t *testing.T) {
	clean(t)
	path := envFile(t, "ZED=1\nBASEMAP_ULR=s3cret\n")
	_, err := Load(path)
	want := path + ` has an unknown setting "BASEMAP_ULR".`
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %s", err, want)
	}
}

// Only the names of the file are checked.
func TestUnknownEnvironmentVariable(t *testing.T) {
	clean(t)
	t.Setenv("BASEMAP_ULR", "x")
	if got := load(t, envFile(t, "")); got != defaults {
		t.Errorf("Load() = %+v, want %+v", got, defaults)
	}
}

func TestExample(t *testing.T) {
	clean(t)
	const example = "../../.env.example"
	values, err := godotenv.Read(example)
	if err != nil {
		t.Fatal(err)
	}
	// The Dockerfile sets DATA_DIR and WEB_DIR, so the example does not have them.
	want := slices.DeleteFunc(slices.Sorted(slices.Values(names)), func(name string) bool {
		return name == "DATA_DIR" || name == "WEB_DIR"
	})
	if got := slices.Sorted(maps.Keys(values)); !slices.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
	// No password is in Git.
	if got := values["POSTGRES_PASSWORD"]; got != "" {
		t.Errorf("POSTGRES_PASSWORD = %q, want empty", got)
	}
	if got := load(t, example); got != defaults {
		t.Errorf("Load() = %+v, want %+v", got, defaults)
	}
}
