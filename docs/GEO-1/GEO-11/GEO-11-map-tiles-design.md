# Map tiles on request: design

Status: **approved by the owner**, 28 December 2026. **Built.** Part 1 of 2. Part 2 is [Image on the world map](GEO-11-image-on-map-design.md), which needs this part.

**Replaced in part:** an image with `no_crs`, `local_crs` or `no_position` is now placed as QGIS places it, except with a CRS in degrees and no position. See [Layers and images sidebar](../GEO-1-layers-sidebar-design.md), "Images without a map position", and "GDAL commands" below.

## Intent

A user wants to see an image at its true place on a world map. The browser cannot do this from the file itself: stretching the picture between its four corners was up to 484 m wrong for a Sentinel-2 image at 45° north. So the server finds the position of each image, and makes small pictures (tiles) that are already in the projection of the map.

This part has no visible change for the user. It is finished when the two new addresses give correct answers.

## Goals

- Say for each image if it can be placed on the map, and if not, why.
- Make 512-pixel tiles in Web Mercator (EPSG:3857), at the exact position that the CRS of the file gives, down to single pixels.
- Let the browser keep the tiles, so that a place seen before needs no server work.
- Work for the images that are already uploaded.

**Not included:** guessing or choosing a CRS, companion files (`.tfw`, `.aux.xml`), RPC data, tiles made in advance, a tile store on the server, new overviews.

**It has failed if** an image is shown at a wrong place without a note, or one user can block the server by moving the map.

## Decisions

Decided by the owner on 28 December 2026: tiles made on request instead of one picture for each view, the server reprojects, OpenStreetMap as the basemap.

| Approach | For | Against |
| --- | --- | --- |
| **Tiles on request (chosen)** | The browser can keep and reuse them | More GDAL programs for the first view |
| One picture for each view | Fewer GDAL programs | Almost never reusable |
| All tiles at upload | Fast afterwards | 3,073 files for one Sentinel-2 image, and a longer upload |

## Which images can be placed

The server decides from `gdalinfo -json`, in this order. The first match counts. Never decide from the exit code of `gdalwarp`: it also succeeds without a CRS, and then the position is wrong.

| Found in the file | Result |
| --- | --- |
| A geotransform and a CRS that is not local | Placed. `source` = `geotransform` |
| Control points (`gcps`) with their own CRS | Placed. `source` = `control_points`. All commands that warp use `-tps`: the default method missed the points of a real Sentinel-1 file by up to 280 m |
| No CRS in either place | `no_crs` |
| A local CRS (WKT starts with `ENGCRS` or `LOCAL_CS`) | `local_crs` |
| A CRS, but no geotransform and no control points | `no_position` |

An image that passes can still fail these checks:

| Check | Result |
| --- | --- |
| GDAL cannot convert the CRS to Web Mercator (exit code not 0) | `not_convertible` |
| The whole image is north or south of the edge of Web Mercator (about 85.05°) | `outside_map` |
| The extent is at least 25% of the world wide, and the pixels of the extent are more than 4 times larger than the real pixels at the image centre. The distance between two points is measured the short way around the world | `crosses_180`. GDAL gives a wrong extent and resolution there. A real world image passes this check. Measured on 19 images: 1.0 to 1.7 times for good extents, 10 times or more for wrong ones. A world image with longitudes from 0° to 360° that reaches the poles is also rejected here |

**Approximate positions.** Some old national CRSs need grid files that may not be installed. GDAL then uses a less exact method and says nothing. The server runs the position command a second time with `-to ONLY_BEST=YES -to ALLOW_BALLPARK=NO`. If only that one fails, `approximate` is true. On the development computer this was so for NAD27 and the British National Grid.

## API

### `GET /api/images/{id}/map`

200 for every known image, 404 `Image not found.` for an unknown or hidden one.

```json
{
  "placed": true,
  "crs": "WGS 84 / UTM zone 51N (EPSG:32651)",
  "source": "geotransform",
  "approximate": false,
  "extent": [13467426.9, 1663470.9, 13472436.1, 1668511.3],
  "min_zoom": 12,
  "max_zoom": 15,
  "tiles": "/api/images/{id}/tiles/{z}/{x}/{y}?v=1"
}
```

