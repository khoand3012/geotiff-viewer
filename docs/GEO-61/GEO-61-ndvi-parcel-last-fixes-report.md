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
