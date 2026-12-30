// Package config reads the settings of the server from a .env file and from
// environment variables.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"net"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds the settings of the server.
type Config struct {
	Addr               string        // address to listen on
	DataDir            string        // folder for the database and the images
	WebDir             string        // folder with the built web app
	BasemapURL         string        // tile address of the basemap; empty means no basemap
	BasemapAttribution string        // credit for the basemap, may contain HTML
	BasemapVectorURL   string        // style address of the vector basemap; empty means none
	MaxFileBytes       int64         // the largest file of an upload
	GDALTimeout        time.Duration // the time limit of one GDAL command
	DatabasePassword   string        // the password of PostgreSQL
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
	"BASEMAP_VECTOR_URL":  "https://tiles.openfreemap.org/styles/liberty",
	"MAX_FILE_MB":         "5000",
	"GDAL_TIMEOUT":        "60s",
	"POSTGRES_PASSWORD":   "", // none: there is no password in Git
}

// Docker and godotenv read other characters of .env in different ways.
var lettersAndDigits = regexp.MustCompile(`^[A-Za-z0-9]+$`)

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
		BasemapVectorURL:   value("BASEMAP_VECTOR_URL"),
		DatabasePassword:   value("POSTGRES_PASSWORD"),
	}
	// Without a basemap, no provider may learn a location. An older .env has
	// only BASEMAP_URL for that.
	if cfg.BasemapURL == "" {
		cfg.BasemapVectorURL = ""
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

	// The message does not show the password.
	if !lettersAndDigits.MatchString(cfg.DatabasePassword) {
		return Config{}, errors.New("POSTGRES_PASSWORD must have only letters (a-z, A-Z) and digits, and at least one.")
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
func readFile(path string) (map[string]string, error) {
	values, err := godotenv.Read(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil && hasByteOrderMark(path):
		return nil, fmt.Errorf("Cannot read %s: it starts with a byte order mark. Save it as UTF-8 without BOM.", path)
	case err != nil:
		// A parse error quotes the rest of the file, on many lines.
		reason, _, _ := strings.Cut(err.Error(), " near ")
		if strings.HasPrefix(reason, "unterminated quoted value") {
			reason = "a quote is not closed"
		}
		return nil, fmt.Errorf("Cannot read %s: %s.", path, reason)
	}
	// godotenv accepts a last line without "=" and gives it no name.
	if _, ok := values[""]; ok {
		return nil, fmt.Errorf("Cannot read %s: a line has no \"=\".", path)
	}
	// A typing mistake must not give the default without a word.
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if _, known := fallbacks[name]; !known {
			return nil, fmt.Errorf("%s has an unknown setting %q.", path, name)
		}
	}
	return values, nil
}

// hasByteOrderMark tells whether the file starts with the mark of UTF-8 or
// UTF-16. godotenv cannot read such a file.
func hasByteOrderMark(path string) bool {
	content, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, mark := range []string{"\xef\xbb\xbf", "\xff\xfe", "\xfe\xff"} {
		if strings.HasPrefix(string(content), mark) {
			return true
		}
	}
	return false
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
