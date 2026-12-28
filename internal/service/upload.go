package service

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/google/uuid"

	"geotiff-viewer/internal/domain"
)

// ErrTooLarge means that the file is over Config.MaxFileBytes.
var ErrTooLarge = errors.New("the file is over the limit")

// Upload saves the file src, makes the pictures and saves the record last. After
// any failure the folder of the image is deleted. name is the user's name for
// the file. It is only kept in the record.
func (s *Service) Upload(ctx context.Context, name string, src io.Reader) (domain.Image, error) {
	id := uuid.NewString()
	dir := s.imageDir(id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return domain.Image{}, err
	}
	saved := false
	defer func() {
		if saved {
			return
		}
		if err := os.RemoveAll(dir); err != nil {
			log.Printf("service: delete the folder of a failed upload: %v", err)
		}
	}()

	original := filepath.Join(dir, originalFile)
	size, err := writeFile(original, src, s.cfg.MaxFileBytes)
	if err != nil {
		return domain.Image{}, err
	}
	info, err := s.renderer.Inspect(ctx, original)
	if err != nil {
		return domain.Image{}, err
	}
	sel, err := s.renderer.Render(ctx, original, info, dir)
	if err != nil {
		return domain.Image{}, err
	}

	// Render succeeded, so there is at least one band.
	img := domain.Image{
		ID:           id,
		OriginalName: name,
		// The store keeps whole microseconds.
		UploadedAt:   time.Now().UTC().Truncate(time.Microsecond),
		FileSize:     size,
		Width:        info.Width,
		Height:       info.Height,
		BandCount:    len(info.Bands),
		BandNames:    bandNames(info.Bands),
		DataType:     info.Bands[0].DataType,
		NoData:       info.Bands[0].NoData,
		CRS:          info.CRS,
		PixelSize:    info.PixelSize,
		BandsAssumed: sel.Assumed,
	}
	if err := s.records.Insert(ctx, img); err != nil {
		return domain.Image{}, err
	}
	saved = true
	return img, nil
}

// writeFile copies at most max bytes from src to a new file at path, and
// returns the size. The file is closed when it returns, so that its folder can
// be deleted on Windows.
func writeFile(path string, src io.Reader, max int64) (size int64, err error) {
	file, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer func() {
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
	}()

	// One byte more than the limit shows that the file is too large.
	size, err = io.Copy(file, io.LimitReader(src, max+1))
	if err == nil && size > max {
		err = ErrTooLarge
	}
	return size, err
}

// bandNames returns the name of each band, or an empty slice when no band has
// a name.
func bandNames(bands []domain.Band) []string {
	names := make([]string, len(bands))
	for i, b := range bands {
		names[i] = b.Name
	}
	if !slices.ContainsFunc(names, func(name string) bool { return name != "" }) {
		return []string{}
	}
	return names
}
