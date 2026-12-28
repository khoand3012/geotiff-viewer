package store

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
)

// openStore opens a store at path and closes it when the test ends.
func openStore(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func newStore(t *testing.T) *Store {
	t.Helper()
	return openStore(t, filepath.Join(t.TempDir(), "viewer.db"))
}

// fullImage has every field set. Its time has whole microseconds, the
// precision that the store keeps.
func fullImage() domain.Image {
	nodata := "NaN"
	crs := "WGS 84 / UTM zone 51N (EPSG:32651)"
	return domain.Image{
		ID:           "0b7f4c1e-2a7d-4f57-9a55-1c2d3e4f5a6b",
		OriginalName: `scene "north" ü.tif`,
		UploadedAt:   time.Date(2026, 12, 25, 10, 30, 15, 123456000, time.UTC),
		FileSize:     500_000_000,
		Width:        10980,
		Height:       10979,
		BandCount:    4,
		BandNames:    []string{"blue", "green", "red", "nir"},
		DataType:     "UInt16",
		NoData:       &nodata,
		CRS:          &crs,
		PixelSize:    &[2]float64{10, 0.000089831528412},
		BandsAssumed: true,
	}
}

func insert(t *testing.T, s *Store, img domain.Image) {
	t.Helper()
	if err := s.Insert(context.Background(), img); err != nil {
		t.Fatalf("Insert: %v", err)
	}
}

func checkGet(t *testing.T, s *Store, want domain.Image) {
	t.Helper()
	got, err := s.Get(context.Background(), want.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Get:\n got %+v\nwant %+v", got, want)
	}
}

func TestInsertAndGet(t *testing.T) {
	s := newStore(t)

	full := fullImage()
	empty := fullImage()
	empty.ID = "second"
	empty.BandNames = []string{}
	empty.NoData, empty.CRS, empty.PixelSize = nil, nil, nil
	empty.BandsAssumed = false

	insert(t, s, full)
	insert(t, s, empty)

	checkGet(t, s, full)
	checkGet(t, s, empty)
}

func TestListNewestFirst(t *testing.T) {
	s := newStore(t)
	for _, hour := range []int{10, 12, 11} {
		img := fullImage()
		img.ID = time.Date(2026, 12, 25, hour, 0, 0, 0, time.UTC).Format("15:04")
		img.UploadedAt = time.Date(2026, 12, 25, hour, 0, 0, 0, time.UTC)
		insert(t, s, img)
	}

	list, err := s.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	var got []string
	for _, img := range list {
		got = append(got, img.ID)
	}
	if want := []string{"12:00", "11:00", "10:00"}; !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestListEmpty(t *testing.T) {
	list, err := newStore(t).List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	b, err := json.Marshal(list)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(b) != "[]" {
		t.Errorf("JSON = %s, want []", b)
	}
}

func TestGetUnknown(t *testing.T) {
	_, err := newStore(t).Get(context.Background(), "no-such-id")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "viewer.db")
	want := fullImage()

	first := openStore(t, path)
	insert(t, first, want)
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	checkGet(t, openStore(t, path), want)
}

// The API calls the store from several requests at the same time.
func TestConcurrentUse(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			img := fullImage()
			img.ID = strconv.Itoa(i)
			if err := s.Insert(ctx, img); err != nil {
				t.Errorf("Insert: %v", err)
			}
			if _, err := s.List(ctx); err != nil {
				t.Errorf("List: %v", err)
			}
			if _, err := s.Get(ctx, img.ID); err != nil {
				t.Errorf("Get: %v", err)
			}
		})
	}
	wg.Wait()

	list, err := s.List(ctx)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 50 {
		t.Errorf("list has %d items, want 50", len(list))
	}
}

func TestHide(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "viewer.db")
	a, b := fullImage(), fullImage()
	a.ID, b.ID = "A", "B"

	// check reports whether s shows B only, and still keeps both rows.
	check := func(s *Store) {
		t.Helper()
		list, err := s.List(ctx)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list) != 1 || list[0].ID != "B" {
			t.Errorf("list = %+v, want B only", list)
		}
		if _, err := s.Get(ctx, "A"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("Get(A) err = %v, want ErrNotFound", err)
		}
		if err := s.Hide(ctx, "A"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("second Hide(A) err = %v, want ErrNotFound", err)
		}
		var rows int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM images`).Scan(&rows); err != nil {
			t.Fatalf("count rows: %v", err)
		}
		if rows != 2 {
			t.Errorf("the table has %d rows, want 2", rows)
		}
	}

	first := openStore(t, path)
	insert(t, first, a)
	insert(t, first, b)
	if err := first.Hide(ctx, "A"); err != nil {
		t.Fatalf("Hide: %v", err)
	}
	check(first)
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	check(openStore(t, path))
}

func TestHideUnknown(t *testing.T) {
	err := newStore(t).Hide(context.Background(), "no-such-id")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}
