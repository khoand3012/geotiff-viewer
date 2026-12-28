# Map tiles task 2 report: prepare an image for the map

## Step 1: Write the failing tests

What I did: wrote `TestPrepareMapPlaced`, `TestPrepareMapNotPlaced` (every row of the table in the brief) and `TestPrepareMapFolder`, with the helper `place`.

Files changed:
- New: `internal/raster/place_test.go`

Choices:
- Extra test cases: a colour table in `TestPrepareMapFolder` (it takes another code path), and a command that fails after the level files are made.
- The placed tests also check the size of each level, and that `base.vrt` has the position of the original.

## Step 2: Run the tests and see them fail

Command: `go test ./internal/raster/ -run PrepareMap`

```
internal\raster\place_test.go:22:39: undefined: Placement
internal\raster\place_test.go:27:25: testRenderer.PrepareMap undefined (type Renderer has no field or method PrepareMap)
...
FAIL	geotiff-viewer/internal/raster [build failed]
```

Why this is expected: `Placement` and `PrepareMap` do not exist.

## Step 3 and 4: Implement the position checks and the VRT files

What I did:
- `internal/raster/place.go` (new): `Placement`, `PrepareMap`, the position checks and the VRT files.
- `internal/raster/render.go`: new method `runInput` passes standard input to a tool; `run` calls it. `expandArgs` now takes the format (`GTiff` or `VRT`).
- `internal/raster/region.go`: the new argument of `expandArgs`.

### First run after the implementation: two failures

```
--- FAIL: TestPrepareMapNotPlaced/degrees_across_180
    place_test.go:218: PrepareMap() = {Placed:true ... Resolution:70327.04210910165 ...}, want {Placed:false Reason:crosses_180 ...}
--- FAIL: TestPrepareMapFolder/colour_table
    place_test.go:279: files in map = [base.vrt expanded-0.vrt level-0.vrt map.json], want [base.vrt expanded-0.vrt expanded-1.vrt level-0.vrt level-1.vrt map.json]
```

1. The colour table failure was a mistake in my test. A 3000-pixel image has no level 1, because 1500 is not over 2048. The test now uses 6000 x 3000.
2. The `179 -10 181 -12` failure was a real gap in point 4 of Step 3 of the brief. I measured it with `gdaltransform`. The image centre is exactly on the 180 degree line:

```
199 200  ->  20036951.7  -1232106.8
200 200  ->  20037508.3  -1232106.8
201 200  -> -20036951.7  -1232106.8
```

The centre and the point to its right are then at the two edges of the map. Their distance is almost the whole world, so the check passed by mistake. Fix: the horizontal distance is now measured the short way around the world (`math.Remainder`). The value in the brief is correct and the test is unchanged.

## Step 5: Run the tests and see them pass

Command: `go test -count=1 ./internal/raster/ -run PrepareMap`

```
ok  	geotiff-viewer/internal/raster	9.969s
```

Command: `go test -count=1 ./...`

```
?   	geotiff-viewer/cmd/server	[no test files]
ok  	geotiff-viewer/internal/api	6.962s
ok  	geotiff-viewer/internal/raster	34.278s
ok  	geotiff-viewer/internal/store	1.067s
```

`go vet ./...` passed. `gofmt -l internal cmd` printed nothing. The NAD27 test ran and was not skipped on this computer.

### Check with a relative data folder

The server uses relative paths. A temporary test (removed after the run) gave `PrepareMap` a relative `src` and `dir`, for an RGB file and a colour table file. Both were placed, `gdalinfo -checksum` read each VRT, and each source was relative.

## Step 6: Commit

`git add internal/raster docs/reports/map-tiles-task-2-report.md`, message "feat: prepare an image for the map".

## Self-review

- The names match the "Produces" block of the brief: `Placement`, `PrepareMap`, the folder `map` with `map.json`, `level-K.vrt`, `base.vrt`, and `expanded-K.vrt` for a colour table.
- An image that is not placed has only `map.json`, with `placed` and `reason`. The number fields are also in the JSON, with 0.
- Every failure removes the temporary folder.
- The original file, `preview.webp`, `thumbnail.webp` and `display.json` are only read.

## Open points

- Two calls at the same time for one new image: the second rename fails with an error. Task 4 adds the lock.
- A server that is stopped during the preparation can leave a `map-*` folder. It does no harm, and the next request prepares the image again.
- A whole-world image that is only 1 or 2 pixels wide can get `crosses_180`, because one pixel is half of the world or more.
- A world image with longitudes from 0 to 360 that reaches the poles gets `crosses_180`. This follows the spec.

## Fixes after the review

The review found four points.

1. A world image with longitudes from 0 to 360 that reaches the poles was placed wrongly: GDAL gave an extent of half of the world, with pixels that were too large. This was a mistake of the plan. The new rule of the spec: check when the extent is at least 25% of the world wide (before: 99%), and answer `crosses_180` when the resolution is more than 4 times the real pixel (before: 2). New test rows, all made from `scene_a_no_crs.tif` in EPSG:4326: `0 90 360 -90` gives `crosses_180`; `0 80 360 -80`, `-180 90 180 0`, `-90 89 90 60` and `-75 84 -10 59` are placed.
2. New test "cancelled during the work": the context is cancelled from the moment the temporary folder exists. It checks for `context.Canceled` and that `dir` has no new entry, so no `map.json` with a reason was saved.
3. New test row for `not_convertible`: the CRS of the Moon (`IAU_2015:30100`). `gdalwarp` cannot convert it to a map of the Earth.
4. The long comment line in `render.go` is now wrapped.

Failing run, with the new tests and the old code. Command: `go test -count=1 ./internal/raster/ -run PrepareMap`

```
--- FAIL: TestPrepareMapNotPlaced
    --- FAIL: TestPrepareMapNotPlaced/the_world_from_0_to_360
        place_test.go:232: PrepareMap() = {Placed:true ... Resolution:842083.7305391554 ...}, want {Placed:false Reason:crosses_180 ...}
FAIL
```

The tests for points 2 and 3 passed at once, because the code already did this correctly. To check that the test for point 2 can fail, I changed `if isExit(err)` to `if err != nil` for one run:

```
--- FAIL: TestPrepareMapFolder/cancelled_during_the_work
    place_test.go:371: PrepareMap() = {Placed:false Reason:not_convertible ...}, <nil>, want context.Canceled
    place_test.go:375: files in dir = [display.json map preview.webp thumbnail.webp], want [display.json preview.webp thumbnail.webp]
```

I then removed this change.

Passing run, same command:

```
ok  	geotiff-viewer/internal/raster	14.754s
```

`go test -count=1 ./...` passed (`api`, `raster`, `store`). `go vet ./...` passed. `gofmt -l internal cmd` printed nothing.
