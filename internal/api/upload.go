package api

import (
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/service"
)

// bodyAllowance is what the request body may hold besides the file itself:
// the multipart boundaries and headers.
const bodyAllowance = 1 << 20

var errNoFile = errors.New("no file in the request")

func (h *handler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, h.maxFileBytes+bodyAllowance)
	part, err := filePart(r)
	if err != nil {
		h.uploadError(w, err)
		return
	}
	// FileName leaves out any folders.
	img, err := h.service.Upload(r.Context(), part.FileName(), part)
	if err != nil {
		h.uploadError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, imageAnswer(img))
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

// uploadError writes the response for a failed upload.
func (h *handler) uploadError(w http.ResponseWriter, err error) {
	var bodyTooLarge *http.MaxBytesError
	switch {
	case errors.Is(err, service.ErrTooLarge), errors.As(err, &bodyTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge,
			"The file is too large. The limit is "+sizeText(h.maxFileBytes)+".")
	case errors.Is(err, errNoFile):
		writeError(w, http.StatusBadRequest, "Choose a file to upload.")
	case errors.Is(err, domain.ErrNotTIFF):
		writeError(w, http.StatusUnprocessableEntity, "This file is not a readable GeoTIFF or TIFF.")
	case errors.Is(err, domain.ErrUnreadable):
		writeError(w, http.StatusUnprocessableEntity, "The image data in this file is damaged and cannot be read.")
	case errors.Is(err, domain.ErrComplex):
		writeError(w, http.StatusUnprocessableEntity, "Files with complex numbers are not supported.")
	case errors.Is(err, domain.ErrTimeout):
		log.Printf("api: %v", err)
		writeError(w, http.StatusInternalServerError, msgTimeout)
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
