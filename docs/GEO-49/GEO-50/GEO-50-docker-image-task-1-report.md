# GEO-50: Run the Go checks on Linux with one command (task 1 report)

Ticket **GEO-50**, epic GEO-49. Branch `docker-image`, BASE `f598b23`.

## Steps 1 and 2: the stage `checks` and `compose.test.yaml`

- `Dockerfile`: stage `checks` from the GDAL image, with `/usr/local/go` from `golang:1.27.5`, `CGO_ENABLED=0`, the user `10001:10001` and two cache folders that it owns. `GOTOOLCHAIN=local`, so Go never downloads another Go.
- `.dockerignore` with `*`: the build sends nothing of the project, so not `data/` or `.env`. Task 2 opens it for what the app needs.
- `compose.test.yaml`: gofmt, `go vet` and the tests run at the same time, each into its own file, printed in one piece.

Choices:

- The plan says "the project read-only at `/src`". It mounts only what the checks read (`cmd`, `internal`, `testdata`, `web/src`, `go.mod`, `go.sum`, `.env.example`), each read-only below `/src`, as the lead asked. So `data/` and `.env` are not in the container. A new top folder that a test reads needs a line here.
- The user is given by its number only, without a line in `/etc/passwd`; `HOME=/tmp`.
- `go test -count=1`: the cache does not notice another GDAL version and would show old passes.
- `init: true`, so that Ctrl+C stops the run.

## Step 3: first run

`docker compose -f compose.test.yaml run --rm --build go`: exit 1, 1 min 15 s with image build and module download. gofmt and vet printed no finding.

```
--- FAIL: TestCancelWhileToolRuns (0.02s)
--- FAIL: TestTimeLimitWhileToolRuns (0.00s)
--- FAIL: TestCheckEachTool (0.00s)
FAIL	geotiff-viewer/internal/gdal	2.424s
ok  	geotiff-viewer/internal/raster	38.596s
FAILED: test
```

Exactly the three expected tests, each with `"gdalinfo": executable file not found in $PATH`. All other packages passed.

## Step 4: the three tests

The fake tools in `internal/gdal/client_test.go` have no file extension now; `TestCheckEachTool` no longer needs `os.Executable`. No assertion changed. Second run: exit 0, 41 s, no module download.

```
ok  	geotiff-viewer/internal/gdal	4.181s
ok  	geotiff-viewer/internal/raster	38.534s
All checks passed.
```

With `go test -v`: 689 `--- PASS` lines and one `--- SKIP`, `TestSentinelUpload` (`SENTINEL_TIF is not set`, the 334 MB image).

## Step 5: the code only for Windows

- `internal/raster/display.go`: `PrepareDisplay` uses `os.Rename`; `renameRetry`, `renameWaits` and `rename_test.go` are gone.
- `cmd/server/main.go`: `wsaeAddrInUse` is gone.
- `internal/service/display_tiles_test.go`: `TestDisplayLimitFolderInUse` has no `runtime.GOOS` part. It now expects, while the file is still open, ten displays without display 3. The later assertion is unchanged.
- `internal/gdal/statistics.go`: comment only.

`compose ... run --rm go`: all packages `ok`, `All checks passed.`

Not changed, for the lead to decide (comments, the code is still needed): `internal/service/upload.go` says the file is closed "so that its folder can be deleted on Windows", and `removeOldDisplays` in `internal/service/displays.go` gives "a tile is being read" as a reason that a folder cannot be removed, which Linux does not do.

## Step 6: `make test`

Added the target `test`. Three faults, one at a time, each in a new file in `internal/domain` that was removed after:

| Fault | Result |
| --- | --- |
| Wrong format | gofmt names the file, tests `ok`, `FAILED: gofmt`, make exit 2 |
| `Printf` with `%d` and a string | `FAILED: vet test` (`go test` runs part of vet), make exit 2 |
| A test with `t.Error` | `FAIL ... internal/domain`, `FAILED: test`, make exit 2 |

In each run the other checks still ran to the end.

## Step 7: all checks

- `make test`: `All checks passed.`, 39 s.
- `docker compose -f compose.test.yaml run --rm --build go` (without Make): `All checks passed.`
- `go test -v` in the container: exit 0, 683 `--- PASS` (689 less the six of `TestRenameRetry`), one `--- SKIP`: `TestSentinelUpload`.
- In the container: `uid=10001 gid=10001`; `/src` has only `.env.example`, `cmd`, `go.mod`, `go.sum`, `internal`, `testdata`, `web` (only `web/src`); `touch /src/internal/x` fails with `Read-only file system`. `git status` showed no new file from the runs.
- `docker compose ... down` removed the network of the runs. The image `geotiff-viewer-test-go` and the two cache volumes `geotiff-viewer-test_*` stay.

## Not checked

- The web part (`npm test`, lint, build): no file in `web/` changed.
- Running the server: task 2. `cmd/server` has no test, so the message for an address in use was only compiled and vetted.
- A checkout with CRLF line ends (`core.autocrlf=true`): gofmt would report every Go file. Here all files have LF. A line `* text=auto eol=lf` in `.gitattributes` would fix it.
- `README.md` still says `go test ./...`: task 4.
