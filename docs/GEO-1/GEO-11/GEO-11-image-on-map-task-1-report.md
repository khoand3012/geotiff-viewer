# Image on the world map, Task 1: the basemap setting

## Step 1: Write the failing test

Added `TestConfig` to `internal/api/api_test.go`. It has two cases: a handler with a basemap address and attribution, and a handler without them. Both compare the whole JSON object, so the keys must be exactly `basemap_url` and `basemap_attribution`.

No command in this step.

Choice: the test makes its own service without a store, because `/api/config` does not use the service.

## Step 2: Run it and see it fail

Command: `go test ./internal/api/ -run TestConfig`

```
# geotiff-viewer/internal/api [geotiff-viewer/internal/api.test]
internal\api\api_test.go:379:36: undefined: Config
FAIL	geotiff-viewer/internal/api [build failed]
FAIL
```

This is expected: `api.Config` does not exist yet.

Inconsistencies or choices: None.

## Step 3: Implement the address and the flags

- `internal/api/api.go`: added `Config`, changed `New` to `New(svc, cfg Config)`, added the `config` handler and the route `GET /api/config`. The route is more specific than `/api/`, so it does not reach the "Not found." handler.
- `cmd/server/main.go`: added the flags `-basemap` and `-basemap-attribution` with the defaults of the spec, "Settings", and passed them to `api.New`.
- `internal/api/api_test.go`: the helper `newAPI` passes `Config{MaxFileBytes: maxFileBytes}`. No existing assertion changed.

Command: `gofmt -l internal cmd; go test ./internal/api/ -run TestConfig -v`

```
--- PASS: TestConfig (0.00s)
    --- PASS: TestConfig/set (0.00s)
    --- PASS: TestConfig/empty (0.00s)
PASS
ok  	geotiff-viewer/internal/api	2.774s
```

`gofmt -l` printed nothing.

Choice: the answer is built once, when the handler is made, because the settings do not change.

## Step 4: Run the tests

Commands: `go test ./...` and `go vet ./...` (at the same time)

```
?   	geotiff-viewer/cmd/server	[no test files]
ok  	geotiff-viewer/internal/api	18.440s
ok  	geotiff-viewer/internal/domain	3.853s
ok  	geotiff-viewer/internal/raster	45.040s
ok  	geotiff-viewer/internal/service	4.045s
ok  	geotiff-viewer/internal/store	2.698s
```

Both ended with exit code 0. `go vet` printed nothing.

Extra check of the flag defaults, which no unit test covers: built the server into my scratchpad folder, ran it on `127.0.0.1:0` with a temporary data folder, and stopped it by process id.

`curl -s -i <address>/api/config` with no flags:

```
HTTP/1.1 200 OK
Content-Type: application/json

{"basemap_attribution":"© \u003ca href=\"https://www.openstreetmap.org/copyright\"\u003eOpenStreetMap\u003c/a\u003e contributors","basemap_url":"https://tile.openstreetmap.org/{z}/{x}/{y}.png"}
```

With `-basemap "" -basemap-attribution ""`:

```
{"basemap_attribution":"","basemap_url":""}
```

Inconsistencies or choices: None. No request was made to openstreetmap.org.

## Step 5: Commit

Files: `internal/api/api.go`, `internal/api/api_test.go`, `cmd/server/main.go` and this report. Message: `feat: add a setting for the basemap`.

## Self-review

- The diff has only what the brief asks for.
- `api` still imports no `store` or `raster` outside tests.
- `TestConfig` checks the status, the content type and the whole JSON object.

## Open points

- The flag defaults have no automated test. They were checked by hand (step 4).
- `REQUIREMENTS.md` was not changed: the brief does not ask for it. If its API list should name `GET /api/config`, a later task or the owner must add it.
