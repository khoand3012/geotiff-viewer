# Layers sidebar, task 2: the API for layers and downloads

Status: done.

## Steps 1 and 2: tests first

- `TestMap/without a CRS` and `TestDownload` are new.
- `TestMap/not placed` and `TestTiles/not_placed` now use a file that crosses 180°, made by the new helper `uploadNotPlaced`. The reason that `TestMap` expects is now `crosses_180`. Their other assertions did not change.
- `TestTiles` makes that file before it starts to watch the temporary folder. Made inside the subtest, `gdaltest` left its folder there and the check failed.

`go test ./internal/api/ -run "TestMap|TestDownload|TestTiles"` before the code:

```
api_test.go:375: download = 404 "application/json", want 200 image/tiff
api_test.go:394: range = 404 "{\"error\":\"Not found.\"}\n", want 206 "II*\x00"
api_test.go:405: body = map[error:Not found.], want error "Image not found."
tiles_test.go:89: answer = map[... crs: ... placed:true ...], want placed, reason no_crs
tiles_test.go:92: answer = map[... crs: ...], want crs null
FAIL
```

## Step 3: implementation

- `service.go`: `Original`.
- `api.go`: the route `GET /api/images/{id}/file`. `picture` and `download` share `sendImageFile` (the name `serveFile` is taken in `static.go`). The headers of a file are set only after it is open.
- `tiles.go`: `crs` is null when empty, `reason` is left out when empty. `tileVersion` did not change.
- `raster/info.go`: the comment of `inDegrees` now includes geocentric CRSs (from the review of task 1). Comment only.

## Step 4: checks

The first run of `go test ./...` had one failure in `internal/raster`, in code that this task does not change:

```
--- FAIL: TestPrepareMapUnreferenced/local_CRS,_control_points (5.04s)
    place_test.go:313: PrepareMap() error: rename ...\map-1032787859 ...\map: Access is denied.
```

The second run passed. This rename error on Windows is already recorded in `GEO-16-gdal-package-summary.md`.

With `CGO_ENABLED=0`, the second run:

```
ok  geotiff-viewer/internal/api     18.231s
ok  geotiff-viewer/internal/raster  64.445s
ok  (config, domain, gdal, gdaltest, service, store)
```

`go vet ./...` and `gofmt -l cmd internal`: no output.

In `web/`: `npm test` 8 files, 169 tests passed. `npm run lint` no findings. `npm run build` built.

## Not checked

- No server was started and nothing was tried in a browser. The tests call the handler.
- `web/src/shared/api.ts` still says `crs: string` for a placed image. Task 3 changes it. The page already shows "No CRS" for null.
