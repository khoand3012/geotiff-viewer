# GeoTIFF Viewer Implementation Plan

Date: 25 December 2026

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a local web app where one user uploads GeoTIFFs, sees them as thumbnails, and opens each whole image in a modal over the list.

**Architecture:** A Go server receives each upload, runs the GDAL command-line tools to read it and create two WebP pictures, and saves the record in SQLite last. A React app shows the list at `/` and one image at `/images/{id}`. Go serves the API and the built React files from one address.

**Tech Stack:** Go, `net/http`, `modernc.org/sqlite`, `github.com/google/uuid`, GDAL command-line tools, React, TypeScript, Vite, Vitest, Testing Library.

**Spec:** [REQUIREMENTS.md](../../REQUIREMENTS.md)

## Global Constraints

- Go 1.27.5 or later. No cgo: every command must work with `CGO_ENABLED=0`.
- GDAL tools must be on the PATH. Checked version: 3.13.4.
- Run GDAL only by the steps and rules in REQUIREMENTS section 6, "GDAL commands".
- Pictures: WebP, `QUALITY=80`. Longest side 2048 pixels (preview) and 256 pixels (thumbnail). Never enlarge.
- Maximum file size: 5000 MB = `5_000_000_000` bytes. Time limit: 60 seconds for each GDAL command.
- No limit on the number of pixels (owner's decision).
- The server listens on `127.0.0.1:8080` by default. The `-addr` flag can open it to the office network, for example `-addr 0.0.0.0:8080`.
- The pages must also work over plain HTTP from another computer. Do not use browser functions that need HTTPS or localhost, such as `crypto.randomUUID` or the clipboard, and use only relative addresses such as `/api/images`.
- The delete button only hides an image. Nothing except the clean-up of a failed upload may delete files in `data/images`.
- Save the database record last. After any failure, delete the image's folder.
- Items marked phase 2 in REQUIREMENTS section 3 are not built. Of the research report's nine changes, only three are built, one of them in part: transparency from the file's mask, 422 for damaged pixel data, and average resampling for the thumbnail only.
- If `go` is not found in a terminal, restart the terminal or app, or use `C:\Program Files\Go\bin\go.exe`.

## Known limits, accepted by the owner

Do not fix these without a request: undeclared NaN values appear black, and a cancel during the few milliseconds of `store.Insert` can leave a list entry without files. If the server stops during an upload, the unfinished folder stays: there is no clean-up at start-up. Such a file must still not crash the server.

## Review Focus

1. **File over the limit, sent from the browser:** the user sees the limit message, not a network error. (Task 6)
2. **NoData declared as NaN:** GDAL writes it as the text `"NaN"`, not a number. The upload must work. (Tasks 1 and 3)
3. **Very thin image, such as 10,000 × 1:** the small size must not become 0 pixels. (Task 2)
4. **Damaged pixels:** `gdalinfo` succeeds, but reading fails. The user sees a clear reason and nothing remains. (Tasks 2 and 4)
5. **Address already in use:** starting the server a second time stops with a clear message. (Task 5)

## File Structure

| Path | Responsibility |
| --- | --- |
| `cmd/server/main.go` | Flags, start-up checks, start the server |
| `internal/raster/info.go` | Turn `gdalinfo` JSON into `Info` |
| `internal/raster/bands.go` | Choose the bands |
| `internal/raster/stretch.go` | Percentiles and output size |
| `internal/raster/render.go` | Run GDAL, check the file, create the pictures |
| `internal/store/store.go` | SQLite records |
| `internal/api/api.go` | Routes, JSON and error responses |
| `internal/api/upload.go` | The upload steps |
| `internal/raster/region.go`, `internal/api/region.go` | Cut one area from the original file, for zoom |
| `internal/api/static.go` | Serve the built React files |
| `testdata/` | The six small synthetic test files |
| `web/src/shared/api.ts` | API calls and types |
| `web/src/image/picture/view.ts`, `PictureViewer.tsx` | Zoom and pan: the calculations and the component |
| `web/src/list/UploadForm.tsx`, `ListPage.tsx`, `web/src/image/ImagePage.tsx`, `web/src/App.tsx` | The two pages |
| `web/src/image/ImageView.tsx`, `ImageDialog.tsx` | The whole image with its details, and the modal that shows it over the list |

Data on disk: `data/viewer.db`, and `data/images/{id}/` with `original.tif`, `preview.webp`, `thumbnail.webp` and `display.json` (the bands and brightness, for zoom).

---

### Task 1: Project setup, metadata and band choice

**Files:**
- Create: `.gitignore`, `.gitattributes`, `go.mod`, `internal/raster/info.go`, `internal/raster/bands.go`, `testdata/*.tif`
- Test: `internal/raster/info_test.go`, `internal/raster/bands_test.go`

**Interfaces:**
- Produces:

```go
type Band struct {
    Name        string  // "" when the file has none
    ColorInterp string  // as GDAL writes it: "Red", "Gray", "Undefined"
    DataType    string  // as GDAL writes it: "Byte", "UInt16", "CInt16"
    NoData      *string // text, because GDAL can write "NaN"; nil when not declared
}
type Info struct {
    Width, Height int
    Bands         []Band
    CRS           *string     // "WGS 84 / UTM zone 51N (EPSG:32651)"; nil when none
    PixelSize     *[2]float64 // width, height, both positive; nil when no geotransform
}
func ParseInfo(gdalJSON []byte) (Info, error)

type Selection struct {
    Bands   [3]int // band numbers from 1, for red, green, blue. Grey repeats one number
    Assumed bool   // true: show "Band order assumed"
}
func SelectBands(bands []Band) Selection
```

- [x] **Step 1: Set up the repository**

The Git repository and branch already exist. Run `go mod init geotiff-viewer`. `.gitignore`: `/data/`, `/web/node_modules/`, `/web/dist/`, `*.exe`. `.gitattributes`: `*.tif binary`. Copy the six `.tif` files named in REQUIREMENTS section 9 from `E:\GIS-Developer-Course\sample-data` to `testdata/` (6 MB, synthetic). Do not copy the `.aux.xml` files or the Sentinel-2 image.

- [x] **Step 2: Write the failing band tests**

`TestSelectBands`, one table row for each case:

| Case | Bands | Expected |
| --- | --- | --- |
| Names | names blue, green, red, nir | `{[3 2 1], false}` |
| Names ignore case and spaces | names `Blue`, ` GREEN `, `Red` | `{[3 2 1], false}` |
| Names win over tags | names blue, green, red; tags Red, Green, Blue | `{[3 2 1], false}` |
| Tags | no names; tags Blue, Green, Red | `{[3 2 1], false}` |
| Neither | 4 bands, no names, tags Gray, Undefined × 3 | `{[1 2 3], true}` |
| One band | 1 band | `{[1 1 1], false}` |
| Two bands | 2 bands | `{[1 1 1], false}` |

- [x] **Step 3: Write the failing metadata tests**

`TestParseInfo` runs `gdalinfo -json` on a test file and checks the result:

| File | Expected |
| --- | --- |
| `multispectral_4band.tif` | 480 × 480; names `blue green red nir`; type `UInt16`; NoData `"0"`; CRS `WGS 84 / UTM zone 51N (EPSG:32651)`; pixel size `[10 10]` |
| `scene_a_no_crs.tif` | 400 × 400; 3 bands; type `Byte`; NoData, CRS and pixel size all nil |

`TestParseInfoNaNNoData` uses inline JSON with `"noDataValue":"NaN"` and expects `NoData` to be `"NaN"`. `TestParseInfoInvalid` expects an error for `not json`.

- [x] **Step 4: Run the tests and see them fail**

Run: `go test ./internal/raster/`
Expected: FAIL, `undefined: SelectBands`

- [x] **Step 5: Implement `SelectBands` and `ParseInfo`**

Names must equal `red`, `green` and `blue` after trimming and lower-casing. Fields: `size`; `bands[].description`, `.colorInterpretation`, `.type`, `.noDataValue`; `coordinateSystem.wkt`; `geoTransform`; `stac."proj:epsg"`. The CRS name is the first quoted text in the WKT; leave out the `(EPSG:…)` part when there is no code. Pixel size is `hypot(gt[1], gt[4])` and `hypot(gt[2], gt[5])`, which also works for rotated images.

- [x] **Step 6: Run the tests and see them pass**

Run: `go test ./internal/raster/`
Expected: `ok`

- [x] **Step 7: Commit**

```bash
git add .gitignore .gitattributes go.mod testdata internal
git commit -m "feat: read GeoTIFF metadata and choose bands"
```

### Task 2: Create the pictures

**Files:**
- Create: `internal/raster/stretch.go`, `internal/raster/render.go`
- Test: `internal/raster/stretch_test.go`, `internal/raster/render_test.go`

**Interfaces:**
- Consumes: `ParseInfo`, `SelectBands`, `Info`, `Selection`
- Produces:

```go
func FitSize(width, height, longest int) (int, int)
// Percentiles skips values where mask is 0. ok is false when no value is left.
func Percentiles(values, mask []float64, low, high float64) (lo, hi float64, ok bool)

type Renderer struct {
    Timeout time.Duration // for each GDAL command
}
func (r Renderer) Inspect(ctx context.Context, src string) (Info, error)
// Render writes preview.webp and thumbnail.webp in dir, and removes its temporary files.
func (r Renderer) Render(ctx context.Context, src string, info Info, dir string) (Selection, error)

var ErrNotTIFF, ErrComplex, ErrUnreadable, ErrTimeout error
```

- [x] **Step 1: Write the failing calculation tests**

```go
// TestFitSize: input -> expected
// (10980,10980,2048) -> 2048,2048    (1000,4000,2048) -> 512,2048
// (480,480,2048) -> 480,480          (10000,1,2048) -> 2048,1

// TestPercentiles
values := []float64{0, 10, 20, 30, 40, 50}
mask := []float64{0, 255, 255, 255, 255, 255}
lo, hi, ok := Percentiles(values, mask, 0, 1)   // 10, 50, true
_, _, ok = Percentiles(values, make([]float64, 6), 0.02, 0.98) // false
```

- [x] **Step 2: Write the failing picture tests**

`TestInspect`:

| Input | Expected |
| --- | --- |
| A text file named `fake.tif` | `ErrNotTIFF` |
| `<VRTDataset rasterXSize="1" rasterYSize="1"></VRTDataset>` in `fake.tif` | `ErrNotTIFF` |
| `scene_c_utm.tif` converted with `gdal_translate -ot CInt16 -b 1` | `ErrComplex` |
| `scene_c_utm.tif` with `Timeout: time.Nanosecond` | `ErrTimeout` |

`TestRender` reads pixels from `preview.webp` with `gdallocationinfo -valonly`:

| File | Selection | Check |
| --- | --- | --- |
| `multispectral_4band.tif` | `{[3 2 1], false}` | Pixel (2,2) has alpha 0. Pixel (300,240), in the river: blue is greater than red |
| `multispectral_4band_cog.tif` | `{[1 2 3], true}` | Pixel (2,2) has alpha 0. Pixel (300,240): red is greater than blue |
| `multispectral_bad_no_crs.tif` | `{[1 2 3], true}` | The picture has 3 bands (no transparency) |
| `scene_a_no_crs.tif` | `{[1 2 3], false}` | 400 × 400 |
| `scene_b_nodata.tif` | `{[1 2 3], false}` | Pixels (2,2) and (397,200) have alpha 0, pixel (200,200) has alpha 255 |
| `scene_c_utm.tif` | `{[1 2 3], false}` | 400 × 400 |

For every row: the thumbnail is 256 × 256, and `dir` holds only the two pictures.

`TestRenderSpecialFiles` makes these files with `gdal_translate` in a temporary folder:
- One band (`-b 1`): succeeds, and red, green and blue are nearly equal (difference of 3 or less).
- 10,000 × 1 pixels (`-b 1 -outsize 10000 1`): succeeds.
- Every pixel is NoData: succeeds.
- Stripes: a 1,024 × 1,024 one-band 8-bit image whose columns repeat 0, 0, 200, 200. Thumbnail pixel (128,128) is between 60 and 140 in red, green and blue, which proves average resampling.
- Damaged: `multispectral_4band.tif` with `-co COMPRESS=DEFLATE`, then 4,000 bytes of `0xFF` written from the middle of the file. `Inspect` succeeds, `Render` returns `ErrUnreadable`, and `dir` is empty.

- [x] **Step 3: Run the tests and see them fail**

Run: `go test ./internal/raster/`
Expected: FAIL, `undefined: FitSize`

- [x] **Step 4: Implement `FitSize` and `Percentiles`**

`FitSize` rounds, and never returns less than 1. `Percentiles` sorts the remaining values and takes index `floor(p × (n − 1))`.

- [x] **Step 5: Implement `Inspect` and `Render`**

Both use one private function:

```go
func (r Renderer) run(ctx context.Context, readsUpload bool, tool string, args ...string) ([]byte, error)
```

It uses `exec.CommandContext` with `r.Timeout`, sets `GDAL_PAM_ENABLED=NO`, and adds `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` only when `readsUpload` is true. It returns standard output, adds standard error to the error text, and returns `ErrTimeout` when its own time limit ended the command. If the caller's context was cancelled, it returns that context's error.

`Inspect` checks that the file opens, then rejects a complex type (GDAL type starts with `C`). `Render` follows steps 2 to 5 in REQUIREMENTS section 6. The mask is `-b mask,N`, where N is the first selected band. Go reads the raw file as little-endian `float64`, one band after another (`-co INTERLEAVE=BSQ`), and uses 0.02 and 0.98. Decide "8-bit" from the data type of the selected bands: `Byte` or `UInt8`. If `Percentiles` returns `ok == false`, leave out the `-scale` options.

- [x] **Step 6: Run the tests and see them pass**

Run: `go test ./internal/raster/`
Expected: `ok`

- [x] **Step 7: Look at the pictures**

Open the previews of the three `multispectral` files and compare the river and the corner with REQUIREMENTS section 9.

- [x] **Step 8: Commit**

```bash
git add internal/raster
git commit -m "feat: create WebP preview and thumbnail with GDAL"
```

### Task 3: Store the records

**Files:**
- Create: `internal/store/store.go`
- Test: `internal/store/store_test.go`

**Interfaces:**
- Produces:

```go
type Image struct {
    ID           string      `json:"id"`
    OriginalName string      `json:"original_name"`
    UploadedAt   time.Time   `json:"uploaded_at"` // UTC
    FileSize     int64       `json:"file_size"`
    Width        int         `json:"width"`
    Height       int         `json:"height"`
    BandCount    int         `json:"band_count"`
    BandNames    []string    `json:"band_names"` // empty slice when no band has a name
    DataType     string      `json:"data_type"`
    NoData       *string     `json:"nodata"`
    CRS          *string     `json:"crs"`
    PixelSize    *[2]float64 `json:"pixel_size"`
    BandsAssumed bool        `json:"bands_assumed"`
}
var ErrNotFound error
func Open(path string) (*Store, error) // creates the table when it is missing
func (s *Store) Insert(ctx context.Context, img Image) error
func (s *Store) List(ctx context.Context) ([]Image, error) // newest first; empty slice, never nil
func (s *Store) Get(ctx context.Context, id string) (Image, error)
func (s *Store) Close() error
```

- [x] **Step 1: Write the failing tests**

- `TestInsertAndGet`: an image with every field set, and one with `NoData`, `CRS` and `PixelSize` nil, both come back equal. Use NoData `"NaN"` in the first.
- `TestListNewestFirst`: insert times 10:00, 12:00, 11:00; the list is 12:00, 11:00, 10:00.
- `TestListEmpty`: `json.Marshal` of the result is `[]`.
- `TestGetUnknown`: `errors.Is(err, ErrNotFound)`.
- `TestReopen`: insert, close, open the same path; the image is still there.

- [x] **Step 2: Run the tests and see them fail**

Run: `go test ./internal/store/`
Expected: FAIL, `undefined: Open`

- [x] **Step 3: Implement the store**

Run `go get modernc.org/sqlite`. One table, `images`. Store `band_names` and `pixel_size` as JSON text, and `uploaded_at` as whole microseconds since 1970, so that the order is exact. Compare times in the tests at that precision.

- [x] **Step 4: Run the tests and see them pass**

Run: `go test ./internal/store/`
Expected: `ok`

- [x] **Step 5: Commit**

```bash
git add go.mod go.sum internal/store
git commit -m "feat: store image records in SQLite"
```

### Task 4: The API

**Files:**
- Create: `internal/api/api.go`, `internal/api/upload.go`
- Test: `internal/api/api_test.go`
- Modify: `internal/store/store_test.go` (one test, owner's decision after Task 3)

**Interfaces:**
- Consumes: `raster.Renderer`, the `raster` errors, `store.Store`, `store.Image`
- Produces:

```go
type Config struct {
    DataDir      string // holds images/{id}/
    MaxFileBytes int64
}
func New(st *store.Store, r raster.Renderer, cfg Config) http.Handler // serves /api/ only
```

The upload is `multipart/form-data` with one field named `file`. Every error response is `{"error": "<message>"}`:

| Case | Status | Message |
| --- | --- | --- |
| File over the limit | 413 | `The file is too large. The limit is 5000 MB.` (from `MaxFileBytes`) |
| `ErrNotTIFF` | 422 | `This file is not a readable GeoTIFF or TIFF.` |
| `ErrUnreadable` | 422 | `The image data in this file is damaged and cannot be read.` |
| `ErrComplex` | 422 | `Files with complex numbers are not supported.` |
| No `file` field | 400 | `Choose a file to upload.` |
| Unknown image or API path | 404 | `Image not found.` / `Not found.` |
| `ErrTimeout` | 500 | `The image took too long to process.` |
| Anything else | 500 | `Something went wrong. Please try again.` (details go to the log only) |

- [x] **Step 1: Write the failing tests**

Use `httptest`, `t.TempDir()` and the real `Renderer`.

- `TestUploadAndRead`: upload `multispectral_4band.tif`. Status 201; `original_name`, `width` 480, `band_count` 4 and `bands_assumed` false are correct. The list has one item. `/thumbnail` and `/preview` return 200 with `Content-Type: image/webp`. The saved `original.tif` has the same bytes as the source.
- `TestUploadSameFileTwice`: two 201 responses with different ids; the list has two items.
- `TestUploadRejected`: text file → 422; damaged file from Task 2 → 422; file over a 1,000-byte `MaxFileBytes` → 413 with the limit in the message; form without `file` → 400. After each, the list is `[]` and `images/` is empty.
- `TestUploadExactLimit`: a file of exactly `MaxFileBytes` → 201.
- `TestUploadCancelled`: a request body that returns `io.ErrUnexpectedEOF` halfway. The list is `[]` and `images/` is empty.
- `TestUploadNameIsNotAPath`: name `../../<b>año.tif` → 201, `original_name` is `<b>año.tif`, and the only new folder is `images/{id}`.
- `TestConcurrentUse`, in `internal/store/store_test.go`: 50 goroutines each call `Insert`, `List` and `Get` on one store. No call returns an error, and the list then has 50 items. Check that it fails when `SetMaxOpenConns(1)` is removed for a moment, then put that line back.
- `TestUnknownImage`: `/api/images/nope`, and its `/thumbnail` and `/preview`, all return 404 with JSON.

- [x] **Step 2: Run the tests and see them fail**

Run: `go test ./internal/api/`
Expected: FAIL, `undefined: New`

- [x] **Step 3: Implement the read routes**

Use patterns such as `GET /api/images/{id}`. Always look up the id in the store first, and build the file path only from the stored id.

- [x] **Step 4: Implement the upload**

Use `r.MultipartReader()`, not `ParseMultipartForm`, so that the file goes directly to `original.tif`. Limit the whole body with `http.MaxBytesReader` at `MaxFileBytes` + 1 MiB, and count the file's own bytes for the exact limit. Then `Inspect`, `Render`, `Insert`. One deferred function deletes the image's folder unless `Insert` succeeded. Pass `r.Context()` to every step, so that a cancelled request also stops GDAL. Run `go get github.com/google/uuid` for the id.

- [x] **Step 5: Run the tests and see them pass**

Run: `go test ./...`
Expected: `ok` for all packages

- [x] **Step 6: Commit**

```bash
git add go.mod go.sum internal/api internal/store/store_test.go
git commit -m "feat: add image upload and read API"
```

#### Addition: hide an image (owner's decision after the first part of this task)

**Files:** modify `internal/store/store.go`, `internal/store/store_test.go`, `internal/api/api.go`, `internal/api/api_test.go`

**Interfaces, new:**

```go
// Hide keeps the record but removes it from List and Get.
// It returns ErrNotFound when the id is unknown or already hidden.
func (s *Store) Hide(ctx context.Context, id string) error
```

Route: `DELETE /api/images/{id}` returns 204 with no body, or 404 `Image not found.`

- [x] **Step 7: Write the failing tests**

- `TestHide` (store): insert A and B, hide A. `List` has only B; `Get` of A and a second `Hide` of A return `ErrNotFound`; the `images` table still has 2 rows. After closing and opening the store again, A is still hidden.
- `TestHideUnknown` (store): `ErrNotFound`.
- `TestDeleteImage` (API): upload two images and delete the first. The answer is 204 with an empty body. The list has only the second. `/api/images/{id}`, `/thumbnail` and `/preview` of the first return 404. Its three files are still in `images/{id}`. A second delete, and a delete of `nope`, return 404.

- [x] **Step 8: Run them and see them fail**

Run: `go test ./internal/store/ ./internal/api/`
Expected: FAIL, `Hide` is undefined

- [x] **Step 9: Implement**

Add the column `hidden INTEGER NOT NULL DEFAULT 0` to the `images` table. No migration is needed, because no database exists yet. `store.Image` does not change.

- [x] **Step 10: Run all tests and commit**

Run: `go test ./...`
Expected: `ok` for all packages

```bash
git add internal/store internal/api
git commit -m "feat: hide an image with the delete route"
```

### Task 5: The server program

**Files:**
- Create: `cmd/server/main.go`, `internal/api/static.go`
- Modify: `internal/store/store.go`, `internal/store/store_test.go` (remove `AllIDs`)
- Test: `internal/api/static_test.go`

**Interfaces:**
- Consumes: `api.New`, `store.Open`, `raster.Renderer`
- Produces:

```go
func WithStatic(apiHandler http.Handler, webDir string) http.Handler
```

Flags: `-addr` (default `127.0.0.1:8080`), `-data` (default `data`), `-web` (default `web/dist`).

- [x] **Step 1: Write the failing tests**

- `TestWithStatic`, with a folder that holds `index.html` and `assets/app.js`: `/` and `/images/abc` return `index.html`; `/assets/app.js` returns the script; `/assets/missing.js` returns 404; `/api/nope` returns the JSON 404.
- `store.AllIDs` is not needed any more, because the owner decided against a clean-up at start-up. Change `TestHide` so that it counts the rows of the `images` table instead.

- [x] **Step 2: Run the tests and see them fail**

Run: `go test ./internal/api/`
Expected: FAIL, `undefined: WithStatic`

- [x] **Step 3: Implement `WithStatic` and `main.go`, and remove `AllIDs`**

At start: check that `gdalinfo` and `gdal_translate` are on the PATH. If not, print `GDAL was not found. Install GDAL and add its tools to the PATH.` and exit with code 1. Then create the data folders, open the store, open the address, and print it. If the address is in use, print `The address 127.0.0.1:8080 is already in use. Is the server already running?` (with the real address) and exit with code 1. Never delete files at start-up. Set `ReadHeaderTimeout` to 10 seconds. Do not set a total read timeout, because large uploads take time.

- [x] **Step 4: Run the tests and see them pass**

Run: `go test ./...`
Expected: `ok` for all packages

- [x] **Step 5: Try it with `curl`**

Start `go run ./cmd/server`, with `-data` set to a temporary folder outside the repository. In a second terminal:

```bash
curl -F "file=@testdata/scene_c_utm.tif" http://127.0.0.1:8080/api/images
curl http://127.0.0.1:8080/api/images
```

Expected: the image details, then a list with one item. Start a second server; it stops with the message from step 3. Restart the first one; the list is the same.

- [x] **Step 6: Commit**

```bash
git add cmd internal/api
git commit -m "feat: add server program"
```

### Task 6: The list page with upload

**Files:**
- Create: `web/` (Vite `react-ts` template), `web/src/api.ts`, `web/src/UploadForm.tsx`, `web/src/ListPage.tsx`, `web/src/App.tsx`, `web/src/styles.css`
- Modify: `web/vite.config.ts`
- Test: `web/src/ListPage.test.tsx`

**Interfaces:**
- Consumes: the API and its error format from Task 4
- Produces:

```ts
export interface ImageRecord {
  id: string; original_name: string; uploaded_at: string; file_size: number;
  width: number; height: number; band_count: number; band_names: string[];
  data_type: string; nodata: string | null; crs: string | null;
  pixel_size: [number, number] | null; bands_assumed: boolean;
}
export const MAX_FILE_BYTES = 500_000_000; // same value as the server
export class ApiError extends Error { status: number }
export function listImages(): Promise<ImageRecord[]>;
export function getImage(id: string): Promise<ImageRecord>;
export function uploadImage(file: File): Promise<ImageRecord>;
export function deleteImage(id: string): Promise<void>;
```

- [x] **Step 1: Create the project**

Run `npm create vite@latest web -- --template react-ts`, then in `web/` add `vitest`, `jsdom`, `@testing-library/react`, `@testing-library/user-event` and `@testing-library/jest-dom` as development packages. Remove the template's demo content. In `vite.config.ts`, proxy `/api` to `http://127.0.0.1:8080` and set the test environment to `jsdom`. Add the script `"test": "vitest run"`.

- [x] **Step 2: Write the failing tests**

Replace `fetch` with a fake in each test.

- Empty list: shows `No images yet. Upload a GeoTIFF to start.`
- One image: shows the name, upload time, `480 × 480 pixels` and `4 bands`. Its link has `href="/images/{id}"` and `target="_blank"`, and its thumbnail uses `/api/images/{id}/thumbnail`.
- Name `<b>año.tif`: appears as plain text.
- Upload: while waiting, the button is disabled and shows `Uploading…`. A second click sends nothing. On success, the new image is first in the list, with no page reload.
- Server error 422: shows the server's message, and the button works again.
- Checks before sending. For each one, the message is shown and `fetch` is not called for the upload:
  - No file chosen: the upload button is disabled.
  - Name `photo.png`: `Choose a .tif or .tiff file.` The names `A.TIF` and `a.tiff` are accepted.
  - Size 0: `This file is empty.`
  - Larger than `MAX_FILE_BYTES` (define `size` on the `File`): `The file is too large. The limit is 5000 MB.`
  - Choosing a correct file afterwards removes the message.
- The upload request fails without an answer (`fetch` rejects): shows `The upload did not finish. Check that the server is running and try again.`, and the button works again.
- Delete: each image has a `Delete` button. It calls `window.confirm` with `Remove this image from the list? The file stays on the server.`
  - Answer yes: `DELETE /api/images/{id}` is sent, and the image leaves the list with no page reload. If it was the last one, the empty-list message appears.
  - Answer no: nothing is sent, and the image stays.
  - The answer is 404: the image leaves the list, because it is already hidden.
  - Any other failure: the image stays, and the page shows `The image could not be removed. Please try again.`
- The list cannot be loaded: shows `The images could not be loaded. Is the server running?`

- [x] **Step 3: Run the tests and see them fail**

Run in `web/`: `npm test`
Expected: FAIL, `ListPage` cannot be found

- [x] **Step 4: Implement the page**

The page checks the file before sending it, but the server's checks stay the ones that protect the app. The size check matters most, because the server closes the connection when a file is too large, and the browser may then show only a network error. The file input accepts `.tif,.tiff`. Thumbnails use `object-fit: contain`, so they are not stretched. `App` shows `ListPage` for `/`.

- [x] **Step 5: Run the tests and the build**

Run in `web/`: `npm test`, then `npm run build`
Expected: all tests pass, and `web/dist/index.html` exists

- [x] **Step 6: Commit**

```bash
git add web
git commit -m "feat: add list page with upload"
```

### Task 7: The image page

**Files:**
- Create: `web/src/ImagePage.tsx`
- Modify: `web/src/App.tsx`, `web/src/styles.css`
- Test: `web/src/ImagePage.test.tsx`, `web/src/App.test.tsx`

**Interfaces:**
- Consumes: `getImage`, `ApiError`, `ImageRecord`
- Produces: `ImagePage({ id }: { id: string })`

- [x] **Step 1: Write the failing tests**

- Full record: shows the name, `480 × 480 pixels`, `4 bands (blue, green, red, nir)`, `UInt16`, the CRS and `10 × 10 (CRS units)`. With `band_names: []`, it shows `4 bands`. The picture uses `/api/images/{id}/preview`. The tab title is the file name.
- `crs: null`: shows `No CRS` and still shows the picture. `pixel_size: null`: shows `Not known`.
- `bands_assumed: true`: shows `Band order assumed`. When false, the note is absent.
- `getImage` gives a 404: shows `Image not found`.
- `App`: `/` shows the list, `/images/abc` shows `ImagePage` with id `abc`, and `/other` shows `Page not found`.

- [x] **Step 2: Run the tests and see them fail**

Run in `web/`: `npm test`
Expected: FAIL, `ImagePage` cannot be found

- [x] **Step 3: Implement the page**

`App` reads `window.location.pathname`; two pages do not need a router package. The page fills the window height without scrolling. The picture uses `max-width: 100%`, `max-height: 100%` and `object-fit: contain`. Use a medium grey background (`#54565c`), so that transparent areas look different from black ones.

- [x] **Step 4: Run the tests and the build**

Run in `web/`: `npm test`, then `npm run build`
Expected: all tests pass, and the build succeeds

- [x] **Step 5: Commit**

```bash
git add web
git commit -m "feat: add whole-image page"
```

### Task 8: README and final check

**Files:**
- Create: `README.md`, `internal/api/sentinel_test.go`

- [x] **Step 1: Write the large-file test**

`TestSentinelUpload` uploads the file named in the environment variable `SENTINEL_TIF`, and is skipped when the variable is empty. It expects 201, 10,980 × 10,980 pixels, a 2048 × 2048 preview, and less than 10 seconds from the end of the upload to the response. It also expects less than 100 MB of growth in Go's `runtime.MemStats.HeapInuse` while the file is received.

- [x] **Step 2: Run every test**

```powershell
$env:SENTINEL_TIF = "E:\gis-onboard\reference\sentinel-2\S2A_51PTS_20240416_0_L2A_TCI.tif"; go vet ./...; go test ./... ; npm --prefix web test
```

Expected: everything passes, and `go test -v -run Sentinel ./internal/api` shows PASS, not SKIP

- [x] **Step 3: Write the README**

Cover: what the app does; install (Go, Node.js, and GDAL with its PATH entry); build and run (`npm --prefix web install`, `npm --prefix web run build`, `go run ./cmd/server`, open `http://127.0.0.1:8080`); development with `npm run dev`; all tests and one test (`go test ./internal/raster -run TestSelectBands`); known limits, including that the delete button does not free disk space; how to open the app to the office network (`go run ./cmd/server -addr 0.0.0.0:8080`, find this computer's address with `ipconfig`, and allow the program in Windows Firewall on private networks only); and that the app has no login, so anyone on that network can see, upload and remove images, and it must never be opened to the internet. Add the credit `Contains modified Copernicus Sentinel data 2024` for any screenshot of the Sentinel-2 image.

- [x] **Step 4: Check the acceptance criteria in a browser**

Start the app from the README's instructions only. Upload all seven files from REQUIREMENTS section 9 and compare each with its expected result. Do the four extra checks below that table, including cancelling an upload halfway by closing the tab. Also start it with `-addr 0.0.0.0:8080` and open it through this computer's network address. Tick each box in REQUIREMENTS section 4 only after you have seen it work.

- [x] **Step 5: Check what is in Git**

Run: `git ls-files`
Expected: no `data/`, `web/dist/` or `node_modules/`, and no `.tif` outside `testdata/`

- [x] **Step 6: Commit**

```bash
git add README.md internal/api/sentinel_test.go REQUIREMENTS.md
git commit -m "docs: add README and final checks"
```

### Task 9: Cut an area from the original file

**Files:**
- Create: `internal/raster/region.go`, `internal/api/region.go`
- Modify: `internal/raster/render.go`, `internal/api/api.go`
- Test: `internal/raster/region_test.go`, `internal/api/region_test.go`

**Interfaces:**
- Consumes: `Renderer.run`, `FitSize`, `Percentiles`, `handler.find`
- Produces:

```go
// Window is an area of the original image, in its pixels.
type Window struct{ X, Y, Width, Height int }

// Region writes the area win of the TIFF file at src to dst as a WebP file, with
// the bands and brightness that Render saved in dir. The longest side is at
// most 2048 pixels, and the area is never enlarged. win must be inside the image.
func (r Renderer) Region(ctx context.Context, src, dir string, win Window, dst string) error
```

`Render` also writes `display.json` in `dir`, for example `{"bands":[3,2,1],"scale":[[312,2541],[305,2380],[298,2207]]}`. An entry of `scale` is `null` when that band is not stretched.

- [x] **Step 1: Write the failing tests**

Raster tests, each after `Inspect` and `Render` on the same file:

- `multispectral_4band.tif`, the whole image as the window: 480 × 480, and the pixels are the same as in `preview.webp`. This proves that the bands and the brightness match.
- `multispectral_4band.tif`, window `{100, 50, 200, 120}`: 200 × 120, and the colours at a few points are close to those of `preview.webp` at the same places (WebP loses a little, so allow a small difference).
- `multispectral_4band.tif`, window `{0, 0, 40, 40}`: the empty corner is transparent.
- `scene_c_utm.tif` (8-bit): `display.json` has three `null` scales, and a window has colours close to the preview.
- A one-band file: the region is grey.
- A 3000 × 1000 file, the whole image as the window: the result is 2048 × 683.
- The folder `dir` has the same files before and after `Region`.

API tests:

- After an upload, `GET /api/images/{id}/region?x=10&y=20&width=100&height=50` returns 200, `image/webp` and a 100 × 50 picture.
- 400 with `The area is not inside the image.` for: a missing value, text, a decimal number, a negative `x`, width 0, `x + width` one over the image width, and numbers so large that a sum would overflow.
- 404 with `Image not found.` for an unknown and for a hidden image.
- No temporary file remains after a request.

- [x] **Step 2: Run the tests and see them fail**

Run: `go test ./internal/raster ./internal/api`
Expected: FAIL, `undefined: Window`

- [x] **Step 3: Implement**

Use GDAL step 6 of REQUIREMENTS section 6, with `EMPTY_DIR`. `Render` and `Region` must build the `-scale` options with the same code. Write the picture to a temporary folder of the system, not to `data/images`, and delete it after the response. When the user moves on, the browser cancels the request: stop GDAL (the request's context does this) and do not log it as an error.

- [x] **Step 4: Run the tests and see them pass**

Run: `go test ./...` and `go vet ./...`
Expected: `ok` for all packages

- [x] **Step 5: Commit**

```bash
git add internal
git commit -m "feat: cut an area of an image for zoom"
```

### Task 10: Zoom and pan on the image page

**Files:**
- Create: `web/src/view.ts`, `web/src/PictureViewer.tsx`
- Modify: `web/src/ImagePage.tsx`, `web/src/styles.css`, `README.md` (features and known limits)
- Test: `web/src/view.test.ts`, `web/src/PictureViewer.test.tsx`, `web/src/ImagePage.test.tsx`

**Interfaces:**
- Consumes: `GET /api/images/{id}/region` from Task 9, `ImageRecord`
- Produces:

```ts
export interface Size { width: number; height: number }
// scale: screen (CSS) pixels for one image pixel. x, y: the top left corner of the image in the frame.
export interface View { scale: number; x: number; y: number }
export interface Area { x: number; y: number; width: number; height: number }
export const MAX_SCALE = 8;
export const PREVIEW_SIDE = 2048; // same value as the server
export function fitView(image: Size, frame: Size): View;
export function zoomAt(view: View, factor: number, px: number, py: number, image: Size, frame: Size): View;
export function moveBy(view: View, dx: number, dy: number, image: Size, frame: Size): View;
export function visibleArea(view: View, image: Size, frame: Size): Area; // whole image pixels, inside the image
export function needsSharp(view: View, image: Size, pixelRatio: number): boolean;

export default function PictureViewer({ image }: { image: ImageRecord })
```

- [x] **Step 1: Write the failing tests for `view.ts`**

- `fitView`: a 4000 × 2000 image in a 1000 × 1000 frame has scale 0.25 and is in the middle (`x` 0, `y` 250). A 100 × 50 image keeps scale 1 and is in the middle.
- `zoomAt`: the image point under `px, py` stays there when the picture is larger than the frame. The scale stays between the fit scale and `MAX_SCALE`. Zooming out fully gives the same result as `fitView`.
- `moveBy`: no empty space appears between the picture and the edge of the frame on a side where the picture is larger than the frame. On a side where it is smaller, it stays in the middle.
- `visibleArea`: whole numbers, inside the image, at least 1 × 1, and it covers everything visible.
- `needsSharp`: false for an image of 2048 pixels or less at every scale. For a 10,980-pixel image: false at the fit scale of a 700-pixel frame, true at scale 1, and it uses `pixelRatio`.

- [x] **Step 2: Write the failing tests for the component**

- The mouse wheel up makes the picture larger, and the event's default action is prevented. The wheel down at the smallest zoom changes nothing.
- Dragging moves the picture. Releasing the button ends the move.
- `+`, `−` and `Fit` are buttons with the names `Zoom in`, `Zoom out` and `Fit`. `Fit` and a double-click on the picture show the whole image. Two fast clicks on `+` zoom in twice and do not reset.
- A 10,980-pixel image: 200 ms after the last movement, one request goes to `/api/images/{id}/region` with the visible area. Many wheel events cause one request. A new movement cancels a request that is still running. An answer that arrives late is not shown in the wrong place.
- A 480-pixel image: no region request at any zoom.
- The region request fails: shows `The sharp picture could not be loaded.`, and the buttons still work. The message disappears after the next success. A cancelled request shows no message.

- [x] **Step 3: Run the tests and see them fail**

Run in `web/`: `npm test`
Expected: FAIL, `view.ts` cannot be found

- [x] **Step 4: Implement**

Add no packages. Show `/preview` at the size of the whole image multiplied by the scale. Put the sharp picture on top, at the place of its own area, so that it stays correct while the user moves. Load it with `fetch` and an `AbortController`, and free each object URL. React adds wheel listeners as passive, so add this one with `addEventListener` and `{ passive: false }`. When the frame changes size, a picture at the fit scale stays fitted. When one image pixel is larger than one screen pixel, use `image-rendering: pixelated`, so that single pixels are clear and not blurred.

- [x] **Step 5: Run the tests and the build**

Run in `web/`: `npm test`, `npm run lint`, `npm run build`
Expected: all pass

- [x] **Step 6: Commit**

```bash
git add web README.md
git commit -m "feat: zoom and pan the whole image"
```
