package service

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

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
		// The calculation holds its own lock and one of the places. The lock of the
		// image stays free for the map.
		if len(s.lock("one")) != 0 {
			t.Error("the lock of the image is taken")
		}
		if len(s.lock("bands/one/3")) != 1 || len(s.jobs) != 1 {
			t.Errorf("lock %d, places %d, want 1 and 1", len(s.lock("bands/one/3")), len(s.jobs))
		}
		return want, nil
	}
	got, err := s.BandNumbers(context.Background(), image3Bands, 3)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("BandNumbers() = %+v, %v, want %+v", got, err, want)
	}
	if len(s.lock("bands/one/3")) != 0 || len(s.jobs) != 0 {
		t.Errorf("lock %d, places %d after the call, want none", len(s.lock("bands/one/3")), len(s.jobs))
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

	t.Run("for the lock of the numbers", func(t *testing.T) {
		s := newService(t, &fakeRenderer{bandNumbers: fails})
		s.lock("bands/one/1") <- struct{}{}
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
		if len(s.lock("bands/one/1")) != 0 {
			t.Error("the lock of the numbers is still taken")
		}
	})

	t.Run("a failure gives both back", func(t *testing.T) {
		s := newService(t, &fakeRenderer{bandNumbers: fails})
		if err := call(s)(context.Background()); !errors.Is(err, errFake) {
			t.Errorf("error = %v, want the error of the renderer", err)
		}
		if len(s.lock("bands/one/1")) != 0 || len(s.jobs) != 0 {
			t.Errorf("lock %d, places %d, want none", len(s.lock("bands/one/1")), len(s.jobs))
		}
	})
}

// While the numbers are calculated, the map and its tiles answer, and another
// request for the same numbers waits.
func TestBandNumbersDoesNotBlockTheMap(t *testing.T) {
	started, release := make(chan struct{}, 2), make(chan struct{})
	s := newService(t, &fakeRenderer{prepareMap: always(eastHalf), tile: write("tile"),
		bandNumbers: func(context.Context, string, string, int) (domain.BandNumbers, error) {
			started <- struct{}{}
			<-release
			return domain.BandNumbers{}, nil
		}})
	s.jobs = make(chan struct{}, 3) // enough places on every computer

	done := make(chan error, 2)
	call := func() {
		_, err := s.BandNumbers(context.Background(), image3Bands, 1)
		done <- err
	}
	go call()
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := s.Map(ctx, image3Bands); err != nil {
		t.Errorf("Map() error: %v", err)
	}
	if _, err := s.Tile(ctx, image3Bands, 1, 1, 0); err != nil {
		t.Errorf("Tile() error: %v", err)
	}

	go call()
	select {
	case <-started:
		t.Error("a second calculation started beside the first")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	for range 2 {
		if err := <-done; err != nil {
			t.Errorf("BandNumbers() error: %v", err)
		}
	}
}

// Two bands are calculated together, and each band only once.
func TestBandNumbersOfTwoBands(t *testing.T) {
	var mu sync.Mutex
	saved := map[int]domain.BandNumbers{}
	calculated := map[int]int{}
	started, release := make(chan int, 4), make(chan struct{})
	s := newService(t, &fakeRenderer{
		savedNumbers: func(_ string, band int) (domain.BandNumbers, bool, error) {
			mu.Lock()
			defer mu.Unlock()
			numbers, ok := saved[band]
			return numbers, ok, nil
		},
		bandNumbers: func(_ context.Context, _, _ string, band int) (domain.BandNumbers, error) {
			started <- band
			<-release
			mu.Lock()
			defer mu.Unlock()
			calculated[band]++
			saved[band] = domain.BandNumbers{Max: float64(band)}
			return saved[band], nil
		}})
	s.jobs = make(chan struct{}, 3) // enough places on every computer

	var done sync.WaitGroup
	call := func(band int) {
		done.Go(func() {
			got, err := s.BandNumbers(context.Background(), image3Bands, band)
			if err != nil || got.Max != float64(band) {
				t.Errorf("band %d: BandNumbers() = %+v, %v", band, got, err)
			}
		})
	}
	call(1)
	call(2)
	for range 2 {
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			close(release)
			t.Fatal("the second band waits for the first")
		}
	}
	call(1)
	select {
	case band := <-started:
		t.Errorf("band %d is calculated a second time beside the first", band)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	done.Wait()
	if !reflect.DeepEqual(calculated, map[int]int{1: 1, 2: 1}) {
		t.Errorf("calculations of each band = %v, want one", calculated)
	}
}

// Saved numbers wait for no lock and no place.
func TestBandNumbersSaved(t *testing.T) {
	want := domain.BandNumbers{Min: 1, Max: 9}
	r := &fakeRenderer{} // without a function: a calculation would stop the test
	s := newService(t, r)
	dir := filepath.Join(s.cfg.DataDir, "images", "one")
	r.savedNumbers = func(gotDir string, band int) (domain.BandNumbers, bool, error) {
		if gotDir != dir || band != 2 {
			t.Errorf("renderer got %q, %d", gotDir, band)
		}
		return want, true, nil
	}
	for range cap(s.jobs) {
		s.jobs <- struct{}{}
	}
	s.lock("bands/one/2") <- struct{}{}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	got, err := s.BandNumbers(ctx, image3Bands, 2)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("BandNumbers() = %+v, %v, want %+v", got, err, want)
	}

	t.Run("a failure to read them", func(t *testing.T) {
		s := newService(t, &fakeRenderer{savedNumbers: func(string, int) (domain.BandNumbers, bool, error) {
			return domain.BandNumbers{}, false, errFake
		}})
		if _, err := s.BandNumbers(context.Background(), image3Bands, 2); !errors.Is(err, errFake) {
			t.Errorf("error = %v, want the error of the renderer", err)
		}
	})
}

