package service

import (
	"context"
	"errors"
	"path/filepath"

	"geotiff-viewer/internal/domain"
)

// ErrNoBand means that the image has no band with this number.
var ErrNoBand = errors.New("the image has no such band")

// BandNumbers returns the numbers of one band of an image. The first call for a
// band calculates them.
func (s *Service) BandNumbers(ctx context.Context, img domain.Image, band int) (domain.BandNumbers, error) {
	if band < 1 || band > img.BandCount {
		return domain.BandNumbers{}, ErrNoBand
	}
	// The lock makes a second request wait for the saved numbers. It is not the
	// lock of the image, so that the map does not wait. The place limits how many
	// commands run.
	lock := s.lock("bands/" + img.ID)
	if err := take(ctx, lock); err != nil {
		return domain.BandNumbers{}, err
	}
	defer func() { <-lock }()
	if err := take(ctx, s.jobs); err != nil {
		return domain.BandNumbers{}, err
	}
	defer func() { <-s.jobs }()
	dir := s.imageDir(img.ID)
	return s.renderer.BandNumbers(ctx, filepath.Join(dir, originalFile), dir, band)
}
