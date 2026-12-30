package service

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
)

var (
	triangle = domain.Outline{{X: 0, Y: 0}, {X: 10, Y: 0}, {X: 10, Y: 10}}
	ndviImg  = domain.Image{ID: "a", BandCount: 4}
)

func TestNDVIChoiceOfImage(t *testing.T) {
	want := domain.NDVIChoice{Bands: []int{1, 2}, Red: 1, NIR: 2}
	var read string
	r := &fakeRenderer{ndviChoice: func(src string) (domain.NDVIChoice, error) {
		read = src
		return want, nil
	}}
	s := newService(t, r)
	got, err := s.NDVIChoice(context.Background(), ndviImg)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("NDVIChoice() = %+v, %v", got, err)
	}
	if file := filepath.Join(s.imageDir("a"), "original.tif"); read != file {
		t.Errorf("read %s, want %s", read, file)
	}
}

func TestNDVI(t *testing.T) {
	want := domain.NDVIResult{Mean: 0.5, Pixels: 2, Valid: 1}
	r := &fakeRenderer{}
	s := newService(t, r)
	r.ndvi = func(_ context.Context, src string, red, nir int, o domain.Outline) (domain.NDVIResult, error) {
		if src != filepath.Join(s.imageDir("a"), "original.tif") || red != 3 || nir != 2 ||
			!reflect.DeepEqual(o, triangle) {
			t.Errorf("NDVI(%s, %d, %d, %v)", src, red, nir, o)
		}
		return want, nil
	}
	got, err := s.NDVI(context.Background(), ndviImg, 3, 2, triangle)
	if err != nil || got != want {
		t.Errorf("NDVI() = %+v, %v", got, err)
	}
}

func TestNDVIRefused(t *testing.T) {
	bowTie := domain.Outline{{X: 0, Y: 0}, {X: 10, Y: 10}, {X: 10, Y: 0}, {X: 0, Y: 10}}
	unavailable := func(string) (domain.NDVIChoice, error) {
		return domain.NDVIChoice{Reason: domain.ReasonOneBand}, nil
	}
	broken := func(string) (domain.NDVIChoice, error) { return domain.NDVIChoice{}, errFake }
	tests := []struct {
		name     string
		choice   func(string) (domain.NDVIChoice, error)
		red, nir int
		o        domain.Outline
		want     error
	}{
		{"two corners", nil, 1, 2, triangle[:2], domain.ErrOutline},
		{"a bow tie", nil, 1, 2, bowTie, domain.ErrCrosses},
		{"band 0", nil, 0, 2, triangle, ErrNoBand},
		{"band 5 of 4", nil, 1, 5, triangle, ErrNoBand},
		{"the same band twice", nil, 2, 2, triangle, domain.ErrNDVIBand},
		{"a band that is not usable", nil, 1, 4, triangle, domain.ErrNDVIBand},
		{"no NDVI", unavailable, 1, 1, triangle, domain.ErrNoNDVI},
		{"the file cannot be read", broken, 1, 2, triangle, errFake},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Without ndvi, a calculation would panic.
			s := newService(t, &fakeRenderer{ndviChoice: tt.choice})
			if _, err := s.NDVI(context.Background(), ndviImg, tt.red, tt.nir, tt.o); !errors.Is(err, tt.want) {
				t.Errorf("NDVI() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestNDVIOneAtATime(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	r := &fakeRenderer{ndvi: func(context.Context, string, int, int, domain.Outline) (domain.NDVIResult, error) {
		started <- struct{}{}
		<-release
		return domain.NDVIResult{}, errFake
	}}
	s := newService(t, r)
	done := make(chan error)
	run := func(img domain.Image) {
		_, err := s.NDVI(context.Background(), img, 1, 2, triangle)
		done <- err
	}
	go run(ndviImg)
	<-started

	// A second one, also of another image, waits, and can be cancelled.
	other := domain.Image{ID: "b", BandCount: 4}
	waitsUntilCancelled(t, func(ctx context.Context) error {
		_, err := s.NDVI(ctx, other, 1, 2, triangle)
		return err
	})

	go run(other)
	select {
	case <-started:
		t.Fatal("two calculations run at the same time")
	case <-time.After(100 * time.Millisecond):
	}
	release <- struct{}{}
	if err := <-done; !errors.Is(err, errFake) {
		t.Errorf("first = %v", err)
	}
	// The failure gave the places back.
	<-started
	release <- struct{}{}
	if err := <-done; !errors.Is(err, errFake) {
		t.Errorf("second = %v", err)
	}
	if len(s.jobs) != 0 {
		t.Errorf("%d places are taken", len(s.jobs))
	}
}

// The choice of the bands takes a place too, and gives it back.
func TestNDVIChoiceWaitsForAPlace(t *testing.T) {
	s := newService(t, &fakeRenderer{})
	for range cap(s.jobs) {
		s.jobs <- struct{}{}
	}
	waitsUntilCancelled(t, func(ctx context.Context) error {
		_, err := s.NDVIChoice(ctx, ndviImg)
		return err
	})
}

// With one place only: a calculation never holds it while it asks for a second.
func TestNDVIWithOnePlace(t *testing.T) {
	var s *Service
	var held []int // the places that are taken during each call
	r := &fakeRenderer{
		ndviChoice: func(string) (domain.NDVIChoice, error) {
			held = append(held, len(s.jobs))
			return domain.NDVIChoice{Bands: []int{1, 2}}, nil
		},
		ndvi: func(context.Context, string, int, int, domain.Outline) (domain.NDVIResult, error) {
			held = append(held, len(s.jobs))
			return domain.NDVIResult{}, nil
		},
	}
	s = newService(t, r)
	s.jobs = make(chan struct{}, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := s.NDVI(ctx, ndviImg, 1, 2, triangle); err != nil {
		t.Fatalf("NDVI() error: %v", err)
	}
	if !reflect.DeepEqual(held, []int{1, 1}) || len(s.jobs) != 0 {
		t.Errorf("places during the calls = %v, after them %d, want [1 1] and 0", held, len(s.jobs))
	}
}

// A calculation takes a place of the tile commands, and can be cancelled while
// it waits for one.
func TestNDVIWaitsForAPlace(t *testing.T) {
	s := newService(t, &fakeRenderer{})
	for range cap(s.jobs) {
		s.jobs <- struct{}{}
	}
	waitsUntilCancelled(t, func(ctx context.Context) error {
		_, err := s.NDVI(ctx, ndviImg, 1, 2, triangle)
		return err
	})
}
