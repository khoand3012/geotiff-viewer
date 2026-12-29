# GDAL package, Task 5: open the upload only as GeoTIFF

## Step 1: the golden file and a test of the effect

A script added `  -if GTiff` at its sorted place in each `gdalwarp` block of `commands.golden` that writes to `/vsistdout/`: 12 blocks, 6 cases with 2 commands each. No `gdaltransform` block and no tile block changed.

New test `TestPositionOpensOnlyGeoTIFF` (`place_test.go`): a VRT with the name `original.tif`, given directly to `position`.

`go test ./internal/raster -run 'TestCommands|TestPositionOpensOnlyGeoTIFF'` before the code change: both FAIL.

- `TestCommands`: line 60, `got: "  -of VRT"`, `want: "  -if GTiff"`.
- The new test: `position() = {Placed:true ...}, want reason "not_convertible"`. So `gdalwarp` opened the VRT.

## Step 2: the change

`place.go`, `position`: `in := upload(src)`, which the other commands for the upload use too. It sets `TIFFOnly`. `gdaltransform` gets the same input, and the package gives it no option.

- `go test ./internal/raster`: ok (61 s).
- `go test` of the other packages: all ok.
- `go vet ./...`: exit 0. `gofmt -l internal`: no file.

`REQUIREMENTS.md` section 6: the command of map step 2 has `-if GTiff`, and one sentence says which commands have it. No other statement about `-if` was wrong.

## Step 3: the comparison

`before.exe` against a new build, on 127.0.0.1:8099, each with its own `DATA_DIR`. Script: a copy of `compare.py` in the scratchpad (`gdal/t5`), made stricter after the review of Task 4. It now:

- stops if an upload does not give 201, or a picture, region, map or tile that must exist does not give 200;
- checks 61 data files for the 9 inputs, with `map/` for each of the 7 placed images;
- compares the `Cache-Control` header too;
- writes the answers of both programs to files;
- exits with 1 if something is different.

| Compared | Answers | Files | Different |
| --- | --- | --- | --- |
| New uploads | 153 | 62 | 0 |
| New program on a copy of the old data | 144 | 62 | 0 |
| The same, `map/` removed | 144 | 62 | 0 |
| Old program on a copy of the new data | 144 | 62 | 0 |
| The same, `map/` removed | 144 | 62 | 0 |

Exit code 0. To see it fail, `--corrupt` changes one byte of one `preview.webp` in a copy: `total different: 2`, exit code 1.

No server is left on port 8099.

## Not checked

- The web page in a browser. The change is not visible.
- A real hostile file. The test shows only that another driver is now refused.

## Three points of the Task 4 review

In a commit of their own, `test: keep the GDAL test helper out of the program`.

- The stricter comparison script: see step 3 above.
- `TestOnlyHere` now also fails for a file outside `internal/gdal` that imports `gdaltest` and is not a `_test.go` file. With a temporary file `internal/raster/zz_temporary.go` it failed: `internal/raster/zz_temporary.go imports gdaltest: it is only for tests`. The file is removed. Then `go test ./internal/gdal/...` and `go vet` passed.
- `REQUIREMENTS.md` section 6: "In the program, only the package ...", and the sentence about `TestOnlyHere` names the new check.

## Fixes after the last review

- New case in `TestPrepareMapNotPlaced`: a world-wide image whose centre is at 105 degrees north gives `crosses_180`. A real file reaches `centrePixelWidth` through `PrepareMap`, so no direct test was needed.
- To see it fail, the three lines for `gdal.ErrNotConverted` were removed for a moment: `PrepareMap() error: GDAL cannot convert these points`. With the lines it passes.
- `gdal.ErrTimeout` has the text `time limit reached`, so the log reads `GDAL took too long: gdalinfo: time limit reached`. No code compares the text. `domain.ErrTimeout` is not changed.
- Text only: `REQUIREMENTS.md` (`-if GTiff`), the comments of `Client.Timeout` and of `expanded.tif`, and the section Tests of `README.md`.
- `CGO_ENABLED=0 go test ./...` passed, `go vet ./...` passed, `gofmt -l cmd internal` printed nothing. `commands.golden` is not changed.
- Not checked: the web tests (no web file changed), and the log line in a running server.
