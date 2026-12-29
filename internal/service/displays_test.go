package service

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"geotiff-viewer/internal/domain"
)

var image3Bands = domain.Image{ID: "one", BandCount: 3}

func TestBandNumbers(t *testing.T) {
	want := domain.BandNumbers{Min: 1, Max: 9, Codes: []int{1, 9}}
	r := &fakeRenderer{}
	s := newService(t, r)
	dir := filepath.Join(s.cfg.DataDir, "images", "one")
	r.bandNumbers = func(_ context.Context, src, gotDir string, band int) (domain.BandNumbers, error) {
		if src != filepath.Join(dir, "original.tif") || gotDir != dir || band != 3 {
			t.Errorf("renderer got %q, %q, %d", src, gotDir, band)
		}
		// The calculation holds the lock of the image and one of the places.
		if len(s.lock("one")) != 1 || len(s.jobs) != 1 {
			t.Errorf("lock %d, places %d, want 1 and 1", len(s.lock("one")), len(s.jobs))
		}
		return want, nil
	}
	got, err := s.BandNumbers(context.Background(), image3Bands, 3)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("BandNumbers() = %+v, %v, want %+v", got, err, want)
	}
	if len(s.lock("one")) != 0 || len(s.jobs) != 0 {
		t.Errorf("lock %d, places %d after the call, want none", len(s.lock("one")), len(s.jobs))
	}
}

func TestBandNumbersNoBand(t *testing.T) {
	s := newService(t, &fakeRenderer{}) // without a function: a call would stop the test
	for _, band := range []int{-1, 0, 4} {
		if _, err := s.BandNumbers(context.Background(), image3Bands, band); !errors.Is(err, ErrNoBand) {
			t.Errorf("band %d: error = %v, want ErrNoBand", band, err)
		}
	}
}

func TestBandNumbersWaits(t *testing.T) {
	call := func(s *Service) func(context.Context) error {
		return func(ctx context.Context) error {
			_, err := s.BandNumbers(ctx, image3Bands, 1)
			return err
		}
	}
	fails := func(context.Context, string, string, int) (domain.BandNumbers, error) {
		return domain.BandNumbers{}, errFake
	}

	t.Run("for the lock of the image", func(t *testing.T) {
		s := newService(t, &fakeRenderer{bandNumbers: fails})
		s.lock("one") <- struct{}{}
		waitsUntilCancelled(t, call(s))
		if len(s.jobs) != 0 {
			t.Errorf("%d places are taken, want none", len(s.jobs))
		}
	})

	t.Run("for a place", func(t *testing.T) {
		s := newService(t, &fakeRenderer{bandNumbers: fails})
		for range cap(s.jobs) {
			s.jobs <- struct{}{}
		}
		waitsUntilCancelled(t, call(s))
		if len(s.lock("one")) != 0 {
			t.Error("the lock of the image is still taken")
		}
	})

	t.Run("a failure gives both back", func(t *testing.T) {
		s := newService(t, &fakeRenderer{bandNumbers: fails})
		if err := call(s)(context.Background()); !errors.Is(err, errFake) {
			t.Errorf("error = %v, want the error of the renderer", err)
		}
		if len(s.lock("one")) != 0 || len(s.jobs) != 0 {
			t.Errorf("lock %d, places %d, want none", len(s.lock("one")), len(s.jobs))
		}
	})
}
