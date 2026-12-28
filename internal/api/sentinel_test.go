package api

import (
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"geotiff-viewer/internal/domain"
	"geotiff-viewer/internal/raster"
)

// heapInUse returns runtime.MemStats.HeapInuse.
func heapInUse() uint64 {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.HeapInuse
}

// watchHeap samples the heap in the background until stop is closed, and then
// sends the highest value.
func watchHeap(stop <-chan struct{}) <-chan uint64 {
	highest := make(chan uint64, 1)
	go func() {
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		var top uint64
		for {
			top = max(top, heapInUse())
			select {
			case <-stop:
				highest <- max(top, heapInUse())
				return
			case <-ticker.C:
			}
		}
	}()
	return highest
}

// sendFile writes the multipart body from file to body, one small block at a
// time, so that the sender never holds the whole file in memory.
func sendFile(w *multipart.Writer, file io.Reader, name string) error {
	part, err := w.CreateFormFile("file", name)
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, file); err != nil {
		return err
	}
	return w.Close()
}

// TestSentinelUpload uploads the large file named in SENTINEL_TIF through a
// real connection, and checks the memory use and the time.
func TestSentinelUpload(t *testing.T) {
	path := os.Getenv("SENTINEL_TIF")
	if path == "" {
		t.Skip("SENTINEL_TIF is not set")
	}
	const (
		maxWait   = 10 * time.Second
		maxGrowth = 100_000_000 // 100 MB
	)
	a := newApp(t, 500_000_000)
	server := httptest.NewServer(a.handler)
	defer server.Close()

	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	body, writer := io.Pipe()
	form := multipart.NewWriter(writer)

	runtime.GC()
	before := heapInUse()
	stop := make(chan struct{})
	highest := watchHeap(stop)

	var (
		sent time.Time // when the whole body was handed to the connection
		peak uint64
	)
	done := make(chan struct{})
	start := time.Now()
	go func() {
		defer close(done)
		err := sendFile(form, file, filepath.Base(path))
		writer.CloseWithError(err) // a nil error ends the body normally
		sent = time.Now()
		close(stop)
		peak = <-highest
	}()

	res, err := http.Post(server.URL+"/api/images", form.FormDataContentType(), body)
	if err != nil {
		t.Fatal(err)
	}
	answered := time.Now()
	defer res.Body.Close()
	<-done

	rec := httptest.NewRecorder()
	rec.Header().Set("Content-Type", res.Header.Get("Content-Type"))
	rec.WriteHeader(res.StatusCode)
	if _, err := io.Copy(rec, res.Body); err != nil {
		t.Fatal(err)
	}
	img := decode[imageAnswer](t, rec, http.StatusCreated)

	wait := answered.Sub(sent)
	growth := int64(peak) - int64(before)
	t.Logf("file %d bytes, upload %v, end of upload to response %v", img.FileSize, sent.Sub(start), wait)
	t.Logf("HeapInuse before %d bytes, highest %d bytes, growth %d bytes", before, peak, growth)

	if img.Width != 10980 || img.Height != 10980 {
		t.Errorf("size = %d x %d, want 10980 x 10980", img.Width, img.Height)
	}
	out, err := exec.Command("gdalinfo", "-json", filepath.Join(a.dataDir, "images", img.ID, domain.PreviewFile)).Output()
	if err != nil {
		t.Fatalf("gdalinfo on the preview: %v", err)
	}
	preview, err := raster.ParseInfo(out)
	if err != nil {
		t.Fatal(err)
	}
	if preview.Width != 2048 || preview.Height != 2048 {
		t.Errorf("preview = %d x %d, want 2048 x 2048", preview.Width, preview.Height)
	}
	if wait >= maxWait {
		t.Errorf("end of upload to response took %v, want less than %v", wait, maxWait)
	}
	if growth >= maxGrowth {
		t.Errorf("HeapInuse grew by %d bytes, want less than %d", growth, int64(maxGrowth))
	}
}
