# Map Tiles on Request Implementation Plan

Date: 28 December 2026

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The server says where each image is on a Web Mercator map, and makes 512-pixel tiles of it on request at the exact position.

**Architecture:** `internal/raster` reads the position, prepares small VRT files once for each image in `data/images/{id}/map/`, and makes one tile with one `gdalwarp` command. `internal/api` adds two addresses, prepares an image on its first request, and limits how many tile commands run at once. No database change and no change to the upload steps.

**Tech Stack:** Go, `net/http`, GDAL command-line tools (`gdalinfo`, `gdal_translate`, `gdalwarp`, `gdaltransform`). No new Go package.

**Spec:** [Map tiles on request](GEO-11-map-tiles-design.md). Do this plan before [Image on the world map](GEO-11-image-on-map-plan.md).

## Global Constraints

- Go 1.27.5 or later, `CGO_ENABLED=0`. GDAL 3.13.4 is the checked version.
- Run GDAL only through `Renderer.run`: arguments as a list, 60 seconds for each command, `GDAL_PAM_ENABLED=NO`. `EMPTY_DIR` is on for every command that opens the upload, directly or through a VRT. It must be **off** when GDAL writes ENVI files (also in tests): they come out broken without a message.
- Never decide from the exit code of `gdalwarp` that an image has a CRS.
- Nothing may change or delete the original file, `preview.webp`, `thumbnail.webp` or `display.json`.
- Tiles: 512 × 512, WebP, `QUALITY=80`. World half width `W = 20037508.342789244`. Pixel width at zoom z: `2*W/512/2^z`.
- Tile header: `Cache-Control: private, max-age=31536000, immutable`, only on status 200.
- Error texts, exact: `Image not found.` and `This map tile does not exist.`
- Tests and temporary files stay outside `data/`.

## Review Focus

1. **The data folder is moved, or the server starts from another folder:** tiles still work. (Task 2)
2. **Two requests open the same new image at once:** both get the same answer, and nothing is broken. (Task 4)
3. **The user closes the image during the first preparation:** nothing remains, and the next opening works. (Task 4)
4. **An image with every pixel opaque, so `preview.webp` has 3 bands:** the zoomed-out tile is still transparent outside the image. (Task 3)
5. **An RGB image that is rotated:** it is placed with its rotation, not as an upright box. (Task 3)

## File Structure

| Path | Responsibility |
| --- | --- |
| `internal/raster/info.go` (change) | Also reads control points, and says where the position comes from |
| `internal/raster/mercator.go` (new) | Tile calculations. Runs no command |
| `internal/raster/place.go` (new) | `PrepareMap`: checks, VRT files, `map.json` |
| `internal/raster/tile.go` (new) | `Tile`: one tile with one command |
| `internal/api/tiles.go` (new) | The two addresses, the lock and the job limit |
| `internal/api/api.go`, `cmd/server/main.go` (change) | Routes, and the start-up check for all four GDAL tools |

---

### Task 1: Read the position, and calculate tiles

**Files:**
- Create: `internal/raster/mercator.go`
- Modify: `internal/raster/info.go`
- Test: `internal/raster/info_test.go`, `internal/raster/mercator_test.go`

**Interfaces:**
- Produces:

```go
// Values of Info.Source.
const (
    SourceGeotransform  = "geotransform"
    SourceControlPoints = "control_points"
)
// Values of Info.Reason and Placement.Reason.
const (
    ReasonNoCRS          = "no_crs"
    ReasonLocalCRS       = "local_crs"
    ReasonNoPosition     = "no_position"
    ReasonNotConvertible = "not_convertible"
    ReasonOutsideMap     = "outside_map"
    ReasonCrosses180     = "crosses_180"
)
// New fields of Info. Exactly one of them is not empty.
//   Source string // how the image is placed
//   Reason string // why it cannot be placed
// Info.CRS: the CRS of the control points when there is no other CRS.

const worldHalf = 20037508.342789244
func pixelWidth(z int) float64                  // metres, for 512-pixel tiles
func TileBounds(z, x, y int) [4]float64         // west, south, east, north
func zoomRange(extent [4]float64, resolution float64) (min, max int)
```

- [x] **Step 1: Write the failing tests**

