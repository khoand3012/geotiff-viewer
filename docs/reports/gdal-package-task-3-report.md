# GDAL package, Task 3: `raster` uses the package

## Tests first

New file `internal/raster/errors_test.go`:

- `TestTimeLimit`: each command of `Inspect` (1), `Render` (4), `PrepareMap` (8), `Region` (2)
  and `Tile` (1) takes too long, one at a time. The result must be `domain.ErrTimeout` and no
  other error of `domain`. `PrepareMap` must leave no folder. The trace hook makes one command
  late, so each path is tested, also the ones after the first command.
- `TestMissingTool`: with an empty PATH, `Inspect` and `PrepareMap` give none of the errors of
  `domain`, and no map folder is made.

All of them **passed on the old code**, before the change. So they protect the move. To see that
they can fail, I removed the wrapping in `domainError` after the change: all 16 cases of
`TestTimeLimit` failed. Then I restored the file.

## Steps 1 to 5: the move

- `TestCommands` uses `gdal.Client.Trace`. The golden file is not changed.
- `Inspect`, `Render`, `Region`, `Tile` and `place.go` call `internal/gdal`. `cmd/server` calls
  `gdal.Check()`.
- Removed: `run`, `runInput`, `markExit`, `isExit`, `expandArgs`, `bandArgs`, `scaleArgs`,
  `formatFloat`, `vrtParts`, `setSource`, the type `command`, and the test helper `transform`.

Lines of `internal/raster` without tests: **882 before, 699 after**.

## Step 6: checks (`CGO_ENABLED=0`)

```
go test -count=1 ./...   ok api, config, domain, gdal, gdal/gdaltest, raster (55 s), service, store
go vet ./...             no output
gofmt -l internal cmd    no output
git diff --exit-code c88a99f -- internal/raster/testdata/commands.golden   no output
grep '"-' and os/exec in internal/raster and cmd, without tests             nothing
```

The server with an empty PATH prints `GDAL was not found. Install GDAL and add its tools to the
PATH.` and ends with code 1 (port 8099, an empty DATA_DIR, started outside the project).

## Choices

- Each exported function of `Renderer` passes its error through `domainError` with one `defer`.
  So a new command in one of them cannot lose the time limit.
- The test helper `gdal` had the same name as the new import, so it had to go. The tests of
  `raster` now use `gdaltest.Run` and `gdaltest.Transform`. This is a part of Task 4, step 2.
  No assertion changed. In `TestTileSource` only the type of the field `resampling` changed.
- `tileSource` returns `gdal.Resampling`.
- The text of an error in the log has a few more words now, for example `GDAL reported a
  failure`. The messages to the user are the same.

## Not checked

- No comparison of pictures and files with the old program, and no old data folder. That is
  Task 4, steps 3 and 4.
- The server was not started with GDAL present.
