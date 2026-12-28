# Map tiles task 5 report: documents and check with real files

## Step 1: Update the documents

Files changed:
- `REQUIREMENTS.md`: the decisions of 28 December 2026, the map commands and the VRT rule in section 6, the two addresses in the API table, and the CRS in the image record.
- `README.md`: the four GDAL tools, one sentence on the map addresses, and new known limits.

Sentences that were no longer true, now corrected:
- "No tiles" (zoom method): the modal still uses no tiles, the map does.
- "Should the image be shown on a map? No": now yes.
- "Use `EMPTY_DIR` only in steps 1, 2 and 6": this is now limited to steps 1 to 6. The map commands have their own sentence.
- "The server needs `gdalinfo` and `gdal_translate`": it needs four tools.

The documents say that the web pages do not show a map yet. I did not change code.

## Step 2: Check with a large file

Setup: `go build -o <temporary folder>\server.exe ./cmd/server`, then `server.exe -data <temporary folder>\data -addr 127.0.0.1:8099`. The computer has 20 processors, so at most 8 tile commands run at once. The image is the 334 MB Sentinel-2 file, read from its own folder.

Commands: `curl -F "file=@..." http://127.0.0.1:8099/api/images`, `curl .../api/images/{id}/map`, and a small Python script for the tiles. The tiles are at the centre of the image.

| Check | Result | Limit |
| --- | --- | --- |
| Upload of the 334 MB file | 201 in 2.48 s | |
| First `/map` (prepares the image) | 200 in 0.78 s | |
| Second `/map` | 200 in 0.02 s | |
| Zoom 8 tile (8/213/117, from `base.vrt`), 3 times | 200, 0.36 / 0.31 / 0.29 s | under 1 s |
| Zoom 11 tile (11/1710/938), 3 times | 200, 0.19 / 0.19 / 0.18 s | under 1 s |
| Zoom 13 tile (13/6843/3753), 3 times | 200, 0.16 / 0.17 / 0.17 s | under 1 s |
| 12 tiles at zoom 11 at the same time, 3 runs | all 200, total 0.59 / 0.58 / 0.65 s | under 3 s |

- `/map`: `placed` true, CRS "WGS 84 / UTM zone 51N (EPSG:32651)", source `geotransform`, `approximate` false, zooms 8 to 15.
- `map/` holds `level-0.vrt` to `level-2.vrt`, `base.vrt` and `map.json`.
- Each tile had `Cache-Control: private, max-age=31536000, immutable`.
- `testdata/scene_a_no_crs.tif`: `/map` answers 200 `{"placed":false,"reason":"no_crs"}`.
- The server wrote no error. No `tile-*` folder stayed in the temporary folder of the system.

### What the tiles show

I converted the tiles to PNG with `gdal_translate` and looked at them.

- Zoom 8: a coast with a peninsula, a bay, green hills, brown farm land and a few clouds. The image fills the upper right part. The rest is transparent (alpha 0).
- Zoom 11: a river delta with many fish ponds, channels and villages along the roads. It is sharp.
- Zoom 13: ponds, a river and rows of houses. Single image pixels are visible.
- A tile at the north-west corner of the image (11/1707/935): the image starts in the lower right part, with straight edges. The rest is transparent.

I did not compare the position of the tiles with a basemap.

### Clean-up

I stopped only the server that I started (by its process id), removed my temporary folder, and checked that nothing listens on port 8099. The `data/` folder of the project and port 8080 were not used.

## Step 3: Commit

`git add REQUIREMENTS.md README.md docs/reports/map-tiles-task-5-report.md`, message "docs: describe the map tiles", with the measured times.

## Open points

- The design file still says "draft, waiting for the owner's approval". I did not change it.
