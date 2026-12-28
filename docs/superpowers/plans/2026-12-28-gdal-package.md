# GDAL Package Implementation Plan

Status: **waits for the owner's approval.** The design is approved.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `internal/gdal` is the only package of the program that knows GDAL commands. All other code calls Go functions with types.

**Architecture:** First, a test records every GDAL command of today. Then the new package is built next to the old code, and `internal/raster` moves to it. The recording proves that the commands are the same.

**Tech Stack:** Go standard library. No new package.

**Spec:** [A separate package for GDAL: design](../specs/2026-12-28-gdal-package-design.md)

## Decision for the owner

| Decision | Proposal | Other choice |
| --- | --- | --- |
| The two `gdalwarp` commands that find the position open the upload without `-if GTiff`. The other commands for the upload have it, except `gdaltransform`, which has no such option. This is an open point of the code review (a missing second check, not a proven attack) | Add it as Task 5, in a commit of its own, after the move is proven. With the new package it is one word: `TIFFOnly: true` | Leave it out. Then no command changes at all |

## Global Constraints

- No visible change: the same addresses, answers, pictures and files in `data/`. `display.json` and `map.json` stay readable in both directions.
- The same commands as now: tool, options, values, environment settings and standard input. The order of different options may change, because GDAL does not use it. The order of a repeated option (`-b`, `-to`) must stay.
- `internal/gdal` imports no other package of this project. `internal/raster` imports `domain` and `gdal`.
- Only options that the program uses. No general "extra arguments" field.
- Every command: `GDAL_PAM_ENABLED=NO`. `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` only when `Input.Upload` is true.
- Only the exit code decides failure. A cancelled request returns the error of its context.
- Go 1.27.5 or later, `CGO_ENABLED=0`, no shell, arguments as a list.
- Existing test assertions are not weakened or deleted. A moved test keeps its assertions.
- Never open or change the owner's `data/` folder. Port 8080 belongs to the owner.
- If a step shows that the approach of this plan should change, stop, explain why, and wait for the owner's decision. A review finding is not a permission to change it.

## Review Focus

1. **A full disk while the position is searched:** still an error, never the saved answer `not_convertible`. (Task 3)
2. **A request that is cancelled during a command:** still the error of the context, not `ErrFailed` and not a time limit. (Tasks 2 and 3)
3. **GDAL is removed from the PATH while the server runs:** still an internal error (500), not "not a readable TIFF file". (Tasks 2 and 3)
4. **A point that GDAL cannot convert (`inf`, `nan` or no output):** still the reason `crosses_180`, not an error. (Tasks 2 and 3)
5. **Metadata that is not UTF-8:** the image still opens on the map. (Tasks 2 and 3)

## File Structure

| Path | Responsibility |
| --- | --- |
| `internal/gdal/client.go` | `Client`, `Command`, `Input`, `ErrTimeout`, `ErrFailed`, `Check`, the types for values |
| `internal/gdal/info.go` | `Info`, `ParseInfo`, `Client.Info` |
| `internal/gdal/translate.go`, `warp.go`, `transform.go`, `vrt.go` | One tool or format each |
| `internal/gdal/gdaltest/gdaltest.go` | GDAL for tests only |
| `internal/raster/commands_test.go`, `testdata/commands.golden` | The recording |
| `internal/raster/*.go` | Our rules: bands, brightness, zoom levels, reasons. No GDAL option text |
| `cmd/server/main.go` | Calls `gdal.Check()` |

---

### Task 1: Record the commands of today

**Files:** Modify `internal/raster/render.go` (only the hook). Create `internal/raster/commands_test.go`, `internal/raster/testdata/commands.golden`.

**Interfaces:**
- Produces: `Renderer.trace func(command)`, not exported, called in `runInput` before the start of a tool. `command{Tool string; Args, Env []string; Stdin string}`. `Env` has only the settings that we add. `nil` means no recording.

- [ ] **Step 1: Write `TestCommands`.** It calls the real functions with `trace` set, and compares the text of all commands with the golden file. The flag `-update` writes the file. One text block for each call:

| Case | File | Calls |
| --- | --- | --- |
| Picture bands, larger than 2048 | `multispectral_4band.tif` enlarged by the test to 5000 pixels wide | `Inspect`, `Render`, `PrepareMap`, `Region` (reduced and not reduced), `Tile` (from a level and from the base) |
| 8-bit colour, no stretch | A `Byte` copy made by the test | `Render`, `Region` |
| Colour table, larger than 2048 | `classMap` of `palette_test.go`, enlarged | `Render`, `PrepareMap`, `Region` |
| Control points | `controlPoints` of `place_test.go` | `PrepareMap`, `Tile` |
| At least 25% of the world wide | `located` of `place_test.go` | `PrepareMap` |
| No CRS | `scene_a_no_crs.tif` | `PrepareMap` |

The text of one command: the tool, then the options with their values, sorted by option name (repeated options keep their order), then the files, the environment settings and the standard input. Temporary folders become `<tmp>`, with a random part of a name as `*`. The number of values of each option is a table in the test; an option that is not in the table fails the test.

