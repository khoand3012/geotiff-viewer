# Task 4 report: the HTTP API

## Step 1: Write the failing tests

- Added `internal/api/api_test.go` with: `TestUploadAndRead`, `TestUploadSameFileTwice`, `TestUploadRejected`, `TestUploadExactLimit`, `TestUploadCancelled`, `TestUploadNameIsNotAPath`, `TestUnknownImage`. They use the real `Renderer` and only files in `testdata/`. The damaged file is made the same way as in Task 2.
- Added `TestConcurrentUse` to `internal/store/store_test.go` (imports `strconv` and `sync`).
- Check of `TestConcurrentUse`. I removed `db.SetMaxOpenConns(1)` for a moment, then put the file back from a copy. `git diff --stat internal/store/store.go` then showed no change.

```
CGO_ENABLED=0 go test -count=20 -run TestConcurrentUse ./internal/store/
ok  	geotiff-viewer/internal/store	4.731s

(line removed) go test -count=1 -run TestConcurrentUse ./internal/store/
--- FAIL: TestConcurrentUse (0.02s)
    store_test.go:155: Insert: insert image: database is locked (5) (SQLITE_BUSY)
    (...)

(line restored) go test -count=1 ./internal/store/
ok  	geotiff-viewer/internal/store	2.135s
```

- My first command to write `api_test.go` failed (`No such file or directory`), because the folder did not exist. I wrote the file again.
- Choices (small additions inside the listed tests):
  - `TestUploadRejected` has two more rows: a body larger than the body limit (the other 413 path), and a `file` field with no chosen file.
  - `TestUploadSameFileTwice` also checks that `band_names` is `[]` in the JSON, because this file has no band names.
  - `TestUploadAndRead` also reads `GET /api/images/{id}` and `file_size`.
  - `TestUnknownImage` also checks an unknown API path (`Not found.`).
- Inconsistencies: None.

## Step 2: Run the tests and see them fail

- Command: `CGO_ENABLED=0 go test ./internal/api/`
- Output (exit code 1):

```
# geotiff-viewer/internal/api [geotiff-viewer/internal/api.test]
internal\api\api_test.go:38:13: undefined: New
internal\api\api_test.go:38:60: undefined: Config
FAIL	geotiff-viewer/internal/api [build failed]
FAIL
```

- This is expected: the package has no code yet. It matches the brief (`undefined: New`).
- Inconsistencies or choices: None.

## Step 3: Implement the read routes

- Added `internal/api/api.go`: `Config`, `New`, the four `GET` routes, the `/api/` fallback, and the JSON and error responses.
- Every image route calls `store.Get` first. The file path is built from the stored id.
- Command: `CGO_ENABLED=0 go test -count=1 -v -run TestUnknownImage ./internal/api/`
- Output (shortened): `--- PASS: TestUnknownImage (0.01s)`, `ok  geotiff-viewer/internal/api`.
- The upload tests still fail at this point, as expected, because there is no `POST` route yet. For example: `status = 404, want 201; body: {"error":"Not found."}`.
- Choices (left open by the brief):
  - A wrong method on a known path (for example `DELETE /api/images`) falls through to the `/api/` fallback and returns 404 `Not found.`, not 405. So the answer is always JSON.
  - A record whose picture file is missing returns 500 and writes a log line.
  - Pictures are sent with `http.ServeContent`, so `HEAD`, `Range` and `If-Modified-Since` work.
- Inconsistencies: None.

## Step 4: Implement the upload