`TestParseInfoPosition`, with small inline JSON for each row:

| JSON has | Source | Reason | CRS |
| --- | --- | --- | --- |
| `geoTransform`, `coordinateSystem.wkt` `PROJCRS["X",…` | `geotransform` | | `X` |
| `gcps.gcpList` with 4 points, `gcps.coordinateSystem.wkt` `GEOGCRS["WGS 84",…` | `control_points` | | `WGS 84` |
| A geotransform with a CRS, and also control points | `geotransform` | | the main CRS |
| `geoTransform` only | | `no_crs` | nil |
| Control points without a CRS | | `no_crs` | nil |
| `coordinateSystem.wkt` starts with `ENGCRS[` or `LOCAL_CS[`, with `geoTransform` | | `local_crs` | the name |
| `coordinateSystem` only | | `no_position` | the name |
| Nothing | | `no_crs` | nil |

Also check the real files: `multispectral_4band.tif` is `geotransform`, `scene_a_no_crs.tif` is `no_crs`.

`TestTileBounds`: `(0,0,0)` is `[-W,-W,W,W]`; `(1,0,0)` is `[-W,0,0,W]`; `(1,1,1)` is `[0,-W,W,0]`. This proves that `y` 0 is in the north.

`TestZoomRange`:

```go
min, max := zoomRange([4]float64{13467426.90, 1663470.92, 13472436.14, 1668511.26}, 10.371084)
// want 12, 15
min, max = zoomRange([4]float64{-worldHalf, -worldHalf, worldHalf, worldHalf}, 76625.3)
// want 0, 3
min, max = zoomRange([4]float64{0, 0, 200, 200}, 10) // 20 x 20 pixels
// want 15, 15
```

- [x] **Step 2: Run the tests and see them fail**

Run: `go test ./internal/raster/ -run 'Position|TileBounds|ZoomRange'`
Expected: FAIL, `undefined: TileBounds`

- [x] **Step 3: Implement**

`min = floor(log2(2W / longer side of extent))`, at least 0. `max = ceil(log2(2W / 512 / resolution)) + 2`. When `min` is larger than `max` (very small images), `min = max`. Take away `1e-6` before `ceil` and add it before `floor`, against rounding errors. Follow the table of the spec, "Which images can be placed", in its order.

- [x] **Step 4: Run all raster tests**

Run: `go test ./internal/raster/`
Expected: `ok`

- [x] **Step 5: Commit**

```bash
git add internal/raster
git commit -m "feat: read the position of an image, also from control points"
```

### Task 2: Prepare an image for the map

**Files:**
- Create: `internal/raster/place.go`
- Test: `internal/raster/place_test.go`

**Interfaces:**
- Consumes: Task 1; `Renderer.run`, `Renderer.Inspect`, `display`, `bandArgs`, `scaleArgs`, `expandArgs`, `expandedBands`, `FitSize`, `previewSide`
- Produces:

```go
// Placement is the content of map.json.
type Placement struct {
    Placed      bool       `json:"placed"`
    Reason      string     `json:"reason,omitempty"`
    CRS         string     `json:"crs,omitempty"`
    Source      string     `json:"source,omitempty"`
    Approximate bool       `json:"approximate,omitempty"`
    Extent      [4]float64 `json:"extent"`     // west, south, east, north, cut at the world
    MinZoom     int        `json:"min_zoom"`
    MaxZoom     int        `json:"max_zoom"`
    Resolution  float64    `json:"resolution"` // metres on the map for one image pixel
    Levels      int        `json:"levels"`     // number of level-K.vrt files
}

// PrepareMap makes the folder "map" in dir and returns its map.json. When the
// folder is there, it only reads map.json. dir must hold the files of Render.
// An image that cannot be placed is not an error.
func (r Renderer) PrepareMap(ctx context.Context, src, dir string) (Placement, error)
```

Folder: `dir/map/` with `map.json`, `level-0.vrt` … and `base.vrt`. An image that is not placed has only `map.json`.

- [x] **Step 1: Write the failing tests**

`place` is a test helper: `render`, copy the source to `dir/original.tif`, then `PrepareMap`. Make the special files with `gdal_translate -a_srs … -a_ullr …` from `scene_a_no_crs.tif` (400 × 400).

