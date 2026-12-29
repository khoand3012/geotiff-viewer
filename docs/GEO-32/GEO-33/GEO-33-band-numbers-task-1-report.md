# GEO-33: Give the numbers of a band (task 1)

29 December 2026. Status: **DONE_WITH_CONCERNS**: all steps are done, and the review findings are solved. The limits that are still open are listed under "Fixes after review". GDAL 3.13.4.

The report has these parts in order of time: the first round (up to its "Checks"), the second round (after the decisions), the third (mask and NoData), the fourth (almost empty band) and the fixes after review. Earlier parts say what was true at that time; where a later part differs, the later part is right.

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

## Decisions needed in the first round (now decided)

Decided on 29 December 2026: 1 as suggested, 2 option A, 3 as suggested, and the declared NoData value is skipped in Go.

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

# Second round: after the decisions

## Step 3: failing test of `gdal.Statistics`

`internal/gdal/statistics_test.go`. First run: `undefined: gdal.Statistics`. It has the four cases that the decision asked for (infinite with NoData, with a mask, alone, all three), NaN and infinite declared NoData, `-FLT_MAX` as NoData, only NoData, only NaN, only infinite, small values, and stored statistics in the file.

## Step 4: `gdal.Statistics`

New `internal/gdal/statistics.go`; `removeVRTStatistics` and `setVRTFinite` in `vrt.go`. `ok` is false when the metadata has no `STATISTICS_MINIMUM`.

Two things that the brief does not have:

- **Stored statistics.** A file can hold its own `STATISTICS_*` values. `gdal_translate` copies them into the VRT, and `gdalinfo` then returns them without reading the pixels (probe: pixels 1 to 5, answer 100 to 200). They are now removed from our VRT before `gdalinfo`, and before the second run, because the first run writes its own into the VRT.
- **Wide images.** GDAL writes `blockXSize` after `band="1"` for images wider than 128 pixels. My first pattern did not match there, and my small test files did not show it. `TestStatisticsWideImage` failed with `band.vrt has no band`, then the pattern was fixed. **For task 2:** the opening tag of a VRT band can have more attributes.

`go test ./internal/gdal`: ok.

## Step 5: failing tests of `raster.BandNumbers`

`internal/raster/bands_test.go`. First run: `undefined: domain.BandNumbers` and others. With `NoOverviews` switched off, the averaged-overviews test fails as it should:

```
BandNumbers() = {Min:1 Max:9 Mean:5 StdDev:4 Low:5 High:5 Codes:[5]}, want min 1, max 9, low 1, high 9, codes [1 9]
```

## Step 6: `raster.BandNumbers`

New `internal/raster/bands.go`. The shared part of `stretch` is now `readValues`. `DataType.Whole()` and `Float32` are new in `gdal`. All `BandNumbers` tests pass; one is skipped (see the open case).

Choices:

- The small version is read **before** the statistics. On damaged data `gdalinfo` succeeds with exit code 0 and leaves the numbers out, as for an empty band. The read of the small version fails. If GDAL gives no statistics but the small version has values, the error is `ErrUnreadable`, not "no values".
- If the small version of a large image misses every value, `low` and `high` are `min` and `max`, and `codes` is null.
- A declared NoData value of a `Float32` band is compared as `Float32`.
- A float band does not get `NoOverviews` (as the brief says). So a float file with averaged overviews could list codes that are averages.

## Step 7: failing tests of the service and the API

`internal/service/displays_test.go`, `internal/api/display_test.go`. First run: `s.BandNumbers undefined`, and the API answered 404 `Not found.` for all cases.

## Step 8: service and API, all checks

New `service/displays.go` and `api/display.go`. An unknown band answers 404 `Not found.` (the design gives no text). The call holds the lock of the image and one of the tile places.

With `CGO_ENABLED=0`: `go test ./...` all packages ok, `go vet ./...` no output, `gofmt -l cmd internal` no output. `commands.golden`: 92 lines added, **0 removed**. It records `BandNumbers` for a large whole-number file and for a file with infinite values (`optionValues` has `-oo` and `-stats`; `randomPart` has `band` and `stats`). No frontend file changed, so no web checks.

The real server (port 8099, new data folder, stopped by its process id):

```
multispectral_4band.tif  {"min":54,"max":5843,"mean":914.77312483666,"stddev":682.77068028081,"low":240,"high":1597,"codes":null}  200, 0.40 s, again 0.01 s
3000 x 2000 with inf     {"min":4,"max":4,"mean":4,"stddev":0,"low":4,"high":4,"codes":[4]}                                     200, 0.68 s, again 0.01 s
```

## Open after the second round: a mask and a NoData value (solved in the third round)

**The brief is wrong here.** It says that GDAL leaves both out. That is true only for `Float32`, which was the only type that the coordinator and I had tested. For a file with **both** an internal mask and a NoData value, `gdalinfo -stats` uses only the NoData value and **counts the masked pixels**:

| Values 1, 100 (masked), 9 (NoData), 2, 5; want max 5, mean 2.67 | max | mean |
| --- | --- | --- |
| `Float32` | 5 | 2.67 |
| `Byte`, `UInt16`, `Int16`, `Float64` (also read directly, without VRT) | **100** | **27** |

So for such a file `min`, `max`, `mean` and `stddev` are wrong today. `low`, `high` and `codes` are right. The test `internal_mask_and_NoData,_range_of_whole_numbers` has the right values and is **skipped**.

A related case: when a band has almost no value (one valid pixel in 3000 x 3000, or in 4096 x 1), GDAL finds none through a VRT, although it finds it in the file itself. The answer is then 422 `This band has no values.`, or 500 if the small version has the value. Large NoData areas are not a problem (tested up to 97%).

**Options.** `reclassify` with `NoData value=nan` and no NoData value on the band (so GDAL uses the mask) gave the right numbers for all the types above, for a 1000 x 1000 file and for the sparse 4096 x 1 file. `UInt32` 16777217 kept all its digits (a file with NoData only).

| Option | What it is | Cost and risk |
| --- | --- | --- |
| **A (suggested)** | Use that VRT for every band with a declared NoData value, with `-inf` and `inf` also mapped to `nan`. One run; the second run is only for files without NoData | No interface change. It also fixes the sparse case. 2.8 s instead of 1.5 s for 10,980 x 10,980 `Float32` with NoData |
| B | The same, only for files with both a NoData value and a mask of their own | No extra time for other files. `Statistics` must know the mask flags of the file: a new field or parameter. The sparse case stays |
| C | Known limit | No work. A wrong range for a rare kind of file |

Not checked for A: infinite values together with it, `Int64` and `UInt64`, an alpha band with NoData.

## Other points

- The calculation holds the lock of the image, as the brief says. Map tiles of the same image also take that lock for a moment, so they wait while the numbers are calculated for the first time (some seconds for a large file). Task 2 uses the same lock.
- Not measured: the time of the whole request for a very large file.

# Third round: a mask and a NoData value

The coordinator accepted option A on 29 December 2026 and changed step 4 of the plan.

## Tests first

`statistics_test.go`: mask and NoData for `Byte`, `UInt16`, `Int16`, `Float32` and `Float64`; the same with infinite values (`Float64`); an almost empty band (one value in 4096); NoData 0.1 and `-3.4e+38` (the mapping needs the exact number of the pixels). Cases with a declared NoData value now expect 2 commands, not 3. `bands_test.go`: the `t.Skip` is removed, and `TestBandNumbersAlmostEmpty` (one value in 3000 x 3000) is new. Before the code:

```
mask and NoData, Byte / UInt16 / Int16 / Float64:  {Min:1 Max:100 Mean:27 ...}, want max 5
almost empty:                                      ok false, want ok true
TestBandNumbersAlmostEmpty:                        the band has no values
infinite and NoData, and others with NoData:       3 commands, want 2
```

## Code

`setVRTFinite` is now `reclassifyVRT` in `vrt.go`, for both cases: the declared NoData value, `-inf` and `inf` to `nan`, the rest `PASS_THROUGH`, `Float64` with `SourceTransferType` `Float64`, and no NoData value on the band. A band with a declared NoData value gets it at once (one `gdalinfo`). A band without one gets it only when a number is not finite (a second `gdalinfo`). The value of a `Float32` band is rounded to `Float32` before it goes into the mapping.

## Checks

With `CGO_ENABLED=0`: `go test ./...` all packages ok, `go vet ./...` no output, `gofmt -l cmd internal` no output. No test is skipped by us. `commands.golden` did not change.

Real server (port 8099, new data folder, stopped by its process id), all 200 with the right numbers: a colour table with NoData, a band with scale and offset, `Int64` with its lowest number as NoData, `Byte` with 255 as NoData.

## Known limits

- **Alpha band and NoData:** GDAL's `mask,N` is then only the NoData, so the transparent pixels are counted. The automatic picture does the same. Left as decided. This is as the coordinator described it; I did not test it.
- **`Int64` and `UInt64`** values above 2^53 lose precision in `Float64`. Accepted.
- A band with NoData takes about 2x as long: 2.8 s instead of 1.5 s for 10,980 x 10,980 `Float32` (measured in the probe).
- Almost empty band hidden only by a mask: was still wrong after this round; fixed in the fourth round.

# Fourth round: an almost empty band without NoData

The coordinator accepted the fix on 29 December 2026 and changed step 4 of the plan.

Tests first. `statistics_test.go`: fully masked (no value, 3 commands), one visible value of 4096; "only NaN" now expects 3 commands, because a band without NoData and without a value is read twice. `bands_test.go`: one visible pixel in 3000 x 3000 behind an internal mask, and a fully masked band. Before the code:

```
only NaN, fully masked:          2 commands, want 3
almost fully masked:             ok false, want ok true
TestBandNumbersAlmostFullyMasked: the band has no values
```

