// Command server runs the GeoTIFF viewer on this computer.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"geotiff-viewer/internal/api"
	"geotiff-viewer/internal/config"
	"geotiff-viewer/internal/gdal"
	"geotiff-viewer/internal/raster"
	"geotiff-viewer/internal/service"
	"geotiff-viewer/internal/store"
)

const readHeaderTimeout = 10 * time.Second

func main() {
	cfg, err := config.Load(".env")
	if err != nil {
		fail(err.Error())
	}

	if err := gdal.Check(); err != nil {
		fail("GDAL was not found. Install GDAL and add its tools to the PATH.")
	}

	// Nothing is deleted at start-up: an unfinished folder of an earlier run
	// stays.
	if err := os.MkdirAll(filepath.Join(cfg.DataDir, "images"), 0o755); err != nil {
		log.Fatalf("create the data folders in DATA_DIR %s: %v", cfg.DataDir, err)
	}
	// The names are those of the service database in compose.yaml.
	st, err := store.Open(context.Background(), store.Config{
		Host: "database", User: "viewer", Database: "viewer", Password: cfg.DatabasePassword,
	})
	if errors.Is(err, store.ErrPassword) {
		fail(`POSTGRES_PASSWORD in .env is not the password of the database. See "Change the password" in the README.`)
	}
	if err != nil {
		log.Fatal(err)
	}

	listener, err := net.Listen("tcp", cfg.Addr)
	if errors.Is(err, syscall.EADDRINUSE) {
		fail("The address " + cfg.Addr + " is already in use. Is the server already running?")
	}
	if err != nil {
		log.Fatalf("listen on ADDR %s: %v", cfg.Addr, err)
	}
	fmt.Printf("GeoTIFF viewer: http://%s\n", listener.Addr())

	svc := service.New(st, raster.Renderer{Timeout: cfg.GDALTimeout},
		service.Config{DataDir: cfg.DataDir, MaxFileBytes: cfg.MaxFileBytes})
	apiHandler := api.New(svc, api.Config{
		MaxFileBytes:       cfg.MaxFileBytes,
		BasemapURL:         cfg.BasemapURL,
		BasemapAttribution: cfg.BasemapAttribution,
		BasemapVectorURL:   cfg.BasemapVectorURL,
	})
	// No total read timeout: a large upload takes time.
	server := &http.Server{
		Handler:           api.WithStatic(apiHandler, cfg.WebDir),
		ReadHeaderTimeout: readHeaderTimeout,
	}
	log.Fatal(server.Serve(listener))
}

// fail prints a message for the user and ends the program with exit code 1.
func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
