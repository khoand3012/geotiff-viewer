# GEO-34: Make tiles with chosen bands and range (task 2)

## Steps 1 and 2: `domain`

- Tests in `internal/domain/display_test.go`. They failed first: `undefined: domain.Display`.
- `display.go` (`Display`, `Check`, `Query`, `Key`) and `lookup.go` (`Lookup`, `Legend`). `go test ./internal/domain`: `ok`.
- Choices:
  - Numbers in `Query` have no exponent (`'f'` format). With `'g'`, 6e+21 has a `+`, which means a space in an address.
  - A grey legend of a range with low = high has one entry, `#808080`, so that it agrees with the map.
  - `domain.DisplaysFolder` names the folder `displays`: the raster and the service both need it.

## Steps 3 and 4: `gdal`

- Tests in `internal/gdal/lookup_test.go` and two new rows in `translate_test.go`. They failed first: `undefined: gdal.SetVRTLookup`, `unknown field Compress`.
- `SetVRTLookup` in `vrt.go`; `TranslateOptions.Compress` (`-co COMPRESS=DEFLATE`) and `NoPosition` (`-co PROFILE=BASELINE`) for `picture.tif`. `go test ./internal/gdal`: `ok`.
- Checked first by hand with GDAL: a LUT with one entry works; a VRT whose source is gone ends `gdalwarp` with exit code 1.
- Found: GDAL keeps the `<ColorTable>` of a palette band in the VRT, and GeoTIFF then prints `ERROR 1: Unable to export color table` (exit code 0). `SetVRTLookup` removes the table from the picture bands.
- `NoPosition` is needed: `picture.tif` would otherwise keep the CRS of the image, and `CopyVRTPosition` adds the position to a `base.vrt` that must have none.

## Step 5: the loop over the levels

- `writeVRTs` now uses `writeLevels` and `writeLevel` in `place.go`. `go test ./internal/raster`: `ok` (78 s), `commands.golden` unchanged.

## Steps 6 and 7: `raster`

- Tests in `internal/raster/display_test.go`; `display.go` has `PrepareDisplay` and `DisplayTile`; `tile.go` has `tile`, used by both.
- I wrote `display.go` while the step 5 run was still busy, before I saw the new tests fail. I then moved it aside: the tests failed with `PrepareDisplay undefined`. With it they pass: `ok` (13 s).
- The alpha-band case fails when the mask fallback is switched off (`pixel (297,495) = [0 0 0], want alpha 0`).
- `commands.golden` has two new cases at the end: 212 lines added, 0 changed. `display` is new in `randomPart`; no new option in `optionValues`.
- Choices:
  - The mask is that of the first band of the display, as the automatic picture does. **One addition:** when that band is the alpha band, it gets the mask of the automatic picture, because GDAL has no mask for the alpha band itself and hidden places would show.
  - `PrepareDisplay` does not use `p` (the signature of the brief): it reads the file for the size and the position, as `PrepareMap` does.
  - The temporary folder is `displays/display-*`, as deep as the final one, so that the relative paths to the image are right while the picture is made.

## Steps 8 and 9: `service`

- Tests in `internal/service/display_tiles_test.go`; the fake renderer in `service_test.go` got the two new functions. They failed first: `s.Display undefined`.
- `Display` and `DisplayTile` in `displays.go`; `Tile` in `maps.go` shares its checks and its tile command with them. `go test -count=1 ./internal/service`: `ok`.
- Choices:
  - Making, touching and removing take the key `displays/{id}`, not the lock of the image (your decision). The design and step 9 of the plan still say "lock of the image".
  - A display that is there needs no lock, so the visible map does not wait while another display is made. Its time is then noted only when the lock is free.
  - A tile that fails and whose folder is gone is made once more. This covers a display that is removed while its tiles are read.
  - A removed folder is renamed to `old-{key}`; what a removal leaves is removed the next time.

## Steps 10 and 11: `api` and all Go checks

- Tests in `internal/api/display_tiles_test.go`. They failed first with 404 `Not found.` (no route). One expected text of mine was then wrong (JSON writes `&` as `\u0026`, also the first one).
- `parseDisplay` and `GET /api/images/{id}/display` in `display.go`; `tiles.go` uses the same function for a tile with more than `v` in its address.
- Choices:
  - A tile "has settings" when its address has any parameter other than `v`, or a query that does not parse. So `?v=1&foo` is 400 now; before it gave the automatic tile. The app makes no such address.
  - `/display` of an image that is not on the map: 404 `Not found.`; a tile of it: 404 `This map tile does not exist.`, as without settings.
- `gofmt -l cmd internal`: nothing. `go vet ./...`: nothing. `CGO_ENABLED=0 go test -count=1 ./...`, four runs:

| Run | Result |
| --- | --- |
| 1 | `api` FAIL: `TestDisplay` got one 500 `Something went wrong`; all other packages `ok` |
| 2, 3 | all `ok` |
| 4 | `raster` FAIL: `TestPrepareMapMetadataNotUTF8`, `rename …\map-3529565248 …\map: Access is denied.`; all other packages `ok` |

- Run 4 fails in the present `PrepareMap`, in a test that I did not change: Windows sometimes refuses to rename a folder that was just written (probably a virus scanner; not proven).
- The 500 of run 1: **cause not proven**, I had filtered the log line out. `TestDisplay` passed 12 times alone afterwards. The same refused rename in `PrepareDisplay` or `PrepareMap` would give this answer.

## Known limits

- The mask is that of the automatic picture: a file with an internal mask and NoData shows its NoData pixels, and a file with an alpha band and NoData shows the places that only the alpha hides. For `rgb`, only the first band gives the mask.
- A preparation that fails leaves no folder, but a crash of the server can leave `displays/display-*`. Nothing removes it, as for `map-*` now.

## Not checked

- No server and no browser: the API is tested in the test process.
- `web/`: not changed.
- Two requests at the same time and a removal during a read are tested with a fake renderer, not with GDAL.
- "A hidden image" of step 8 is tested in the API (404 `Image not found.`): the service gets a record only for an image that is not hidden.
- Only Windows.

## Fixes after review

- The legend of a grey display has the kind `ramp`, not `grey`: the design has only ramp, classes and codes. Tests corrected first; they failed with `Kind:grey`.
- A refused rename of a display folder (`os.ErrPermission`) is tried again after 20, 50, 100, 200, 400 and 800 ms (`renameRetry` in `raster/display.go`). `rename_test.go` failed first with `undefined: renameRetry`. `PrepareMap` is not changed: it needs its own ticket.
- A `small.vrt` that cannot be removed no longer fails the preparation. No test: the failure cannot be made from outside.
- A long comment line in `tile.go` is wrapped.
- Design ("Files") and step 9 of the plan: the displays of an image have their own lock. Design, "Known limits": the precision of the lookup table for a very narrow Float64 range (from the review; I did not check it).
- `gofmt -l cmd internal`: nothing. `go vet ./...`: ok. `CGO_ENABLED=0 go test -count=1 ./...`, once: all packages `ok`. No 500 and no refused rename in this run.
