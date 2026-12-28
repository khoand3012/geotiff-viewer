# Report: all settings in a .env file

Plan: [2026-12-28-env-settings.md](../superpowers/plans/2026-12-28-env-settings.md). Branch `image-on-map`, start commit `aff3515`.

## Step 0: the link opens in a new tab (separate commit)

The default attribution is in one place, so this change was easy to separate. It is commit `7c6b6a6`, `fix: open the basemap credit in a new tab`: `cmd/server/main.go` and the image-on-map design. Before the commit: `gofmt -l cmd internal` printed nothing, `go vet ./...` and `go build ./cmd/server` passed. The browser check is in step 5.

## Step 1: tests of Load

Added `github.com/joho/godotenv v1.5.1` (`go get`, then `go mod tidy`; no other module changed). Files: `internal/config/config_test.go`, and a `config.go` stub so that the tests compile.

`go test ./internal/config` (shortened):

```
--- FAIL: TestNoFileGivesDefaults
    config_test.go:61: Load() = {Addr: DataDir: ... MaxFileBytes:0 GDALTimeout:0s}, want {Addr:127.0.0.1:8080 DataDir:data ...}
--- FAIL: TestFile
--- FAIL: TestRealVariableWins
--- FAIL: TestRealVariableReplacesWrongValue
--- FAIL: TestEmptyBasemap
--- FAIL: TestWrongValues
        config_test.go:181: Load() error = nil
FAIL	geotiff-viewer/internal/config	2.165s
```

Expected: the stub returns an empty `Config` and no error.

What I read in the source of godotenv 1.5.1 (`parser.go`), and tested for:

- A parse error quotes the whole rest of the file. So `Load` cuts the message.
- A last line without `=` is accepted under an empty name. `Load` refuses it.
- A byte order mark at the start is a parse error. So the start stops; it does not silently use defaults.

## Step 2: internal/config, main.go, Makefile, .gitignore, .env.example, .env

