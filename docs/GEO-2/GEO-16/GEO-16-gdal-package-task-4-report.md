# GDAL package, Task 4: the limit, the documents and the proof

## Step 1: `TestOnlyHere`

New: `internal/gdal/only_here_test.go`. It reads the imports of each `.go` file from the project root and skips `web/`, `data/`, `docs/` and folders that start with ".". It fails if it sees no file in `internal/raster` or `cmd/server`.

`go test ./internal/gdal -run TestOnlyHere` before the change: FAIL, with `internal/api/api_test.go`, `region_test.go`, `sentinel_test.go`, `tiles_test.go`, `internal/raster/info_test.go` and `place_test.go`.

## Step 2: tests use `gdaltest`, `raster.ParseInfo` is removed

- The API tests read pictures with `gdaltest.Info` (`Size.Width` in place of `Width`, the same values).
- The tests of `ParseInfo` in `raster` now call `gdal.ParseInfo` and `describe`, through the test helper `parseInfo`. Each assertion stays.
- New helper `gdaltest.Succeeds`, for the test "no grid files": it needs a command that is allowed to fail.
- `gdalInfoJSON` no longer sets `GDAL_DISABLE_READDIR_ON_OPEN`. It reads files of `testdata/`, and the setting was not part of an assertion.

Two points of the last review:

- `errors_test.go`: a late-command case now also checks that the run stopped at command n. To see it fail, command 1 was made late too: `stopped at command 1, want 2`. Then the change was undone.
- `place.go`: the error text is now `the warped VRT has no geotransform`. New test `TestGridWithoutGeoTransform`, which failed with the old text first.

## Step 3: the comparison

`before.exe` was built from `76f841e`, before any code of this plan. Each program started in an empty folder, with `ADDR=127.0.0.1:8099`, its own new `DATA_DIR` and `WEB_DIR`. Script: `compare.py` in the scratchpad (`gdal/t4`).

Files: the 6 of `testdata/`, and three made with GDAL: `made_colour_table.tif` (600 x 300), `made_control_points.tif` (400 x 400) and `made_wide.tif` (5000 x 3000).

All 9 uploads gave 201. Images are matched by the original file name. `id` and `uploaded_at` are not compared. Pictures are compared by SHA-256.

| Compared, `before.exe` against the new program | Count | Different |
| --- | --- | --- |
| Answers: list, upload, details, thumbnail, preview, 2 regions for each image, `/map`, tiles, a tile beside the image and a zoom out of range | 153 | 0 |
| Files in `data/images/`: `original.tif`, `preview.webp`, `thumbnail.webp`, `display.json` and all of `map/`, and the number of folders | 62 | 0 |

| Image | `/map` | Tiles from |
| --- | --- | --- |
| `multispectral_4band.tif`, `multispectral_4band_cog.tif`, `scene_b_nodata.tif`, `scene_c_utm.tif` | placed | level 0 |
| `made_control_points.tif` | placed, control points | level 0 |
| `made_colour_table.tif` (with `expanded-0.vrt`) | placed | level 0 |
| `made_wide.tif` | placed, 2 levels | level 1, level 0, `base.vrt` |
| `multispectral_bad_no_crs.tif`, `scene_a_no_crs.tif` | `no_crs` | none |

Tiles: at each zoom from `min_zoom` to `max_zoom`, the centre of the image and two corners. The level of a tile is calculated from `map.json` with the rule of `tileSource`. Only the region of the whole `made_wide.tif` is reduced.

## Step 4: old data, in both directions

Each program ran on a copy of the data folder of the other one. 144 answers (no new upload) and 62 files each time.

| Run | Different answers | Different files |
| --- | --- | --- |
| New program on the data of `before.exe` | 0 | 0 |
| New program, the same data with `map/` removed | 0 | 0 |
| `before.exe` on the data of the new program | 0 | 0 |
| `before.exe`, the same data with `map/` removed | 0 | 0 |

The runs without `map/` are extra: they make the new program prepare an old upload, and compare the result.

## Step 5: documents

- `REQUIREMENTS.md` section 6: the row "Structure" and a short text about the package. No command changed.
- Design: status is "Built", with a link to the plan.
- `README.md` does not name the packages: no change.

## Step 6: checks

With `CGO_ENABLED=0`:

- `go test -count=1 ./...`: all packages `ok` (`raster` 61 s, `api` 19 s).
- `go vet ./...`: no output. `gofmt -l .`: no output.
- `git diff --exit-code c88a99f -- internal/raster/testdata/commands.golden`: no output.

## Not checked

- The large Sentinel-2 test is skipped (no file). Its code compiles and passes `go vet`.
- `TestOnlyHere` looks for `os/exec` only, not for other ways to start a program such as `os.StartProcess`.
- The web pages were not opened or tested: no file of `web/` changed.
