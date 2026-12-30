package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
)

// grey is a display of image3Bands. Each high value gives another one.
func grey(high int) domain.Display {
	return domain.Display{Type: domain.DisplayGrey, Bands: []int{1}, Ranges: [][2]float64{{0, float64(high)}}}
}

// shownService has an image on the map, whose display tiles are "tile".
func shownService(t *testing.T, r *fakeRenderer) *Service {
	t.Helper()
	if r.prepareMap == nil {
		r.prepareMap = always(eastHalf)
	}
	if r.displayTile == nil {
		r.displayTile = func(ctx context.Context, _ string, _ domain.Display, dst string) error {
			return write("tile")(ctx, dst)
		}
	}
	return newService(t, r)
}

func displayPath(s *Service, d domain.Display) string {
	return filepath.Join(s.cfg.DataDir, "images", "one", "displays", d.Key())
}

// show prepares the display, and fails the test when that fails.
func show(t *testing.T, s *Service, d domain.Display) {
	t.Helper()
	if err := s.Display(context.Background(), image3Bands, d); err != nil {
		t.Fatalf("Display() error: %v", err)
	}
}

// displayTileOf gets a tile of the display that eastHalf has.
func displayTileOf(s *Service, d domain.Display) ([]byte, error) {
	return s.DisplayTile(context.Background(), image3Bands, d, 1, 1, 0)
}

// usedAgo sets the time at which the display was used last.
func usedAgo(t *testing.T, s *Service, d domain.Display, ago time.Duration) {
	t.Helper()
	at := time.Now().Add(-ago)
	if err := os.Chtimes(displayPath(s, d), at, at); err != nil {
		t.Fatal(err)
	}
}

// age returns how long ago the display was used last.
func age(t *testing.T, s *Service, d domain.Display) time.Duration {
	t.Helper()
	info, err := os.Stat(displayPath(s, d))
	if err != nil {
		t.Fatal(err)
	}
	return time.Since(info.ModTime())
}

// displayNames returns the sorted names in the folder of the displays.
func displayNames(t *testing.T, s *Service) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(displayPath(s, grey(1))))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func keys(from, to int) []string {
	var out []string
	for i := from; i <= to; i++ {
		out = append(out, grey(i).Key())
	}
	slices.Sort(out)
	return out
}

func TestDisplay(t *testing.T) {
	r := &fakeRenderer{}
	s := shownService(t, r)
	dir := filepath.Join(s.cfg.DataDir, "images", "one")
	r.prepareDisplay = func(_ context.Context, src, gotDir string, d domain.Display) error {
		if src != filepath.Join(dir, "original.tif") || gotDir != dir {
			t.Errorf("renderer got %q, %q", src, gotDir)
		}
		// The preparation holds its own lock and one of the places. The lock of
		// the image stays free for the map.
		if len(s.lock("one")) != 0 || len(s.lock("displays/one")) != 1 || len(s.jobs) != 1 {
			t.Errorf("image lock %d, lock %d, places %d, want 0, 1, 1",
				len(s.lock("one")), len(s.lock("displays/one")), len(s.jobs))
		}
		return os.MkdirAll(displayPath(s, d), 0o755)
	}
	show(t, s, grey(1))
	show(t, s, grey(1))
	if r.prepared != 1 {
		t.Errorf("prepared %d times, want once", r.prepared)
	}
	if len(s.lock("displays/one")) != 0 || len(s.jobs) != 0 {
		t.Errorf("lock %d, places %d after the calls, want none", len(s.lock("displays/one")), len(s.jobs))
	}
}

