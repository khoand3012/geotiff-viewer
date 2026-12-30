// Package service has the use cases of the viewer. It knows nothing about HTTP,
// the database or GDAL: it uses them through the interfaces Records and Renderer.
package service

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"geotiff-viewer/internal/domain"
)

// Records keeps the image records.
type Records interface {
	Insert(ctx context.Context, img domain.Image) error
	// List returns the images that are not hidden, newest first.
	List(ctx context.Context) ([]domain.Image, error)
	// Get and Hide return domain.ErrNotFound for an unknown or hidden image.
	Get(ctx context.Context, id string) (domain.Image, error)
	Hide(ctx context.Context, id string) error
}

// Renderer reads images and makes pictures.
type Renderer interface {
	Inspect(ctx context.Context, src string) (domain.Info, error)
	// Render writes domain.PreviewFile and domain.ThumbnailFile in dir. It
	// returns an error for an image without bands.
	Render(ctx context.Context, src string, info domain.Info, dir string) (domain.Selection, error)
	Region(ctx context.Context, src, dir string, win domain.Window, dst string) error
	// PrepareMap is quick when the image is already prepared.
	PrepareMap(ctx context.Context, src, dir string) (domain.Placement, error)
	Tile(ctx context.Context, dir string, p domain.Placement, z, x, y int, dst string) error
	// BandNumbers saves the numbers in dir, and is quick the next time.
	BandNumbers(ctx context.Context, src, dir string, band int) (domain.BandNumbers, error)
	// SavedBandNumbers reads what BandNumbers saved, and is false without it.
	SavedBandNumbers(dir string, band int) (domain.BandNumbers, bool, error)
	// BandValues returns the valid values of the small version of a band, sorted.
	BandValues(ctx context.Context, src, dir string, band int) ([]float64, error)
	// PrepareDisplay makes the folder of the display in dir. It does nothing
	// when the folder is there.
	PrepareDisplay(ctx context.Context, src, dir string, d domain.Display) error
	DisplayTile(ctx context.Context, dir string, p domain.Placement, d domain.Display, z, x, y int, dst string) error
	NDVIChoice(ctx context.Context, src string) (domain.NDVIChoice, error)
	NDVI(ctx context.Context, src string, red, nir int, o domain.Outline) (domain.NDVIResult, error)
}

// Config holds the settings of the service.
type Config struct {
	DataDir      string // holds images/{id}/
	MaxFileBytes int64
}

// originalFile is the uploaded file in the folder of an image.
const originalFile = "original.tif"

// Service has the use cases. It is safe for use by several goroutines.
type Service struct {
	records  Records
	renderer Renderer
	cfg      Config
	locks    sync.Map      // a key, such as an image id, to its lock
	jobs     chan struct{} // one place for each tile command that runs
}

// New returns a service that keeps its files in cfg.DataDir.
func New(records Records, renderer Renderer, cfg Config) *Service {
	return &Service{records: records, renderer: renderer, cfg: cfg,
		jobs: make(chan struct{}, min(maxJobs, runtime.NumCPU()))}
}

// List returns the images that are not hidden, newest first.
func (s *Service) List(ctx context.Context) ([]domain.Image, error) {
	return s.records.List(ctx)
}

// Get returns one image, or domain.ErrNotFound when it is unknown or hidden.
func (s *Service) Get(ctx context.Context, id string) (domain.Image, error) {
	return s.records.Get(ctx, id)
}

// Hide removes an image from List and Get. It deletes no files.
func (s *Service) Hide(ctx context.Context, id string) error {
	return s.records.Hide(ctx, id)
}

// Preview opens the large picture of an image. The caller closes it.
func (s *Service) Preview(img domain.Image) (*os.File, error) {
	return os.Open(filepath.Join(s.imageDir(img.ID), domain.PreviewFile))
}

// Thumbnail opens the small picture of an image. The caller closes it.
func (s *Service) Thumbnail(img domain.Image) (*os.File, error) {
	return os.Open(filepath.Join(s.imageDir(img.ID), domain.ThumbnailFile))
}

// Original opens the uploaded file of an image. The caller closes it.
func (s *Service) Original(img domain.Image) (*os.File, error) {
	return os.Open(filepath.Join(s.imageDir(img.ID), originalFile))
}

// imageDir is the folder of one image. id must be an id that Upload made, never
// text from a request.
func (s *Service) imageDir(id string) string {
	return filepath.Join(s.cfg.DataDir, "images", id)
}
