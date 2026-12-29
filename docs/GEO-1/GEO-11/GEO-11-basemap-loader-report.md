# Report: basemap loader, the .env reader and the Sentinel-1 record

> **Later change, 28 December 2026:** the owner decided to use `godotenv` again. Our own `.env` reader in part B2 is removed. The check for unknown names stays.

## Step A1: failing tests for the recommended basemap source

Files: `web/src/mapSetup.test.ts`, `web/src/MapView.test.tsx`.

`ImageTile` has no `getUrls()`, so the tests now check the address that a tile asks for. New tests: subdomain range, `{-y}`, date line, no CORS, stop on dispose. The tests of the time limit are the same checks, now asynchronous (the loader answers through a promise). The early load/error test also checks that `src` stays.

`npx vitest run src/mapSetup.test.ts src/MapView.test.tsx` on the old code:

```
× loads the basemap with the recommended source
    AssertionError: expected XYZ{...} to be an instance of ImageTileSource
× stops the request when the tile is disposed
    AssertionError: expected 'https://tiles.example/13/6849/3755.png' to be ''
Tests  2 failed | 34 passed (36)
```

Both failures are expected: the source was `XYZ`, and nothing stopped a disposed tile. The address tests passed on the old code. That is correct: they guard behaviour that must not change.

## Step A2: the source and the loader

Files: `web/src/mapSetup.ts`, `web/src/MapView.tsx`.

The basemap is `ol/source/ImageTile.js` with a `loader`. The image source stays `XYZ`. Addresses use `expandUrl`, `pickUrl` and `renderXYZTemplate` of `ol/uri.js`, with `maxY` from the options. The loader makes the image itself and sets no `crossOrigin` (the source would replace a null value with `anonymous`).

The first run after the change had 1 failure: `expected 3 to be +0` for the timers in the dispose test. The three timers were animation frames of the map. The test now lets them run first, like the early load test.

```
npm test      Test Files 8 passed (8), Tests 162 passed (162)
npm run lint  no findings
npm run build ✓ built
```

Mutation checks (each undone after the run):

```
no clearTimeout         3 tests failed (early load, early error, dispose)
crossOrigin anonymous   1 test failed (no CORS)
no expandUrl, maxY = 0  2 tests failed (subdomains, {-y})
```

Choices: a disposed tile sends no `tileloaderror` (OpenLayers removes its listeners), so no message appears for it. The loader does not check for a signal that is already aborted: OpenLayers does not load a disposed tile.

## Step A3: browser check

Server on 8099, started from a scratchpad folder (no `.env` file) with its own `DATA_DIR`. Fake basemap without CORS headers on 8098. Image `testdata/scene_c_utm.tif`. The built-in browser pane was hidden, so the map drew frames only when a screenshot was taken.

- Normal basemap: tiles visible. A pixel read of the canvas gives `SecurityError`, so the tiles loaded without CORS and are still drawn.
- Hanging basemap: after a zoom, image tiles loaded in 0.46 s and 0.47 s while 33 basemap tiles hung. First basemap request at 21567 ms, first stop at 31569 ms, message "The basemap could not be loaded." at 31572 ms. All 33 requests stopped.
- Close with 12 basemap tiles hanging: 13 s later all 12 were stopped, no error event, no console message.
- OpenStreetMap default: the street map and the credit show as before, console clean.

## Step B1: failing tests for the .env reader and unknown names

Parts B and B2 are done together, in one commit. B2 changed the order rule of B: the first unknown name by file order is named, with its line number. So no alphabetical rule is needed.

File: `internal/config/config_test.go`. New tests: values stay as written, each wrong line, byte order mark, text that is not UTF-8, unknown environment variable. Removed or replaced, because B2 changes the rule: the byte order mark of UTF-8 is now accepted.

`go test ./internal/config` on the old code (shortened):

```
--- FAIL: TestValuesStayAsWritten
    DATA_DIR="D:\maps\images": DataDir = "D:mapsimages"
    DATA_DIR=C:\data$OLD: DataDir = "C:\\data"
    DATA_DIR=${HOME}\data: DataDir = "\\data"
--- FAIL: TestWrongLines  (unknown name: error = <nil>)
--- FAIL: TestByteOrderMark
--- FAIL: TestNotUTF8
```

Expected: `godotenv` changed values and accepted unknown names.

## Step B2: the reader, the dependency and the documents

Files: `internal/config/config.go`, `go.mod`, `go.sum`, `cmd/server/main.go`, `.env.example`, `README.md`, `docs/GEO-2/GEO-14/GEO-14-env-settings-plan.md`.

- One list of names: the map `fallbacks` (name and default).
- `go mod tidy` removed only `godotenv` (1 line in `go.mod`, 2 in `go.sum`).
- `go vet ./...` no findings. `go test ./...` passes.

`main.go`, data folder that is a file, before and after:

```
create the data folders: mkdir ...\afile: The system cannot find the path specified.
create the data folders in DATA_DIR C:/.../afile: mkdir ...\afile: The system cannot find the path specified.
```

`cmd/server` has no tests, so this was checked by a run. A run with `BASEMAP_ULR=x` in a test `.env`:

```
.env line 1 has an unknown setting "BASEMAP_ULR".
exit 1
```

Choices:
- A tab before `#` is treated like a space, so that a comment cannot become part of a value.
- ` #` directly after `=` (`BASEMAP_URL= # none`) is refused too.
- Text before `=` that is not a plain name is not repeated (it can be part of a value). The message is then `... has an unknown setting.`
- A zero byte is treated as "not UTF-8", so that UTF-16 without a mark is refused.
- `export NAME=value` and `NAME: value`, which `godotenv` accepted, now stop the start.

## Last check

```
go vet ./...   no findings
go test -count=1 ./...   ok: api, config, domain, raster, service, store (cmd/server has no tests)
npm test       Test Files 8 passed (8), Tests 162 passed (162)
npm run lint   no findings
npm run build  ✓ built
```

The record of the Sentinel-1 check is in `docs/GEO-1/GEO-11/GEO-11-image-on-map-task-4-report.md`. No current document names `tileLoadFunction`.

## Self-review

- The test programs on ports 8098 and 8099 are stopped, and my browser tab is closed.
- The folder `data/`, port 8080 and the `.env` file of the owner were not used.

## Open points

- The owner's `.env` was not read. If it has a comment after a value, an unknown name or `export`, the next start stops with a line that says so.
- In the browser, only one small image was used. A tile that is disposed by the cache while it loads was tested in the unit tests only.