`TestPrepareMapPlaced`:

- `multispectral_4band.tif`: source `geotransform`, CRS `WGS 84 / UTM zone 51N (EPSG:32651)`, zooms 12 and 15, 1 level, not approximate. Extent within 1 metre of `[13467426.90, 1663470.92, 13472436.14, 1668511.26]`.
- The same file enlarged to 9000 × 9000 with `-outsize`: 3 levels.
- Control points: `gdal_translate -a_srs EPSG:4326 -gcp …` with the four corners and the centre: source `control_points`.
- `EPSG:4326 -a_ullr -180 90 180 -90`: placed, west and east are the edges of the world.
- `EPSG:26714 -a_ullr 500000 4300000 540000 4260000`: `Approximate` is true. Skip this one with a message if the strict `gdalwarp` command succeeds, because the computer then has the grid files.

`TestPrepareMapNotPlaced`:

| File | Reason |
| --- | --- |
| `scene_a_no_crs.tif` | `no_crs` |
| `-a_ullr 0 400 400 0` without a CRS | `no_crs` |
| `-a_srs EPSG:32651` without `-a_ullr` | `no_position` |
| `-a_srs 'LOCAL_CS["Site grid",UNIT["metre",1]]' -a_ullr 0 400 400 0` | `local_crs` |
| `EPSG:4326 -a_ullr 10 89 20 86` | `outside_map` |
| `EPSG:3413 -a_ullr -300000 300000 300000 -300000` | `outside_map` |
| `EPSG:32701 -a_ullr 100000 8200000 240000 8060000` | `crosses_180` |
| `EPSG:4326 -a_ullr 179 -10 181 -12` | `crosses_180` |

`TestPrepareMapFolder`:

- The other files in `dir` have the same names and content as before.
- No VRT contains the path of `dir`. Rename `dir`, and `gdalinfo -checksum map/level-0.vrt` and `map/base.vrt` still succeed.
- A second call returns the same `Placement` without running GDAL: use a `Renderer` with a `Timeout` of 1 nanosecond.
- With a cancelled context: an error, and `dir` has no new entry.

- [x] **Step 2: Run the tests and see them fail**

Run: `go test ./internal/raster/ -run PrepareMap`
Expected: FAIL, `PrepareMap undefined`

- [x] **Step 3: Implement the position checks**

1. `Inspect`. When `Info.Reason` is set, that is the answer.
2. Extent and resolution: `gdalwarp -q -of VRT -t_srs EPSG:3857 [-tps] src grid.vrt`, then `gdalinfo -json grid.vrt`. An exit error of `gdalwarp` means `not_convertible`; a time limit or a cancelled context stays an error. Resolution is `geoTransform[1]`.
3. South at or above `worldHalf`, or north at or below `-worldHalf`: `outside_map`.
4. Only when the extent is at least `0.25 * 2 * worldHalf` wide: send the image centre and the point one pixel to its right to `gdaltransform -t_srs EPSG:3857 -output_xy [-tps] src` on standard input. When the resolution is more than 4 times their distance (measured the short way around the world), or the output has no finite numbers: `crosses_180`. `Renderer.run` needs a way to pass standard input.
5. Cut the extent at `±worldHalf` on all sides.
6. Approximate: the command of point 2 again, with `-to ONLY_BEST=YES -to ALLOW_BALLPARK=NO`. An exit error means true.

- [x] **Step 4: Implement the VRT files**

Level k has the size `ceil(width / 2^k) × ceil(height / 2^k)`. Make level 0 always, and each next level while its longest side is over 2048.

- Normal: `gdal_translate -q -if GTiff -of VRT -ot Byte` + `bandArgs` + `scaleArgs` + `-outsize` (k > 0) + `-a_nodata none -colorinterp red,green,blue,alpha`.
- Colour table: first `expanded-K.vrt` with the options of `expandArgs`, but `-of VRT`, and with `-outsize`. Then `level-K.vrt` from it, with `bandArgs(expandedBands)` and the same last options.
- `base.vrt`: `gdal_translate -q -of VRT preview.webp base.vrt`. Then copy the elements `<SRS>`, `<GeoTransform>` and `<GCPList>` that are direct children of the root into it, right after its opening `<VRTDataset …>` tag. Take them from `gdal_translate -q -if GTiff -of VRT -outsize W H src`, where W × H is the size of `preview.webp`: GDAL adapts the numbers to that size.