- [ ] **Step 2: Run it without the hook.** `go test ./internal/raster -run TestCommands`. Expected: it does not compile, `trace` is missing.
- [ ] **Step 3: Add the hook, and write the golden file with `-update`.** Read the file: each of the four tools is there, and each option that the code can build is there at least once. List both in the report.
- [ ] **Step 4: Run it 5 times without `-update`.** Expected: PASS each time. Change one option in `render.go`, see the test fail, and change it back.
- [ ] **Step 5: Keep the program of today.** `go build -o <scratchpad>/before.exe ./cmd/server`. Task 4 compares with it.
- [ ] **Step 6: All Go tests, vet, commit** `test: record the GDAL commands`

### Task 2: The package `internal/gdal`

**Files:** Create the files of `internal/gdal` in the table above, each with its `_test.go`, and `gdaltest`.

**Interfaces, produced:**

```go
// client.go
type Client struct {
	Timeout time.Duration // for each command
	Trace   func(Command) // called before each command; can be nil
}
type Command struct { Tool string; Args, Env []string; Stdin string }

var ErrTimeout = errors.New("GDAL took too long")
var ErrFailed = errors.New("GDAL reported a failure") // the tool ran, and its exit code is not 0

func Check() error // names the first tool that is not in the PATH

type Input struct {
	Path     string
	Upload   bool // a file from a user, or a VRT that reads one: do not read files next to it
	TIFFOnly bool // -if GTiff
}
type Format string     // WebP "WEBP", GTiff "GTiff", VRT "VRT", ENVI "ENVI"
type DataType string   // Byte "Byte", Float64 "Float64"; other values come from ParseInfo
type Resampling string // Nearest "near", Average "average"
type CRS string        // WebMercator "EPSG:3857"
type Size struct{ Width, Height int }
type Window struct{ X, Y, Width, Height int }
type Range struct{ Low, High float64 }

func (t DataType) Complex() bool  // the name starts with "C"
func (t DataType) Is8Bit() bool   // "Byte" or "UInt8"

// info.go
type Info struct {
	Size          Size
	Bands         []BandInfo
	WKT           string // empty without a CRS
	EPSG          *int
	GeoTransform  *[6]float64
	ControlPoints int    // how many
	ControlWKT    string // the CRS of the control points
}
type BandInfo struct { Description, ColorInterp string; Type DataType; NoData *string }
func ParseInfo(data []byte) (Info, error)
func (c Client) Info(ctx context.Context, in Input) (Info, error)

// translate.go
type Band struct { Number int; Mask bool } // Mask: "mask,N"
type TranslateOptions struct {
	Format       Format
	DataType     DataType // empty: as the source
	Bands        []Band   // empty: all
	Scale        []*Range // for each band of the result, to 0-255; nil: not changed
	ExpandRGB    bool     // the colour table becomes three bands
	Mask         *Band    // -mask, as an internal mask of the file
	Window       *Window
	Size         *Size
	Resampling   Resampling
	RemoveNoData bool     // -a_nodata none
	RGBA         bool     // -colorinterp red,green,blue,alpha
	Quality      int      // of WebP; 0: not set
	BandAfterBand bool    // -co INTERLEAVE=BSQ, for ENVI
}
func (c Client) Translate(ctx context.Context, in Input, dst string, o TranslateOptions) error

// warp.go
type WarpOptions struct {
	Format        Format
	To            CRS
	ControlPoints bool // -tps
	Extent        *[4]float64 // west, south, east, north
	Size          *Size
	Alpha         bool
	Resampling    Resampling
	Quality       int
	BestOnly      bool // ONLY_BEST=YES and ALLOW_BALLPARK=NO
}
func (c Client) Warp(ctx context.Context, in Input, dst string, o WarpOptions) error
func (c Client) WarpVRT(ctx context.Context, in Input, o WarpOptions) ([]byte, error) // sets Format itself

// transform.go
type Point struct{ X, Y float64 }
type TransformOptions struct { To CRS; ControlPoints bool }
var ErrNotConverted = errors.New("GDAL cannot convert these points")
func (c Client) Transform(ctx context.Context, in Input, points []Point, o TransformOptions) ([]Point, error)

// vrt.go
func SetVRTSource(file, source string) error    // every source; source is relative to the file
func CopyVRTPosition(from, to string) error     // SRS, GeoTransform and GCPList; cleans text that is not UTF-8

// gdaltest/gdaltest.go
func Run(t testing.TB, tool string, args ...string) []byte
func Info(t testing.TB, path string) gdal.Info
func Transform(t testing.TB, x, y float64, args ...string) (float64, float64) // gdaltransform to EPSG:3857
```

The code of `raster` is copied, not moved, so that the program works after this task. `Transform` returns `ErrNotConverted` for a missing, `nan` or `inf` value.