Files: `internal/config/config.go`, `cmd/server/main.go` (no flags, no setting constants), `Makefile`, `.gitignore` (`/.env`), `.env.example`, `.env` (the owner's copy with `ADDR=0.0.0.0:8080`, not in git).

```
> gofmt -l cmd internal
> go test ./internal/config
ok  	geotiff-viewer/internal/config	2.215s
> go vet ./cmd/... ./internal/config
> git check-ignore -v .env
.gitignore:5:/.env	.env
```

`git status --short` does not list `.env`.

Choices (the plan leaves them open):

- `ADDR` must be `host:port` with a port number from 0 to 65535. The host can be empty. A port name such as `:http` is refused. An address that has this form but cannot be used (for example a host that does not exist) now stops with `listen on ADDR <value>: ...`, so that the line names the setting.
- `DATA_DIR` and `WEB_DIR` must not be empty. `BASEMAP_URL` and `BASEMAP_ATTRIBUTION` are not checked: any text is accepted.
- `MAX_FILE_MB` has an upper bound, 9223372036853, so that the size in bytes (plus 1 MiB for the rest of a request) is still a number.
- A wrong value in `.env` that a real environment variable replaces does not stop the start.
- A name in `.env` that is not a setting (for example a typing error such as `ADRR`) is ignored.
- A `.env` with a byte order mark stops the start (`unexpected character` in a variable name). Windows PowerShell 5.1 writes this mark with `Set-Content -Encoding utf8`.

## Step 3: /api/config and the upload form

Tests first: `internal/api/api_test.go` (`TestConfig` expects `max_file_bytes`), `web/src/ListPage.test.tsx` (new group "the largest file"; the request lists now have `GET /api/config`), `web/src/App.test.tsx` (the same).

Before the code:

```
> go test ./internal/api -run TestConfig
--- FAIL: TestConfig/set
    api_test.go:391: config = map[...], want map[... "max_file_bytes":...]
> npx vitest run src/ListPage.test.tsx src/App.test.tsx
 ❯ src/App.test.tsx (7 tests | 1 failed)
 ❯ src/ListPage.test.tsx (41 tests | 14 failed)
AssertionError: expected [ '/api/images' ] to deeply equal [ '/api/images', '/api/config' ]
```

Expected: the server did not send the field and the page did not ask for it.

Code: `internal/api/api.go`, `web/src/api.ts` (no `MAX_FILE_BYTES`), `UploadForm.tsx`, `ListPage.tsx`, and `mapSetup.ts` (type only: `addBasemap` needs only the two basemap fields, so its tests did not change).

After the code, one test failed that I did not expect: `ImageView.test.tsx`, "shows the plain picture when the code of the map cannot be loaded". It queues the answers of the list page by position (list, then map position), so `/api/config` took the second one. I added one queued answer for `/api/config`. No assertion changed.

```
> npx vitest run
 Test Files  8 passed (8)
      Tests  155 passed (155)
> go test ./internal/api -run TestConfig
ok  	geotiff-viewer/internal/api	2.931s
```

`npm run lint`, `tsc -b` and `npm run build` passed.

Choices: the list page asks for `/api/config` in its own effect, after the list. An answer without a positive `max_file_bytes` counts as no answer. The label then reads "GeoTIFF file (.tif or .tiff)".

## Step 4: the Vite proxy

File: `web/vite.config.ts`. There is no unit test for this file. I checked it with a temporary script that loads the config with Vite's `loadConfigFromFile` and prints the proxy (the script is removed).

Before the change, `ADDR=127.0.0.1:8099` still gave `{"/api":"http://127.0.0.1:8080"}`. After it:

```
from .env (ADDR=0.0.0.0:8080):   {"/api":"http://127.0.0.1:8080"}
ADDR=127.0.0.1:8099:             {"/api":"http://127.0.0.1:8099"}
no .env:                         {"/api":"http://127.0.0.1:8080"}
temporary .env with 8111:        {"/api":"http://127.0.0.1:8111"}
```

(For the last two, the owner's `.env` was renamed for a moment and then put back.) `npm run build` passed. A search in `web/dist` for `0.0.0.0:8080`, `BASEMAP_URL`, `GDAL_TIMEOUT`, `DATA_DIR` and `tile.openstreetmap` found nothing.

Choice: `loadEnv` also reads `.env.local` and `.env.development` of the project root, which the server does not read. The proxy host stays `127.0.0.1`, as the plan asks only for the port.

## Step 5: browser check with the real server

The server was built to the scratchpad and started from the project folder with `ADDR=127.0.0.1:8099` and a new, empty `DATA_DIR` in the scratchpad. These variables replace the owner's `.env`. Two files were uploaded with curl (`multispectral_4band.tif`, `scene_a_no_crs.tif`, both 201). Each server was stopped by its task id. The Browser pane was hidden.

- Default limit: `/api/config` gave `"max_file_bytes":5000000000`. The form showed "GeoTIFF file (.tif or .tiff, up to 5000 MB)".
- The link: `<a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a>`. After one click, the pane reported that the page tried to open a new tab for `www.openstreetmap.org` and that the pane blocked it (it does not open new tabs from automated clicks). So I did not see the new tab itself. The image stayed open in its tab, with the same address and 4 image tiles on the map.
- `MAX_FILE_MB=1`: the label showed "up to 1 MB". A 3 MB file chosen in the form gave "The file is too large. The limit is 1 MB." and no upload request. `curl` with the same file:

```
{"error":"The file is too large. The limit is 1 MB."}
 413
```

- `BASEMAP_URL=`: `/api/config` gave `"basemap_url":""`. The image opened on a plain background with its 4 tiles, no credit and no message. The browser's list of loaded resources had one host: `127.0.0.1:8099`.

Each wrong value, started from an empty scratchpad folder without `.env` (all exit 1):

```
ADDR=8080                        ADDR must be a host and a port, such as 127.0.0.1:8080, but it is "8080".
ADDR=                            ADDR must be a host and a port, such as 127.0.0.1:8080, but it is "".
ADDR=256.1.1.1:8099              2026/12/28 14:52:41 listen on ADDR 256.1.1.1:8099: listen tcp: lookup 256.1.1.1: no such host
DATA_DIR=                        DATA_DIR must be a folder, but it is empty.
WEB_DIR=                         WEB_DIR must be a folder, but it is empty.
MAX_FILE_MB=abc                  MAX_FILE_MB must be a whole number above 0, but it is "abc".
MAX_FILE_MB=0                    MAX_FILE_MB must be a whole number above 0, but it is "0".
MAX_FILE_MB=99999999999999999999 MAX_FILE_MB must be at most 9223372036853, but it is "99999999999999999999".
GDAL_TIMEOUT=60                  GDAL_TIMEOUT must be a duration above 0, such as 60s, but it is "60".
GDAL_TIMEOUT=0s                  GDAL_TIMEOUT must be a duration above 0, such as 60s, but it is "0s".
.env with an open quote          Cannot read .env: a quote is not closed.
.env line without "="            Cannot read .env: a line has no "=".
.env with a byte order mark      Cannot read .env: unexpected character "»" in variable name.
```

The last line was not clear. I added a test (`TestFileWithByteOrderMark`, UTF-8 and UTF-16; it failed with the line above), then the message `Cannot read .env: it starts with a byte order mark. Save it as UTF-8 without BOM.` `go test ./internal/config` passes.

## Step 6: documents

Changed: `README.md` (new section "Settings", the privacy text with `BASEMAP_URL=`, the network text, the proxy), `REQUIREMENTS.md` (network, basemap, largest file, time limit, `/api/config`, a new "Decided" table), the image-on-map design (section "Settings", privacy), and one sentence of the map tiles design (the time limit is `GDAL_TIMEOUT`). A search for `-addr`, `-data`, `-web`, `-basemap` and `MAX_FILE_BYTES` in `README.md`, `REQUIREMENTS.md`, the specs, the Makefile and the code found nothing. Old reports, old plans and research are unchanged.

## Step 7: last checks and commit

Run at the same time:

```
go vet ./...                 exit 0
go test -count=1 ./...       ok api, config, domain, raster, service, store; exit 0
npm test                     Test Files 8 passed (8), Tests 155 passed (155); exit 0
npm run lint                 exit 0
npm run build                built; exit 0
gofmt -l cmd internal        (no output)
```

`make -n start` shows the build of the pages, then `go run ./cmd/server`. The owner's `.env` differs from `.env.example` only in `ADDR=0.0.0.0:8080`. I did not run `make start`, because port 8080 belongs to the owner.

## Self-review

- Every setting of the plan has the name and default of its table; `TestExample` checks that `.env.example` gives exactly the defaults.
- `internal/config` imports no other package of the project. The imports of `internal/api` did not change.
- The size text of the server is unchanged.
- No assertion was removed or weakened. Changes in existing tests are only for the new `/api/config` request and the new field.
- `.env` is not in git.

## Open points

- `make start` now opens the app to the network only because of the owner's `.env`. A new copy of the project listens on this computer only.
- The new browser tab itself was not seen: the pane blocks new tabs from automated clicks.
- A typing error in the name of a setting is ignored, and the default is used.
- The Vite proxy always uses `127.0.0.1`. If `ADDR` names one network address only, the development server cannot reach the Go server.
- In PowerShell, an empty environment variable is removed, so set `BASEMAP_URL=` in `.env`.