func TestClasses(t *testing.T) {
	d := domain.Display{Type: domain.DisplayRamp, Bands: []int{2}, Ranges: [][2]float64{{0, 4}}, Ramp: "viridis"}
	quantile := domain.ClassRequest{Count: 4, Mode: domain.ClassesQuantile}
	r := &fakeRenderer{}
	s := newService(t, r)
	dir := filepath.Join(s.cfg.DataDir, "images", "one")
	r.bandValues = func(_ context.Context, src, gotDir string, band int) ([]float64, error) {
		if src != filepath.Join(dir, "original.tif") || gotDir != dir || band != 2 {
			t.Errorf("renderer got %q, %q, %d", src, gotDir, band)
		}
		// Reading takes one of the places, and not the lock of the image.
		if len(s.lock("one")) != 0 || len(s.jobs) != 1 {
			t.Errorf("lock %d, places %d, want 0 and 1", len(s.lock("one")), len(s.jobs))
		}
		return []float64{1, 2, 3, 4}, nil
	}
	got, err := s.Classes(context.Background(), image3Bands, d, quantile)
	if err != nil || !reflect.DeepEqual(got.Limits, []float64{1, 2, 3}) || len(s.jobs) != 0 {
		t.Errorf("Classes() = %+v, %v; places %d", got, err, len(s.jobs))
	}

	t.Run("equal intervals read nothing", func(t *testing.T) {
		s := newService(t, &fakeRenderer{}) // without a function: a call would stop the test
		got, err := s.Classes(context.Background(), image3Bands, d, domain.ClassRequest{Count: 4, Mode: domain.ClassesEqual})
		if err != nil || !reflect.DeepEqual(got.Limits, []float64{1, 2, 3}) {
			t.Errorf("Classes() = %+v, %v", got, err)
		}
	})

	t.Run("wrong settings read nothing", func(t *testing.T) {
		s := newService(t, &fakeRenderer{})
		noBand, grey, limits := d, d, d
		noBand.Bands = []int{4}
		grey.Type, grey.Ramp = domain.DisplayGrey, ""
		limits.Limits = []float64{1}
		for name, tt := range map[string]struct {
			d domain.Display
			c domain.ClassRequest
		}{
			"no such band": {noBand, quantile},
			"grey":         {grey, quantile},
			"with limits":  {limits, quantile},
			"2 classes":    {d, domain.ClassRequest{Count: 2, Mode: domain.ClassesQuantile}},
		} {
			if _, err := s.Classes(context.Background(), image3Bands, tt.d, tt.c); !errors.Is(err, domain.ErrDisplay) {
				t.Errorf("%s: error = %v, want ErrDisplay", name, err)
			}
		}
	})

	t.Run("a failure", func(t *testing.T) {
		s := newService(t, &fakeRenderer{bandValues: func(context.Context, string, string, int) ([]float64, error) {
			return nil, errFake
		}})
		if _, err := s.Classes(context.Background(), image3Bands, d, quantile); !errors.Is(err, errFake) || len(s.jobs) != 0 {
			t.Errorf("error = %v, places %d", err, len(s.jobs))
		}
	})

	t.Run("waits for a place", func(t *testing.T) {
		s := newService(t, &fakeRenderer{})
		for range cap(s.jobs) {
			s.jobs <- struct{}{}
		}
		waitsUntilCancelled(t, func(ctx context.Context) error {
			_, err := s.Classes(ctx, image3Bands, d, quantile)
			return err
		})
	})
}
