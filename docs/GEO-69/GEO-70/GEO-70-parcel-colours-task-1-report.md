# GEO-70: a picture of the land classes with the NDVI (task 1 of GEO-69)

Date: 31 December 2026. Branch `parcel-colours`, BASE `2d4bfbb`. Status: done. The first version failed the review. See "Fixes after review", which replaces the concerns of the first version.

`GO` below is `docker compose -f compose.test.yaml run --rm --build go`.

## Step 1: tests first

- `domain`: `TestNDVIClassOfEachPixel` (the byte of each pixel at the limits, outside, without data; the counts of the bytes equal `Classes`).
- `raster`, new file `ndvi_picture_test.go`: exact size, extent and class of every pixel in EPSG:3857 (also past the edges, with a triangle, with south at the top, with east at the left); UTM and degrees; share of each class against `Classes`; no picture; a side above 4096; a cancel at each new command.
- `api`: `TestNDVI` checks `picture`.

`GO sh -c 'go test -count=1 ./internal/domain ./internal/raster ./internal/api'`, before the code:

```
internal/domain/ndvi_test.go:157:14: assignment mismatch: 2 variables but NDVI returns 1 value
internal/raster/ndvi_picture_test.go:46:41: undefined: domain.NDVIPicture
internal/raster/ndvi_picture_test.go:120:33: got.Picture undefined (type domain.NDVIResult has no field or method Picture)
--- FAIL: TestNDVI (0.40s)
    ndvi_test.go:80: picture = <nil>
```

The raster tests failed to compile, so their assertions were first seen to fail in step 2 and in the check below.

Changes to existing tests: `TestNDVI` of `domain` takes the second result (`got, _ :=`). `TestNDVI` of `api` counts 8 fields in place of 7, and its expected answer without pixels has `"picture": nil`. No assertion is weaker.

## Step 2: code

`domain.NDVI` returns the class of each pixel. `raster.classPicture` makes the picture. The API adds `picture`. `internal/service/ndvi.go` did not need a change: it passes the result on.

The first run failed in one case:

```
--- FAIL: TestNDVIPicturePixels/south_at_the_top (0.23s)
    ndvi_picture_test.go:141: pixel 0,0 has class 0, want 3
```

The picture was upside down. The warp with the outline already writes the values with north at the top and west at the left, also for such an image. So the class file gets the corners of that box, not of the first and last pixel of the window. One helper, `windowBox`, gives the box to both.

Check that the tests see a shift. For one run, a copy of the code moved the picture by half a picture pixel:

```
--- FAIL: TestNDVIPicturePixels/the_whole_image
--- FAIL: TestNDVIPictureOtherCRS/UTM
    ndvi_picture_test.go:227: pixel 16,5 is at 10.373,0.010 of the image: class 0, want 1
--- FAIL: TestNDVIPictureOtherCRS/degrees
```

Choices:
- The last `gdalwarp` has GDAL's normal precision (at most 0.125 pixel off), as the image tiles below it. With exact positions (`-et 0`), UTM images took about 0.5 s more (1.65-1.93 s against 1.17-1.47 s), and no test needs it.
- `gdalinfo` runs twice on the grid: once for the size, and once inside `gridExtent`. This keeps `place.go` as it is.
- `gdalwarp` writes the last file as ENVI, so no more command is needed to read the bytes.
- `Picture` is set only when `Valid > 0`.

## Step 3: time, memory and size

A temporary test (not committed) called `Renderer.NDVI` on images of 2000 x 2000 pixels (`long`: 8000 x 500), with a parcel over the whole image, so about 4,000,000 pixels. Each run had its own container. Old is `2d4bfbb`, one run. New is the final code, three runs. "Go peak" is `VmHWM` of the test program. The GDAL programs are not in it.

| Image | Time old / new (s) | Go peak old / new (kB) | `picture.png` in base64 |
| --- | --- | --- | --- |
| Random values, UTM | 1.25 / 1.33-1.45 | 319,648 / 331,956 | 1.41 MB |
| Random values, EPSG:3857 | 1.31 / 1.28-1.38 | 319,820 / 331,616 | 1.40 MB |
| Random values, 8000 x 500 | 1.03 / 1.15-1.22 | 319,736 / 327,216 | 0.37 MB |
| Sentinel-2, Luzon, April | 1.07 / 1.33-1.48 | 320,008 / 330,472 | 0.68 MB |
| Sentinel-2, Luzon, November | 1.02 / 1.24-1.31 | 319,920 / 330,532 | 0.76 MB |
| Sentinel-2, Italy | 0.97 / 1.19-1.22 | 319,924 / 330,088 | 0.36 MB |

