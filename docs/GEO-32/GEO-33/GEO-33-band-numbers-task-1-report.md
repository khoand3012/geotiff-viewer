# GEO-33: Give the numbers of a band (task 1)

29 December 2026. Status: **NEEDS_CONTEXT**. Steps 1, 2 and a part of step 6 are built. Steps 3 to 8 wait for the owner's decision on the points below. GDAL 3.13.4.

## Probe of `gdalinfo -stats` (before any code)

Small files in the temporary folder, `GDAL_PAM_ENABLED=NO`. "Brief VRT" is `gdal_translate -q -of VRT -b 1 -mask mask,1 -a_nodata none`, then `gdalinfo -json -stats`.

### A. Infinite values are not left out

| Values | STATISTICS_MINIMUM | MAXIMUM | MEAN | STDDEV |
| --- | --- | --- | --- | --- |
| 1 2 NaN 5 | 1 | 5 | 2.6667 | 1.6997 |
| 1 2 inf 5 | 1 | inf | -nan(ind) | -nan(ind) |
| 1 2 -inf 5 | -inf | 5 | -nan(ind) | -nan(ind) |
| only inf | inf | inf | inf | 0 |
| only NaN | none ("no valid pixels", exit 0) | | | |

NaN is left out. Infinite values are not. In the JSON they are the texts `"Infinity"` and `"NaN"`. The API could not write them as JSON numbers.

### B. The brief's VRT counts NoData pixels

100 x 100 Float32, 30 columns -9999 (declared NoData), the others 5:

| Command | min | max | mean |
| --- | --- | --- | --- |
| `gdalinfo -stats` on the file | 5 | 5 | 5 |
| Brief VRT | **-9999** | 5 | **-2996.2** |
| The same without `-a_nodata none` | 5 | 5 | 5 |

The VRT has a correct mask band, but GDAL takes the statistics from the source band, and `-a_nodata none` then loses the NoData. An internal mask and a UInt16 alpha band are left out also with the brief's command. So the brief's check (internal mask) passes and does not show this.

Without `-a_nodata none`: NoData, internal mask and a file with both (NoData 5 and a mask) gave the right numbers.

### C. The JSON fields are rounded to 3 decimals

All pixels 0.000123456: `"minimum":0.0`, `"maximum":0.0`, `"mean":0.0`, `"stdDev":0.0`. The band metadata `STATISTICS_MINIMUM` and so on has `0.00012345600407571`. The brief says to read `minimum`, `maximum`, `mean` and `stdDev`. For reflectance data these are wrong or coarse.

### Side files

No `.aux.xml` appeared next to any input. GDAL writes the statistics into the VRT itself, which is our temporary file.

## Decisions needed

### 1. NoData (B)

The plan's step 4 command is wrong for NoData files. Suggestion: the same command **without `-a_nodata none`**. No other option is needed.

### 2. Infinite values (A)

| Option | What it is | Cost and risk |
| --- | --- | --- |
| **A (suggested)** | Keep `gdalinfo -stats`. Only when a result is not finite, run it again on a derived VRT that uses GDAL's own pixel function `reclassify` with `-inf=NO_DATA; inf=NO_DATA; default=PASS_THROUGH` | Normal files cost nothing more. A new VRT that we write, and a second command for such files. The declared NoData must be in the mapping, and the mask needs a `MaskBand`. Needs GDAL 3.11 or later |
| B | Calculate the four numbers in Go from a raw copy of the band | Replaces the library with our own code. About 1.9 GB of temporary disk and 1.7 s for 10,980 x 10,980 (value and mask as Float64) |
| C | Accept it as a known limit and change the criterion | Weaker criterion. The answer for such a file must still be defined (error, or numbers of the small version) |

Checked for A: internal mask with infinite value (got min 1, max 5, mean 3, as wanted), and NoData with infinite value (the same). Not checked: all three together, NaN as declared NoData, integer types (they cannot hold infinite values).

Not possible here: an `expression` pixel function (this GDAL build has no muparser and no ExprTk). `-a_nodata inf` removes only one of the two infinite values.

### 3. Precision (C)

Suggestion: read the `STATISTICS_*` metadata of the band from the same `gdalinfo -json -stats` output, not the rounded fields. It is the same command and no change of the approach, but it is not what the brief says.

## Also found, for the owner to know

A file with **both** an internal mask and a NoData value: `mask,1` holds only the internal mask. The statistics are right (GDAL uses both), but the small version of step 6 would count the NoData value in `low`, `high` and `codes`. The present preview and its brightness use the same mask. I have not decided anything here. A fix in step 6 would be to skip the declared NoData value in Go too.

## Step 1 and 2: `domain.Codes`

Test first, `internal/domain/numbers_test.go`:

```
internal\domain\codes_test.go:48:11: undefined: Codes
FAIL	geotiff-viewer/internal/domain [build failed]
```

(The file was renamed to `numbers_test.go` after this run.) Then `internal/domain/numbers.go`; `TestCodes` passed, 10 cases.

Choices: a whole number above 2^53 gives nil, because it cannot be kept exactly. A band without any value gives nil.

## Step 6, the independent part: `NoOverviews`

`TranslateOptions.NoOverviews` gives `-oo OVERVIEW_LEVEL=NONE`. Test first (`unknown field NoOverviews`), then `TestTranslate*` passed. Not checked with real overviews: that is the raster test of step 5. When a recorded command uses it, `"-oo": 1` must go into `optionValues`.

## Checks

With `CGO_ENABLED=0`: `go test ./...` all packages ok, `go vet ./...` no output, `gofmt -l cmd internal` no output. `commands.golden` is not changed. No frontend file changed, so no web checks.

## Not built

Steps 3, 4, 5, 7, 8 and the rest of step 6 (`gdal.Statistics`, `raster.BandNumbers`, service, API). `BandNumbers` and `ErrNoValues` are not added, as nothing uses them yet.