GDAL writes absolute paths. In each file, replace every `<SourceFilename …>…</SourceFilename>` with `relativeToVRT="1"` and `../original.tif` (from `filepath.Rel`, with `/`), `../preview.webp` or `expanded-K.vrt`. Each file has only one source.

Work in `os.MkdirTemp(dir, "map-*")`, write `map.json` last, then rename the folder to `map`. Remove the temporary folder on every failure.

- [x] **Step 5: Run the tests and see them pass**

Run: `go test ./internal/raster/`
Expected: `ok`

- [x] **Step 6: Commit**

```bash
git add internal/raster
git commit -m "feat: prepare an image for the map"
```

### Task 3: Make one tile

**Files:**
- Create: `internal/raster/tile.go`
- Test: `internal/raster/tile_test.go`

**Interfaces:**
- Consumes: `Placement`, `TileBounds`, `pixelWidth`, `Renderer.run`
- Produces:

```go
// Tile writes the map tile z, x, y to dst as a 512 x 512 WebP file. dir must
// hold the folder that PrepareMap made, and p is what it returned.
func (r Renderer) Tile(ctx context.Context, dir string, p Placement, z, x, y int, dst string) error
```

- [x] **Step 1: Write the failing test for the exact position**

`TestTilePosition`. The image is 400 × 400, black, with a white 3 × 3 block whose centre is pixel (100.5, 300.5). Subtests:

| CRS | `-a_ullr` |
| --- | --- |
| EPSG:32633 | `600000 7000000 604000 6996000` |
| EPSG:4326 | `15 63.1 15.08 63.02` |
| EPSG:3414 | `28000 34000 32000 30000` |
| EPSG:3857 | `1600000 9000000 1604000 8996000` |
| EPSG:32633, rotated by 30°: `-a_gt 600000 8.660254 5 7000000 5 -8.660254` | |

Get the true map position of (100.5, 300.5) with `gdaltransform -t_srs EPSG:3857`. Make the tile at `MaxZoom` that contains it. The centre of its white pixels must be within **half an image pixel** of that position. If the block touches the edge of a tile, move the block in the test image, not the limit.

- [x] **Step 2: Write the other failing tests**

`TestTile`:

- `multispectral_4band.tif` at `MinZoom`: 512 × 512. A tile over the empty corner is transparent there. The colour at the centre of the image is close to `preview.webp` (use the block method of `closeToPreview`).
- `scene_c_utm.tif` (opaque), at `MinZoom`: transparent outside the image, opaque inside.
- The colour-table file of `classMap` with a CRS: the three colours are correct, at level 0 and from `base.vrt`. With NoData 0, the left part is transparent.
- Control points with one point moved 200 m from its regular place: a marker at that point is within one image pixel. This fails without `-tps`.
- A 9000 × 9000 file: `MinZoom` uses `base.vrt`, `MaxZoom` uses `level-0.vrt`. Test the choice through a small function `tileSource(p Placement, z int) (file, resampling string)`: k is `floor(log2(pixelWidth(z)/p.Resolution))`, at least 0; `level-K.vrt` and `near` when `k < p.Levels`, otherwise `base.vrt` and `average`.
- A tile that is far away from the image: no error, fully transparent.

- [x] **Step 3: Run the tests and see them fail**

Run: `go test ./internal/raster/ -run Tile`
Expected: FAIL, `Tile undefined`

- [x] **Step 4: Implement**

The command is in the spec, "One tile is one command". Add `-tps` when the source is `control_points`. Write numbers with `formatFloat`.

- [x] **Step 5: Run the tests and see them pass**

Run: `go test ./internal/raster/`
Expected: `ok`

- [x] **Step 6: Commit**

```bash
git add internal/raster
git commit -m "feat: make one map tile of an image"
```

### Task 4: The two addresses

**Files:**
- Create: `internal/api/tiles.go`
- Modify: `internal/api/api.go`, `cmd/server/main.go`
- Test: `internal/api/tiles_test.go`

