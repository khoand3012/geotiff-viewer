# GDAL package, Task 2: the package `internal/gdal`

Nothing uses the package yet. `internal/raster`, `internal/api` and `cmd` are not changed.

## Steps 1 to 3: tests first

Tests for the arguments (with `Trace` and a cancelled context), the errors, `ParseInfo`,
`Transform` and the VRT functions. Before the package existed,
`go test ./internal/gdal/...` failed to build:

```
geotiff-viewer/internal/gdal/gdaltest: no non-test Go files
internal\gdal\export_test.go:4:19: undefined: parsePoints
```

## Step 4: the package

The code is a copy of `internal/raster`. First run: one failure, in a new test.
`Warp` to WebP with `Alpha` gave 3 bands, because GDAL leaves the alpha band out of a WebP
when the picture is fully opaque. The test now writes a GeoTIFF and finds 4 bands.

## Step 5: all checks (`CGO_ENABLED=0`)

```
go test -count=1 ./internal/gdal/...   ok gdal, ok gdal/gdaltest
go test -count=1 (all other packages)  ok api, config, domain, service, store, raster (73 s)
go vet ./...                           no output
gofmt -l internal                      no output
```

`go list`: `internal/gdal` imports only the standard library. No code imports `gdaltest`
outside tests.

## Recorded commands

I compared each form in `commands.golden` with the types, by reading. All can be written.
The proof by test is Task 3.

## Choices

- **Number formats.** `-scale` and `-te` use `strconv` `'g'`, `-1`. The points of `gdaltransform`
  use `%g`, as now. In Go, `%g` is the shortest form that keeps all digits, so it loses none:
  200.5 gives `200.5`, 1234567.5 gives `1.2345675e+06`. The present code sends the same text.
- **Error text.** `gdalinfo: GDAL reported a failure: exit status 1: <text of GDAL>`. The words
  "GDAL reported a failure" are new. `errors.As` still finds the `exec.ExitError`.
- `ErrFailed` covers every `exec.ExitError`, as `isExit` does now.
- `Input.TIFFOnly` has no effect in `Transform`: `gdaltransform` has no `-if`.
- An empty `Format`, `To` or other zero field adds no option.
- `Check` returns the error of `exec.LookPath`, which names the tool.
- Tests reach `parsePoints` through `export_test.go`, because real GDAL cannot be made to write
  `nan`.

## Not checked

- A cancel while a tool runs. The tests cancel before the start. The order of the cases is the
  same as in `runInput`.
- A tool that is killed by a signal.
- The server was not started: no code of the program changed.
