# Task 9 report: cut an area from the original file

## Step 1: Write the failing tests

What I did: wrote the raster and API tests from the brief. I also added tests for these cases: a cancelled request, a missing `display.json`, the GDAL time limit, a file where no band is stretched, and no logging after a cancel.

Files changed:
- New: `internal/raster/region_test.go`, `internal/api/region_test.go`
- Changed existing tests that list the exact files of an image folder, to add `display.json`: `render` helper in `internal/raster/render_test.go`, and `TestUploadNameIsNotAPath` in `internal/api/api_test.go`

Command: `gofmt -l internal` printed nothing.

Inconsistencies or choices: None.

## Step 2: Run the tests and see them fail

Command: `go test ./internal/raster ./internal/api`

```
internal\raster\region_test.go:14:48: undefined: Window
internal\raster\region_test.go:18:25: testRenderer.Region undefined (type Renderer has no field or method Region)
...
FAIL	geotiff-viewer/internal/raster [build failed]
--- FAIL: TestUploadNameIsNotAPath (0.56s)
    api_test.go:304: files = [... /original.tif ... /preview.webp ... /thumbnail.webp], want [... /display.json ...]
--- FAIL: TestRegion (0.83s)
    region_test.go:66: region = 404 "application/json" {"error":"Not found."}
        , want 200 image/webp
--- FAIL: TestRegionOutsideTheImage (0.83s)
    --- FAIL: TestRegionOutsideTheImage/no_values (0.00s)
        region_test.go:121: status = 404, want 400; body: {"error":"Not found."}
...
```

Why this is expected: `Window` and `Region` do not exist, the route does not exist (404 "Not found."), and `Render` does not write `display.json` yet.

Inconsistencies or choices: None.

## Step 3: Implement

What I did:
- `internal/raster/region.go` (new): `Window` and `Region`. It reads `display.json`, then runs one `gdal_translate` command (REQUIREMENTS section 6, step 6) with `EMPTY_DIR`.
- `internal/raster/render.go`: `Render` writes `display.json` after both pictures. `stretch` now returns the values, not the options. `Render` and `Region` both build the `-scale` options with `scaleArgs`.
- `internal/api/region.go` (new): the handler. It checks the area against the size in the stored record before any GDAL command. It makes the picture in a temporary folder of the system and removes the folder after the response.
- `internal/api/api.go`: the new route. `find` now writes and logs nothing when the request was cancelled.

Commands and results, in order:

1. `go test ./internal/raster ./internal/api` with the code above, before the change to `find`:

```
--- FAIL: TestRegion (1.36s)
    --- FAIL: TestRegion/part_of_the_image (0.25s)
        region_test.go:96: pixel (50,30) = [0 10 0], preview [0 9 0 255]
--- FAIL: TestRegionFailures (0.51s)
    --- FAIL: TestRegionFailures/cancelled_before_the_start (0.00s)
        region_test.go:156: log = "2026/12/25 14:55:25 api: get image: context canceled\n", want nothing
```

The second failure was expected and led to the change in `find`. The first was a mistake in my test: WebP leaves out the alpha band when the whole area is opaque. I changed the test to compare red, green and blue at opaque points.

2. Next run:

```
--- FAIL: TestRegion/part_of_the_image (1.23s)
    region_test.go:98: pixel (150,30) = [50 98 41], preview [35 88 29 255]
```

I compared this with a lossless cut of the same area with the same scale values:

```
(50 30) lossless: 16 2 0      | region: 0 10 0      | preview: 0 9 0 255
(150 30) lossless: 33 96 39   | region: 50 98 41    | preview: 35 88 29 255
(100 60) lossless: 230 192 148 | region: 241 188 149 | preview: 236 182 148 255
(150 90) lossless: 25 82 41   | region: 31 81 21    | preview: 36 84 27 255
```

The differences are WebP loss in single pixels, not a shift or a wrong brightness. The brief gives no allowed difference. I changed my test to compare the average of a 9 x 9 block at each point, with a limit of 10 (before: single pixels, limit 12). The test for the whole image still requires identical pixels.

Choices:
- On the GDAL time limit, the route answers with the same message as an upload: "The image took too long to process." The brief names no message.
- Any other GDAL failure gives the general 500 message.
- The response has no `Last-Modified` header, because the file is new for each request.

## Step 4: Run the tests and see them pass

Command: `go vet ./... && go test -count=1 ./...` (`gofmt -l internal cmd` printed nothing)

```
?   	geotiff-viewer/cmd/server	[no test files]
ok  	geotiff-viewer/internal/api	5.491s
ok  	geotiff-viewer/internal/raster	15.966s
ok  	geotiff-viewer/internal/store	1.403s
```

`go test -count=5 -run Region ./internal/...` also passed. `CGO_ENABLED=0 go build ./...` passed.

### Measurement on the real file

Server built from this code, started on `127.0.0.1:8097` with `-data` in a temporary folder, and stopped by its process id. File: `S2A_51PTS_20240416_0_L2A_TCI.tif` (333,811,619 bytes, 10980 x 10980, 8-bit). Upload: 201 in 3.14 s. `display.json`: `{"bands":[1,2,3],"scale":[null,null,null]}`.

Times are from `curl`, three runs each:

| Area (x, y) | Size asked | Result | Times |
| --- | --- | --- | --- |
| 0, 0 | 5000 x 3000 | 2048 x 1229 | 0.59, 0.59, 0.59 s |
| 3000, 4000 | 5000 x 3000 | 2048 x 1229 | 0.57, 0.58, 0.57 s |
| 5980, 7980 | 5000 x 3000 | 2048 x 1229 | 0.54, 0.54, 0.54 s |
| 0, 0 | 1400 x 900 | 1400 x 900 | 0.27, 0.27, 0.28 s |
| 4000, 5000 | 1400 x 900 | 1400 x 900 | 0.32, 0.33, 0.33 s |
| 9580, 10080 | 1400 x 900 | 1400 x 900 | 0.25, 0.24, 0.25 s |

The server log had only the start line. The image folder held `display.json`, `original.tif`, `preview.webp` and `thumbnail.webp` after the requests.

This file has built-in overviews. A large file without them can be slower.

## Step 5: Commit

Command: `git add` for the files of this task and this report, then `git commit` with the message "feat: cut an area of an image for zoom". The untracked folder `.claude/` is not part of the task and is not added.

## Self-review

- The interface matches the brief.
- The area is checked with subtraction, so large numbers cannot overflow.
- The image folder is only read by `Region`. No file in `web/` changed.
- The existing upload rule removes `display.json` with the folder after a failed upload.
- Values that are not finite (NaN or infinity) cannot reach `display.json`: `gdal_translate` already rejects them in `-scale`, so the upload fails at the large picture, as before. I checked this with GDAL 3.13.4.
- The test "cancelled while GDAL runs" cancels when the temporary folder of the request appears. It depends on GDAL taking more than a few milliseconds.

## Open points

- A band is `null` in `display.json` only when it has no valid pixel. A flat band (one value only) has equal low and high values and keeps its `-scale` option, in `Render` and in `Region`. This is the behaviour from before this task.
- `Render` can read a large file through its overviews. Damaged full-size pixels could then pass the upload and fail only at zoom, with the general 500 message. I did not test this case.
- There is no limit on the number of region commands that run at the same time.
