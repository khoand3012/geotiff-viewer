# Map tiles task 3 report: make one tile

## Step 1 and 2: Write the failing tests

What I did: wrote `TestTilePosition` (the five CRSs of the brief), `TestTileControlPoints`, `TestTile` (every case of Step 2) and `TestTileSource`.

Files changed:
- New: `internal/raster/tile_test.go`

Choices:
- `TestTileControlPoints` uses UTM 33N with 10 m pixels: four corner points, and the marker point 20 pixels (200 m) east of its regular place. The true position comes from the UTM point, not from the image.
- The "opaque image" case also makes a tile two zooms below `MinZoom`. A 400-pixel image uses `level-0.vrt` at `MinZoom`, so only this tile tests `base.vrt` with a preview of 3 bands.
- `TestTileSource` uses a made-up `Placement`, to test each border between the files.

## Step 3: Run the tests and see them fail

Command: `go test ./internal/raster/ -run Tile`

```
internal\raster\tile_test.go:35:25: testRenderer.Tile undefined (type Renderer has no field or method Tile)
internal\raster\tile_test.go:203:17: undefined: tileSource
...
FAIL	geotiff-viewer/internal/raster [build failed]
```

Why this is expected: `Tile` and `tileSource` do not exist.

## Step 4: Implement

`internal/raster/tile.go` (new): `Tile` runs one `gdalwarp` command, as in the spec, with `-tps` for control points. `tileSource` chooses `level-K.vrt` with `near`, or `base.vrt` with `average`.

## Step 5: Run the tests and see them pass

Command: `go test -count=1 -v ./internal/raster/ -run Tile`

```
ok  	geotiff-viewer/internal/raster	17.027s
```

All tests passed at the first run.

### Measured position errors

In image pixels, at `MaxZoom`:

| Image | Zoom | Error | Limit |
| --- | --- | --- | --- |
| UTM 33N | 14 | 0.047 | 0.5 |
| WGS 84 | 14 | 0.054 | 0.5 |
| Singapore SVY21 | 15 | 0.075 | 0.5 |
| Web Mercator | 15 | 0.051 | 0.5 |
| UTM 33N, rotated by 30° | 14 | 0.015 | 0.5 |
| Control points (with `-tps`) | 14 | 0.035 | 1 |

### The control point test fails without -tps

For one run, I removed `-tps` from `tile.go`, and then put it back.

Command: `go test -count=1 -v ./internal/raster/ -run TileControlPoints`

```
tile_test.go:155: zoom 14: the marker is 13.257 image pixels from its place
tile_test.go:155: the marker is 13.257 image pixels wrong, want at most 1
--- FAIL: TestTileControlPoints
```

### All tests

`go test -count=1 ./...` passed (`api`, `raster`, `store`). `go vet ./...` passed. `gofmt -l internal cmd` printed nothing.

## Step 6: Commit

`git add internal/raster docs/reports/map-tiles-task-3-report.md`, message "feat: make one map tile of an image".

## Self-review

- The signature of `Tile` matches the "Produces" block of the brief.
- `Tile` writes only `dst`. It only reads the files in `dir`.
- `Tile` does not check `z`, `x` and `y`, or if the image is placed. Task 4 does this before the call.

## Open points

- `dst` must not exist yet. `gdalwarp` does not replace a WebP file: it fails with "exists, but cannot be opened in update mode". Task 4 must use a new path in a temporary folder, as its brief says.
