# GeoTIFF viewer: base design

Date: 30 December 2026. This document has the rules of the app that no other design has. They were in `REQUIREMENTS.md`, which was written at the start of the project and is deleted. Everything here is built, unless it says otherwise.

| Part | Design |
| --- | --- |
| Position on the map, and map tiles | [Map tiles](GEO-11/GEO-11-map-tiles-design.md) |
| The map in the page, basemaps | [Image on the map](GEO-11/GEO-11-image-on-map-design.md) |
| Viewer, layers, sidebar, download, images without a position | [Layers and sidebar](GEO-1-layers-sidebar-design.md) |
| The package that runs GDAL | [GDAL package](../GEO-2/GEO-16/GEO-16-gdal-package-design.md) |
| Messages for failures | [Failure notice](../GEO-3/GEO-3-failure-notice-design.md) |
| Bands, range, ramps, classes, codes, hillshade | [Display settings](../GEO-32/GEO-32-display-settings-design.md) |
| Opacity, brightness, contrast, gamma, saturation | [Layer rendering](../GEO-44/GEO-44-layer-rendering-design.md) |
| Docker, data, settings | [Docker](../GEO-49/GEO-49-docker-image-design.md), and the [README](../../README.md) |
| NDVI of a parcel | [NDVI](../GEO-61/GEO-61-ndvi-parcel-design.md) |
| Colours of the land classes in a parcel | [Parcel colours](../GEO-69/GEO-69-parcel-colours-design.md) |
| The colours of the land classes that the user chooses | [Class colours](../GEO-69/GEO-69-class-colours-design.md) |
| Image details: the container `database`, its volume `geotiff-viewer-database`, `POSTGRES_PASSWORD` | [PostgreSQL](../GEO-56/GEO-56-postgresql-design.md) |

## The task

A web application where a user uploads GeoTIFF images, sees them in a list with thumbnails, and clicks a thumbnail to see the whole image.

Most browsers cannot display a GeoTIFF. It can also have more than 3 bands, 16-bit values, or be too large to download. So the server makes normal web pictures from it. The original file never changes.

The original task asked for a new tab for the whole image. The project owner chose a modal over the list on 25 December 2026. The address `/images/{id}` shows the same view as a full page.

The project owner makes the decisions. The tech lead grades the finished work, and has not seen a demo yet. The users are one person on a local computer, and viewers on the office network during the demo.

## Scope

- **Only if the owner asks for it:** zoom with two fingers on the plain picture, several uploads at once, restoring or permanently deleting an image.
- **Not included:** login and permissions, search and STAC catalogue, other formats, editing, analysis other than the NDVI of a parcel. Each design has its own list.

## Technology

| Choice | Reason |
| --- | --- |
| Go runs the GDAL command-line tools | Go has no equivalent of rasterio, and the tools need no C compiler. A slow command can be stopped, and a crash of GDAL does not stop the server |
| The standard `net/http` package | Its router supports methods and `{id}`, so no framework is needed |
| The layers `domain` (types and calculations), `service` (use cases), `api`, `store`, `raster` (image rules), `gdal` (commands) | The rules can be tested without HTTP, PostgreSQL or GDAL |
| PostgreSQL, with `github.com/jackc/pgx/v5` | Decided by the owner (GEO-56). The image details are in PostgreSQL, the files stay in a Docker volume. The library is maintained and needs no C compiler |
| React with Vite | Used in the course |
| No limit on the number of pixels | Decided by the owner. The limits of file size and time still apply |

## Upload and storage