- The picture adds 0.1-0.4 s, about 12,000 kB of peak memory and 0.4-1.4 MB to the answer. The design estimated 1-2 MB.
- The size is the difference of the JSON of `domain.NDVIResult` with and without the picture. The API answer also has the colours and names, under 200 bytes.
- The peak memory of the whole container (`memory.peak`, with GDAL and the file cache) was 833-845 MB old and new.
- The float slices need no extra step: they are free after `domain.NDVI`, and the peak stays near that of today.
- The temporary files grow by the class file and the picture file, at most a few MB each. This was not measured.
- The Sentinel-2 files were copies of those in `E:\gis-onboard\reference\sentinel-2`. The copies are removed. The owner's `data/` was not read.

## Step 4: checks

`make test` (the `docker compose ... up` form), on the final code:

```
== gofmt
== vet
== test
ok  	geotiff-viewer/internal/api	14.976s
ok  	geotiff-viewer/internal/config	0.035s
ok  	geotiff-viewer/internal/domain	0.014s
ok  	geotiff-viewer/internal/gdal	4.377s
ok  	geotiff-viewer/internal/gdal/gdaltest	0.101s
ok  	geotiff-viewer/internal/raster	51.192s
ok  	geotiff-viewer/internal/service	0.852s
ok  	geotiff-viewer/internal/store	14.253s
All checks passed.
```

`commands.golden` has no change.

## Not checked

- Web checks: `web/` did not change. The API has a new field, which the pages ignore until GEO-71.
- No test server and no look in a browser.
- Time and memory of the whole server under load.

## Concerns of the first version (corrected)

The first version of this section was wrong in two ways.

- It said that the brief makes a failure of the picture steps fail the request, also for this case. The brief says no such thing about a window that cannot be placed. The sentence came from the message that started the task.
- It described the 180 degree case as parcels that end at the line, with an error. The review showed more: parcels short of the line failed too, also large ones, and some requests succeeded with a picture about 40,068 km wide and no coloured pixel. There were other failures that the report did not name (below).

## Fixes after review

The owner approved a change of the approach: we calculate the grid of the picture, GDAL still moves the pixels. New rule: every parcel that got numbers before still gets them.

### Failures of the first version

| Finding | Failure |
| --- | --- |
| C1 | A window of 1 pixel: GDAL does not open a `classes.raw` of 1 byte |
| C2 | Thin windows with pixels that are not square: GDAL suggests a grid with 0 pixels on one side |
| C3 | 180 degree line: errors, or a picture of the whole world without colour |
| I1 | Pixels that are not square on the map were left out (window 3 x 200 became 1 x 200) |

### Tests first

New file `internal/raster/ndvi_grid_test.go`: thin windows (1 x 1 to 200 x 3) in nine grids, the 180 degree line in UTM zone 60, a pole inside the window (EPSG:3413 and 3031), and an image of the whole world. Against the first version:

```
ndvi_grid_test.go:119: 1 x 1: gdal_translate: ... classes.raw' not recognized as being in a supported file format.
ndvi_grid_test.go:119: 1 x 50: gdalwarp: ... Attempt to create 0x50 dataset is illegal
ndvi_grid_test.go:127: 3 x 200: 200 pixels of the image are in the picture
ndvi_grid_test.go:161: gap 0, side 50: 0 valid pixels, gdalwarp: ... Attempt to create 8x0 dataset is illegal
ndvi_grid_test.go:205: 1688 valid pixels, picture true, <nil>     (the pole: a picture around it)
```

The test of the whole world passed before and after. It guards the new code. The first form of the pole test did not put the pole in the window; it was corrected before the code.

### Code

`pictureGrid` in `internal/raster/ndvi.go` replaces `WarpVRT`, `Info` and `gridExtent`. One `gdaltransform` on the class file converts up to 20 points on each edge, and the pixel beside each. Extent and pixel side are as in the design. No picture: neighbour points more than half the world apart, `gdal.ErrNotConverted`, or an empty extent. Other errors stay errors. Three commands open the upload, as before.

- The number of pixels is `ceil(extent / side - 0.01)`: an EPSG:3857 image keeps its grid, and no picture pixel is larger than `side`.
- A class file of 1 byte gets a second byte. GDAL also writes 2 bytes for a picture of 1 pixel.

Test changes, both in tests of this task: `TestNDVIPictureCancelled` now expects exactly three picture commands (before: at least four). In the new helper `pixelsSeen`, a picture pixel within 0.01 of an image edge may have either class beside it. At first it was skipped, which hid the only picture pixel of some image pixels (3 x 200: 591 of 600).

### Checks

`make test` on the final code:

```
== gofmt
== vet
== test
ok  	geotiff-viewer/internal/api	14.694s
ok  	geotiff-viewer/internal/config	0.036s
ok  	geotiff-viewer/internal/domain	0.014s
ok  	geotiff-viewer/internal/gdal	4.344s
ok  	geotiff-viewer/internal/gdal/gdaltest	0.103s
ok  	geotiff-viewer/internal/raster	72.987s
ok  	geotiff-viewer/internal/service	0.848s
ok  	geotiff-viewer/internal/store	14.234s
All checks passed.
```

