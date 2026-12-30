# GEO-58: Keep the image details in PostgreSQL

Task 2 of the [plan](../GEO-56-postgresql-plan.md). Date: 30 December 2026. Branch `postgresql`, base 35633c5.

## Steps 1 to 4: test helper and failing tests

- New package `internal/store/storetest`: `Config` and `New`, as in the brief. A third function, `Connect`, gives a test its own connection (used by `TestHide` and `TestLostConnection`).
- `store_test.go`: now package `store_test`, with fixed UUIDs. What the tests check did not change. `TestGetUnknown` and `TestHideUnknown` use an unknown UUID; other text is in `TestIDThatIsNoUUID`.
- Six new tests, as in the brief.
- `TestLostConnection` sets `PGAPPNAME`, so it ends only the connections of its own store. It fails when it finds none.

`docker compose -f compose.test.yaml run --rm --build go go test -count=1 ./internal/store/...`

```
internal/store/storetest/storetest.go:19:33: undefined: store.Config
FAIL	geotiff-viewer/internal/store [build failed]
```

A build failure does not show that each test can fail. So after step 5, I broke four behaviours on purpose (ID check, cleaning, UTC, `ErrPassword`), ran the tests and restored the file:

```
--- FAIL: TestIDThatIsNoUUID   (Get("nope") err = ... SQLSTATE 22P02, want ErrNotFound)
--- FAIL: TestTextThatPostgreSQLRefuses   (... 0x00 (SQLSTATE 22021))
--- FAIL: TestTimeIsUTC   (location = x, want UTC)
--- FAIL: TestWrongPassword   (... SQLSTATE 28P01), want ErrPassword)
```

`TestLostConnection` and `TestNoServer` were not seen to fail: `database/sql` and pgx give this behaviour.

## Steps 5 to 7: store, main and API tests

- `store.go` and `main.go` as in the brief. The connection text is only `sslmode=disable`; the password is a field.
- API tests use `storetest.New`.
- pgx added and `go mod tidy` run in a `golang:1.27.5` container, with only `go.mod`, `go.sum`, `cmd` and `internal` mounted. `grep -c sqlite go.mod go.sum` gives `go.mod:0` and `go.sum:0`.

## Step 8: all Go checks

`docker compose -f compose.test.yaml up --build --force-recreate --no-log-prefix --attach go --exit-code-from go` (after the fix of step 9):

```
== gofmt
== vet
== test
ok  	geotiff-viewer/internal/api	12.658s
ok  	geotiff-viewer/internal/raster	39.761s
ok  	geotiff-viewer/internal/store	9.979s
All checks passed.
```

(The other packages passed too.) `commands.golden` did not change.

## Step 9: test server (`geo58test`, 127.0.0.1:8099)

**Defect found, and fixed.** `docker compose restart` restarts both containers at once and does not wait for the health check. The app found PostgreSQL not ready and stopped. It stayed down, because there is no restart policy:

```
viewer-1  | open database viewer on database: failed to connect to ... dial tcp 172.21.0.3:5432: connect: connection refused
```

The design says "Not ready at the start: The app waits". So `Open` now tries again every 0.5 s, for 8 s in total. A wrong password is not tried again. The interface did not change. New test, seen to fail first:

```
--- FAIL: TestServerStartsLate (1.01s)   (... 127.0.0.1:5432: connect: connection refused)
```

`TestNoServer` now takes 8 s (limit: 10 s).

Then all of step 9 again, with new volumes:

| Check | Result |
| --- | --- |
| Upload `scene_c_utm.tif`, thumbnail, preview, map tile | 200, `image/webp` |
| Download | same sha256 (`c4de612e…`) |
| Name with a zero byte and a byte that is not UTF-8 | uploaded; details and download name show `a�b�c.tif` |
| `docker compose restart`, three times | list and download as before |
| `docker compose stop database` | list and details: 500, "Something went wrong. Please try again." |
| `docker compose start database` | list works at the first try, no restart of `viewer` |
| Delete | 204, then "Image not found." (404) |
| Data folder | only `images`, no `viewer.db` |
| Other password in `.env` | `viewer Exited (1)`, `POSTGRES_PASSWORD in .env is not the password of the database. See "Change the password" in the README.` The new password is in no log line |

In the first run, also `nope`, an unknown UUID, the id in capital letters and in `{}` gave 404 for `GET` and `DELETE`.

The containers, network, image and the volumes `geo58test-data` and `geo58test-database` are removed.

## Notes

- The answer of the upload itself still has the zero byte (`"a\u0000b�c.tif"`), because the service returns its own record, not the saved one. The list and the details show `�`. To change this, `internal/service` or the API would have to change.
- The message for a wrong password names "Change the password" in the README. That section does not exist yet (task 4).
- The README still names `viewer.db` (tasks 3 and 4).
- Two unnamed Docker volumes (`1e921041…`, `503d5e4b…`, made 07:53:26 UTC) appeared during this task. No command of this task makes one, so they are still there. They may come from the review that ran at the same time.

## Not checked

- The pages in a browser (task 4). `web/` did not change, so no web checks.
- A restart of the computer or of Docker.
