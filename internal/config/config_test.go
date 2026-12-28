package config

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var names = []string{"ADDR", "DATA_DIR", "WEB_DIR", "BASEMAP_URL", "BASEMAP_ATTRIBUTION", "MAX_FILE_MB", "GDAL_TIMEOUT"}

var defaults = Config{
	Addr:       "127.0.0.1:8080",
	DataDir:    "data",
	WebDir:     "web/dist",
	BasemapURL: "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
	BasemapAttribution: `© <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">` +
		`OpenStreetMap</a> contributors`,
	MaxFileBytes: 5_000_000_000,
	GDALTimeout:  60 * time.Second,
}

// clean removes the settings of the computer that runs the test. t.Setenv puts
// them back after the test.
func clean(t *testing.T) {
	t.Helper()
	for _, name := range names {
		t.Setenv(name, "")
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	}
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
DATA_DIR=C:\my data\new
WEB_DIR=pages
BASEMAP_URL=https://tiles.test/{z}/{x}/{y}.png
BASEMAP_ATTRIBUTION='© <a href="https://tiles.test/#a" target="_blank">Tiles $1</a>'
MAX_FILE_MB=12
GDAL_TIMEOUT=1m30s
`

var fromFull = Config{
	Addr:               "0.0.0.0:9000",
	DataDir:            `C:\my data\new`,
	WebDir:             "pages",
	BasemapURL:         "https://tiles.test/{z}/{x}/{y}.png",
	BasemapAttribution: `© <a href="https://tiles.test/#a" target="_blank">Tiles $1</a>`,
	MaxFileBytes:       12_000_000,
	GDALTimeout:        90 * time.Second,
}

func TestFile(t *testing.T) {
	clean(t)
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
	want.BasemapURL, want.BasemapAttribution = "", ""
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
		if got := load(t, envFile(t, full)); got.BasemapURL != "" || got.BasemapAttribution != "" {
			t.Errorf("basemap = %q, %q, want empty", got.BasemapURL, got.BasemapAttribution)
		}
	})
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
		"a folder":         func(t *testing.T) string { return t.TempDir() },
		"a wrong name":     func(t *testing.T) string { return envFile(t, "ADDR-X=1\n"+long) },
		"an open quote":    func(t *testing.T) string { return envFile(t, "DATA_DIR=\"data\n"+long) },
		"a line without =": func(t *testing.T) string { return envFile(t, "ADDR=127.0.0.1:1\nMAX_FILE_MB 100") },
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

// Windows PowerShell 5.1 writes the mark of UTF-8, and UTF-16 with ">".
func TestByteOrderMark(t *testing.T) {
	clean(t)
	if got := load(t, envFile(t, "\ufeffADDR=127.0.0.1:1\r\n")); got.Addr != "127.0.0.1:1" {
		t.Errorf("Addr = %q, want 127.0.0.1:1", got.Addr)
	}
}

func TestNotUTF8(t *testing.T) {
	for name, content := range map[string]string{
		"UTF-16":              "\xff\xfeA\x00=\x001\x00",
		"UTF-16 without mark": "A\x00=\x001\x00",
		"another code page":   "DATA_DIR=caf\xe9\n",
	} {
		t.Run(name, func(t *testing.T) {
			clean(t)
			path := envFile(t, content)
			_, err := Load(path)
			want := "Cannot read " + path + ": it is not UTF-8 text. Save it as UTF-8."
			if err == nil || err.Error() != want {
				t.Errorf("error = %v, want %s", err, want)
			}
		})
	}
}

// A value is used exactly as it is written.
func TestValuesStayAsWritten(t *testing.T) {
	for line, want := range map[string]string{
		`DATA_DIR="D:\maps\images"`:    `D:\maps\images`,
		`DATA_DIR='D:\maps\images'`:    `D:\maps\images`,
		`DATA_DIR=D:\maps\images`:      `D:\maps\images`,
		`DATA_DIR=C:\data$OLD`:         `C:\data$OLD`,
		`DATA_DIR="C:\data$OLD"`:       `C:\data$OLD`,
		`DATA_DIR=${HOME}\data`:        `${HOME}\data`,
		`DATA_DIR=a#b`:                 `a#b`,
		`DATA_DIR="a #b"`:              `a #b`,
		`DATA_DIR=" data "`:            ` data `,
		`DATA_DIR='it''s'`:             `it''s`,
		`DATA_DIR=it's`:                `it's`,
		`  DATA_DIR  =  my data  `:     `my data`,
		"\tDATA_DIR\t=\t\"my data\"\t": `my data`,
		`DATA_DIR=a=b`:                 `a=b`,
	} {
		clean(t)
		if got := load(t, envFile(t, line+"\n")); got.DataDir != want {
			t.Errorf("%s: DataDir = %q, want %q", line, got.DataDir, want)
		}
	}
	clean(t)
	const url = "https://tiles.test/{z}/{x}/{y}.png?key=ab$CD"
	if got := load(t, envFile(t, "BASEMAP_URL="+url)); got.BasemapURL != url {
		t.Errorf("BasemapURL = %q, want %q", got.BasemapURL, url)
	}
}

func TestWrongLines(t *testing.T) {
	const secret = "s3cret"
	for _, tt := range []struct{ name, content, want string }{
		{"no =", "# c\n\nMAX_FILE_MB " + secret + "\n", `line 3 has no "=".`},
		{"unknown name", "ADDR=127.0.0.1:1\r\nBASEMAP_ULR=" + secret + "\r\n", `line 2 has an unknown setting "BASEMAP_ULR".`},
		{"the first unknown name", "ZED=1\nALPHA=2\n", `line 1 has an unknown setting "ZED".`},
		{"a name in small letters", "addr=" + secret, `line 1 has an unknown setting "addr".`},
		// The text before "=" can be a part of a value. It is not repeated.
		{"no name", "BASEMAP_URL https://tiles.test/?key=" + secret, `line 1 has an unknown setting.`},
		{"twice", "DATA_DIR=a\nDATA_DIR=" + secret + "\n", `line 2 sets DATA_DIR a second time.`},
		{"open double quote", `DATA_DIR="` + secret, `line 1: the quote of DATA_DIR is not closed at the end of the line.`},
		{"open single quote", `DATA_DIR='`, `line 1: the quote of DATA_DIR is not closed at the end of the line.`},
		{"two kinds of quotes", `DATA_DIR="` + secret + `'`, `line 1: the quote of DATA_DIR is not closed at the end of the line.`},
		{"text after the quote", `DATA_DIR="` + secret + `" # c`, `line 1: the quote of DATA_DIR is not closed at the end of the line.`},
		{"comment after a value", "DATA_DIR=" + secret + " # c", `line 1: DATA_DIR has " #" in its value. Put a comment on its own line.`},
		{"comment after a tab", "DATA_DIR=" + secret + "\t# c", `line 1: DATA_DIR has " #" in its value. Put a comment on its own line.`},
		{"comment in place of a value", "BASEMAP_URL= # none", `line 1: BASEMAP_URL has " #" in its value. Put a comment on its own line.`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clean(t)
			path := envFile(t, tt.content)
			_, err := Load(path)
			want := path + " " + tt.want
			if err == nil || err.Error() != want {
				t.Errorf("error = %v, want %s", err, want)
			}
		})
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
	values, err := readFile(example)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := slices.Sorted(maps.Keys(values)), slices.Sorted(slices.Values(names)); !slices.Equal(got, want) {
		t.Errorf("names = %v, want %v", got, want)
	}
	if got := load(t, example); got != defaults {
		t.Errorf("Load() = %+v, want %+v", got, defaults)
	}
}
