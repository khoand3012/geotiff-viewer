package service

import (
	"context"
	"errors"
	"math"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
)

// tempFolder makes the temporary folder of the system a new folder.
func tempFolder(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"TMP", "TEMP", "TMPDIR"} {
		t.Setenv(name, dir)
	}
	return dir
}

func checkEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("%s has %d entries, want none", dir, len(entries))
	}
}

func write(content string) func(context.Context, string) error {
	return func(_ context.Context, dst string) error { return os.WriteFile(dst, []byte(content), 0o600) }
}

func always(p domain.Placement) func(context.Context, string) (domain.Placement, error) {
	return func(context.Context, string) (domain.Placement, error) { return p, nil }
}

func newService(t *testing.T, r *fakeRenderer) *Service {
	t.Helper()
	return New(&fakeRecords{}, r, Config{DataDir: t.TempDir(), MaxFileBytes: 10})
}

var image480 = domain.Image{ID: "one", Width: 480, Height: 480}

func TestRegion(t *testing.T) {
	tmp := tempFolder(t)
	want := domain.Window{X: 380, Y: 0, Width: 100, Height: 480} // up to the edges
	r := &fakeRenderer{region: func(ctx context.Context, win domain.Window, dst string) error {
		if win != want {
			t.Errorf("window = %+v, want %+v", win, want)
		}
		return write("region")(ctx, dst)
	}}
	got, err := newService(t, r).Region(context.Background(), image480, want)
	if err != nil || string(got) != "region" {
		t.Errorf("Region() = %q, %v", got, err)
	}
	checkEmpty(t, tmp)

	r.region = func(context.Context, domain.Window, string) error { return domain.ErrTimeout }
	if _, err := newService(t, r).Region(context.Background(), image480, want); !errors.Is(err, domain.ErrTimeout) {
		t.Errorf("Region() error = %v, want ErrTimeout", err)
	}
	checkEmpty(t, tmp)
}

func TestRegionOutside(t *testing.T) {
	r := &fakeRenderer{}
	s := newService(t, r)
	tests := []struct {
		name                string
		x, y, width, height int
	}{
		{"negative x", -1, 0, 10, 10},
		{"negative y", 0, -1, 10, 10},
		{"width 0", 0, 0, 0, 10},
		{"height 0", 0, 0, 10, 0},
		{"negative width", 10, 0, -5, 10},
		{"one over the width", 381, 0, 100, 10},
		{"one over the height", 0, 431, 10, 50},
		{"x sum overflows", math.MaxInt, 0, 10, 10},
		{"width sum overflows", 1, 0, math.MaxInt, 10},
		{"y sum overflows", 0, math.MaxInt, 10, 10},
		{"height sum overflows", 0, 1, 10, math.MaxInt},
	}
	for _, tt := range tests {
		win := domain.Window{X: tt.x, Y: tt.y, Width: tt.width, Height: tt.height}
		if _, err := s.Region(context.Background(), image480, win); !errors.Is(err, ErrOutsideImage) {
			t.Errorf("%s: error = %v, want ErrOutsideImage", tt.name, err)
		}
	}
	if r.calls != 0 {
		t.Errorf("the renderer was called %d times, want 0", r.calls)
	}
}

// eastHalf is an image that covers the east half of the world.
var eastHalf = domain.Placement{Placed: true, Extent: [4]float64{0, -domain.WorldHalf, domain.WorldHalf, domain.WorldHalf},
	MinZoom: 1, MaxZoom: 3, Resolution: 10000}

func TestTile(t *testing.T) {
	tmp := tempFolder(t)
	r := &fakeRenderer{prepareMap: always(eastHalf), tile: write("tile")}
	got, err := newService(t, r).Tile(context.Background(), image480, 1, 1, 0)
	if err != nil || string(got) != "tile" {
		t.Errorf("Tile() = %q, %v", got, err)
	}
	checkEmpty(t, tmp)
}

func TestTileErrors(t *testing.T) {
	notPlaced := domain.Placement{Reason: domain.ReasonNoCRS}
	tests := []struct {
		name    string
		p       domain.Placement
		z, x, y int
		want    error
	}{
		{"not placed", notPlaced, 1, 1, 0, ErrNoTile},
		{"not placed, and a bad number", notPlaced, -1, 1, 0, ErrNoTile},
		{"zoom below the range", eastHalf, 0, 0, 0, ErrInvalidTile},
		{"zoom above the range", eastHalf, 4, 8, 0, ErrInvalidTile},
		{"negative zoom", eastHalf, -1, 0, 0, ErrInvalidTile},
		{"negative x", eastHalf, 1, -1, 0, ErrInvalidTile},
		{"negative y", eastHalf, 1, 1, -1, ErrInvalidTile},
		{"x outside the grid", eastHalf, 1, 2, 0, ErrInvalidTile},
		{"y outside the grid", eastHalf, 1, 1, 2, ErrInvalidTile},
		{"beside the image", eastHalf, 1, 0, 0, ErrNoTile},
	}
	for _, tt := range tests {
		r := &fakeRenderer{prepareMap: always(tt.p)}
		if _, err := newService(t, r).Tile(context.Background(), image480, tt.z, tt.x, tt.y); !errors.Is(err, tt.want) {
			t.Errorf("%s: error = %v, want %v", tt.name, err, tt.want)
		}
		if r.calls != 0 {
			t.Errorf("%s: the renderer made a tile", tt.name)
		}
	}
}