- Added `internal/api/upload.go` and the route `POST /api/images` in `api.go`.
- The body is read with `r.MultipartReader()`, so the file goes directly to `original.tif`. `http.MaxBytesReader` limits the body to `MaxFileBytes` + 1 MiB. The file's own bytes are counted for the exact limit.
- Order: `Inspect`, `Render`, `Insert`, all with `r.Context()`. One deferred function deletes `images/{id}/` unless `Insert` succeeded. The file is closed before any delete.
- Commands: `go get github.com/google/uuid`, then `go mod tidy`. `github.com/google/uuid v1.6.0` moved from an indirect to a direct requirement. `go.sum` did not change.
- Choices (left open by the brief):
  - `No file` (400) also covers a request that is not multipart, and a `file` field with an empty file name (a form sent with no chosen file).
  - Only the first `file` field is used.
  - A broken or cancelled body returns 500 and writes a log line. So does a cancelled request during GDAL. No client reads these answers.
  - `original_name` is `part.FileName()`. Go removes folder parts from it (`/`, and on Windows also `\`).
  - `band_names`: when at least one band has a name, the list has one entry per band, with `""` for a band without a name.
  - `uploaded_at` is cut to whole microseconds, so the 201 answer is the same as later reads.
  - The time limit error is also written to the log.
- Inconsistencies: one, about `Insert` and a cancelled request. See "Open points".

## Step 5: Run the tests and see them pass

- Command: `CGO_ENABLED=0 go test -count=1 ./...`
- Output:

```
ok  	geotiff-viewer/internal/api	4.996s
ok  	geotiff-viewer/internal/raster	7.051s
ok  	geotiff-viewer/internal/store	1.801s
```

- `gofmt -l .` printed nothing. `go vet ./...` passed. `go test -count=5 ./internal/api/` gave `ok`.
- Extra checks with a temporary test file, removed afterwards (not committed):
  - Request cancelled after 0, 20, 60, 120 and 200 ms: status 500 each time, 0 folders left.
  - Time limit of 1 ns: `500 {"error":"The image took too long to process."}`, 0 folders left.
  - Limit text: `500 MB`, `1000 bytes`, `1500000 bytes`.
  - Over the limit through a real local connection (Go client, limit 1000 bytes, files of 1,001 bytes to 50 MiB, 10 times each): 413 every time.
  - Cancel during `Insert`: see "Open points".
- Inconsistencies or choices: None new.

## Step 6: Commit

- Files: `go.mod`, `internal/api/`, `internal/store/store_test.go`, and this report. `go.sum` is unchanged.
- Message: `feat: add image upload and read API`, with the co-author line.

## Self-review

- Every row of the error table is in `uploadError` or the read routes, with the exact text.
- File paths use only ids that the server made or stored.
- The database record is saved last. The one exception to "no broken entry" is below.
- Temporary checks are removed. `git status` showed only the files of this task.

## Open points

1. **Decision needed: a cancelled request during `Insert` can leave a list entry without files.**
   - The brief says: pass `r.Context()` to every step, and delete the folder unless `Insert` succeeded. REQUIREMENTS section 6 says that the list never shows a broken image, and section 9 expects no entry after a cancelled upload.
   - Found: `modernc.org/sqlite v1.64.0` (`stmt.go`, lines 130 to 135) returns the context's error when the context ends during the statement, even if the row is already saved. The handler then deletes the folder, but the record stays.
   - Evidence: a temporary test called `store.Insert` 3,000 times and cancelled the context at a random time (0 to 3 ms). `Insert` returned an error 1,686 times. In 1,603 of these the record was saved. These numbers show that it can happen, not how often it happens in use: the request must be cancelled in the few milliseconds of the insert.
   - Effect: an entry with a broken thumbnail. Phase 1 has no delete function.
   - I did not change the code. Options:
     - A. In `store.Insert`, return early if the context has ended, then run the statement with `context.WithoutCancel(ctx)`. The handler does not change. (My recommendation.)
     - B. In the handler, call `Insert` with `context.WithoutCancel(r.Context())`. This differs from the brief's "every step".
     - C. In the handler, after a failed `Insert`, look for the record and keep the folder if it exists.
     - D. Accept it as a known limit.
2. For Task 6: the real-connection check used the Go client only. A browser can behave differently when the server answers before it has read the whole body. The check in the page before sending is still needed.
