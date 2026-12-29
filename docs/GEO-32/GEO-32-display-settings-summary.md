# Display settings: summary

Branch `display-settings`, 29 December 2026. [Design](GEO-32-display-settings-design.md), [plan](GEO-32-display-settings-plan.md).

## What was built

- A layer on the map has a "Display" button (palette icon). Its panel changes how the layer is shown: Automatic, Colour, Grey, Colour ramp (smooth or 3 to 9 classes), Codes or Hillshade.
- The legend is below the layer in the list.
- The server makes the tiles with GDAL. The settings are in the address of the tiles, so other users and the list of images do not change.
- New tool for the server: `gdaldem`. GDAL 3.11 or newer is needed. No new package in Go or in the web part.

## Checks

| Check | Result |
| --- | --- |
| All Go tests, `go vet`, `gofmt` | Pass, no findings |
| Web tests and lint, type check and build | 569 tests pass, no findings |
| Commands of the automatic display | No line of `commands.golden` was changed or removed |
| Tiles over HTTP: the seven files of section 9, and three synthetic ones, with each type that fits, at three zooms | 210 tiles, all delivered |
| Browser | Every type at least once, two layers with different displays, mouse, keyboard, 375 pixels wide. Class and code tiles had only the colours of the legend |
| Reviews | Each task, the whole branch, and the fixes: no critical or important finding is open |

Times on the 334 MB image (10,980 × 10,980 pixels), on the owner's computer:

| Step | Time |
| --- | --- |
| Numbers of one band, first time only | 5.3 s. Three bands together: 6.1 s |
| Prepare a display | 1.3 s for Colour, Grey and a smooth ramp, 1.5 s for hillshade, 3.0 s for codes, 3.4 s for quantiles |
| 12 tiles at once | 0.4–0.7 s for Colour, Grey, ramp and classes, 0.4–1.1 s for codes, about 1–1.2 s for hillshade |

**Not checked:**

- A real elevation file: hillshade was tried on a synthetic one, and on images that are not elevation.
- Each file with each type by eye. The tiles were asked for by a script, which looks only at the status.
- A real screen reader, a touch screen, the colour window of the browser (its events were simulated), and a GDAL version other than 3.13.4.
- One Go test (`TestDisplay`) failed once during task 2 with status 500. The cause was not proven. A retry for a refused rename on Windows was added, and it was not seen again.

## Decisions

| Decision | Cost if wrong |
| --- | --- |
| Band numbers never use the overviews of a file, because these can hold averages | More reading, once for each band |
| Infinite values and NoData are removed with GDAL's `reclassify` | GDAL 3.11 or newer is needed |
| A display uses the same mask as the automatic picture | Files with two kinds of masks can show hidden places, as today |
| Automatic ranges are rounded, so that the field, the address and the legend agree | The ends move by at most a thousandth of the range |
| A failure while the panel is closed is shown in the row of the layer | Small |
| All light directions of a band share one folder | Small |
| Hillshade tiles use `-et 0`, else they do not fit at the edge of the data | 0.04 s for each tile, more than 1 s with many control points |
| Displays have their own lock, and each band has its own | More commands at the same time, at most 8 |
| An unknown name in the address of a tile gives 400 | None seen |

## Open points

- A band with more than 98% of one value is one flat colour with 2–98%. Min–max shows it. The owner decides.
- A diverging ramp with quantiles has its neutral colour at the middle class, not at the middle value. The owner decides.
- `ramps.ts` is compared with the server only by a Go test. The table of checks in the skill `build-plan` does not say so yet.
- Proposed tickets: retry a refused rename in `PrepareMap`, remove folders that a crash leaves, give the page the bands of the automatic display, check the GDAL version at the start.
- The other limits are in the [design](GEO-32-display-settings-design.md#known-limits).
