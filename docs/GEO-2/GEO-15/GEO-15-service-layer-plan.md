# Service Layer Implementation Plan

Status: **approved by the owner**, 28 December 2026.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The application rules work without HTTP, SQLite or GDAL, and every dependency points to the rules.

**Architecture:** A new package `domain` has the types, errors and pure calculations. A new package `service` has the use cases (upload, list, read, hide, area, map, tile) and two small interfaces. `store` and `raster` implement those interfaces, `api` only translates HTTP, and `cmd/server` connects the parts.

**Tech Stack:** Go standard library, and the packages already in `go.mod`. No new package, no ORM, no GDAL library.

**Spec:** There is no separate design. This plan follows the review of 28 December 2026. [REQUIREMENTS.md](../../../REQUIREMENTS.md) sections 6 and 7 stay valid and are not changed in meaning.

```
cmd/server ──> api ──> service ──> domain
     ├───────> store ───────────────> domain
     └───────> raster ──────────────> domain
```

## Decisions for the owner

| Decision | Proposal | Other choice |
| --- | --- | --- |
| Where the types of an image live | A new package `domain`, which imports nothing of this project | Keep them in `raster`. Fewer moved files, but `service` then depends on the GDAL package |
| How far to split `raster` | Move only the pure calculations. The GDAL steps stay together | Also split decisions from commands in `Render` and `PrepareMap`. More change, more risk, no new behaviour |
| When | After the map tiles are merged, and before part 2 (the map page) | After part 2. Then `GET /api/config` must be moved too |

## Global Constraints

- No visible change: every address, status, header, message and JSON field stays exactly the same.
- No change to `data/`: the database table, `display.json` and `map.json` stay readable, in both directions.
- Go 1.27.5 or later. Every command must work with `CGO_ENABLED=0`.
- The record is saved last. After any failure of an upload, its folder is deleted.
- At most 8 tile commands at the same time, or the number of processors if that is lower. One preparation at a time for each image.
- An upload is never held in memory as a whole.
- Existing test assertions are not weakened or deleted. A moved test keeps its assertions.

## Review Focus

1. **An existing `data/` folder with prepared maps:** old `map.json` files give the same answer after the change. (Task 1)
2. **A database error at the last step of an upload:** the folder is deleted, and the list has no entry. (Task 2)
3. **A time limit during the first map preparation:** the request gets 500, and the next request tries again. (Task 3)
4. **An unknown image together with a bad tile number or area:** still 404 `Image not found.`, not 400. (Task 4)
5. **The browser cancels while it waits for a tile:** no answer, no log line, and no place in the job limit is lost. (Task 3)

## File Structure

| Path | Responsibility |
| --- | --- |
| `internal/domain/image.go` (new) | `Image`, `Info`, `Band`, `Selection`, `Window`, `Placement`, the source and reason values, and all shared errors |
| `internal/domain/bands.go`, `stretch.go`, `mercator.go` (moved from `raster`) | Pure calculations |
| `internal/service/service.go` (new) | `Service`, its interfaces and settings, list, read, hide, pictures |
| `internal/service/upload.go` (new) | The upload steps and the clean-up |
| `internal/service/maps.go` (new) | Areas, map position, tiles, the lock and the job limit |
| `internal/raster/*` (change) | Runs GDAL. Uses the types of `domain` |
| `internal/store/store.go` (change) | SQLite. Uses `domain.Image` |
| `internal/api/*` (change) | Routes, reading requests, JSON types, status codes and messages |
| `cmd/server/main.go` (change) | Builds the service and gives it to the API |

---

### Task 1: The domain package

**Files:**
- Create: `internal/domain/image.go`
- Move: `internal/raster/{bands,stretch,mercator}.go` and their tests to `internal/domain/`
- Modify: `internal/raster/*.go`, `internal/store/store.go`, `internal/api/*.go`
- Test: `internal/raster/place_test.go`, `internal/api/api_test.go`

**Interfaces:**
- Produces, in `domain`: the present types with the same fields, **without JSON tags**: `Image`, `Info`, `Band`, `Selection`, `Window`, `Placement`. The `Source…` and `Reason…` constants.
- `ErrNotFound`, `ErrNotTIFF`, `ErrComplex`, `ErrUnreadable`, `ErrTimeout`, with their present texts.
- `SelectBands`, `FitSize`, `Percentiles`, `TileBounds` as they are. Exported because `raster` needs them: `WorldHalf`, `TileSize`, `PixelWidth(z int) float64`, `ZoomRange(extent [4]float64, resolution float64) (min, max int)`.
- In `domain/image.go`: `PreviewFile = "preview.webp"` and `ThumbnailFile = "thumbnail.webp"`, used by `raster` and later by `service`.

