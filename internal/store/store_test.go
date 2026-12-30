package store_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/store"
	"geotiff-viewer/internal/store/storetest"
)

// Fixed ids: the database takes only UUIDs.
const (
	idA = "aaaaaaaa-0000-4000-8000-000000000001"
	idB = "bbbbbbbb-0000-4000-8000-000000000002"
)

// openStore opens a store and closes it when the test ends.
func openStore(t *testing.T, c store.Config) *store.Store {
	t.Helper()
	s, err := store.Open(context.Background(), c)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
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

func insert(t *testing.T, s *store.Store, img domain.Image) {
	t.Helper()
	if err := s.Insert(context.Background(), img); err != nil {
		t.Fatalf("Insert: %v", err)
	}
}

func checkGet(t *testing.T, s *store.Store, want domain.Image) {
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
	s := storetest.New(t)

	full := fullImage()
	empty := fullImage()
	empty.ID = idB
	empty.BandNames = []string{}
	empty.NoData, empty.CRS, empty.PixelSize = nil, nil, nil
	empty.BandsAssumed = false

	insert(t, s, full)
	insert(t, s, empty)

	checkGet(t, s, full)
	checkGet(t, s, empty)
}

func TestListNewestFirst(t *testing.T) {
	s := storetest.New(t)
	// The ids are not in the order of the times.
	ids := map[int]string{10: idA, 11: idB, 12: fullImage().ID}
	for _, hour := range []int{10, 12, 11} {
		img := fullImage()
		img.ID = ids[hour]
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
	if want := []string{ids[12], ids[11], ids[10]}; !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

func TestListEmpty(t *testing.T) {
	list, err := storetest.New(t).List(context.Background())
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
	_, err := storetest.New(t).Get(context.Background(), idA)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestReopen(t *testing.T) {
	c := storetest.Config(t)
	want := fullImage()

	first := openStore(t, c)
	insert(t, first, want)
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	checkGet(t, openStore(t, c), want)
}

// The API calls the store from several requests at the same time.
func TestConcurrentUse(t *testing.T) {
	s := storetest.New(t)
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			img := fullImage()
			img.ID = fmt.Sprintf("00000000-0000-4000-8000-%012d", i)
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
	c := storetest.Config(t)
	conn := storetest.Connect(t, c)
	a, b := fullImage(), fullImage()
	a.ID, b.ID = idA, idB

	// check reports whether s shows B only, and still keeps both rows.
	check := func(s *store.Store) {
		t.Helper()
		list, err := s.List(ctx)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if len(list) != 1 || list[0].ID != idB {
			t.Errorf("list = %+v, want B only", list)
		}
		if _, err := s.Get(ctx, idA); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("Get(A) err = %v, want ErrNotFound", err)
		}
		if err := s.Hide(ctx, idA); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("second Hide(A) err = %v, want ErrNotFound", err)
		}
		var rows int
		if err := conn.QueryRow(ctx, `SELECT COUNT(*) FROM images`).Scan(&rows); err != nil {
			t.Fatalf("count rows: %v", err)
		}
		if rows != 2 {
			t.Errorf("the table has %d rows, want 2", rows)
		}
	}

	first := openStore(t, c)
	insert(t, first, a)
	insert(t, first, b)
	if err := first.Hide(ctx, idA); err != nil {
		t.Fatalf("Hide: %v", err)
	}
	check(first)
	if err := first.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	check(openStore(t, c))
}

func TestHideUnknown(t *testing.T) {
	err := storetest.New(t).Hide(context.Background(), idA)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

// PostgreSQL also reads some of these as a UUID. They are no id of an image.
func TestIDThatIsNoUUID(t *testing.T) {
	ctx := context.Background()
	s := storetest.New(t)
	img := fullImage()
	img.ID = idA
	insert(t, s, img)

	for _, id := range []string{"", "nope", "../x", strings.ToUpper(idA), "{" + idA + "}"} {
		if _, err := s.Get(ctx, id); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("Get(%q) err = %v, want ErrNotFound", id, err)
		}
		if err := s.Hide(ctx, id); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("Hide(%q) err = %v, want ErrNotFound", id, err)
		}
	}
	checkGet(t, s, img)
}

// A file can give names with a zero byte or with bytes that are not UTF-8.
func TestTextThatPostgreSQLRefuses(t *testing.T) {
	const bad, good = "a\x00b\xffc.tif", "a\uFFFDb\uFFFDc.tif"
	// image has the text in every field that the file or the user gives.
	image := func(text string) domain.Image {
		img := fullImage()
		nodata, crs := text, text
		img.OriginalName, img.DataType, img.NoData, img.CRS = text, text, &nodata, &crs
		img.BandNames = []string{"red", text}
		return img
	}
	s := storetest.New(t)
	img := image(bad)

	insert(t, s, img)

	checkGet(t, s, image(good))
	if !reflect.DeepEqual(img, image(bad)) {
		t.Errorf("Insert changed the image of the caller: %+v", img)
	}
}

func TestTimeIsUTC(t *testing.T) {
	s := storetest.New(t)
	img := fullImage()
	img.UploadedAt = time.Date(2026, 12, 25, 18, 30, 15, 123456789, time.FixedZone("UTC+8", 8*60*60))
	insert(t, s, img)

	got, err := s.Get(context.Background(), img.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.UploadedAt.Location() != time.UTC {
		t.Errorf("location = %v, want UTC", got.UploadedAt.Location())
	}
	if want := time.Date(2026, 12, 25, 10, 30, 15, 123456000, time.UTC); !got.UploadedAt.Equal(want) {
		t.Errorf("time = %v, want %v", got.UploadedAt, want)
	}
}

// As after a restart of PostgreSQL.
func TestLostConnection(t *testing.T) {
	ctx := context.Background()
	c := storetest.Config(t)
	conn := storetest.Connect(t, c)
	// pgx reads it: it marks the connections of this store, so that those of
	// other tests stay.
	t.Setenv("PGAPPNAME", c.Schema)
	s := openStore(t, c)
	insert(t, s, fullImage())

	var ended int
	err := conn.QueryRow(ctx, `SELECT COUNT(*) FILTER (WHERE pg_terminate_backend(pid, 5000))
		FROM pg_stat_activity WHERE application_name = $1`, c.Schema).Scan(&ended)
	if err != nil {
		t.Fatalf("end the connections: %v", err)
	}
	if ended == 0 {
		t.Fatal("no connection of the store was found")
	}

	deadline := time.Now().Add(5 * time.Second)
	for {
		list, err := s.List(ctx)
		if err == nil {
			if len(list) != 1 {
				t.Errorf("list has %d items, want 1", len(list))
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("List still fails after 5 seconds: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// After "docker compose restart", the app can be up before PostgreSQL.
func TestServerStartsLate(t *testing.T) {
	c := storetest.Config(t)
	server := net.JoinHostPort(c.Host, "5432")
	c.Host = "127.0.0.1" // nothing listens here yet

	ready := make(chan net.Listener, 1)
	go func() {
		time.Sleep(time.Second)
		listener, err := net.Listen("tcp", "127.0.0.1:5432")
		if err != nil {
			t.Error(err)
		} else {
			go forward(listener, server)
		}
		ready <- listener
	}()
	t.Cleanup(func() {
		if listener := <-ready; listener != nil {
			listener.Close()
		}
	})

	openStore(t, c)
}

// forward passes each connection of listener on to the server at address.
func forward(listener net.Listener, address string) {
	for {
		in, err := listener.Accept()
		if err != nil {
			return // the listener is closed
		}
		out, err := net.Dial("tcp", address)
		if err != nil {
			in.Close()
			continue
		}
		go func() { io.Copy(out, in); out.Close() }()
		go func() { io.Copy(in, out); in.Close() }()
	}
}

// The error text goes to the log, so it must not show the password.
func TestWrongPassword(t *testing.T) {
	c := storetest.Config(t)
	c.Password = "notThePassword123"

	s, err := store.Open(context.Background(), c)
	if err == nil {
		s.Close()
		t.Fatal("Open: no error")
	}
	if !errors.Is(err, store.ErrPassword) {
		t.Errorf("err = %v, want ErrPassword", err)
	}
	if strings.Contains(err.Error(), c.Password) {
		t.Errorf("the error shows the password: %v", err)
	}
}

func TestNoServer(t *testing.T) {
	// Nothing listens here.
	c := store.Config{Host: "127.0.0.1", User: "viewer", Password: "notThePassword123", Database: "viewer"}
	start := time.Now()

	s, err := store.Open(context.Background(), c)
	if err == nil {
		s.Close()
		t.Fatal("Open: no error")
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("Open took %v, want 10 seconds at most", took)
	}
	if errors.Is(err, store.ErrPassword) || strings.Contains(err.Error(), c.Password) {
		t.Errorf("err = %v, want another error, without the password", err)
	}
}
