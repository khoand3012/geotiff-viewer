# Layers sidebar, task 1: place images as QGIS does

Status: **NEEDS_CONTEXT**. One rule of the brief does not work for images with control points. All other work is done.

## Open question: control points and `-a_srs`

The brief says: for `no_crs` and `local_crs` with only control points, give `-a_srs EPSG:3857` and warp with `-tps`.

Found with GDAL 3.13.4: on a file with control points, `-a_srs` sets the main CRS of the file, not the CRS of the points.

| File | What happens now |
| --- | --- |
| Control points with a **local CRS** | The points stay local. `gdalwarp` fails: `Cannot find coordinate operations from ... EngineeringCRS "site" to EPSG:3857`, exit 1. The image is **not placed** (`local_crs`). The rules table says it is placed. |
| Control points with **no CRS** | Extent and tile are right. But `base.vrt` and the level files have points without a CRS, so `checkLevels` fails: `base.vrt source = "", want "control_points"`. |

The local case was run with the same GDAL commands as the code, not through a Go test. The brief has no test for it.

Options, each tried by hand on a local-CRS file (all three gave the extent 1000, 4000, 2000, 5000):

| Option | For and against |
| --- | --- |
| A. Give the points again with `gdal_translate -gcp ...`. `-a_srs` then applies to them | Only GDAL options. `gdal.Info` must return the points and `TranslateOptions` gets them. Not tried: whether `-outsize` scales these points for the level files |
| **B. Set the `Projection` of `GCPList` in the VRTs, in `internal/gdal`** (suggested) | Small, like `SetVRTSource`. Fixes both rows. It is our own edit of the VRT |
| C. `gdalwarp -s_srs EPSG:3857` | Changes the warp of the position and of the tiles. The points in `base.vrt` still have no CRS, so the test stays red |

Note: with the present code, a local-CRS image with control points is saved as not placed with `"version":2`, so it is not prepared again later. This matters only if the present code runs on real data.

## Steps 1 to 5: tests first

Added the `AssignCRS`/`Corners` case, `TestPrepareMapUnreferenced`, `TestPrepareMapOldFolder`, two tile tests, the `EPSG:4326` row and the `version` key. Moved the four rows out of `TestPrepareMapNotPlaced`.

`go test ./internal/gdal/ ./internal/raster/` before the code:

```
internal\gdal\translate_test.go:41:43: unknown field AssignCRS in struct literal of type gdal.TranslateOptions
place_test.go:300: PrepareMap() = {Placed:false Reason:no_crs ...}, want placed, reason "no_crs", ...
tile_test.go:280: PrepareMap() = {Placed:false Reason:no_crs ...}, want placed
FAIL
```

## Step 6: implementation

- `gdal/translate.go`: `AssignCRS`, `Corners`.
- `raster/place.go`: the rules (`placing`), `placed.vrt` for the warp, the same options on all level files and `position.vrt`, `map.json` version 2, old folder removed just before the rename.
- `raster/render.go`: `inspect` also returns the GDAL metadata, because `domain.Info` does not say if there are control points. No new command.
- `domain/image.go`: comments.

Choices:

- `position` has a new argument. Its two test calls got it; their assertions did not change.
- `checkLevels` compares with `level-0.vrt`, as the brief says. It also compares the other levels with level 0, so that a level without the options is seen.

## Step 7: results

`go test ./internal/raster -run TestCommands -update`: ok. `git diff --stat`: 67 insertions, 0 deletions, all in `no CRS: PrepareMap`.

`CGO_ENABLED=0 go test ./...`:

```
--- FAIL: TestMap/not_placed      (internal/api, expected)
--- FAIL: TestTiles/not_placed    (internal/api: status = 400, want 404)
--- FAIL: TestPrepareMapUnreferenced/no_CRS,_control_points
    place_test.go:311: base.vrt source = "", want "control_points"
ok  config, domain, gdal, gdaltest, service, store
```

`go vet ./...` and `gofmt -l cmd internal`: no output.

`TestTiles/not_placed` was not named in the task. It has the same cause as `TestMap/not_placed`: the file without a CRS is now placed. `internal/api` was not edited. Task 2 must change both.

## Not checked

- Frontend: not changed.
- The server was not started.
- QGIS was not run: the extents are those of the brief.
- From reading the code, not run: an image whose numbers are beyond the east or west edge of the world (for example x = 30,000,000 without a CRS) is cut to an extent of zero width. Only north and south are checked for `outside_map`.