func TestDisplayRefused(t *testing.T) {
	ctx := context.Background()
	wrong := grey(1)
	wrong.Bands = []int{4}

	t.Run("wrong settings", func(t *testing.T) {
		s := newService(t, &fakeRenderer{}) // without a function: a call would stop the test
		if err := s.Display(ctx, image3Bands, wrong); !errors.Is(err, domain.ErrDisplay) {
			t.Errorf("Display() error = %v, want ErrDisplay", err)
		}
		if _, err := s.DisplayTile(ctx, image3Bands, wrong, 1, 1, 0); !errors.Is(err, domain.ErrDisplay) {
			t.Errorf("DisplayTile() error = %v, want ErrDisplay", err)
		}
	})

	t.Run("not on the map", func(t *testing.T) {
		r := &fakeRenderer{prepareMap: always(domain.Placement{Reason: domain.ReasonCrosses180})}
		s := shownService(t, r)
		if err := s.Display(ctx, image3Bands, grey(1)); !errors.Is(err, ErrNotOnMap) {
			t.Errorf("Display() error = %v, want ErrNotOnMap", err)
		}
		if _, err := displayTileOf(s, grey(1)); !errors.Is(err, ErrNoTile) {
			t.Errorf("DisplayTile() error = %v, want ErrNoTile", err)
		}
		if r.prepared != 0 || r.calls != 0 {
			t.Errorf("prepared %d, tiles %d, want none", r.prepared, r.calls)
		}
	})

	t.Run("no such tile", func(t *testing.T) {
		r := &fakeRenderer{}
		s := shownService(t, r)
		for _, tt := range []struct {
			z, x, y int
			want    error
		}{{4, 8, 0, ErrInvalidTile}, {1, 2, 0, ErrInvalidTile}, {1, 0, 0, ErrNoTile}} {
			if _, err := s.DisplayTile(ctx, image3Bands, grey(1), tt.z, tt.x, tt.y); !errors.Is(err, tt.want) {
				t.Errorf("DisplayTile(%d, %d, %d) error = %v, want %v", tt.z, tt.x, tt.y, err, tt.want)
			}
		}
		if r.prepared != 0 {
			t.Error("a tile outside the image prepared the display")
		}
	})
}

