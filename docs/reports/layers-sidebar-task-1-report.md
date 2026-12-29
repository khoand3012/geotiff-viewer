# Layers sidebar, task 1: place images as QGIS does

Status: done. The open question below was decided: option B. See "Fixes after review".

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

## Fixes after review

Decision: option B. Also: an image without a real position that lies completely east or west of the world is not placed.

Tests first. `go test ./internal/gdal/ ./internal/raster/` before the code:

```
vrt_test.go:62:19: undefined: gdal.SetVRTGCPProjection
local CRS, control points: {Placed:false Reason:local_crs ...}, want placed
no CRS, control points: base.vrt source = "", want "control_points"
no CRS, east of the map: {Placed:true ... Extent:[2.0037508342789244e+07 0 2.0037508342789244e+07 400] ...}
no CRS, west of the map: {Placed:true ...}, the same at the west edge
```

So the zero width extent of "Not checked" below was real.

Done:

- `gdal/vrt.go`: `SetVRTGCPProjection`, with two tests. It fails on a VRT without control points.
- `raster/place.go`: used on `placed.vrt`, `expanded-K.vrt`, the level files and `position.vrt`, only for control points that get a CRS. `base.vrt` gets it from `position.vrt`.
- `raster/place.go`: `outside_map` also for east and west, only when the image has a reason. So it keeps that reason.
- New tests: the local CRS row with control points, both sides of the world, and real tiles of a local-CRS colour table image with control points. The tiles use `level-0.vrt` and `level-1.vrt`, and so the expanded files.

Results, `CGO_ENABLED=0`:

- `go test ./...`: only `TestMap/not_placed` and `TestTiles/not_placed` in `internal/api` fail (Task 2). `config`, `domain`, `gdal`, `gdaltest`, `raster`, `service`, `store` pass.
- `go vet ./...` and `gofmt -l cmd internal`: no output.
- `commands.golden`: no change in this commit. From the start of the task, it only gained lines in `no CRS: PrepareMap`.

Not checked: frontend (not changed), a running server, QGIS.

## Fixes after review: the findings of the task review

### A CRS in degrees without a position

Now never drawn, whatever its size. `inDegrees` in `raster/info.go` decides it from the WKT, before any warp: `GEOGCRS`, `GEODCRS` or `GEOGCS`, and no `PROJCRS` or `PROJCS`. `no_crs` and `local_crs` did not change.

Before the code, `TestPrepareMapDegreesWithoutPosition`:

```
FAIL EPSG:4326 80x80       {Placed:true Reason:no_position ...}
FAIL EPSG:4326 300x80      {Placed:true Reason:no_position ...}
FAIL EPSG:4326+5773 80x80  {Placed:true Reason:no_position CRS:WGS 84 + EGM96 height ...}
PASS EPSG:32651+5773
```

### No test for the CRS of the points in the level files

New test: `TestTile/local CRS, control points, no colour table`, with `checkSameColour`. With `how.setPoints(level)` removed for a moment:

```
tile_test.go:341: Tile(17, 65541, 65521) error: gdalwarp: ... ERROR 6: Cannot find coordinate operations ...
--- FAIL: TestTile/local_CRS,_control_points,_no_colour_table
```

With the call back: `ok`.

### Degrees without a CRS (minor)

The tile test now asks for an opaque pixel with the colour of the preview. It passed at once: the code was right.

### `assign` and `setPoints` on `expanded-K.vrt`

Redundant, and removed. The level file is made from `expanded-K.vrt` and then gets its own CRS, corners and points. Only the pixels of `expanded-K.vrt` are read. The brief named these files too; the review asked for this decision.

### Results, `CGO_ENABLED=0`

`go test ./...`: only `TestMap/not_placed` and `TestTiles/not_placed` in `internal/api` fail (Task 2). All other packages pass. `go vet ./...` and `gofmt -l cmd internal`: no output. `commands.golden` did not change.
