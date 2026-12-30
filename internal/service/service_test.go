package service

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"geotiff-viewer/internal/domain"
)

var errFake = errors.New("fake failure")

// fakeRecords keeps the records in memory.
type fakeRecords struct {
	insertErr error
	images    []domain.Image
}

func (f *fakeRecords) Insert(_ context.Context, img domain.Image) error {
	if f.insertErr != nil {
		return f.insertErr
	}
	f.images = append(f.images, img)
	return nil
}

func (f *fakeRecords) List(context.Context) ([]domain.Image, error) { return f.images, nil }

func (f *fakeRecords) Get(_ context.Context, id string) (domain.Image, error) {
	for _, img := range f.images {
		if img.ID == id {
			return img, nil
		}
	}
	return domain.Image{}, domain.ErrNotFound
}

func (f *fakeRecords) Hide(_ context.Context, id string) error {
	for i, img := range f.images {
		if img.ID == id {
			f.images = append(f.images[:i], f.images[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

// fakeRenderer runs no GDAL. The functions replace the default behaviour.
type fakeRenderer struct {
	info       domain.Info
	inspectErr error
	renderErr  error
	region     func(ctx context.Context, win domain.Window, dst string) error
	prepareMap func(ctx context.Context, dir string) (domain.Placement, error)
	tile       func(ctx context.Context, dst string) error
	// bandNumbers answers BandNumbers.
	bandNumbers func(ctx context.Context, src, dir string, band int) (domain.BandNumbers, error)
	bandValues  func(ctx context.Context, src, dir string, band int) ([]float64, error)
	// savedNumbers answers SavedBandNumbers. Without it, no numbers are saved.
	savedNumbers func(dir string, band int) (domain.BandNumbers, bool, error)

	// prepareDisplay is called in place of the default, which only makes the
	// folder of the display. displayTile answers DisplayTile.
	prepareDisplay func(ctx context.Context, src, dir string, d domain.Display) error
	displayTile    func(ctx context.Context, dir string, d domain.Display, dst string) error

	// ndviChoice answers NDVIChoice. Without it, bands 1 to 3 can be used.
	ndviChoice func(src string) (domain.NDVIChoice, error)
	ndvi       func(ctx context.Context, src string, red, nir int, o domain.Outline) (domain.NDVIResult, error)

	mu       sync.Mutex
	calls    int // of Region, Tile and DisplayTile
	prepared int // calls of PrepareDisplay
}

func (f *fakeRenderer) count() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
}

func (f *fakeRenderer) Inspect(context.Context, string) (domain.Info, error) {
	return f.info, f.inspectErr
}

func (f *fakeRenderer) Render(_ context.Context, _ string, _ domain.Info, dir string) (domain.Selection, error) {
	for _, name := range []string{domain.PreviewFile, domain.ThumbnailFile} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			return domain.Selection{}, err
		}
	}
	return domain.Selection{Bands: [3]int{1, 2, 3}, Assumed: true}, f.renderErr
}

func (f *fakeRenderer) Region(ctx context.Context, _, _ string, win domain.Window, dst string) error {
	f.count()
	return f.region(ctx, win, dst)
}

func (f *fakeRenderer) PrepareMap(ctx context.Context, _, dir string) (domain.Placement, error) {
	return f.prepareMap(ctx, dir)
}

func (f *fakeRenderer) Tile(ctx context.Context, _ string, _ domain.Placement, _, _, _ int, dst string) error {
	f.count()
	return f.tile(ctx, dst)
}

func (f *fakeRenderer) BandNumbers(ctx context.Context, src, dir string, band int) (domain.BandNumbers, error) {
	return f.bandNumbers(ctx, src, dir, band)
}

func (f *fakeRenderer) SavedBandNumbers(dir string, band int) (domain.BandNumbers, bool, error) {
	if f.savedNumbers == nil {
		return domain.BandNumbers{}, false, nil
	}
	return f.savedNumbers(dir, band)
}

func (f *fakeRenderer) BandValues(ctx context.Context, src, dir string, band int) ([]float64, error) {
	return f.bandValues(ctx, src, dir, band)
}

func (f *fakeRenderer) PrepareDisplay(ctx context.Context, src, dir string, d domain.Display) error {
	f.mu.Lock()
	f.prepared++
	f.mu.Unlock()
	if f.prepareDisplay != nil {
		return f.prepareDisplay(ctx, src, dir, d)
	}
	return os.MkdirAll(filepath.Join(dir, domain.DisplaysFolder, d.Key()), 0o755)
}

func (f *fakeRenderer) DisplayTile(ctx context.Context, dir string, _ domain.Placement, d domain.Display,
	_, _, _ int, dst string) error {
	f.count()
	return f.displayTile(ctx, dir, d, dst)
}

func (f *fakeRenderer) NDVIChoice(_ context.Context, src string) (domain.NDVIChoice, error) {
	if f.ndviChoice == nil {
		return domain.NDVIChoice{Bands: []int{1, 2, 3}}, nil
	}
	return f.ndviChoice(src)
}

func (f *fakeRenderer) NDVI(ctx context.Context, src string, red, nir int, o domain.Outline) (domain.NDVIResult, error) {
	return f.ndvi(ctx, src, red, nir, o)
}

func text(s string) *string { return &s }

func fakeInfo() domain.Info {
	return domain.Info{
		Width: 40, Height: 30,
		Bands: []domain.Band{
			{Name: "blue", DataType: "UInt16", NoData: text("0")},
			{DataType: "UInt16"},
			{Name: "red", DataType: "UInt16"},
		},
		CRS:       text("WGS 84"),
		PixelSize: &[2]float64{10, 20},
	}
}

func checkNoFolders(t *testing.T, dataDir string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(dataDir, "images"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("images has %d entries, want none", len(entries))
	}
}

func TestUpload(t *testing.T) {
	dataDir := t.TempDir()
	records := &fakeRecords{}
	s := New(records, &fakeRenderer{info: fakeInfo()}, Config{DataDir: dataDir, MaxFileBytes: 1000})
	source := []byte("the content of the file")
	before := time.Now().Add(-time.Millisecond)

	got, err := s.Upload(context.Background(), "scene.tif", bytes.NewReader(source))
	if err != nil {
		t.Fatalf("Upload() error: %v", err)
	}

	want := domain.Image{
		ID: got.ID, OriginalName: "scene.tif", UploadedAt: got.UploadedAt, FileSize: int64(len(source)),
		Width: 40, Height: 30, BandCount: 3, BandNames: []string{"blue", "", "red"}, DataType: "UInt16",
		NoData: text("0"), CRS: text("WGS 84"), PixelSize: &[2]float64{10, 20}, BandsAssumed: true,
	}
	if got.ID == "" || !reflect.DeepEqual(got, want) {
		t.Errorf("Upload() = %+v, want %+v", got, want)
	}
	if at := got.UploadedAt; at.Location() != time.UTC || !at.Equal(at.Truncate(time.Microsecond)) ||
		at.Before(before) || at.After(time.Now()) {
		t.Errorf("time = %v, want now in UTC, in whole microseconds", at)
	}
	if len(records.images) != 1 || !reflect.DeepEqual(records.images[0], got) {
		t.Errorf("records = %+v, want the returned image", records.images)
	}
	saved, err := os.ReadFile(filepath.Join(dataDir, "images", got.ID, "original.tif"))
	if err != nil || !bytes.Equal(saved, source) {
		t.Errorf("original.tif = %q, %v, want %q", saved, err, source)
	}

	for name, open := range map[string]func(domain.Image) (*os.File, error){
		domain.PreviewFile: s.Preview, domain.ThumbnailFile: s.Thumbnail,
	} {
		file, err := open(got)
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}
		content, err := io.ReadAll(file)
		file.Close()
		if err != nil || string(content) != name {
			t.Errorf("%s = %q, %v", name, content, err)
		}
	}
}

func TestUploadWithoutBandNames(t *testing.T) {
	info := fakeInfo()
	info.Bands = []domain.Band{{DataType: "Byte"}}
	s := New(&fakeRecords{}, &fakeRenderer{info: info}, Config{DataDir: t.TempDir(), MaxFileBytes: 1000})
	img, err := s.Upload(context.Background(), "scene.tif", strings.NewReader("x"))
	if err != nil || img.BandNames == nil || len(img.BandNames) != 0 {
		t.Errorf("band names = %#v, %v, want an empty list", img.BandNames, err)
	}
}

func TestUploadFailureLeavesNothing(t *testing.T) {
	source := strings.NewReader
	tests := []struct {
		name     string
		src      io.Reader
		records  *fakeRecords
		renderer *fakeRenderer
		want     error
	}{
		{"the source fails", io.MultiReader(source("some"), iotest.ErrReader(errFake)),
			&fakeRecords{}, &fakeRenderer{}, errFake},
		{"one byte too many", source(strings.Repeat("x", 11)), &fakeRecords{}, &fakeRenderer{}, ErrTooLarge},
		{"Inspect fails", source("x"), &fakeRecords{}, &fakeRenderer{inspectErr: domain.ErrNotTIFF}, domain.ErrNotTIFF},
		{"Render fails", source("x"), &fakeRecords{}, &fakeRenderer{renderErr: domain.ErrTimeout}, domain.ErrTimeout},
		{"Insert fails", source("x"), &fakeRecords{insertErr: errFake}, &fakeRenderer{}, errFake},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dataDir := t.TempDir()
			tt.renderer.info = fakeInfo()
			s := New(tt.records, tt.renderer, Config{DataDir: dataDir, MaxFileBytes: 10})
			if _, err := s.Upload(context.Background(), "scene.tif", tt.src); !errors.Is(err, tt.want) {
				t.Errorf("Upload() error = %v, want %v", err, tt.want)
			}
			checkNoFolders(t, dataDir)
			if len(tt.records.images) != 0 {
				t.Errorf("records = %+v, want none", tt.records.images)
			}
		})
	}
}