```json
{ "placed": false, "reason": "no_crs" }
```

- `extent`: west, south, east, north in EPSG:3857 metres, cut at the edges of the world.
- In the real answer, `tiles` contains the id of the image. `{z}`, `{x}` and `{y}` stay as text for the browser. `v` changes when the drawing rules change, so that old tiles are not reused.
- `min_zoom` is the largest zoom where the image fits in the size of one tile. `max_zoom` is the first zoom that shows every image pixel, plus 2. There, one image pixel is 4 to 8 screen pixels, as in the present viewer. For a very small image, `min_zoom` is lowered to `max_zoom`.

### `GET /api/images/{id}/tiles/{z}/{x}/{y}`

- The normal web map numbering (`y` = 0 in the north), but with 512-pixel tiles. The width of one pixel at zoom `z` is `40075016.685578488 / 512 / 2^z` metres.
- 200: a 512 × 512 WebP, transparent outside the image, with `Cache-Control: private, max-age=31536000, immutable`.
- 400 `This map tile does not exist.`: a value that is not a whole number, a zoom outside `min_zoom` to `max_zoom`, or a number outside the grid.
- 404 `This map tile does not exist.`: the tile does not touch the extent, or the image is not placed. 404 `Image not found.` for an unknown or hidden image.
- 500 for a time limit or another error. Errors have no `Cache-Control` header.

## How it works

**The first request for an image prepares it.** This also covers old uploads, and the upload itself does not change. The server writes a folder `data/images/{id}/map/`:

| File | Content |
| --- | --- |
| `map.json` | The answer above without `tiles`, and the numbers the tiles need |
| `level-0.vrt`, `level-1.vrt`, … | The original with the display bands, brightness, colour table and mask of the present viewer. Level `k` is 2^k times smaller. These are small text files, not pictures |
| `base.vrt` | `preview.webp` with the position data of the original |

The levels are needed because GDAL then uses the built-in small copies of a file. Levels are made while their longest side is over 2048 pixels, and level 0 always. Zoomed-out tiles use `base.vrt`, so they never read the large original. Without it, one zoomed-out tile of a Sentinel-1 file took 2.7 s. With it, 0.3 to 0.4 s.

The VRT files must name their source relative to themselves, so that the data folder can be moved. The folder is written under a temporary name and then renamed. Two requests at the same time must not prepare the same image twice. If preparing fails because of a time limit or a cancelled request, nothing remains and the next request tries again. An image that cannot be placed is also remembered in `map.json`.

**One tile is one command:**

`gdalwarp -q -of WEBP -co QUALITY=80 -t_srs EPSG:3857 -te WEST SOUTH EAST NORTH -ts 512 512 -dstalpha -r near [-tps] level-K.vrt tile.webp`

Use the largest level whose pixels are not larger than the pixels of the tile. If that level is not made, use `base.vrt` with `-r average`.

