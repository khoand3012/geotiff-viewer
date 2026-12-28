// Command server runs the GeoTIFF viewer on this computer.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"geotiff-viewer/internal/api"
	"geotiff-viewer/internal/raster"
	"geotiff-viewer/internal/service"
	"geotiff-viewer/internal/store"
)

const (
	maxFileBytes      = 5_000_000_000 // 5000 MB
	gdalTimeout       = 60 * time.Second
	readHeaderTimeout = 10 * time.Second
)

// wsaeAddrInUse is the Windows error for an address that is in use. On Windows
// it does not match syscall.EADDRINUSE.
const wsaeAddrInUse = syscall.Errno(10048)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	dataDir := flag.String("data", "data", "folder for the database and the images")
	webDir := flag.String("web", "web/dist", "folder with the built web app")
	basemap := flag.String("basemap", "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
		"tile address of the basemap; empty means no basemap")
	basemapAttribution := flag.String("basemap-attribution",
		`© <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a> contributors`,
		"credit for the basemap, shown on the map")
	flag.Parse()

	for _, tool := range []string{"gdalinfo", "gdal_translate", "gdalwarp", "gdaltransform"} {
		if _, err := exec.LookPath(tool); err != nil {
			fail("GDAL was not found. Install GDAL and add its tools to the PATH.")
		}
	}

	// Nothing is deleted at start-up: an unfinished folder of an earlier run
	// stays.
	if err := os.MkdirAll(filepath.Join(*dataDir, "images"), 0o755); err != nil {
		log.Fatalf("create the data folders: %v", err)
	}
	st, err := store.Open(filepath.Join(*dataDir, "viewer.db"))
	if err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("tcp", *addr)
	if errors.Is(err, syscall.EADDRINUSE) || errors.Is(err, wsaeAddrInUse) {
		fail("The address " + *addr + " is already in use. Is the server already running?")
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("GeoTIFF viewer: http://%s\n", listener.Addr())

	svc := service.New(st, raster.Renderer{Timeout: gdalTimeout},
		service.Config{DataDir: *dataDir, MaxFileBytes: maxFileBytes})
	apiHandler := api.New(svc, api.Config{
		MaxFileBytes:       maxFileBytes,
		BasemapURL:         *basemap,
		BasemapAttribution: *basemapAttribution,
	})
	// No total read timeout: a large upload takes time.
	server := &http.Server{
		Handler:           api.WithStatic(apiHandler, *webDir),
		ReadHeaderTimeout: readHeaderTimeout,
	}
	log.Fatal(server.Serve(listener))
}

// fail prints a message for the user and ends the program with exit code 1.
func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
