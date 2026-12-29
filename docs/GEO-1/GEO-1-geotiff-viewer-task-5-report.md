# Task 5 report: the server program

## Step 1: Write the failing tests

What I did:
- New `internal/api/static_test.go`:
  - `TestWithStatic`: `/` and `/images/abc` give `index.html`; `/assets/app.js` gives the script; `/assets/missing.js`, `/assets/` and `/assets` give 404; `/api/nope` gives the JSON 404.
  - `TestWithStaticWithoutWebFolder`: without the web folder, page addresses give 404 and `GET /api/images` gives 200.
- `internal/store/store_test.go`: `TestHide` now counts the rows of the `images` table and no longer calls `AllIDs`.

Command and output:

```
$ go test ./internal/store/
ok  	geotiff-viewer/internal/store	2.496s
```

The changed `TestHide` passes at once. This is expected: it checks behaviour that already exists, in another way.

Inconsistencies or choices: the checks for `/assets/`, `/assets` and the missing web folder are not in the brief's test list. They come from the task instructions for this run.

## Step 2: Run the tests and see them fail

```
$ go test ./internal/api/
# geotiff-viewer/internal/api [geotiff-viewer/internal/api.test]
internal\api\static_test.go:35:7: undefined: WithStatic
internal\api\static_test.go:70:20: undefined: WithStatic
FAIL	geotiff-viewer/internal/api [build failed]
FAIL
```

This is the failure that the brief expects: `WithStatic` does not exist yet.

Inconsistencies or choices: None.

## Step 3: Implement `WithStatic` and `main.go`, and remove `AllIDs`

What I did:
- New `internal/api/static.go`: `WithStatic`.
- New `cmd/server/main.go`: flags `-addr`, `-data`, `-web`; GDAL check; data folders; store; open the address; print it; `ReadHeaderTimeout` 10 seconds; no total read timeout.
- `internal/store/store.go`: removed `AllIDs`.

Command and output:

```
$ gofmt -l .          (no output)
$ go vet ./...        vet=0
$ CGO_ENABLED=0 go build ./...   build=0
```

Choices that the brief leaves open:
- Requests with a path that starts with `/api/` go to the API handler. All other requests are for the web files.
- A missing path under `/assets/` returns 404. Any other path that is not a file returns `index.html`, also a path with a dot such as `/favicon.ico`.
- A folder is never served, so no file list is shown.
- For web files, methods other than GET and HEAD return 405.
- Address in use: the program checks `syscall.EADDRINUSE` and the Windows error 10048 (private name `wsaeAddrInUse`). Other errors when the address is opened are printed as they are.
- The printed line is `GeoTIFF viewer: http://<address>`.

Inconsistencies: the global constraints say "The server listens on `127.0.0.1` only", but the brief also asks for an `-addr` flag. The flag accepts any address, for example `0.0.0.0:8080` or `:8080`. I did not add a check. See "Open points".

## Step 4: Run the tests and see them pass

```
$ go test ./...
?   	geotiff-viewer/cmd/server	[no test files]
ok  	geotiff-viewer/internal/api	5.803s
ok  	geotiff-viewer/internal/raster	15.973s
ok  	geotiff-viewer/internal/store	2.967s
```

`cmd/server` has no tests; the brief asks for none. Step 5 checks it by hand.

Inconsistencies or choices: None.

## Step 5: Try it with `curl`

What I did: ran `go run ./cmd/server -data <temporary folder>`. The folder is in the session scratchpad, outside the repository. Port 8080 was free, so I used the default address. `web/dist` does not exist.

```
GeoTIFF viewer: http://127.0.0.1:8080
--- upload (testdata/scene_c_utm.tif)
{"id":"cf4299dd-32f7-448e-b949-8a3388df922d","original_name":"scene_c_utm.tif","uploaded_at":"2026-12-25T07:33:12.89178Z","file_size":486765,"width":400,"height":400,"band_count":3,"band_names":[],"data_type":"Byte","nodata":null,"crs":"WGS 84 / UTM zone 51N (EPSG:32651)","pixel_size":[5,5],"bands_assumed":false}
HTTP 201
--- list
[ the same record, one item ]
HTTP 200
--- pages
/: 404 page not found                      HTTP 404
/images/abc: 404 page not found            HTTP 404
/api/nope: {"error":"Not found."}          HTTP 404
--- second server
The address 127.0.0.1:8080 is already in use. Is the server already running?
exit status 1
exit=1
--- list after restart
[ one item ]   HTTP 200   (compared byte for byte with the first list: SAME)
--- files
data/images/cf4299dd-.../original.tif
data/images/cf4299dd-.../preview.webp
data/images/cf4299dd-.../thumbnail.webp
data/viewer.db
--- GDAL not on the PATH (built program, run with PATH=/usr/bin)
GDAL was not found. Install GDAL and add its tools to the PATH.
exit=1
```

With GDAL not found, the data folder was not created.

I stopped the two servers that I started, by process id (580 and 27428; both were `server.exe` from the Go build folders). After that, nothing listened on port 8080.

Inconsistencies or choices: None.

## Step 6: Commit

Commit message `feat: add server program`, with the co-author line. Files: `cmd/server/main.go`, `internal/api/static.go`, `internal/api/static_test.go`, `internal/store/store.go`, `internal/store/store_test.go` and this report. The commit command in the brief names only `cmd` and `internal/api`. The brief also changes `internal/store`, so I added those two files too.

## Self-review

- Start order is as the brief says: GDAL check, data folders, store, address, print.
- Nothing is deleted at start-up.
- Values: 500,000,000 bytes, 60 seconds, `ReadHeaderTimeout` 10 seconds, no total read timeout.
- `http.Dir` refuses names that leave the web folder.
- The test for `/api/nope` uses the real API handler.

## Open points

1. For the owner: the constraint "The server listens on `127.0.0.1` only" and the `-addr` flag can conflict. The default is correct, but a user can start the server with `-addr 0.0.0.0:8080`. The app has no login. Options: (a) keep as it is; (b) refuse addresses that are not on this computer; (c) let the flag set only the port.
2. The pages were not tried with a real React build. It does not exist yet (Tasks 6 and 7).
3. The address-in-use message was checked with a second copy of this server. I did not check the case of another program that listens on `0.0.0.0:8080`.