func TestUploadExactLimit(t *testing.T) {
	s := New(&fakeRecords{}, &fakeRenderer{info: fakeInfo()}, Config{DataDir: t.TempDir(), MaxFileBytes: 10})
	img, err := s.Upload(context.Background(), "scene.tif", strings.NewReader(strings.Repeat("x", 10)))
	if err != nil || img.FileSize != 10 {
		t.Errorf("Upload() = %+v, %v, want 10 bytes", img, err)
	}
}

func TestListGetHide(t *testing.T) {
	ctx := context.Background()
	s := New(&fakeRecords{}, &fakeRenderer{info: fakeInfo()}, Config{DataDir: t.TempDir(), MaxFileBytes: 10})
	img, err := s.Upload(ctx, "scene.tif", strings.NewReader("x"))
	if err != nil {
		t.Fatal(err)
	}
	if list, err := s.List(ctx); err != nil || len(list) != 1 || list[0].ID != img.ID {
		t.Errorf("List() = %+v, %v, want the image", list, err)
	}
	if got, err := s.Get(ctx, img.ID); err != nil || got.ID != img.ID {
		t.Errorf("Get() = %+v, %v, want the image", got, err)
	}
	if err := s.Hide(ctx, img.ID); err != nil {
		t.Errorf("Hide() error: %v", err)
	}
	if _, err := s.Get(ctx, img.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("Get() after Hide() error = %v, want ErrNotFound", err)
	}
	// Hiding deletes no files.
	if file, err := s.Preview(img); err != nil {
		t.Errorf("preview after Hide(): %v", err)
	} else {
		file.Close()
	}
}
