package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"geotiff-viewer/internal/domain"
)

var (
	ErrOutsideImage = errors.New("the area is not inside the image")
	// ErrInvalidTile means that no image can have this tile, or that its zoom is
	// not between the smallest and the largest zoom of the image.
	ErrInvalidTile = errors.New("the tile is not in the grid or the zoom range")
	// ErrNoTile is also the answer for an image that is not placed.
	ErrNoTile = errors.New("the tile does not touch the image")
)

// maxJobs is the most tile commands at the same time.
const maxJobs = 8

// Region returns one area of the original image as a WebP file.
func (s *Service) Region(ctx context.Context, img domain.Image, win domain.Window) ([]byte, error) {
	// Subtract, because a sum of two large numbers can overflow.
	if win.X < 0 || win.Y < 0 || win.Width < 1 || win.Height < 1 ||
		win.Width > img.Width-win.X || win.Height > img.Height-win.Y {
		return nil, ErrOutsideImage
	}
	dir := s.imageDir(img.ID)
	return makePicture("region", func(dst string) error {
		return s.renderer.Region(ctx, filepath.Join(dir, originalFile), dir, win, dst)
	})
}

// Map says where an image is on the map. The first call for an image prepares
// it. Only one call at a time does this for the same image.
func (s *Service) Map(ctx context.Context, img domain.Image) (domain.Placement, error) {
	lock := s.lock(img.ID)
	if err := take(ctx, lock); err != nil {
		return domain.Placement{}, err
	}
	defer func() { <-lock }()
	dir := s.imageDir(img.ID)
	return s.renderer.PrepareMap(ctx, filepath.Join(dir, originalFile), dir)
}

// Tile returns one map tile of an image as a WebP file.
func (s *Service) Tile(ctx context.Context, img domain.Image, z, x, y int) ([]byte, error) {
	p, err := s.tilePlacement(ctx, img, z, x, y)
	if err != nil {
		return nil, err
	}
	return s.makeTile(ctx, func(dst string) error {
		return s.renderer.Tile(ctx, s.imageDir(img.ID), p, z, x, y, dst)
	})
}

// tilePlacement returns the placement of an image that has the tile z, x, y.
func (s *Service) tilePlacement(ctx context.Context, img domain.Image, z, x, y int) (domain.Placement, error) {
	p, err := s.Map(ctx, img)
	if err != nil {
		return p, err
	}
	if !p.Placed {
		return p, ErrNoTile
	}
	// The grid has 2^z tiles in each direction. A shift cannot overflow.
	if z < p.MinZoom || z > p.MaxZoom || x < 0 || y < 0 || x>>z != 0 || y>>z != 0 {
		return p, ErrInvalidTile
	}
	if !overlap(domain.TileBounds(z, x, y), p.Extent) {
		return p, ErrNoTile
	}
	return p, nil
}

// makeTile is makePicture for a tile, in one of the places.
func (s *Service) makeTile(ctx context.Context, write func(dst string) error) ([]byte, error) {
	if err := take(ctx, s.jobs); err != nil {
		return nil, err
	}
	defer func() { <-s.jobs }()
	return makePicture("tile", write)
}

// makePicture returns the WebP file that write makes. The file is made in the
// temporary folder of the system, never in the data folder.
func makePicture(name string, write func(dst string) error) ([]byte, error) {
	tmp, err := os.MkdirTemp("", name+"-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	dst := filepath.Join(tmp, name+".webp")
	if err := write(dst); err != nil {
		return nil, err
	}
	return os.ReadFile(dst)
}

// overlap reports whether two areas share more than an edge or a corner. Both
// are west, south, east, north.
func overlap(a, b [4]float64) bool {
	return a[0] < b[2] && a[2] > b[0] && a[1] < b[3] && a[3] > b[1]
}

// lock is the lock of one key: a channel with one place. Unlike a mutex, a
// request can stop waiting for it.
func (s *Service) lock(id string) chan struct{} {
	lock, _ := s.locks.LoadOrStore(id, make(chan struct{}, 1))
	return lock.(chan struct{})
}

// take takes one of the places, and waits until one is free or ctx ends.
func take(ctx context.Context, places chan struct{}) error {
	select {
	case places <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
