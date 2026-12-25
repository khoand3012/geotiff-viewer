package api

import (
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/google/uuid"

	"geotiff-viewer/internal/raster"
	"geotiff-viewer/internal/store"
)

// bodyAllowance is what the request body may hold besides the file itself:
// the multipart boundaries and headers.
const bodyAllowance = 1 << 20

var (
	errNoFile   = errors.New("no file in the request")
	errTooLarge = errors.New("the file is over the limit")
)

func (h *handler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.cfg.MaxFileBytes+bodyAllowance)
	img, err := h.saveImage(r)
	if err != nil {
		h.uploadError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, img)
}

// saveImage receives the file, makes the pictures and saves the record last.
// After any failure the folder of the image is deleted.
func (h *handler) saveImage(r *http.Request) (store.Image, error) {
	part, err := filePart(r)
	if err != nil {
		return store.Image{}, err
	}

	id := uuid.NewString()
	dir := h.imageDir(id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return store.Image{}, err
	}
	saved := false
	defer func() {
		if saved {
			return
		}
		if err := os.RemoveAll(dir); err != nil {
			log.Printf("api: delete the folder of a failed upload: %v", err)
		}
	}()

	src := filepath.Join(dir, originalFile)
	size, err := writeFile(src, part, h.cfg.MaxFileBytes)
	if err != nil {
		return store.Image{}, err
	}
	info, err := h.renderer.Inspect(r.Context(), src)
	if err != nil {
		return store.Image{}, err
	}
	sel, err := h.renderer.Render(r.Context(), src, info, dir)
	if err != nil {
		return store.Image{}, err
	}

	// Render succeeded, so there is at least one band.
	img := store.Image{
		ID:           id,
		OriginalName: part.FileName(), // without any folders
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
	if err := h.store.Insert(r.Context(), img); err != nil {
		return store.Image{}, err
	}
	saved = true
	return img, nil
}

// filePart returns the part of the field "file". It reads the body as a
// stream, so that the file is not held in memory.
func filePart(r *http.Request) (*multipart.Part, error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoFile, err)
	}
	for {
		part, err := reader.NextPart()
		if err == io.EOF { // not wrapped: the body ended correctly
			return nil, errNoFile
		}
		if err != nil {
			return nil, err
		}
		// A form sent without a chosen file has an empty file name.
		if part.FormName() == "file" && part.FileName() != "" {
			return part, nil
		}
	}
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
		err = errTooLarge
	}
	return size, err
}

// bandNames returns the name of each band, or an empty slice when no band has
// a name.
func bandNames(bands []raster.Band) []string {
	names := make([]string, len(bands))
	for i, b := range bands {
		names[i] = b.Name
	}
	if !slices.ContainsFunc(names, func(name string) bool { return name != "" }) {
		return []string{}
	}
	return names
}

// uploadError writes the response for a failed upload.
func (h *handler) uploadError(w http.ResponseWriter, err error) {
	var bodyTooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, errTooLarge), errors.As(err, &bodyTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge,
			"The file is too large. The limit is "+sizeText(h.cfg.MaxFileBytes)+".")
	case errors.Is(err, errNoFile):
		writeError(w, http.StatusBadRequest, "Choose a file to upload.")
	case errors.Is(err, raster.ErrNotTIFF):
		writeError(w, http.StatusUnprocessableEntity, "This file is not a readable GeoTIFF or TIFF.")
	case errors.Is(err, raster.ErrUnreadable):
		writeError(w, http.StatusUnprocessableEntity, "The image data in this file is damaged and cannot be read.")
	case errors.Is(err, raster.ErrComplex):
		writeError(w, http.StatusUnprocessableEntity, "Files with complex numbers are not supported.")
	case errors.Is(err, raster.ErrTimeout):
		log.Printf("api: %v", err)
		writeError(w, http.StatusInternalServerError, "The image took too long to process.")
	default:
		internalError(w, err)
	}
}

// sizeText writes a size in MB (1 MB = 1,000,000 bytes) when it is a whole
// number of MB, and otherwise in bytes.
func sizeText(bytes int64) string {
	const mb = 1_000_000
	if bytes%mb == 0 {
		return fmt.Sprintf("%d MB", bytes/mb)
	}
	return fmt.Sprintf("%d bytes", bytes)
}