- [ ] **Step 1: Tests for the arguments,** with `Trace` and a cancelled context, so that no tool runs. One test for each field of `TranslateOptions`, `WarpOptions`, `TransformOptions` and `Input`, and one for the zero value. Run: they do not compile.
- [ ] **Step 2: Tests for the errors:** time limit of 1 ns → `ErrTimeout`; cancelled context → `context.Canceled`, and not `ErrFailed`; a text file → `ErrFailed`, with the text of GDAL; an empty PATH (`t.Setenv`) → none of the two, and `Check` names `gdalinfo`.
- [ ] **Step 3: Tests for the rest:** `ParseInfo` with the JSON texts of `raster/info_test.go`, also NoData `NaN`, no size and text that is not JSON; `Transform` with two points, and with a point that has no result; `SetVRTSource` with `&` in the path, and with a VRT without a source; `CopyVRTPosition` with metadata that is not UTF-8.
- [ ] **Step 4: Write the package.** Run `go test ./internal/gdal/...`. Expected: PASS.
- [ ] **Step 5: All Go tests, vet, commit** `feat: add a package for GDAL`

### Task 3: `raster` uses the package

**Files:** Modify all files of `internal/raster`, and `cmd/server/main.go`.

**Interfaces:**
- Consumes: Task 2. `Renderer{Timeout}` and its five functions keep their signatures, so `service` and `api` do not change.
- Produces: `func (r Renderer) gdal() gdal.Client`; `func describe(gdal.Info) domain.Info` in place of the main part of `raster.ParseInfo`; `func domainError(err error) error`, which adds `domain.ErrTimeout` to `gdal.ErrTimeout` and keeps other errors. `raster.ParseInfo` stays until Task 4, as `gdal.ParseInfo` and `describe`, because tests use it.

- [ ] **Step 1: Point `TestCommands` to `Client.Trace`.** Do not change the golden file, in this task or in Task 4.
- [ ] **Step 2: Change `info.go` and `Inspect`.** `gdal.ErrFailed` becomes `domain.ErrNotTIFF`. A complex type stays `domain.ErrComplex`.
- [ ] **Step 3: Change `Render`, `Region` and `Tile`.** Only the first command of `Render` turns `gdal.ErrFailed` into `domain.ErrUnreadable`, as now.
- [ ] **Step 4: Change `place.go`.** `not_convertible` and `approximate` come only from `gdal.ErrFailed`. `gdal.ErrNotConverted` gives `crosses_180`. A warped VRT without a geotransform stays an error.
- [ ] **Step 5: Remove the old code** (the helper `transform` in `tile_test.go` uses it, and changes to `gdaltest.Transform`)**:** `run`, `runInput`, `markExit`, `isExit`, `expandArgs`, `bandArgs`, `scaleArgs`, `formatFloat`, `vrtParts`, `setSource`, and the old hook. `main.go` calls `gdal.Check()` and shows the same message: `GDAL was not found. Install GDAL and add its tools to the PATH.`
- [ ] **Step 6: Check.** `go test -count=1 ./...` and `go vet ./...`. Expected: PASS, and `git diff --exit-code <Task 1> -- internal/raster/testdata/commands.golden` prints nothing.
- [ ] **Step 7: Commit** `refactor: run GDAL only through its package`

### Task 4: The limit, the documents and the proof

**Files:** Create `internal/gdal/only_here_test.go`. Modify the tests in `internal/raster` and `internal/api` that run GDAL, `REQUIREMENTS.md` section 6, `README.md` if it names the packages, the status of the design.

- [ ] **Step 1: Write `TestOnlyHere`.** It reads the imports of every `.go` file of the project, and fails for each file outside `internal/gdal` that imports `os/exec`. Run it. Expected: FAIL, with the test files of `raster` and `api`.
- [ ] **Step 2: Use `gdaltest` in these tests,** and remove `raster.ParseInfo`. No assertion changes. Run it. Expected: PASS.
- [ ] **Step 3: Compare the files.** Start `before.exe` and the new program, one after the other, on port 8099, each with its own empty data folder. For the 6 files of `testdata/`: upload, `/map`, one region, and two tiles where the image is placed. Expected: the preview, thumbnail, region and tiles, `display.json` and the files of `map/` are the same, byte for byte. Put the list in the report.
- [ ] **Step 4: Old data.** Start the new program with the folder that `before.exe` made. Expected: the same `/map` answers and tiles.
- [ ] **Step 5: Documents.** Section 6: the row "Structure" names `gdal`, and a short text says that only this package builds commands. The commands in section 6 stay.
- [ ] **Step 6: All Go tests, vet, commit** `test: keep GDAL in its package`

### Task 5: Open the upload only as GeoTIFF (only if the owner agrees)

**Files:** Modify `internal/raster/place.go`, `internal/raster/testdata/commands.golden`, `REQUIREMENTS.md` section 6.

- [ ] **Step 1: Change the golden file by hand:** `-if GTiff` in the two `gdalwarp` commands that read the upload and write to `/vsistdout/`. Run `TestCommands`. Expected: FAIL.
- [ ] **Step 2: Set `TIFFOnly: true` for these two calls.** Run all Go tests. Expected: PASS. The commands of the tiles read a VRT, so they do not change.
- [ ] **Step 3: Repeat step 3 of Task 4** for the files of `map/`. Expected: no difference.
- [ ] **Step 4: Commit** `fix: open an upload only as GeoTIFF when it is placed on the map`
