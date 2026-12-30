package service

import (
	"context"
	"path/filepath"
	"slices"

	"geotiff-viewer/internal/domain"
)

// NDVIChoice says which bands of an image can give its NDVI.
func (s *Service) NDVIChoice(ctx context.Context, img domain.Image) (domain.NDVIChoice, error) {
	if err := take(ctx, s.jobs); err != nil {
		return domain.NDVIChoice{}, err
	}
	defer func() { <-s.jobs }()
	return s.renderer.NDVIChoice(ctx, filepath.Join(s.imageDir(img.ID), originalFile))
}

// NDVI calculates the numbers of the pixels of an image inside o. Nothing is
// saved. Only one calculation runs at a time, because one needs much memory.
func (s *Service) NDVI(ctx context.Context, img domain.Image, red, nir int,
	o domain.Outline) (domain.NDVIResult, error) {
	var none domain.NDVIResult
	if err := o.Check(); err != nil {
		return none, err
	}
	if min(red, nir) < 1 || max(red, nir) > img.BandCount {
		return none, ErrNoBand
	}
	choice, err := s.NDVIChoice(ctx, img)
	switch {
	case err != nil:
		return none, err
	case choice.Reason != "":
		return none, domain.ErrNoNDVI
	case red == nir || !slices.Contains(choice.Bands, red) || !slices.Contains(choice.Bands, nir):
		return none, domain.ErrNDVIBand
	}
	lock := s.lock("ndvi")
	if err := take(ctx, lock); err != nil {
		return none, err
	}
	defer func() { <-lock }()
	if err := take(ctx, s.jobs); err != nil {
		return none, err
	}
	defer func() { <-s.jobs }()
	return s.renderer.NDVI(ctx, filepath.Join(s.imageDir(img.ID), originalFile), red, nir, o)
}