- [x] **Step 1: Write two tests that fix the present formats.** They pass before the change and must still pass after it.
  - `TestMapFileFormat` in `raster`: write a `map/map.json` by hand with the literal text below. `PrepareMap` with `Renderer{Timeout: time.Nanosecond}` returns all ten values without running a command.

```json
{"placed":true,"crs":"WGS 84","source":"geotransform","approximate":true,"extent":[1,2,3,4],"min_zoom":5,"max_zoom":6,"resolution":7.5,"levels":2}
```

  - `TestImageJSON` in `api`: the keys of `GET /api/images/{id}` are exactly `band_count, band_names, bands_assumed, crs, data_type, file_size, height, id, nodata, original_name, pixel_size, uploaded_at, width`.
- [x] **Step 2: Run them.** `go test ./internal/raster -run TestMapFileFormat` and `go test ./internal/api -run TestImageJSON`. Expected: PASS.
- [x] **Step 3: Move the types, errors and calculations.** The JSON tags move to private types with the same fields in the same order, so that a plain Go conversion works: `mapRecord` in `raster/place.go` and `imageAnswer` in `api/api.go`. A list with no images stays `[]`, not `null`.
- [x] **Step 4: Check the direction.** `go list -f '{{join .Imports "\n"}}' ./internal/domain` shows no `geotiff-viewer/` line, and no `net/http`, `os/exec` or `database/sql`.
- [x] **Step 5: Run everything.** `go vet ./...` and `go test ./...`. Expected: PASS.
- [x] **Step 6: Commit.** `refactor: move the image types and calculations to a domain package`

### Task 2: The service, with upload, list, read and hide

**Files:**
- Create: `internal/service/service.go`, `internal/service/upload.go`
- Test: `internal/service/service_test.go`

**Interfaces:**
- Consumes: `domain` from Task 1.
- Produces:

```go
// Records keeps the image records. *store.Store implements it.
type Records interface {
	Insert(ctx context.Context, img domain.Image) error
	List(ctx context.Context) ([]domain.Image, error)
	Get(ctx context.Context, id string) (domain.Image, error)
	Hide(ctx context.Context, id string) error
}

// Renderer reads images and makes pictures. raster.Renderer implements it.
type Renderer interface {
	Inspect(ctx context.Context, src string) (domain.Info, error)
	Render(ctx context.Context, src string, info domain.Info, dir string) (domain.Selection, error)
	Region(ctx context.Context, src, dir string, win domain.Window, dst string) error
	PrepareMap(ctx context.Context, src, dir string) (domain.Placement, error)
	Tile(ctx context.Context, dir string, p domain.Placement, z, x, y int, dst string) error
}

type Config struct {
	DataDir      string
	MaxFileBytes int64
}

var ErrTooLarge = errors.New("the file is over the limit")

func New(records Records, renderer Renderer, cfg Config) *Service
func (s *Service) Upload(ctx context.Context, name string, src io.Reader) (domain.Image, error)
func (s *Service) List(ctx context.Context) ([]domain.Image, error)
func (s *Service) Get(ctx context.Context, id string) (domain.Image, error)
func (s *Service) Hide(ctx context.Context, id string) error
func (s *Service) Preview(img domain.Image) (*os.File, error)   // the caller closes it
func (s *Service) Thumbnail(img domain.Image) (*os.File, error) // the caller closes it
```

- [x] **Step 1: Write the failing tests** with a `fakeRecords` and a `fakeRenderer` in the test file. Each fake can return a chosen error. The fake `Render` writes the two picture files.
  - `TestUpload`: the record has the given name, the size of the source, and the values of `Inspect` and `Render`. `original.tif` has the same bytes as the source. The time is UTC in whole microseconds.
  - `TestUploadFailureLeavesNothing`: a table with a failing source, a source of `MaxFileBytes`+1 bytes (`ErrTooLarge`), a failing `Inspect`, a failing `Render` and a failing `Insert`. Each time the error is returned (`errors.Is`), `images/` is empty and `Insert` saved nothing.
  - `TestUploadExactLimit`: exactly `MaxFileBytes` bytes are accepted.
- [x] **Step 2: Run them.** `go test ./internal/service`. Expected: FAIL, because `New` is not defined.
- [x] **Step 3: Implement.** Move the body of `saveImage`, `writeFile`, `bandNames` and `imageDir` from `api`. `filePart` and `errNoFile` stay in `api`, because they are about HTTP. The old code in `api` stays until Task 4.
- [x] **Step 4: Run them again.** Expected: PASS.
- [x] **Step 5: Commit.** `feat: add a service with the upload steps`

### Task 3: Areas, map and tiles in the service