The raster tests take about 20 s longer than before, mostly the thin windows.

The reviewer's two probe files, run once on a copy of the new code: no error in any case. Near the 180 degree line, a parcel has a picture or none, and always its numbers.

### Time, memory and size

As in step 3. Old is `2d4bfbb` (one run), new is the final code (three runs).

| Image | Picture (pixels) | Time old / new (s) | Go peak old / new (kB) | `picture.png` in base64 |
| --- | --- | --- | --- | --- |
| Random, UTM | 2069 x 2076 | 1.13 / 1.30-1.35 | 320,180 / 332,080 | 1.42 MB |
| Random, EPSG:3857 | 2000 x 2000 | 1.14 / 1.27-1.34 | 320,100 / 331,632 | 1.40 MB |
| Random, 8000 x 500 | 4096 x 265 | 1.14 / 1.16-1.20 | 319,700 / 327,004 | 0.37 MB |
| Random, degrees at 70N | 1408 x 4096 | 1.33 / 1.27-1.34 | 319,828 / 333,444 | 1.03 MB |
| Random, grid turned 45 degrees | 2847 x 2849 | 1.26 / 1.36-1.37 | 319,844 / 335,852 | 1.47 MB |
| Sentinel-2, Luzon, April | 2022 x 2034 | 1.16 / 1.28-1.31 | 320,128 / 330,692 | 0.68 MB |
| Sentinel-2, Luzon, November | 2022 x 2034 | 1.09 / 1.21-1.25 | 319,820 / 330,476 | 0.77 MB |
| Sentinel-2, Italy | 2023 x 2029 | 1.11 / 1.16-1.22 | 319,716 / 329,940 | 0.36 MB |

The picture adds at most about 0.25 s, 16,000 kB of peak memory and 1.5 MB to the answer. `memory.peak` of the whole container was 839-848 MB old and 847-857 MB new.

### Limits that stay

- **4096 and pixels that are not square.** The cap on the longest side also counts for a large ordinary parcel there: at 70N in degrees, 2000 x 2000 pixels become 1408 x 4096, so about 3 of 10 columns are left out of the picture. The numbers are exact. The design names the cap only for long, thin parcels.
- **180 degree line.** A window that reaches it has no picture. The window of a turned grid is larger than the parcel, so a parcel can lose its colours while it is short of the line (seen: 30 m short, 3,000 m wide).
- **GDAL's normal precision** (at most 0.125 pixel off), as before.

## A large parcel far north keeps its columns

A decision of the leading session, inside the approach that the owner approved: each side of the picture has its own limit of 4096, in place of `domain.FitSize`, which made both sides smaller together. The extent is the same. A picture pixel can then be not square; the map stretches the picture over its extent. This replaces the first point of "Limits that stay" above. The long side is still cut to 4096, so it can leave pixels out.

### Tests first

`TestNDVIPictureKeepsTheShortSide` (100 columns, 2000 rows of 30 m) and the corrected `TestNDVIPictureMadeSmaller`, before the change:

```
ndvi_grid_test.go:154: size = 68 x 4096, want 100 x 4096
ndvi_picture_test.go:299: size = 4096 x 3, want 4096 x 4
```

`TestNDVIPictureMadeSmaller` expected the short side to shrink (5000 x 4 to 4096 x 3). It now expects 4096 x 4, and reads picture row 2 in place of row 1: the rows are now those of the image.

New tests that only guard the behaviour (they passed before the change):
- Thin windows with south at the top and with east at the left, in EPSG:3857 and UTM.
- `TestNDVIPictureOfATurnedGrid`: EPSG:3413, turned about 45 degrees. Numbers, coloured pixels, each with the class of its place.
- `TestNDVIPicturePastTheGlobe`: an orthographic image with a window past the edge of the globe. GDAL gives `ErrNotConverted`, so numbers and no picture.

No simple case gives an empty extent: the window holds corners of the outline, which are inside the world. That branch has no test.

### Checks and measurements

`make test` on the final code: `All checks passed.` (`internal/raster` 87 s).

As before, three runs, about 4,000,000 pixels:

| Image | Picture (pixels) | Time (s) | Go peak (kB) | `picture.png` in base64 |
| --- | --- | --- | --- | --- |
| Random, degrees at 70N | 2000 x 4096 (before: 1408 x 4096) | 1.41-1.59 | 335,400-336,000 | 1.45 MB (before: 1.03 MB) |
| Random, 8000 x 500 | 4096 x 518 (before: 4096 x 265) | 1.27-1.34 | 328,440-328,592 | 0.72 MB (before: 0.37 MB) |
| Random, UTM | 2069 x 2076 (no change) | 1.41-1.45 | 331,804-332,308 | 1.42 MB |

`web/` was not changed or checked.