1. The steps are: receive the file in parts, check it, read its data, make the large picture, make the thumbnail, save the record. The record is last, so the list never shows a broken image. One rare exception is in the known limits of the [README](../../README.md#known-limits): the answer of the database is lost.
2. If a step fails, the files are deleted. Exception: the server itself stops.
3. The upload goes to the disk in parts. The whole file is never in memory.
4. Files are saved under the generated `id` (a UUID), never under the name of the user. So `../../file.tif` cannot leave the data folder, and two files with the same name both stay.
5. The page checks that a file is chosen, that its name ends in `.tif` or `.tiff`, that it is not empty, and that it is not over the limit. The server checks again and does not trust the name: `gdalinfo -if GTiff` must open the file.
6. The progress bar shows how much is sent, and then that the server makes the pictures. The form cannot be sent twice.
7. Complex numbers are rejected, because they need special handling.

Speed target: the thumbnail of the 334 MB test image appears within 10 seconds after the upload.

## List, image page and delete

- Each item has the thumbnail with its real shape, the name, the upload time, the size in pixels and the number of bands. The newest is first. An empty list says `No images yet. Upload a GeoTIFF to start.`
- When the modal closes, the list is as before, with the same scroll position.
- An unknown address, or that of a removed image, shows "Image not found".
- A picture that fails shows `The picture could not be loaded.` A modal that cannot open shows `The image could not be opened. Reload the page to try again.` The list and a running upload stay.
- "Delete" first asks `Remove this image from the list? The file stays on the server.` It only sets `hidden` in the record. The files stay, so a wrong click loses nothing.

## The pictures of an image

These rules are for the thumbnail, the large picture, the zoom, and a layer with the display "Automatic".

1. **Bands.** First the bands named red, green and blue. Else the bands with these colour tags. Else bands 1, 2 and 3, with the note "Band order assumed". With one or two bands: the first band, in the colours of its colour table, or in grey.
2. **Colour table.** Its values are class numbers, not brightness: in grey, the classes 1 and 2 look black. So the colours of the file are used everywhere.
3. **Brightness.** 8-bit values stay as they are. Other types are stretched for each band from the 2nd to the 98th percentile, without masked, NaN and infinite values. Without this, a 16-bit image looks almost black. A band shown with its colour table is not stretched.
4. **Transparency.** The mask that GDAL gives for the first chosen band: declared NoData, alpha band or internal mask. A value that is not declared is never guessed as NoData. With two kinds of mask, only one counts.
5. **Size.** The file is read directly at the small size. A small image is never enlarged.
6. **Format.** WebP with quality 80: small files, with transparency. The research suggested PNG.
7. The large picture has at most 2048 pixels on its longest side. It uses the nearest pixel, so that the first read of a large file is not slower.
8. The thumbnail has at most 256 pixels. It is made from the large picture with averages: no second read of the file, and not grainy.

## The plain picture: zoom and pan

It is shown for an image that the map cannot draw, and when the map cannot be loaded.

- The page zooms the large picture. 0.2 seconds after the movement stops, the server cuts the visible area from the original file, with the same bands and brightness, down to single pixels. This happens only for an image over 2048 pixels. One cut took 0.6 seconds or less on images of 10,980 pixels, so these images need no tiles.
- The mouse wheel zooms. The point under the mouse stays in place, and the page does not scroll.
- Dragging moves the picture. It cannot be lost outside the frame.
- The smallest zoom shows the whole image. The largest shows one image pixel as 8 screen pixels.
- "+", "−" and "Fit" work with the mouse, the keyboard and touch. "Fit" and a double-click show the whole image.
- The blurry picture stays until the sharp one is here. If that fails, `The sharp picture could not be loaded.` shows, and zoom and pan still work.

## GDAL commands

The server does not start without `gdalinfo`, `gdal_translate`, `gdalwarp`, `gdaltransform` and `gdaldem`. The display settings need GDAL 3.11 or newer. Tested with 3.13.4 only. The exact commands of each case are in `internal/raster/testdata/commands.golden`.

**Upload**

1. `gdalinfo -json -if GTiff` reads the size, bands, names, colour tags, data type, NoData, CRS and pixel size. It fails if the file is not a TIFF.
2. `gdal_translate -if GTiff -ot Float64 -b ... -b mask,N -outsize ...` makes a small temporary GeoTIFF with the chosen bands. The last band is the mask. Grey repeats its band three times, because WebP needs 3 or 4 bands. `-outsize` is left out for an image that is small enough. Else it has the width and the height, at least 1 pixel each.
3. For types other than 8-bit, the small file becomes raw values (`-of ENVI`). Go calculates the percentiles, because GDAL has no direct option for them.
4. `gdal_translate -ot Byte -scale_1 ... -a_nodata none -colorinterp red,green,blue,alpha -of WEBP -co QUALITY=80` makes the large picture. Without `-scale` for 8-bit.
5. `gdal_translate -r average -outsize ... -of WEBP -co QUALITY=80` makes the thumbnail from the large picture.

**Zoom of the plain picture**

6. `gdal_translate -if GTiff -ot Byte -b ... -b mask,N -scale_1 ... -srcwin X Y WIDTH HEIGHT -outsize ... -a_nodata none -colorinterp red,green,blue,alpha -of WEBP -co QUALITY=80`. The bands and the scale are in `display.json` in the folder of the image, from the upload.

**Colour table.** Steps 2 and 6 first make a temporary GeoTIFF in colour, because `-expand` cannot write the mask as a band: `gdal_translate -if GTiff -of GTiff --config GDAL_TIFF_INTERNAL_MASK YES -b N -expand rgb -mask mask,N -a_nodata none`, with the size or the area of the step. The WebP is made from this file, without `-scale`. `display.json` then has `"palette": true`. An image that was uploaded before this rule does not have it and stays grey, until the file is uploaded again.

**Rules for all commands**

- Arguments go as a list, never through a shell. The name that the user gave a file is never in a command.
- Each command has a time limit, `GDAL_TIMEOUT`.
- Only the exit code decides if a command failed. GDAL printed an error for `multispectral_4band_cog.tif` and still succeeded.
- `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` is on for every command that opens the upload, directly or through a VRT. GDAL then reads only this file, and no files next to it. It is not on for the other commands: in step 3 it makes GDAL fail without a message.
- `GDAL_PAM_ENABLED=NO` is always on, so that GDAL writes no `.aux.xml` files.
- Temporary files are deleted after success and after failure.

## API

The addresses for the map, the tiles, the file, the numbers of a band, the display and the NDVI are in the designs of these parts. `GET /api/config` is in [Image on the map](GEO-11/GEO-11-image-on-map-design.md).

| Method and path | Does | Success | Errors |
| --- | --- | --- | --- |
| `POST /api/images` | Uploads one file, in the form field `file` | 201 with the image record | 400 `Choose a file to upload.`; 413 with the limit; 422 `This file is not a readable GeoTIFF or TIFF.`, `The image data in this file is damaged and cannot be read.` or `Files with complex numbers are not supported.` |
| `GET /api/images` | The list, newest first | 200 | |
| `GET /api/images/{id}` | One image record | 200 | 404 |
| `DELETE /api/images/{id}` | Hides the image. Deletes no files | 204 | 404 |
| `GET /api/images/{id}/thumbnail`, `/preview` | The small and the large WebP | 200 | 404 |
| `GET /api/images/{id}/region?x=&y=&width=&height=` | WebP of one area, in pixels of the original. At most 2048 pixels on the longest side, never enlarged | 200 | 400 the area is missing or not inside the image; 404 |

- An unknown or hidden image gives 404 `Image not found.`
- Any request can give 500, for the time limit of GDAL or an unexpected error.
- An error is `{"error": "..."}`, with a text for the user.

**Image record:** `id`, `original_name`, `uploaded_at` (UTC), `file_size`, `width`, `height`, `band_count`, `band_names`, `data_type`, `nodata`, `crs`, `pixel_size` and `bands_assumed`. `nodata`, `crs` and `pixel_size` can be null. The database also has `hidden`, which the API does not return. In a text, a zero byte or bytes that are not UTF-8 are saved as `�`.

## Data and safety

- **Use only synthetic or open data. Do not upload client or operational data.** There is no login, and the basemap provider learns which place is viewed.
- Use the app only on this computer, or on the office network for the demo. Never open it to the internet.

## Test files

The first six are in `testdata`. The Sentinel-2 images are in `E:\gis-onboard\reference\sentinel-2`, not in Git. The files for the NDVI are in [its summary](../GEO-61/GEO-61-ndvi-parcel-summary.md).

| File | What it is | The picture | On the map |
| --- | --- | --- | --- |
| `multispectral_4band.tif` | 4 bands, 16-bit, named blue, green, red, nir | Bands 3, 2, 1. The river is blue. The empty corner is transparent | Near 121.00° east, 14.80° north |
| `multispectral_4band_cog.tif` | The same without band names | Bands 1, 2, 3, "Band order assumed". The river is dark red, because the order is wrong | The same place |
| `multispectral_bad_no_crs.tif` | No CRS, NoData or band names | "No CRS detected", "Band order assumed". The corner is black | At 0,0, 480 metres east and south. Not the real place |
| `scene_a_no_crs.tif` | 8-bit, no CRS | Normal, with "No CRS detected" | At 0,0, 400 metres east and south. Not the real place |
| `scene_b_nodata.tif` | NoData at the borders | The top and right edges are transparent | Near 120.97° east, 14.83° north |
| `scene_c_utm.tif` | 8-bit | Normal | Near 121.06° east, 14.77° north |
| `S2A_51PTS_20240416_0_L2A_TCI.tif` | 334 MB, 10,980 x 10,980 pixels, with overviews | The whole scene. Both pictures took less than 2 seconds. A file without overviews is slower | Luzon |

The automated tests also make small files: with a colour table (8-bit, 16-bit, with NoData, with an internal mask, wider than 2048 pixels), a text file with the name `.tif`, a file over the limit, the same file twice, and an upload that is cancelled halfway.