The fully masked raster case passed before and after: it keeps `ErrNoValues` (422).

Code: in `gdal.Statistics` the second run happens for a band without NoData when a number is not finite **or** GDAL finds no value.

Checks with `CGO_ENABLED=0`: `go test ./...` all packages ok, `go vet ./...` no output, `gofmt -l cmd internal` no output. `commands.golden` did not change. The server was not started again.

# Fixes after review

Tests first. Before the code:

```
AveragedOverviews/Float32:          Low:5 High:5 Codes:[5], want 1, 9, [1 9]
Alpha (Byte, UInt16, alpha between other bands): Max:100 Codes:[1 5 100], want 5 and [1 5]
DamagedSavedFile:                   read 1.json: unexpected end of JSON input
service: the lock of the image is taken; Map() and Tile(): context deadline exceeded
```

| Finding | Fix |
| --- | --- |
| I1: false codes in a float band | `NoOverviews` for every type. `DataType.Whole()` had no other use and is removed |
| I2: alpha and NoData counts transparent pixels | When the file has an alpha band and the asked band is not one, the alpha band is the mask, in the small version and in `Statistics` (new parameter `alpha`, 0 for none). Only an alpha above 0 counts. An asked alpha band keeps the old way |
| I3: ticks of tasks 2, 3 and 4 | Set back to `- [ ]`. My `sed` for step 4 matched the same text there |
| M1: a saved file that does not parse | Calculated again and replaced |
| M3: map tiles waited | The numbers have their own lock (`bands/{id}` in the same table). The same band is still calculated once |
| M5: repeated subtest | Removed. The other one checks all that it checked, and `min` and `max` too |
| M6: header of this report | Corrected |

One more case was found while testing I2: without NoData, `gdalinfo` reads a plain VRT through to the source and **ignores the alpha mask of the VRT** when GDAL itself does not use that band as a mask (test "alpha between other bands, without NoData": max 100). So a band with an alpha mask also gets `reclassify` at once.

The service tests of this task that checked the lock of the image now check the lock of the numbers, and that the image lock is free.

Checks with `CGO_ENABLED=0`: `go test ./...` all packages ok, `go vet ./...` no output, `gofmt -l cmd internal` no output. `commands.golden`: since the commit before this task 136 lines added and **0 removed**. A new entry records an alpha band; one entry of this task got `-oo OVERVIEW_LEVEL=NONE`. The server was not started again.

## Limits that are still open

- **Internal mask and alpha band in one file:** the internal mask is used (see the second fix round), so pixels that only the alpha hides are counted.
- **`Float` alpha band:** GDAL turns it into an 8-bit mask, so an alpha below 0.5 can count as transparent in `min` to `stddev` but not in `low`, `high` and `codes`. Not tested.
- **`Int64` and `UInt64`** values above 2^53 lose precision. Accepted.
- A band with NoData or with an alpha mask takes about 2x as long (measured for NoData: 2.8 s instead of 1.5 s for 10,980 x 10,980).
- A large float file with overviews is now read in full for the small version, which takes longer. Not measured.

## Second fix round

**N1.** In a file with an internal mask and an alpha band, the alpha band replaced the internal mask (I2 fix). Now the alpha band is the mask only when the mask flags of the asked band do not contain `PER_DATASET`. `gdal.BandInfo` has the new field `MaskFlags`.

Mask flags of band 1 from `gdalinfo -json`, GDAL 3.13.4, checked before the code:

| File | `Byte`, `UInt16` | `Int16`, `Float32` | What is used |
| --- | --- | --- | --- |
| Gray and alpha, or RGBA | `PER_DATASET`, `ALPHA` | none | `mask,N` (it is the alpha) for `Byte`/`UInt16`, the alpha band for the others |
| Alpha and NoData | none | none | the alpha band |
| Alpha between other bands, with or without NoData | none | none | the alpha band |
| Internal mask and alpha, with or without NoData | `PER_DATASET` | `PER_DATASET` | the internal mask |

(RGBA with NoData was not checked; the other rows were checked for all four types. `mask,1` of a `UInt16` alpha is 1 where the alpha is above 0, which counts as visible.)

Tests first, `TestBandNumbersInternalMaskAndAlpha` (with and without NoData), before the code: `Max:100 Codes:[1 2 5 100]`, want max 5 and `[1 2 5]`. `TestParseInfoMaskFlags` failed with `MaskFlags undefined`. The earlier alpha tests did not change and pass.

`commands.golden` did not change. Its alpha entry now has NoData in the input (`commands_test.go`), so that it still records the alpha band as the mask: without NoData a `UInt16` gray and alpha file now keeps `mask,N`.

**N2.** Steps 4, 6 and 7 of task 1 in the plan now say what the code does.

**Known limit:** in a file with both an internal mask and an alpha band, pixels that only the alpha hides are counted.

Checks with `CGO_ENABLED=0`: `go test ./...` all packages ok, `go vet ./...` no output, `gofmt -l cmd internal` no output. The server was not started again.