**Files:**
- Create: `internal/service/maps.go`
- Test: `internal/service/maps_test.go`

**Interfaces:**
- Consumes: `Service` and `Renderer` from Task 2.
- Produces:

```go
var (
	ErrOutsideImage = errors.New("the area is not inside the image")
	ErrInvalidTile  = errors.New("the tile is not in the grid or the zoom range") // 400
	ErrNoTile       = errors.New("the tile does not touch the image")             // 404, also for an image that is not placed
)

func (s *Service) Region(ctx context.Context, img domain.Image, win domain.Window) ([]byte, error)
func (s *Service) Map(ctx context.Context, img domain.Image) (domain.Placement, error)
func (s *Service) Tile(ctx context.Context, img domain.Image, z, x, y int) ([]byte, error)
```

They take the `domain.Image` of `Get`, so that the API looks up the image first and only once.

- [x] **Step 1: Write the failing tests**, with the fakes of Task 2.
  - `TestRegionOutside`: the cases of `TestRegionOutsideTheImage` in `api` that have four whole numbers give `ErrOutsideImage`, and the renderer is not called.
  - `TestTileErrors`: not placed → `ErrNoTile`. Zoom outside the range, a negative number, or `x` = 2^z → `ErrInvalidTile`. A tile beside the extent → `ErrNoTile`.
  - `TestMapTimeoutIsTriedAgain`: the first `PrepareMap` returns `domain.ErrTimeout`, the second succeeds. `Map` returns `ErrTimeout`, then the placement.
  - `TestMapOneAtATime`: 10 calls at once for one image never run two `PrepareMap` calls together. Calls for two images can.
  - Move `TestTileLimit`, `TestMapWaitCancelled` and `TestOverlap` from `api`. The fake renderer replaces the failing `gdalwarp`.
- [x] **Step 2: Run them.** `go test ./internal/service`. Expected: FAIL, because `Region`, `Map` and `Tile` are not defined.
- [x] **Step 3: Implement.** Move `prepare`, `lock`, `makeTile`, `take`, `overlap`, `maxJobs` and the temporary folder of `region` from `api`. Temporary files stay in the temporary folder of the system.
- [x] **Step 4: Run them again, also with many repeats.** `go test -count=5 ./internal/service`. Expected: PASS. (`go test -race` needs cgo, so it cannot run here.)
- [x] **Step 5: Commit.** `feat: move areas, map and tiles to the service`

### Task 4: Connect the API, and remove the old code

**Files:**
- Modify: `internal/api/{api,upload,region,tiles}.go`, `cmd/server/main.go`
- Test: `internal/api/{api,region,tiles,sentinel}_test.go`
- Modify: `REQUIREMENTS.md` (section 6)

**Interfaces:**
- Consumes: the `Service` of Tasks 2 and 3.
- Produces: `func New(svc *service.Service, maxFileBytes int64) http.Handler`. The number limits the request body and is used in the "too large" message.

- [x] **Step 1: Change only the test helpers.** `newApp` and `TestRegionFailures` build the handler with `New(service.New(st, renderer, cfg), cfg.MaxFileBytes)`. No assertion changes.
- [x] **Step 2: Add `TestUnknownImageFirst`:** for an unknown id, `/tiles/a/b/c` and `/region?x=-1` give 404 `Image not found.`
- [x] **Step 3: Run them.** `go test ./internal/api`. Expected: FAIL to build, because `New` has other parameters.
- [x] **Step 4: Implement.** Each handler looks up the image with `Get`, reads its values, calls the service, and writes the answer. One function translates all errors to a status and message, with the present texts. A cancelled request writes nothing and logs nothing where it does so now. Pictures and areas are still sent with `http.ServeContent`.
- [x] **Step 5: Check the direction.** `go list -f '{{join .Imports "\n"}}' ./internal/api ./internal/service` shows neither `internal/store` nor `internal/raster`. Test files may import them.
- [x] **Step 6: Add one row to the design table in REQUIREMENTS section 6:** `Structure | domain, service, api, store, raster | The rules can be tested without HTTP, SQLite or GDAL`.
- [x] **Step 7: Run everything.** `gofmt -l .` prints nothing. `go vet ./...` and `go test ./...` pass.
- [x] **Step 8: Check with the real program.** Start it with a **new, empty** data folder: `go run ./cmd/server -addr 127.0.0.1:8090 -data <temporary folder>`. Upload `multispectral_4band.tif`. The list, the modal, zoom, `/map` and one tile work. Then delete the image from the list.
- [x] **Step 9: Commit.** `refactor: let the API use the service`

## Not in this plan

- An ORM, a GDAL library, PostgreSQL or object storage. The interfaces make a later change smaller.
- Changes in `web/`.
- A change to how GDAL is run.