func TestDisplayTwoAtTheSameTime(t *testing.T) {
	started, release := make(chan struct{}, 2), make(chan struct{})
	r := &fakeRenderer{}
	s := shownService(t, r)
	s.jobs = make(chan struct{}, 3)
	r.prepareDisplay = func(_ context.Context, _, _ string, d domain.Display) error {
		started <- struct{}{}
		<-release
		return os.MkdirAll(displayPath(s, d), 0o755)
	}
	done := make(chan error, 2)
	call := func() { done <- s.Display(context.Background(), image3Bands, grey(1)) }
	go call()
	<-started
	go call()
	select {
	case <-started:
		t.Error("a second preparation started beside the first")
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	for range 2 {
		if err := <-done; err != nil {
			t.Errorf("Display() error: %v", err)
		}
	}
	if r.prepared != 1 {
		t.Errorf("prepared %d times, want once", r.prepared)
	}
}

// While a display is made, the map and the tiles of the displays that are there
// answer, also a display that was not used for a while.
func TestDisplayDoesNotBlockTheMap(t *testing.T) {
	r := &fakeRenderer{tile: write("tile")}
	s := shownService(t, r)
	s.jobs = make(chan struct{}, 3)
	show(t, s, grey(1))
	usedAgo(t, s, grey(1), time.Hour)

	started, release := make(chan struct{}), make(chan struct{})
	r.prepareDisplay = func(context.Context, string, string, domain.Display) error {
		close(started)
		<-release
		return errFake
	}
	done := make(chan error)
	go func() { done <- s.Display(context.Background(), image3Bands, grey(2)) }()
	<-started

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := s.Tile(ctx, image3Bands, 1, 1, 0); err != nil {
		t.Errorf("Tile() error: %v", err)
	}
	if _, err := s.DisplayTile(ctx, image3Bands, grey(1), 1, 1, 0); err != nil {
		t.Errorf("DisplayTile() error: %v", err)
	}
	close(release)
	if err := <-done; !errors.Is(err, errFake) {
		t.Errorf("Display() error = %v, want the error of the renderer", err)
	}
}

func TestDisplayWaits(t *testing.T) {
	call := func(s *Service) func(context.Context) error {
		return func(ctx context.Context) error { return s.Display(ctx, image3Bands, grey(1)) }
	}

	t.Run("for the lock of the displays", func(t *testing.T) {
		s := shownService(t, &fakeRenderer{})
		s.lock("displays/one") <- struct{}{}
		waitsUntilCancelled(t, call(s))
		if len(s.jobs) != 0 {
			t.Errorf("%d places are taken, want none", len(s.jobs))
		}
	})

	t.Run("for a place", func(t *testing.T) {
		s := shownService(t, &fakeRenderer{})
		for range cap(s.jobs) {
			s.jobs <- struct{}{}
		}
		waitsUntilCancelled(t, call(s))
		if len(s.lock("displays/one")) != 0 {
			t.Error("the lock of the displays is still taken")
		}
	})

	// A tile takes one place at a time: with one place it does not wait for itself.
	t.Run("a tile with one place", func(t *testing.T) {
		s := shownService(t, &fakeRenderer{})
		s.jobs = make(chan struct{}, 1)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		got, err := s.DisplayTile(ctx, image3Bands, grey(1), 1, 1, 0)
		if err != nil || string(got) != "tile" {
			t.Errorf("DisplayTile() = %q, %v", got, err)
		}
	})
}

func TestDisplayUsed(t *testing.T) {
	uses := map[string]func(*testing.T, *Service){
		"Display": func(t *testing.T, s *Service) { show(t, s, grey(1)) },
		"a tile": func(t *testing.T, s *Service) {
			if _, err := displayTileOf(s, grey(1)); err != nil {
				t.Fatalf("DisplayTile() error: %v", err)
			}
		},
	}
	for name, use := range uses {
		t.Run(name, func(t *testing.T) {
			s := shownService(t, &fakeRenderer{})
			show(t, s, grey(1))
			usedAgo(t, s, grey(1), time.Hour)
			use(t, s)
			if got := age(t, s, grey(1)); got > time.Minute {
				t.Errorf("used %v ago, want now", got)
			}
			// Not more often than once a minute.
			usedAgo(t, s, grey(1), 30*time.Second)
			use(t, s)
			if got := age(t, s, grey(1)); got < 29*time.Second {
				t.Errorf("used %v ago, want the time of before", got)
			}
		})
	}
}

// tenDisplays makes ten displays. Display 3 was used longest ago, then 4.
func tenDisplays(t *testing.T, s *Service) {
	t.Helper()
	for i := 1; i <= 10; i++ {
		show(t, s, grey(i))
		usedAgo(t, s, grey(i), time.Duration(100-i)*time.Hour)
	}
	usedAgo(t, s, grey(3), 200*time.Hour)
	usedAgo(t, s, grey(4), 150*time.Hour)
	usedAgo(t, s, grey(1), 30*time.Second)
}

func TestDisplayLimit(t *testing.T) {
	s := shownService(t, &fakeRenderer{})
	tenDisplays(t, s)
	if got := displayNames(t, s); !slices.Equal(got, keys(1, 10)) {
		t.Fatalf("folders = %v, want the 10 displays", got)
	}
	// What a removal left behind goes too.
	left := filepath.Join(filepath.Dir(displayPath(s, grey(1))), "old-left")
	if err := os.Mkdir(left, 0o755); err != nil {
		t.Fatal(err)
	}
	show(t, s, grey(11))
	want := keys(1, 11)
	want = slices.DeleteFunc(want, func(k string) bool { return k == grey(3).Key() })
	if got := displayNames(t, s); !slices.Equal(got, want) {
		t.Errorf("folders = %v, want without display 3: %v", got, want)
	}
}

// Linux renames and removes a folder also while one of its files is open, as
// when GDAL reads it.
func TestDisplayLimitFolderInUse(t *testing.T) {
	s := shownService(t, &fakeRenderer{})
	tenDisplays(t, s)
	name := filepath.Join(displayPath(s, grey(3)), "picture.tif")
	if err := os.WriteFile(name, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	usedAgo(t, s, grey(3), 200*time.Hour)
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	show(t, s, grey(11))
	if got := displayNames(t, s); len(got) != 10 || slices.Contains(got, grey(3).Key()) {
		t.Errorf("folders = %v, want 10 without display 3", got)
	}
	// The limit holds for the next new display too.
	file.Close()
	show(t, s, grey(12))
	if got := displayNames(t, s); len(got) != 10 || slices.Contains(got, grey(3).Key()) {
		t.Errorf("folders = %v, want 10 without display 3", got)
	}
}

// The rename of display 3 fails: a folder with the new name is there, and the
// rights do not allow to empty it. The tests run as a user that is not root.
func TestDisplayLimitFolderCannotBeRemoved(t *testing.T) {
	s := shownService(t, &fakeRenderer{})
	tenDisplays(t, s)
	left := filepath.Join(filepath.Dir(displayPath(s, grey(3))), "old-"+grey(3).Key())
	locked := filepath.Join(left, "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(locked, "picture.tif"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	// So that the temporary folder of the test can be removed.
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	show(t, s, grey(11))
	got := displayNames(t, s)
	got = slices.DeleteFunc(got, func(n string) bool { return n == filepath.Base(left) })
	if !slices.Equal(got, keys(1, 11)) {
		t.Errorf("folders = %v, want all 11 displays: %v", got, keys(1, 11))
	}

	// The next new display removes it.
	if err := os.Chmod(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	show(t, s, grey(12))
	if got := displayNames(t, s); len(got) != 10 || slices.Contains(got, grey(3).Key()) {
		t.Errorf("folders = %v, want 10 without display 3", got)
	}
}

func TestDisplayTileMadeAgain(t *testing.T) {
	t.Run("the folder is gone", func(t *testing.T) {
		r := &fakeRenderer{}
		s := shownService(t, r)
		show(t, s, grey(1))
		if err := os.RemoveAll(displayPath(s, grey(1))); err != nil {
			t.Fatal(err)
		}
		got, err := displayTileOf(s, grey(1))
		if err != nil || string(got) != "tile" || r.prepared != 2 {
			t.Errorf("DisplayTile() = %q, %v after %d preparations, want the tile after 2", got, err, r.prepared)
		}
	})

	// The display is deleted while its tile is read.
	deletes := func(times int) (*fakeRenderer, *Service) {
		r := &fakeRenderer{}
		s := shownService(t, r)
		r.displayTile = func(ctx context.Context, _ string, d domain.Display, dst string) error {
			if r.calls > times {
				return write("tile")(ctx, dst)
			}
			if err := os.RemoveAll(displayPath(s, d)); err != nil {
				t.Fatal(err)
			}
			return errFake
		}
		return r, s
	}
	t.Run("deleted while its tile is read", func(t *testing.T) {
		r, s := deletes(1)
		got, err := displayTileOf(s, grey(1))
		if err != nil || string(got) != "tile" || r.prepared != 2 {
			t.Errorf("DisplayTile() = %q, %v after %d preparations, want the tile after 2", got, err, r.prepared)
		}
	})
	t.Run("deleted again", func(t *testing.T) {
		r, s := deletes(2)
		if _, err := displayTileOf(s, grey(1)); !errors.Is(err, errFake) || r.calls != 2 {
			t.Errorf("error = %v after %d tiles, want the error after 2", err, r.calls)
		}
	})

	// A failure with the folder there is not tried again.
	t.Run("another failure", func(t *testing.T) {
		r := &fakeRenderer{displayTile: func(context.Context, string, domain.Display, string) error {
			return errFake
		}}
		s := shownService(t, r)
		if _, err := displayTileOf(s, grey(1)); !errors.Is(err, errFake) || r.calls != 1 {
			t.Errorf("error = %v after %d tiles, want the error after 1", err, r.calls)
		}
		if len(s.jobs) != 0 {
			t.Errorf("%d places are taken, want none", len(s.jobs))
		}
	})
}