**Interfaces:**
- Consumes: `Renderer.PrepareMap`, `Renderer.Tile`, `handler.find`, `handler.imageDir`, `handler.regionError`
- Produces: `GET /api/images/{id}/map` and `GET /api/images/{id}/tiles/{z}/{x}/{y}`, exactly as in the spec, "API"

- [x] **Step 1: Write the failing tests**

`TestMap`:

- After uploading `multispectral_4band.tif`: 200, and exactly the keys `placed`, `crs`, `source`, `approximate`, `extent`, `min_zoom`, `max_zoom`, `tiles`. `approximate` is `false`, not missing. `tiles` is `/api/images/{the real id}/tiles/{z}/{x}/{y}?v=1`.
- After uploading `scene_a_no_crs.tif`: 200 and exactly `{"placed":false,"reason":"no_crs"}`.
- 404 `Image not found.` for an unknown and a hidden image.
- An image with a missing `map` folder, as after an old upload, gives the same answer again.
- 10 requests at the same time for a new image: all are 200 with the same body, and the folder of the image has one `map` and no `map-*`.
- A request that is cancelled during the preparation leaves no `map` and no `map-*`. The next request is 200. Nothing is logged for the cancelled one.

`TestTiles`, with a tile that touches the image:

- 200, `image/webp`, 512 × 512, `Cache-Control` as in Global Constraints. It works without an earlier call of `/map`.
- 400 `This map tile does not exist.`: `z` is `a`, `1.5`, `-1`, one below `min_zoom`, one above `max_zoom`; `x` or `y` is negative or `2^z`; a number that does not fit in an int.
- 404 `This map tile does not exist.`: a valid tile that does not touch the extent, and every tile of an image that is not placed.
- 404 `Image not found.` for an unknown and a hidden image.
- With the original file removed: 500, and no `Cache-Control`.
- The system's temporary folder is empty after each request.

`TestTileLimit`: with all places of the job limit taken, a request with a cancelled context returns without waiting.

- [x] **Step 2: Run the tests and see them fail**

Run: `go test ./internal/api/ -run 'Map|Tile'`
Expected: FAIL, status 404 `Not found.`

- [x] **Step 3: Implement**

- `handler` gets a lock for each image id (`sync.Map` of `*sync.Mutex`), held during `PrepareMap`, and `jobs chan struct{}` with room for `min(8, runtime.NumCPU())`. Take a place with `select` on the channel and `r.Context().Done()`.
- The answer of `/map` is its own struct. Do not send `resolution` and `levels`.
- Make the tile in a temporary folder, as `region` does, and use `regionError` for failures.
- `main.go`: the start-up check covers `gdalinfo`, `gdal_translate`, `gdalwarp` and `gdaltransform`.

- [x] **Step 4: Run all tests**

Run: `go test ./...` and `go vet ./...`
Expected: `ok` for all packages

- [x] **Step 5: Commit**

```bash
git add internal cmd
git commit -m "feat: serve map tiles of an image"
```

### Task 5: Documents and check with real files

**Files:**
- Modify: `REQUIREMENTS.md` (section 6: GDAL commands, API; section 2: decisions), `README.md` (Install: the four GDAL tools)

- [x] **Step 1: Update the documents**

Add the two addresses to the API table, the tile command and the VRT rule to "GDAL commands", and the decisions of the spec with the date 28 December 2026. Do not copy the whole spec: link to it.

- [x] **Step 2: Check with a large file**

Work on copies, never in the real `data` folder. Build once with `go build -o` into a temporary folder. Start the server with `-data` set to a new temporary folder and `-addr 127.0.0.1:8099`. Upload the 334 MB Sentinel-2 image of REQUIREMENTS section 9. Check:

- `/map`: UTM zone 51N, zooms 8 and 15.
- One tile at zoom 8, 11 and 13: status 200, and each in less than 1 second.
- 12 tiles at zoom 11 at the same time: less than 3 seconds in total.

Write the measured times into the commit message. Stop the server and remove the temporary folder.

- [x] **Step 3: Commit**

```bash
git add REQUIREMENTS.md README.md
git commit -m "docs: describe the map tiles"
```
