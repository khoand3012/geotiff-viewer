# GEO-63, GEO-64, GEO-65: fixes after the last review of the branch

Epic GEO-61. Branch `ndvi-parcel`.

## Server (GEO-63)

Each new test failed for the right reason before the fix, except the one of M5.

| Finding | Fix | Test that proves it |
| --- | --- | --- |
| M1: an image of the Moon was available, then 500 | `NDVIChoice` warps to a VRT as the map does; a GDAL failure is `no_position` | `raster.TestNDVIChoice/the_Moon`, `api.TestNDVIGDALCannot` |
| M2: "Cutline polygon is invalid" was 500 | `gdal.ErrInvalidCutline`, only for this message, becomes `domain.ErrCrosses` (400) | `gdal.TestWarpInvalidCutline`, `raster.TestNDVICutlineRefused`, `api.TestNDVIGDALCannot` |
| M3: longitudes from 0 to 360 gave 0 pixels | `no_position` for an image in degrees that reaches past -180 or 180, with 1e-6 degrees for rounding. No shift | `raster.TestNDVIChoice` (0 to 360, past 180 east and west, whole world, rounded world), `api.TestNDVIGDALCannot` |
| M5: no test of an internal mask | Test only. It passed at once. With the mask bands removed from a copy of the code, it failed (16 valid, want 12) | `raster.TestNDVIInternalMask` |
| M6: the band choice had no job place | It takes one, and gives it back before the calculation asks for its own | `service.TestNDVIChoiceWaitsForAPlace`, `service.TestNDVIWithOnePlace` |

Check: `docker compose -f compose.test.yaml run --rm --build go` ended with `All checks passed.`

Note on M3: a grid whose edges are half a pixel past 180 (cell centres at -180 to 180) is also refused.

## Page (GEO-64, GEO-65)

| Finding | Fix | Test that proves it |
| --- | --- | --- |
| N1: all results were asked at once | One result request at a time, in the order in which the results were first wanted. Band requests are as before | `parcels.test.ts`, "the requests for results" (6 tests: answer, failure, removed parcel, removed layer, new bands, band requests) |
| N2: no limit of corners in the drawing | `maxPoints: 1000`. The 1,000th corner ends the drawing with 1,000 corners | `mapSetup.test.ts`, "takes 1,000 corners, and then ends the drawing" (mouse events) |
| N3: a 500 lost the text of the server | The text of the server when there is one. "Try again" for 500 and higher and for network errors | `parcels.test.ts`, "shows the text of a 500, and has a new try", "has no new try after a failure below 500 without a text" |
| N4: the text for failed bands was twice | `NdviTab.tsx` uses `BANDS_FAILED` | No new test: the text does not change, and `NdviTab.test.tsx` checks it |

Changes to existing tests in `parcels.test.ts`:

- Three tests expected several requests at once. They now answer one before they look for the next: "calculates the missing results of all parcels for another image", "replaces only the results of an image for its new bands, not with an old answer", "waits for "Use these bands" for an image whose fields were changed". They check the same things.
- "can try again after a 500" now sends a 500 without a text, because a text is now shown. The new test above covers a 500 with a text.

Checks in `web/`: `npm test` (27 files, 822 tests passed), `npm run lint` (no findings), `npm run build` (passed).

Not checked: a real browser. `REQUIREMENTS.md`: the server commit corrected the meaning of `no_position` there. After that, the instruction was not to edit the file, so it was not touched again.
