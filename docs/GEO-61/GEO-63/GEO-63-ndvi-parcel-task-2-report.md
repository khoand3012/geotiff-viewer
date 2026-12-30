# GEO-63: the NDVI of an outline (task 2 of GEO-61)

Date: 30 December 2026. Branch `ndvi-parcel`, BASE `defa9ef`.

`GO` below is `docker compose -f compose.test.yaml run --rm --build go`.

## Step 1 and 2: `domain`

Tests first, in `internal/domain/ndvi_test.go`. `GO go test -count=1 ./internal/domain`:

```
internal/domain/ndvi_test.go:12:20: undefined: Outline
internal/domain/ndvi_test.go:16:10: undefined: Point
FAIL	geotiff-viewer/internal/domain [build failed]
```

Then `internal/domain/ndvi.go`. Same command:

```
ok  	geotiff-viewer/internal/domain	0.011s
```

Choices:
- A corner that is there twice in a row, also the first corner again at the end, is `This parcel is not valid.`, not "crosses itself".
- "Marked" follows the brief: a NIR colour tag alone (no name, no red, green or blue) does not mark the file. A file with `nir` but no `red` gets `Red 0, NIR 0`, as rule 4 says.
- "3 and 4" are the third and fourth usable bands. This is bands 3 and 4 unless an alpha or colour table band comes before them.

## Step 3: `gdal`

Tests of `-i`, `-cutline`, and grey for four bands. The test of `Gray` with one band was there and is not changed. `GO go test -count=1 ./internal/gdal`, first:

```
internal/gdal/transform_test.go:91:48: unknown field Inverse in struct literal of type gdal.TransformOptions
internal/gdal/warp_test.go:84:21: unknown field Cutline in struct literal of type gdal.WarpOptions
```

After `Inverse`, `Cutline` and `Gray` for each band:

```
ok  	geotiff-viewer/internal/gdal	4.118s
ok  	geotiff-viewer/internal/gdal/gdaltest	0.103s
```

## Step 4 and 5: `raster`

Tests first, in `internal/raster/ndvi_test.go`: `testRenderer.NDVI undefined` (build failed). Then `internal/raster/ndvi.go`. `GO go test -count=1 -v -run NDVI ./internal/raster`:

```
--- PASS: TestNDVIKnownNumbers
--- PASS: TestNDVIPastTheEdges      (all four edges, with and without NoData)
--- PASS: TestNDVINoDataInOneBand
--- PASS: TestNDVIAlphaBand
--- PASS: TestNDVISmallerThanAPixel
--- PASS: TestNDVIOutside           (7 cases, also another continent)
--- PASS: TestNDVITooLarge          (a box of exactly 4,000,000 pixels is measured)
--- PASS: TestNDVIChoice
--- PASS: TestNDVICommands          (EMPTY_DIR and -if GTiff, no file left, cancel, time limit)
ok  	geotiff-viewer/internal/raster	6.174s
```

All three known results came out as in the brief, with the first one's standard deviation, min, max and classes.

Choices:
- The limit in hectares needs `Placement.Resolution`. `NDVI` gets no placement, so it finds it with `position`, only when the parcel is too large. An image that is not placed, or a limit below 1 hectare, gives 1.
- "Two digits" means two significant digits.
- "Different NoData in red and near infrared" is tested as a pixel without data in only one band: a GeoTIFF has one NoData value for the file.

## Step 6: `service`

Tests first, in `internal/service/ndvi_test.go`: `s.NDVI undefined` (build failed). Then `internal/service/ndvi.go`, both methods in `Renderer`, and in `fakeRenderer`. `GO go test -count=1 ./internal/service`:

```
ok  	geotiff-viewer/internal/service	0.794s
```

Choices:
- The order of the checks is: outline, band numbers, availability, usable bands. So an image without NDVI answers 422 also when both bands are 1.
- The band check reads the file (`NDVIChoice`) before the calculation waits for its turn.
- A calculation takes its own lock and then one of the places of the tile commands.

## Step 7: `api`

Tests first, in `internal/api/ndvi_test.go`. All failed with `404 Not found.`, because the addresses were not there. `TestNDVICancelled` then failed only because of an error in its set-up (413), so it was checked in another way, below.

## Step 8: implement, check

`internal/api/ndvi.go`, the routes and the errors in `api.go`. `GO go test -count=1 -run NDVI ./internal/api`:

```
ok  	geotiff-viewer/internal/api	1.910s
```

To see that the cancel test can fail: the handler was changed for one run to decode the JSON without reading the body to its end, with 50 KB of spaces after the JSON in the test.

```
--- FAIL: TestNDVICancelled (10.26s)
    ndvi_test.go:208: the calculation ended with <nil>, want context.Canceled
```

The real handler was then put back. All Go checks, `GO`:

```
== gofmt
== vet
== test
ok  	geotiff-viewer/internal/api	14.294s
ok  	geotiff-viewer/internal/config	0.038s
ok  	geotiff-viewer/internal/domain	0.014s
ok  	geotiff-viewer/internal/gdal	4.625s
ok  	geotiff-viewer/internal/gdal/gdaltest	0.095s
ok  	geotiff-viewer/internal/raster	44.635s
ok  	geotiff-viewer/internal/service	0.805s
ok  	geotiff-viewer/internal/store	0.286s
All checks passed.
```

`commands.golden` has no change.

Choices:
- "100 KB" is 102,400 bytes.
- A corner that is not two numbers, also `null`, is `This parcel is not valid.`
- A request without `red` or `nir` reads as band 0: 404 `Not found.`

## Not checked

- The web part: it did not change.
- No test server and no call from a browser. The API tests call the handler, and `TestNDVICancelled` uses a real HTTP connection.
- The memory of a parcel at the limit was not measured. From the sizes: about 320 MB in the Go program, and about 450 MB of temporary files on disk, removed at the end.
