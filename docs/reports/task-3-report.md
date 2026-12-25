# Task 3 report: store the image records in SQLite

## Step 1: Write the failing tests

- Added `internal/store/store_test.go` with the five tests in the brief: `TestInsertAndGet`, `TestListNewestFirst`, `TestListEmpty`, `TestGetUnknown` and `TestReopen`.
- Command: none in this step. The tests are run in step 2.
- Choices:
  - The test times have whole microseconds, the precision that the brief sets. So the tests compare whole records with `reflect.DeepEqual`.
  - The second record in `TestInsertAndGet` also has no band names (empty slice) and `BandsAssumed` false.
- Inconsistencies: None.

## Step 2: Run the tests and see them fail

- Command: `CGO_ENABLED=0 go test ./internal/store/`
- Output (exit code 1):

```
# geotiff-viewer/internal/store [geotiff-viewer/internal/store.test]
internal\store\store_test.go:14:44: undefined: Store
internal\store\store_test.go:16:12: undefined: Open
internal\store\store_test.go:24:30: undefined: Store
internal\store\store_test.go:31:18: undefined: Image
(...)
internal\store\store_test.go:124:21: undefined: ErrNotFound
internal\store\store_test.go:124:21: too many errors
FAIL	geotiff-viewer/internal/store [build failed]
FAIL
```

- This is expected: the package has no code yet. The output includes `undefined: Open`, as the brief says.
- Inconsistencies or choices: None.

## Step 3: Implement the store

- Added `internal/store/store.go`: `Image`, `ErrNotFound`, `Store`, `Open`, `Insert`, `List`, `Get`, `Close`, with the signatures in the brief. The package does not import `internal/raster`.
- Ran `go get modernc.org/sqlite`, then `go mod tidy`. `go.mod` and the new `go.sum` changed. The only direct requirement is `modernc.org/sqlite v1.64.0`.
- `go get` output (shortened):

```
go: downloading modernc.org/sqlite v1.64.0
go: downloading modernc.org/libc v1.80.1
(...)
go: added modernc.org/sqlite v1.64.0
```

- `go mod tidy` also downloaded modules that the dependencies use in their own tests (for `go.sum` checks). It added no new requirement.
- `github.com/google/uuid v1.6.0` is now in `go.mod` as indirect, because SQLite's dependencies use it. This task does not import it.
- Concurrency (Task 4 calls the store from several requests): I used a temporary test with 50 goroutines, each doing `Insert`, `List` and `Get`.
  - Before the fix it failed: `100 errors, first: insert image: database is locked (5) (SQLITE_BUSY)`
  - Fix: `db.SetMaxOpenConns(1)` in `Open`, so that calls wait for each other.
  - After the fix, `CGO_ENABLED=0 go test -count=20 -run Tmp ./internal/store/` gave `ok`.
  - I removed the temporary test, because the brief does not list it.
- Choices (left open by the brief):
  - One connection, as above. No other SQLite settings.
  - Records with the same time are ordered by `id`.
  - `Get` and `List` always return an empty slice for `band_names`, also if `nil` was inserted.
  - `nodata`, `crs` and `pixel_size` are stored as NULL when nil.
  - `Open` does not create the folder of the database file. A temporary test showed: `open database data/viewer.db: unable to open database file (14)`. With the folder present, the relative path `data/viewer.db` works on Windows.
- Inconsistencies: None.

## Step 4: Run the tests and see them pass

- Command: `CGO_ENABLED=0 go test -count=1 -v ./internal/store/` (run before the connection fix)
- Output:

```
--- PASS: TestInsertAndGet (0.01s)
--- PASS: TestListNewestFirst (0.01s)
--- PASS: TestListEmpty (0.00s)
--- PASS: TestGetUnknown (0.00s)
--- PASS: TestReopen (0.01s)
PASS
ok  	geotiff-viewer/internal/store	2.273s
```

- Final checks, after the fix and after removing the temporary tests:

```
CGO_ENABLED=0 go test -count=1 ./...   ok  geotiff-viewer/internal/raster  7.252s
                                       ok  geotiff-viewer/internal/store   2.579s
gofmt -l .                             (no output)
CGO_ENABLED=0 go vet ./...             (no output, exit 0)
CGO_ENABLED=0 go build ./...           (no output, exit 0)
go mod verify                          all modules verified
```

- Inconsistencies or choices: None. Steps 3 and 4 were written to this report together, after the final checks.

## Step 5: Commit

- Command: `git add go.mod go.sum internal/store docs/reports/task-3-report.md`, then `git commit` with the message `feat: store image records in SQLite` and the Co-Authored-By line.
- The report file is added too, as the implementer rules require. The brief's `git add` line does not name it.
- Inconsistencies or choices: None.

## Self-review

- The signatures, JSON tags and table content match the brief. The record fields match REQUIREMENTS section 6, "Image record".
- All values in SQL are passed as parameters. The uploaded file name is never part of the SQL text.
- All five tests in the brief exist and pass. They failed first because the package had no code.
- `-race` was not run, because it needs cgo.

## Open points

- Task 5 must create the `data` folder before it calls `store.Open`.
- No permanent test covers concurrent calls. If someone removes `SetMaxOpenConns(1)`, the tests still pass. The owner can ask for a concurrency test.
- Task 4: when `github.com/google/uuid` is imported, `go mod tidy` moves it to the direct requirements.
