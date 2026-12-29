# Map tiles task 4 report: the two addresses

## Step 1 and 2: Write the failing tests

What I did: wrote `TestMap`, `TestMapAtTheSameTime`, `TestMapCancelled`, `TestTiles` and `TestTileLimit`, with every case of the brief. I also added `TestOverlap` (tiles that only meet the extent at an edge or a corner) and `TestMapWaitCancelled` (a request that waits for the lock).

Files changed:
- New: `internal/api/tiles_test.go`

## Step 3: Run the tests and see them fail

Command: `go test ./internal/api/ -run 'Map|Tile|Overlap'`

```
internal\api\tiles_test.go:179:18: undefined: mapAnswer
internal\api\tiles_test.go:291:13: undefined: overlap
internal\api\tiles_test.go:322:7: undefined: newHandler
internal\api\tiles_test.go:357:7: undefined: newHandler
FAIL	geotiff-viewer/internal/api [build failed]
```

To see the failure of the addresses too, I ran the HTTP tests alone once: without the tests of inside functions, and with a temporary stub for `mapAnswer`. Both changes were then removed.

```
--- FAIL: TestMap/placed (0.00s)
    tiles_test.go:59: status = 404, want 200; body: {"error":"Not found."}
--- FAIL: TestMapAtTheSameTime (0.51s)
    tiles_test.go:121: answer 0 = 404 {"error":"Not found."}
```

Why this is expected: the two addresses do not exist.

## Step 4: Implement

- `internal/api/tiles.go` (new): the two handlers, `prepare` with the lock, `makeTile` with the job limit.
- `internal/api/api.go`: the two routes, the fields `locks` and `jobs`, and `newHandler`, so that a test can reach the handler.
- `cmd/server/main.go`: the start-up check covers the four GDAL tools.

Choices:
- **Different from the brief:** the lock of an image is a channel with one place, not a `*sync.Mutex`. A request cannot stop waiting for a mutex when it is cancelled. The `sync.Map` for each image id is as in the brief. The spec leaves this to the builder.
- A place of the job limit is given back before the tile is sent, so that a slow browser does not hold it.
- The tile is read into memory and written directly. `http.ServeContent` would also send `Cache-Control` with status 206, and the brief allows it only with 200.
- `z`, `x` and `y` are read before the image is prepared, so that a value that is not a number starts no GDAL command.

## Step 5: Run the tests and see them pass

Command: `go test -count=1 ./internal/api/ -run 'Map|Tile|Overlap'`

```
ok  	geotiff-viewer/internal/api	10.725s
```

Command: `go test -count=5 ./internal/api/ -run 'MapAtTheSameTime|MapCancelled|MapWait|TileLimit'`

```
ok  	geotiff-viewer/internal/api	15.918s
```

### The test of 10 requests fails without the lock

For one run, I removed the lock from `prepare`, and then put it back.

```
api: rename ...\map-34235410 ...
--- FAIL: TestMapAtTheSameTime (1.79s)
    tiles_test.go:123: answer 0 = 500 {"error":"Something went wrong. Please try again."}
```

### All tests

`go test -count=1 ./...` passed (`api`, `raster`, `store`). `go vet ./...` passed. `gofmt -l internal cmd` printed nothing.

## Step 6: Commit

`git add internal cmd docs/reports/map-tiles-task-4-report.md`, message "feat: serve map tiles of an image".

## Self-review

- The two addresses, status codes, error texts and the `Cache-Control` value match the brief and the spec.
- The data folder of the project was not touched. All tests use temporary folders.

## Open points

- Every tile request takes the lock of its image for a short time, to read `map.json`. During the first preparation of an image, its other requests wait.
- The job limit counts tile commands only, as in the spec. The first preparation of different images is not limited.
