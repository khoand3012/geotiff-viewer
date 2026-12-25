# Task 1 report: project setup, metadata and band choice

## Step 1: Set up the repository
Done: ran `go mod init geotiff-viewer`, wrote `.gitignore` and `.gitattributes`, and copied the six synthetic `.tif` files to `testdata/`. No `.aux.xml` files and no Sentinel-2 image were copied.

Files: `go.mod`, `.gitignore`, `.gitattributes`, `testdata/` (6 files).

Command and output (`go version`, `gdalinfo --version`, then the setup, with a `cmp` of each copy against its source that printed no difference):
```
go version go1.27.5 windows/amd64
GDAL 3.13.4 "Iowa City", released 2026/12/07
go: creating new go.mod: module geotiff-viewer
5.9M	testdata
```

Inconsistencies or choices:
- `go mod init` wrote `go 1.27.5` in `go.mod`. The plan says "Go 1.22 or later". With this line, a Go older than 1.27.5 will not build the module as it is (it must download a newer toolchain). I left the generated value. Owner to decide: keep it, or set `go 1.22`.
- `docs/reports/` did not exist. I created it for this report.

## Step 2: Write the failing band tests
Done: wrote `TestSelectBands` with one table row for each of the seven cases in the brief.

Files: `internal/raster/bands_test.go`.

Command and output: none in this step. The tests run in step 4.

Inconsistencies or choices: the test builds its bands with two small local helpers. Where the brief gives no colour tags, the named bands use `Undefined`.

## Step 3: Write the failing metadata tests
Done: wrote `TestParseInfo` (both files, the whole `Info` is compared), `TestParseInfoNaNNoData` and `TestParseInfoInvalid`. The test runs `gdalinfo -json -if GTiff` with `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` and `GDAL_PAM_ENABLED=NO`.

Files: `internal/raster/info_test.go`.

Command and output (checked the real GDAL output before writing the expected values): `gdalinfo -json -if GTiff testdata/multispectral_4band.tif` gives `"size":[480,480]`, `"type":"UInt16"`, names `blue green red nir`, `"noDataValue":0` (a number), `"proj:epsg":32651`, geotransform `[282610, 10, 0, 1639400, 0, -10]`. `scene_a_no_crs.tif` gives `"size":[400,400]`, 3 `Byte` bands, no `noDataValue`, no `coordinateSystem`, no `geoTransform`. Both match the brief.

Inconsistencies or choices: the brief gives no colour tags for these files; the test uses the tags that gdalinfo reports.

## Step 4: Run the tests and see them fail
Done: ran the tests before any production code existed.

Files: none.

Command and output of `go test ./internal/raster/` (shortened):
```
internal\raster\info_test.go:87:16: undefined: Info
internal\raster\bands_test.go:7:35: undefined: Band
...
internal\raster\bands_test.go:31:51: too many errors
FAIL	geotiff-viewer/internal/raster [build failed]
```
Go stops after 10 errors, so `undefined: SelectBands` is not in that list. With all errors shown, `go test -gcflags=-e ./internal/raster/`, filtered to the undefined names:
```
     10 undefined: Band
      4 undefined: Info
      3 undefined: ParseInfo
      1 undefined: SelectBands
      8 undefined: Selection
```
This failure is expected: the types and functions do not exist yet. It includes the `undefined: SelectBands` that the brief names.

Inconsistencies or choices: None.

## Step 5: Implement `SelectBands` and `ParseInfo`
Done: wrote both functions with the types in the Interfaces block. `ParseInfo` only parses bytes and runs no command.

Files: `internal/raster/bands.go`, `internal/raster/info.go`.

Command and output: none in this step. The tests run in step 6.

Inconsistencies or choices (details the brief leaves open):
- Private helpers: `findRGB` and `firstQuoted`.
- Fewer than three bands gives grey before names or tags are checked.
- If two bands have the same colour name, the first one is used.
- Colour tags are compared in the same way as names (spaces and case ignored).
- A NoData number keeps the text that GDAL wrote (`0` becomes `"0"`).
- `ParseInfo` also returns an error when the JSON has no image size.

## Step 6: Run the tests and see them pass
Done: ran the tests, then gofmt and go vet.

Files: none.

Command and output:
```
$ go test -count=1 ./internal/raster/
ok  	geotiff-viewer/internal/raster	1.757s
$ gofmt -l .

$ go vet ./...

```
`gofmt` and `go vet` printed nothing. A verbose run (`go test -v`) showed PASS for all seven band cases, both metadata files, the NaN case and the invalid JSON case.

As an extra check, I read `gdalinfo -json` for all six files in `testdata/`. Their names and colour tags agree with the band choice expected in REQUIREMENTS section 9. `multispectral_4band_cog.tif` prints `ERROR 1: MissingRequired:TIFF directory is missing required "ImageLength" field` but succeeds, as REQUIREMENTS section 6 already says.

Inconsistencies or choices: None.

## Step 7: Commit
Done: commit of the files of this task and this report, with the brief's message `feat: read GeoTIFF metadata and choose bands`.

Files: `.gitignore`, `.gitattributes`, `go.mod`, `testdata/`, `internal/`, `docs/reports/task-1-report.md`.

Command: `git add .gitignore .gitattributes go.mod testdata internal docs/reports/task-1-report.md`, then `git commit`. The commit id is in the final message only.

Inconsistencies or choices:
- The implementer rules give the last line `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`. The session instruction for this agent gives `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`, and this agent is Claude Sonnet 5.6. I used the Sonnet line, so the history names the model that wrote the code. Owner to confirm.

## Self-review
- All seven steps of the brief are done. Types and signatures match the Interfaces block.
- Each band case and each metadata expectation in the brief has a test. Tests were seen failing before the code was written.
- Not tested: CRS without an EPSG code, and rotated geotransforms. The brief asks for no test for them.
- No `go.sum`: the code uses only the standard library.

## Open points
1. `go.mod` says `go 1.27.5`; the plan says "Go 1.22 or later". Keep or lower?
2. Commit trailer: the rules say Opus 5.6, the commit uses Sonnet 5.6. Is this correct?
