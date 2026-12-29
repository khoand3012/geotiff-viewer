# GEO-38: Show elevation as hillshade (task 6)

Branch `display-settings`, base `5f7f778`.

## Step 1: `domain`

- New: `DisplayHillshade`, `Light{Azimuth, Altitude, Exaggeration}`, `Display.Light`, `LatitudeFactor`.
- The address is `type=hillshade&band=1&azimuth=315&altitude=45&z=1`. `-0` is written as `0`.
- `Display.Key` leaves out the light, so a new direction uses the same folder and not one of the 10.
- Codes above 2^53 or below −2^53 are refused (leftover).
- `TestRampStops` moved to `ramps_test.go`. New there: `TestRampsOfThePage` reads `ramps.ts` and compares names and colours. It needs `export_test.go` to see all names of the table. `web/.../ramps.test.ts` is deleted. The comments in `ramps.ts` and `ramps.go` did not name it.
- Tests first: the package did not build (`undefined: domain.DisplayHillshade`, `domain.Light`, `domain.LatitudeFactor`). After the code: `ok geotiff-viewer/internal/domain`.

## Step 2: tests with GDAL

- `raster/hillshade_test.go`: slopes, flat land 181, internal mask, alpha band, NoData, NaN as NoData (also at reduced sizes), the alpha band as elevation, tile borders (also with control points), temporary files after a late command.
- `gdal`: arguments of the new options, `Check` names `gdaldem`.
- Tests first: both packages did not build (`c.Hillshade undefined`, `testRenderer.shade undefined`).
- Mutation: with a margin of 0 pixels the border test failed.

## Step 3: server

- `gdal`: `Hillshade`, `WarpOptions.DataType`, `NoData`, `PixelSpace`, `Compress`, `Exact`, `TranslateOptions.Gray`, `Bilinear`, `gdaldem` in `Check`. No script or CI file lists the tools. `README.md` is task 7.
- `raster`: level files are Float32 with `-mask mask,N` and no lookup table. A tile runs the three commands of the design. Temporary files are in a folder `hillshade-*` beside the tile.
- `api`: all three numbers are required for a hillshade and refused for other types.
- `commands.golden`: 288 lines added, none removed or changed.

Choices and findings:

1. **`-et 0` on the first command** (not in the design, now written there). With GDAL's default the border test gave a largest difference of 151 of 255 (123 pixels, level 1) and 2 (`base.vrt`). With control points, `-et 0.001` and `-et 0.0001` still gave 2. With `-et 0` it is 0 in all cases.
   Time of the first command, average of 3 runs:

   | | default | `-et 0` |
   | --- | --- | --- |
   | UTM | 0.13 s | 0.17 s |
   | 210 control points | 0.09 s | 1.34 s |

2. **`picture.tif`** is made by `gdalwarp` in pixel space (`-to SRC_METHOD=NO_GEOTRANSFORM`, same for `DST`). A GeoTIFF without a position (`PROFILE=BASELINE`) loses the NoData. `base.vrt` keeps `<NoDataValue>-99999</NoDataValue>`, and takes the position as before.
3. The elevation VRT gets `-colorinterp gray`, so that an alpha band chosen as elevation is not read as a mask.

Known limits (rare files):

- NaN or infinite elevation that is not declared as NoData: `gdaldem` leaves the pixel and its neighbours transparent.
- A valid elevation of exactly −99999 counts as no data.
- A partly transparent alpha pixel is opaque in a hillshade.

## Steps 4 and 5: page

- Sliders "Direction" and "Height" with their number. The request goes out on the native `change` event. "Exaggeration" is a text field, applied as the others.
- The light is kept for each layer until Reset. A hillshade asks for no numbers before it draws.
- Changing the type keeps the band between grey, ramp, codes and hillshade. From Automatic or Colour a hillshade starts with band 1, as codes do.
- Tests first: 20 failed, 96 passed. After the code, `src/image/sidebar`: 244 passed.
- Leftovers: the test for one `/bands/1` request passed at once (the code was already right). The test "asks for the numbers of the chosen band when it opens" is now "does not ask again for numbers that it has, when it opens again".
- Start colours: the greys after the first 8 are replaced. Indices 0–14 are as before, there are 256 different colours, and the nearest to `#cccccc` is 22 away (before: 1.7).

## Checks

Run once at the end, Go (`CGO_ENABLED=0`) and web at the same time. Every command ended with exit code 0.

| Command | Result |
| --- | --- |
| `go test ./...` | all packages `ok` (`internal/raster` 137 s); `cmd/server` has no tests |
| `go vet ./...` | no output |
| `gofmt -l cmd internal` | no files |
| `npm test` | 22 files, 567 tests passed |
| `npm run lint` | no findings |
| `npm run build` | built |

No rename failure ("Access is denied") occurred.

Not checked:

- Nothing in a real browser: the look of the panel, the sliders and the keyboard. jsdom does not move a slider with arrow keys, so the test sends the events that a browser sends.
- No server was started.
- The time of a whole view in the running app, and a real elevation file.