func TestMapTimeoutIsTriedAgain(t *testing.T) {
	calls := 0
	s := newService(t, &fakeRenderer{prepareMap: func(context.Context, string) (domain.Placement, error) {
		if calls++; calls == 1 {
			return domain.Placement{}, domain.ErrTimeout
		}
		return eastHalf, nil
	}})
	if _, err := s.Map(context.Background(), image480); !errors.Is(err, domain.ErrTimeout) {
		t.Errorf("first Map() error = %v, want ErrTimeout", err)
	}
	if p, err := s.Map(context.Background(), image480); err != nil || p != eastHalf {
		t.Errorf("second Map() = %+v, %v, want %+v", p, err, eastHalf)
	}
}

func TestMapOneAtATime(t *testing.T) {
	t.Run("one image", func(t *testing.T) {
		var running, together atomic.Int32
		s := newService(t, &fakeRenderer{prepareMap: func(context.Context, string) (domain.Placement, error) {
			if running.Add(1) > 1 {
				together.Add(1)
			}
			time.Sleep(5 * time.Millisecond)
			running.Add(-1)
			return eastHalf, nil
		}})
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				if _, err := s.Map(context.Background(), image480); err != nil {
					t.Errorf("Map() error: %v", err)
				}
			})
		}
		wg.Wait()
		if n := together.Load(); n != 0 {
			t.Errorf("%d preparations ran beside another one, want 0", n)
		}
	})

	t.Run("two images", func(t *testing.T) {
		// Each preparation waits until the other one runs too.
		var both sync.WaitGroup
		both.Add(2)
		s := newService(t, &fakeRenderer{prepareMap: func(ctx context.Context, _ string) (domain.Placement, error) {
			both.Done()
			met := make(chan struct{})
			go func() { both.Wait(); close(met) }()
			select {
			case <-met:
				return eastHalf, nil
			case <-ctx.Done():
				return domain.Placement{}, ctx.Err()
			}
		}})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var wg sync.WaitGroup
		for _, id := range []string{"one", "two"} {
			wg.Go(func() {
				if _, err := s.Map(ctx, domain.Image{ID: id}); err != nil {
					t.Errorf("Map(%s) error = %v, want both to run together", id, err)
				}
			})
		}
		wg.Wait()
	})
}

// Tiles that only share an edge or a corner with the extent do not touch it.
func TestOverlap(t *testing.T) {
	extent := [4]float64{0, 0, 10, 10}
	tests := []struct {
		name string
		tile [4]float64
		want bool
	}{
		{"inside", [4]float64{2, 2, 3, 3}, true},
		{"around", [4]float64{-5, -5, 15, 15}, true},
		{"one corner inside", [4]float64{9, 9, 19, 19}, true},
		{"west edge", [4]float64{-10, 0, 0, 10}, false},
		{"east edge", [4]float64{10, 0, 20, 10}, false},
		{"south edge", [4]float64{0, -10, 10, 0}, false},
		{"north edge", [4]float64{0, 10, 10, 20}, false},
		{"corner", [4]float64{10, 10, 20, 20}, false},
		{"apart", [4]float64{30, 30, 40, 40}, false},
	}
	for _, tt := range tests {
		if got := overlap(tt.tile, extent); got != tt.want {
			t.Errorf("%s: overlap = %v, want %v", tt.name, got, tt.want)
		}
	}
}

// waitsUntilCancelled calls wait with a context that ends while it waits, and
// checks that it returns the error of the context.
func waitsUntilCancelled(t *testing.T, wait func(context.Context) error) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- wait(ctx) }()
	select {
	case err := <-done:
		t.Fatalf("returned %v, want to wait", err)
	case <-time.After(50 * time.Millisecond):
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("error = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting after the cancel")
	}
}

func TestTileLimit(t *testing.T) {
	s := newService(t, &fakeRenderer{prepareMap: always(eastHalf),
		tile: func(context.Context, string) error { return errFake }})
	if want := min(8, runtime.NumCPU()); cap(s.jobs) != want {
		t.Fatalf("places = %d, want %d", cap(s.jobs), want)
	}
	tile := func(ctx context.Context) error {
		_, err := s.Tile(ctx, image480, 1, 1, 0)
		return err
	}

	// A failed tile gives its place back.
	for range cap(s.jobs) + 1 {
		if err := tile(context.Background()); !errors.Is(err, errFake) {
			t.Fatalf("error = %v, want the error of the renderer", err)
		}
	}
	if len(s.jobs) != 0 {
		t.Fatalf("%d places are still taken, want 0", len(s.jobs))
	}

	for range cap(s.jobs) {
		s.jobs <- struct{}{}
	}
	waitsUntilCancelled(t, tile)
	if len(s.jobs) != cap(s.jobs) {
		t.Errorf("%d places are taken, want all %d", len(s.jobs), cap(s.jobs))
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := tile(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

// A request that waits for the preparation of another one can be cancelled.
func TestMapWaitCancelled(t *testing.T) {
	s := newService(t, &fakeRenderer{prepareMap: always(eastHalf)})
	s.lock("one") <- struct{}{}
	waitsUntilCancelled(t, func(ctx context.Context) error {
		_, err := s.Map(ctx, image480)
		return err
	})
}
