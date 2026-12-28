// Package config reads the settings of the server from a .env file and from
// environment variables.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Config holds the settings of the server.
type Config struct {
	Addr               string        // address to listen on
	DataDir            string        // folder for the database and the images
	WebDir             string        // folder with the built web app
	BasemapURL         string        // tile address of the basemap; empty means no basemap
	BasemapAttribution string        // credit for the basemap, may contain HTML
	MaxFileBytes       int64         // the largest file of an upload
	GDALTimeout        time.Duration // the time limit of one GDAL command
}

const (
	bytesPerMB = 1_000_000
	// The API adds up to 1 MiB to the limit for the rest of a request, and the
	// sum must still be a number.
	maxFileMB = (math.MaxInt64 - 1<<20) / bytesPerMB
)

// fallbacks has the name of every setting, with its default.
var fallbacks = map[string]string{
	"ADDR":                "127.0.0.1:8080",
	"DATA_DIR":            "data",
	"WEB_DIR":             "web/dist",
	"BASEMAP_URL":         "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
	"BASEMAP_ATTRIBUTION": `© <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a> contributors`,
	"MAX_FILE_MB":         "5000",
	"GDAL_TIMEOUT":        "60s",
}

// Load reads the settings. A real environment variable wins over envFile, and
// envFile wins over the default. A missing envFile is not an error. The
// environment of the process is not changed.
func Load(envFile string) (Config, error) {
	file, err := readFile(envFile)
	if err != nil {
		return Config{}, err
	}
	// value returns the setting. A value that is present but empty counts.
	value := func(name string) string {
		if v, ok := os.LookupEnv(name); ok {
			return v
		}
		if v, ok := file[name]; ok {
			return v
		}
		return fallbacks[name]
	}

	cfg := Config{
		Addr:               value("ADDR"),
		DataDir:            value("DATA_DIR"),
		WebDir:             value("WEB_DIR"),
		BasemapURL:         value("BASEMAP_URL"),
		BasemapAttribution: value("BASEMAP_ATTRIBUTION"),
	}

	if !isAddress(cfg.Addr) {
		return Config{}, fmt.Errorf("ADDR must be a host and a port, such as 127.0.0.1:8080, but it is %q.", cfg.Addr)
	}
	if cfg.DataDir == "" {
		return Config{}, errors.New("DATA_DIR must be a folder, but it is empty.")
	}
	if cfg.WebDir == "" {
		return Config{}, errors.New("WEB_DIR must be a folder, but it is empty.")
	}

	size := value("MAX_FILE_MB")
	mb, err := strconv.ParseInt(size, 10, 64)
	// Out of range, ParseInt returns the largest or the smallest number.
	if mb > maxFileMB {
		return Config{}, fmt.Errorf("MAX_FILE_MB must be at most %d, but it is %q.", int64(maxFileMB), size)
	}
	if err != nil || mb < 1 {
		return Config{}, fmt.Errorf("MAX_FILE_MB must be a whole number above 0, but it is %q.", size)
	}
	cfg.MaxFileBytes = mb * bytesPerMB

	timeout := value("GDAL_TIMEOUT")
	cfg.GDALTimeout, err = time.ParseDuration(timeout)
	if err != nil || cfg.GDALTimeout <= 0 {
		return Config{}, fmt.Errorf("GDAL_TIMEOUT must be a duration above 0, such as 60s, but it is %q.", timeout)
	}
	return cfg, nil
}

// readFile reads the settings of the file. Without the file, there are none.
//
// Each line is NAME=value. Empty lines and lines that start with "#" are
// skipped. A value is used exactly as it is written, without its spaces around
// it and without one pair of quotes: there are no escapes and no variables. A
// message never repeats a value.
func readFile(path string) (map[string]string, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		// The path is in the message once.
		var pathError *fs.PathError
		if errors.As(err, &pathError) {
			err = pathError.Err
		}
		return nil, fmt.Errorf("Cannot read %s: %v.", path, err)
	}
	// Windows PowerShell writes the mark of UTF-8.
	content = bytes.TrimPrefix(content, []byte("\ufeff"))
	// UTF-16 without its mark is valid UTF-8, but it has zero bytes.
	if !utf8.Valid(content) || bytes.IndexByte(content, 0) >= 0 {
		return nil, fmt.Errorf("Cannot read %s: it is not UTF-8 text. Save it as UTF-8.", path)
	}

	values := map[string]string{}
	number := 0
	for line := range strings.Lines(string(content)) {
		number++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		wrong := func(format string, args ...any) (map[string]string, error) {
			return nil, fmt.Errorf("%s line %d"+format, append([]any{path, number}, args...)...)
		}

		name, rest, found := strings.Cut(line, "=")
		if !found {
			return wrong(` has no "=".`)
		}
		name = strings.TrimSpace(name)
		if _, known := fallbacks[name]; !known {
			// Other text before "=" can be a part of a value.
			if !isName(name) {
				return wrong(" has an unknown setting.")
			}
			return wrong(" has an unknown setting %q.", name)
		}
		if _, twice := values[name]; twice {
			return wrong(" sets %s a second time.", name)
		}

		value := strings.TrimSpace(rest)
		switch {
		case strings.HasPrefix(value, `"`) || strings.HasPrefix(value, "'"):
			if len(value) < 2 || value[len(value)-1] != value[0] {
				return wrong(": the quote of %s is not closed at the end of the line.", name)
			}
			value = value[1 : len(value)-1]
		// A comment here would become a part of the value.
		case strings.Contains(rest, " #") || strings.Contains(rest, "\t#"):
			return wrong(`: %s has " #" in its value. Put a comment on its own line.`, name)
		}
		values[name] = value
	}
	return values, nil
}

// isName tells whether text can be the name of a setting.
func isName(text string) bool {
	for _, r := range text {
		if r != '_' && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return text != ""
}

// isAddress tells whether addr is "host:port" with a port number. The host can
// be empty, which means all addresses.
func isAddress(addr string) bool {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	_, err = strconv.ParseUint(port, 10, 16)
	return err == nil
}
