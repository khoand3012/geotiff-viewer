# GEO-70: a picture of the land classes with the NDVI (task 1 of GEO-69)

Date: 31 December 2026. Branch `parcel-colours`, BASE `2d4bfbb`. Status: done, with the concerns at the end.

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

## Concerns

1. **A parcel on the 180 degree line can now fail.** On a projected image that crosses that line (tried: UTM zone 60), a parcel that ends at the line gets the error below, and so no numbers. Before, it got numbers. It comes from the new `gdalwarp` of the class file. The brief says that a failure of the picture steps fails the request, so this was not changed.
   ```
   gdalwarp: GDAL reported a failure: exit status 1: ERROR 1: Attempt to create 11x0 dataset is illegal
   ```
2. **Edge of the picture.** GDAL's own grid can end up to half a picture pixel inside the window at the east or south side (seen with a large pixel in degrees: 10 degrees wide). On parcels of 20 to 300 pixels of the UTM test image, every corner was inside the extent.