**Limits.** At most 8 tile commands run at the same time, or the number of processors if that is lower. Others wait. A request that the browser cancels stops waiting, and its command is stopped. The [rules for GDAL commands](../GEO-1-geotiff-viewer-design.md#gdal-commands) still apply, including the time limit (`GDAL_TIMEOUT`, 60 seconds by default) and `EMPTY_DIR`. The tile is written to the temporary folder of the system.

**The CRS in the image details.** For new uploads, `crs` is the CRS of the control points when they place the image, or when there is no other. Old records stay as they are; the page uses the `crs` of the map answer.

## Measured

GDAL 3.13.4 on the development computer, 28 December 2026:

| Test | Result |
| --- | --- |
| One tile of the 334 MB Sentinel-2 image | 0.12 to 0.19 s |
| 12 tiles, 1 / 4 / 8 at the same time | 1.9 / 0.6 / 0.4 s |
| Position of a marker pixel, in UTM 33N, WGS 84, Singapore SVY21 and Web Mercator | 0.0 image pixels wrong |

## Known limits

- After an image is removed from the list, its tiles can stay in the cache of browsers that showed it.
- An image that crosses the 180° line is not placed. One that is partly beyond 85.05° is cut there.
- Files with only RPC data count as `no_crs`.
- A wrong CRS in the file gives a wrong place. The server cannot know this.
- On a very large file without built-in small copies, the middle zoom levels can be slow.
- Between control points, the accuracy depends on the file.

## Left to the builder

Names inside the code, how the lock and the job limit are written, and the extra numbers in `map.json`.

## GDAL commands

Moved here from `REQUIREMENTS.md` on 30 December 2026. They use GDAL 3.13.4 and the rules of [the base design](../GEO-1-geotiff-viewer-design.md#gdal-commands). Every command that opens the upload directly has `-if GTiff`, except `gdaltransform`, which has no such option. A command that reads a VRT does not have it.

The first map or tile request for an image prepares it, also for old uploads. The server writes `/data/images/{id}/map/`:

1. `gdalinfo -json -if GTiff` is the first check: does the image have a CRS that is not local, and a geotransform or control points? Never decide this from the exit code of `gdalwarp`.

   An image that fails this check has no real place (`no_crs`, `local_crs` or `no_position`). It is placed as QGIS places it:
   - With no CRS or a local one, its numbers are metres in EPSG:3857: `-a_srs EPSG:3857`.
   - With no geotransform and no control points, it also gets `-a_ullr 0 0 WIDTH -HEIGHT`: from 0,0 to the east and south, one for each pixel.
   - With a CRS but no position, the pixel numbers are coordinates of that CRS. A CRS in degrees is not placed.
   - `gdal_translate -if GTiff -of VRT` with these options makes `placed.vrt`, which steps 2 to 4 read. `level-K.vrt` and `position.vrt` of steps 5 and 6 get the same options. For control points, the server writes the CRS of the points into these VRT files itself.
2. `gdalwarp -q -if GTiff -of VRT -t_srs EPSG:3857 [-tps] original.tif /vsistdout/`, then `gdalinfo -json grid.vrt`, gives the extent and the pixel width on the map. The server writes `grid.vrt` from the output of `gdalwarp`, so that a full disk is an error and not a reason. `-tps` is used only for control points. If the command fails, the reason is `not_convertible`. If the extent is completely north or south of the map, it is `outside_map`. For an image without a real place, this also applies east and west, and it keeps its first reason when it cannot be placed.
3. Only for an extent at least 25% of the world wide: `gdaltransform -t_srs EPSG:3857 -output_xy [-tps] original.tif` converts the image centre and the point one pixel to its right. This finds images that cross the 180° line (`crosses_180`).
4. The command of step 2 again, with `-to ONLY_BEST=YES -to ALLOW_BALLPARK=NO`. If only this one fails, the position is marked as approximate.
5. `level-0.vrt`, `level-1.vrt`, …: `gdal_translate -of VRT` with the bands, mask and `-scale` values of `display.json`, as for the zoom of the plain picture. Level `k` is 2^k times smaller. Level 0 is always made, and more levels while the longest side is over 2048 pixels. For a colour table, an `expanded-K.vrt` in colour comes first.
6. `base.vrt`: `preview.webp` with the position data of the original. Zoomed-out tiles use it, so they do not read the large original.
7. `map.json` keeps the answer. An image that cannot be placed is also remembered there. It has `"version": 2`. An older answer that did not place an image for `no_crs`, `local_crs` or `no_position` is made again.

**VRT rule:** each VRT names its source relative to itself, so that the data folder can be moved. The folder `map/` is written under a temporary name and then renamed.

One tile is one command:

`gdalwarp -q -of WEBP -co QUALITY=80 -t_srs EPSG:3857 -te WEST SOUTH EAST NORTH -ts 512 512 -dstalpha -r near [-tps] level-K.vrt tile.webp`

It uses the largest level whose pixels are not larger than the pixels of the tile. When the map is zoomed in further than the original, it uses level 0. If the level is not made, it uses `base.vrt` with `-r average`. The tile is written to the temporary folder of the system. At most 8 tile commands run at the same time, or the number of processors if that is lower.

`EMPTY_DIR` is on for every command that opens the upload, directly or through a VRT.
