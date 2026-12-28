# A separate package for GDAL: summary

28 December 2026. Branch `gdal-package`, commits `71e52df` to `2fcf5ef`, after `image-on-map` (`98ec24d`). Not merged and not pushed.

[Design](../superpowers/specs/2026-12-28-gdal-package-design.md) · [Plan](../superpowers/plans/2026-12-28-gdal-package.md)

## What was built

The program runs GDAL only through the package `internal/gdal`. It has typed Go functions: `Info`, `Translate`, `Warp`, `WarpVRT` and `Transform`. `internal/raster` keeps our own rules: bands, brightness, zoom levels and map position.

| Part | Commits | Report |
| --- | --- | --- |
| Record the present commands | `71e52df`, `c88a99f` | [Task 1](gdal-package-task-1-report.md) |
| The package | `ace0cec`, `985e529` | [Task 2](gdal-package-task-2-report.md) |
| `raster` uses the package | `a1168e7` | [Task 3](gdal-package-task-3-report.md) |
| Limit, documents and comparison | `da2cb48`, `830674c` | [Task 4](gdal-package-task-4-report.md) |
| The map position opens an upload only as GeoTIFF | `9bbcb4e` | [Task 5](gdal-package-task-5-report.md) |
| Fixes after the last review | `2fcf5ef` | [Task 5, last section](gdal-package-task-5-report.md) |

## Checks

- **Same commands:** a recording of 88 GDAL commands was the same before and after the move. Task 5 then added `-if GTiff` to 12 of them, on purpose.
- **Same files:** the old and the new program gave the same 153 answers and the same 61 stored files, byte for byte, for 9 images. Each program can read the data folder of the other.
- **The limit:** `TestOnlyHere` fails when a file outside `internal/gdal` imports `os/exec`, or when the program imports the test helper `gdaltest`.
- On `2fcf5ef`: all Go tests and `go vet` pass. On `830674c`: 162 web tests and the build pass, and an image is shown in the right place in a browser. No web file changed after that.
- Every part had an independent review, and the whole branch had one more.

**Not checked:** the large Sentinel-2 file (its test is skipped, because the file is not on this computer), and the images in `data/`, which belong to the owner.

## Decisions made during the work

| Decision | Why | Cost if wrong |
| --- | --- | --- |
| The branch starts from `image-on-map`, without a merge | That branch is not merged yet and changes the same files | None |
| Two small points of the Task 3 review were fixed in Task 4 | Same files | None |
| Three small points of the Task 4 review were fixed together with Task 5 | The comparison was repeated there | None |
| One inexact sentence in the requirements was fixed after the last review | A document only | None |
| All six points of the last review were fixed, also the small ones | One test, comments, documents and one text in the log | None |
| The points that the last reviewer did not judge stay as they are | They are documented, not new, or asked for by the design | A small cleanup later |

## Open point, not caused by this work

Once, the old program could not rename the finished map folder of an image on Windows: `Access is denied`. It is in one log of the comparison runs. The map request fails, nothing wrong is saved, and the next request tries again. The cause is not known. The code is still the same, so it can happen again. A possible fix is to try the rename again for a short time.

## Known limits

- `TestOnlyHere` finds only `os/exec`. It does not find `os.StartProcess`.
- Another GDAL version can change some numbers in `commands.golden`. The README says what to do.
