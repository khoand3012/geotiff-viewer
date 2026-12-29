# Task 8 report: README and large-file test

Step 4 (browser check) is not part of this work. The reviewer does it.

## Step 1: Write the large-file test

What I did: added `TestSentinelUpload` in `internal/api/sentinel_test.go`. It reuses `newApp` and `decode` from `api_test.go`. It runs the handler with `httptest.NewServer` and sends the file as a stream (`io.Pipe` and a multipart writer). `HeapInuse` is read every 10 ms while the file is sent. The highest value is compared with the value before the upload. The size of the preview is read with `gdalinfo`.

Failing-test step: the server code already exists, so the test cannot fail for missing code. To show that the memory check works, I changed the sender to read the whole file into memory (`io.ReadAll`), ran the test, and then removed the change. Expected failure: the memory limit.

```
sentinel_test.go:126: file 333811619 bytes, upload 804.899ms, end of upload to response 1.5980657s
sentinel_test.go:127: HeapInuse before 1392640 bytes, highest 832577536 bytes, growth 831184896 bytes
sentinel_test.go:147: HeapInuse grew by 831184896 bytes, want less than 100000000
--- FAIL: TestSentinelUpload (2.48s)
```

Result without the break (`go test -count=1 -v -run Sentinel ./internal/api`, run twice):

```
sentinel_test.go:122: file 333811619 bytes, upload 611.8447ms, end of upload to response 1.6107997s
sentinel_test.go:123: HeapInuse before 1236992 bytes, highest 1703936 bytes, growth 466944 bytes
--- PASS: TestSentinelUpload (2.30s)
sentinel_test.go:122: file 333811619 bytes, upload 590.9319ms, end of upload to response 1.6019429s
sentinel_test.go:123: HeapInuse before 1228800 bytes, highest 1761280 bytes, growth 532480 bytes
--- PASS: TestSentinelUpload (2.28s)
```

With `SENTINEL_TIF` empty the test shows `--- SKIP` ("SENTINEL_TIF is not set").

Inconsistencies or choices:
- My first version of the test failed with "status = 200, want 201". The cause was in the test: `ResponseRecorder` sets `Code` again on the first write. I now use `WriteHeader`. The server answered correctly.
- Choices: helper names `heapInUse`, `watchHeap`, `sendFile`. "End of upload" is the moment when the sender has handed the whole body to the connection.
- The memory figure covers the Go test process (server and test client). It does not include the GDAL programs.

## Step 2: Run every test

What I did: ran the commands of the brief in PowerShell, with `CGO_ENABLED=0` and `-count=1` (no cached results). No files changed.

```
go vet ./...          -> exit 0
go test ./...         -> ok internal/api, ok internal/raster, ok internal/store (cmd/server has no tests)
npm --prefix web test -> Test Files 3 passed (3), Tests 45 passed (45)
go test -v -run Sentinel ./internal/api:
  file 333811619 bytes, upload 1.3627375s, end of upload to response 3.6388539s
  HeapInuse before 1212416 bytes, highest 1654784 bytes, growth 442368 bytes
  --- PASS: TestSentinelUpload (5.13s)
```

The time to the response was 1.6 s to 3.6 s over the runs. The limit is 10 s.

Inconsistencies or choices: None.

## Step 3: Write the README

What I did: added `README.md`. Known limits come from REQUIREMENTS sections 2 and 3. Before writing, I checked that GDAL reads the CRS with only the OSGeo4W `bin` folder on the PATH (without `GDAL_DATA` and `PROJ_LIB`): it does.

Commands of the README that I ran:

| Command | Result |
| --- | --- |
| `go version`, `node --version`, `gdalinfo --version` | go1.27.5, v26.15.1, GDAL 3.13.4 |
| `npm --prefix web run build` | built, 21 modules |
| `go run ./cmd/server` (with `-data` in a temporary folder and `-web web/dist`; port 8080) | page 200, upload of `scene_c_utm.tif` 201 |
| `npm --prefix web run dev` | `http://localhost:5173/` 200, `/api/images` through it 200 |
| `go test ./...`, `npm --prefix web test` | pass (step 2) |
| `go test ./internal/raster -run TestSelectBands` | pass |
| `go vet ./...`, `npm --prefix web run lint` | no findings |
| Large-file test commands (with the real file path) | pass (steps 1 and 2) |
| `ipconfig` | shows an IPv4 address |

Not run: `npm --prefix web install` (`web/node_modules` is complete, `npm ls` exit 0) and `go run ./cmd/server -addr 0.0.0.0:8080` (opens the app to the network). The firewall steps were not tried. Ctrl+C was not tried: I stopped the servers that I started by process id. The server on port 18080 was not touched.

Note: the build wrote `web/dist` again from unchanged sources.

Inconsistencies or choices:
- The plan header lists two accepted limits that are not in REQUIREMENTS: files with a colour table show wrong greys, and undeclared NaN values can spoil the brightness. The task said to take the limits from REQUIREMENTS, so the README does not list them. I did not test them. See "Open points".

## Step 5: Check what is in Git

Command: `git ls-files`, before the commit (60 files).

- No `data/`, `web/dist/` or `node_modules/`.
- The only `.tif` files are the six in `testdata/`.
- No database, WebP or key files.

The commit adds three files: `README.md`, `internal/api/sentinel_test.go` and this report.

Inconsistencies or choices: None.

## Step 6: Commit

What I did: committed the three files with the message `docs: add README and final checks`. `REQUIREMENTS.md` is not in the commit and no box is ticked, as the task says (the brief's `git add` line includes it).

Inconsistencies or choices: None.

## Self-review

- The test streams the file. The deliberate break shows that the memory check detects a whole-file read.
- The test checks status 201, the image size, the preview size, the time and the memory growth.
- The README has no names of people, companies or clients, and no email addresses.
- `gofmt -l` and `go vet` are clean.

## Open points

- Should the README also list the two limits from the plan header (colour table, undeclared NaN)? Options: add them to the README, add them to REQUIREMENTS section 2 too, or leave them out.
- Step 4 (browser check, including `-addr 0.0.0.0:8080`) is for the reviewer.
