# Map tiles task 1 report: read the position, and calculate tiles

## Step 1: Write the failing tests

What I did: wrote `TestParseInfoPosition` (every row of the table in the brief, plus the two real files), `TestTileBounds` and `TestZoomRange`. The row "local CRS" runs twice, once with `ENGCRS[` and once with `LOCAL_CS[`.

Files changed:
- New: `internal/raster/mercator_test.go`
- Changed: `internal/raster/info_test.go`. The expected values in the existing `TestParseInfo` now also have `Source` or `Reason`.

Inconsistencies or choices: the first version of my inline JSON had one backslash too many. I corrected it before the run below.

## Step 2: Run the tests and see them fail

Command: `go test -gcflags=-e ./internal/raster/ -run 'Position|TileBounds|ZoomRange'` (`-gcflags=-e` shows all errors, not only the first ten)

```
internal\raster\info_test.go:51:4: unknown field Source in struct literal of type Info
internal\raster\info_test.go:51:15: undefined: SourceGeotransform
internal\raster\info_test.go:57:4: unknown field Reason in struct literal of type Info
...
internal\raster\mercator_test.go:6:12: undefined: worldHalf
internal\raster\mercator_test.go:16:13: undefined: TileBounds
internal\raster\mercator_test.go:30:35: undefined: worldHalf
internal\raster\mercator_test.go:35:16: undefined: zoomRange
FAIL	geotiff-viewer/internal/raster [build failed]
```

Why this is expected: the constants, the new fields and the tile functions do not exist.

Inconsistencies or choices: None.

## Step 3: Implement

What I did:
- `internal/raster/mercator.go` (new): `worldHalf`, `pixelWidth`, `TileBounds`, `zoomRange`. I added the constant `tileSize = 512`.
- `internal/raster/info.go`: the `Source` and `Reason` constants and fields. `ParseInfo` also reads `gcps`, and decides the position in the order of the table in the design, "Which images can be placed".

Choices:
- The table does not name this case: a CRS with control points that have no CRS of their own, and no geotransform. It gives `no_position`.
- When the main CRS is local and the control points have a CRS that is not local, the image is placed by the control points. This follows the order of the table.
- The EPSG code is added only to the main CRS. `stac.proj:epsg` belongs to that CRS. The name of the control point CRS has no code.

## Step 4: Run the tests and see them pass

Command: `go test ./internal/raster/ -run 'Position|TileBounds|ZoomRange'`, then `go test ./internal/raster/`

```
ok  	geotiff-viewer/internal/raster	2.187s
ok  	geotiff-viewer/internal/raster	35.544s
```

`gofmt -l` listed `internal/raster/info.go` after this run (spacing of one struct field). I ran `gofmt -w` on it. Then, at the same time:

Command: `go test -count=1 ./...`

```
?   	geotiff-viewer/cmd/server	[no test files]
ok  	geotiff-viewer/internal/api	11.344s
ok  	geotiff-viewer/internal/raster	42.919s
ok  	geotiff-viewer/internal/store	2.605s
```

Command: `go vet ./...` passed. `gofmt -l internal cmd` printed nothing.

### Check of the inline JSON against real GDAL output

The tests for control points and local CRS use JSON that I wrote. I made two temporary files with `gdal_translate` (GDAL 3.13.4) in a folder outside the project: `scene_a_no_crs.tif` with 4 control points in EPSG:4326, and with a `LOCAL_CS` CRS. A temporary test (removed after the run) gave:

```
gcp.json   control_points  WGS 84
local.json  local_crs Site grid
```

## Step 5: Commit

Command: `git add internal/raster docs/reports/map-tiles-task-1-report.md`, then `git commit` with the message "feat: read the position of an image, also from control points".

## Self-review

- The names match the "Produces" block of the brief.
- `ParseInfo` still runs no command. `PixelSize` is as before.
- `info.CRS` is now also set for a file with control points only. The upload stores it, so such a new upload shows a CRS where it showed none before. This follows the brief.
- The values of `TileBounds` for zoom 0 and 1 are exact, so the test compares them without a tolerance.

## Open points

- `Source` and `Reason` are not stored in the database. The later tasks read them again with `gdalinfo`.
- The `Reason` constants `not_convertible`, `outside_map` and `crosses_180` are not used yet. Task 2 uses them.

## Fixes after the review

The review found four points.

1. `zoomRange` could return negative zooms. For 36 x 18 pixels of the whole world it gave (-1, -1). Now `max` is at least 0. This rule comes before the rule "`min` is not larger than `max`".
2. With `Source` = `control_points`, `Info.CRS` gave the name of the main CRS when there was one (for example a local CRS). Now it is always the CRS of the control points. I changed the comment of the field. This also applies to a file with a normal main CRS, control points and no geotransform.
3. New test row: a normal main CRS, no geotransform, control points without a CRS gives `no_position`.
4. New test cases in `TestZoomRange`: a wide extent and a tall extent.

Failing run, with the new tests and the old code. Command: `go test -count=1 ./internal/raster/ -run "ParseInfo|TileBounds|ZoomRange"`

```
--- FAIL: TestParseInfoPosition (0.22s)
    --- FAIL: TestParseInfoPosition/local_CRS_ENGCRS_and_control_points (0.00s)
        info_test.go:123: ParseInfo() source "control_points", reason "", CRS "Site grid", want "control_points", "", "WGS 84"
    --- FAIL: TestParseInfoPosition/local_CRS_LOCAL_CS_and_control_points (0.00s)
        info_test.go:123: ParseInfo() source "control_points", reason "", CRS "Site grid", want "control_points", "", "WGS 84"
--- FAIL: TestZoomRange (0.00s)
    --- FAIL: TestZoomRange/36_x_18_pixels_of_the_whole_world (0.00s)
        mercator_test.go:40: zoomRange() = -1, -1, want 0, 0
FAIL
```

The tests for points 3 and 4 passed at once. The code already did this correctly; they now protect it.

Passing run, same command:

```
ok  	geotiff-viewer/internal/raster	2.266s
```

`go test -count=1 ./...` passed (`api`, `raster`, `store`). `go vet ./...` passed. `gofmt -l internal cmd` printed nothing (after `gofmt -w` on the field spacing in `info.go`).
