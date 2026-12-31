# PostgreSQL Implementation Plan

> **For agentic workers:** built with the project skill [build-plan](../../.claude/skills/build-plan/SKILL.md), task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the app keeps its image details in PostgreSQL in place of SQLite. The files stay in the Docker volume.

**Architecture:** `compose.yaml` gets a second container, `database`. The package `internal/store` keeps its methods and talks to PostgreSQL through `database/sql`. A script, run one time by hand, copies today's records.

**Tech Stack:** `postgres:18.7`, `github.com/jackc/pgx/v5` v5.14.1 (its package `stdlib`). `modernc.org/sqlite` goes.

**Spec:** [PostgreSQL: design](GEO-56-postgresql-design.md)

Date: 30 December 2026. Status: **approved by the owner.** On 31 December 2026, the branch was rebased on `main`, which has the NDVI of a parcel and no `REQUIREMENTS.md` any more. The base design and the Docker design take its place in this plan. Commit IDs in the reports of task 1 and 2 are from before the rebase.

## Tickets

All are under the epic GEO-56.

| Task | Ticket | Type | Title | Depends on |
| --- | --- | --- | --- | --- |
| 1 | GEO-57 | Task | Start PostgreSQL together with the app and the Go checks | – |
| 2 | GEO-58 | Story | Keep the image details in PostgreSQL | 1 |
| 3 | GEO-59 | Task | Copy today's image details, and back up both volumes | 2 |
| 4 | GEO-60 | Task | Describe PostgreSQL in the documents, and check the whole app | 1–3 |

## Global Constraints

- Work on the branch `postgresql`, made from `main`. Its first commit has the design and this plan.
- The pages, the API and the GDAL commands do not change. `commands.golden`, `web/`, `internal/service`, `internal/raster`, `internal/gdal` and `internal/domain` do not change.
- `data/`, `.env`, port 8080 and the volumes `geotiff-viewer-data` and `geotiff-viewer-database` belong to the owner. **No task uses them.** Copying the owner's records is a step of the lead after task 4, and only after the owner says yes.
- A test server follows "A test server" in build-plan. In addition, set `POSTGRES_PASSWORD=testonly` in its `.env`, and remove the volume `NAME-database` at the end.
- PostgreSQL never gets `ports:`. It runs with `user: postgres`, `cap_drop: [ALL]` and `no-new-privileges:true`.
- Names inside Docker: service and host `database`, user `viewer`, database `viewer`, data folder `/var/lib/postgresql`.
- No password in Git, except `testonly` for the test database, which has no open port and no volume.
- No error message or log line shows the password.
- Remove only containers, volumes and images of this work, by name. Never `prune`.
- Text for the user in short, simple English. Files have LF line ends.

## Review Focus

1. An address with an id that is not a UUID, such as `/api/images/nope`: PostgreSQL refuses it for a `uuid` column. It must stay "Image not found." (404), not a 500 (task 2).
2. A file or band name with a zero byte or bytes that are not UTF-8: the upload works, with `�` in the name (task 2).
3. PostgreSQL restarts while the app runs: the next requests work again without a restart of the app (task 2).
4. `POSTGRES_PASSWORD` in `.env` was changed after the first start: a clear message, not a stack of errors (task 2).
5. The copy or the restore stops halfway, or runs a second time: nothing is half there or lost without a word (task 3).

## File Structure

| Path | Change |
| --- | --- |
| `compose.yaml` | The service `database`, its volume, the wait of `viewer` |
| `compose.test.yaml` | The service `database` for the tests, in memory only |
| `Makefile` | `make test` also stops the test database |
| `.env.example`, `internal/config/config.go`, `config_test.go` | `POSTGRES_PASSWORD` |
| `internal/store/store.go`, `store_test.go` | PostgreSQL |
| `internal/store/storetest/storetest.go` (new) | An empty database for one test |
| `internal/api/api_test.go`, `region_test.go` | Use `storetest` |
| `cmd/server/main.go`, `go.mod`, `go.sum` | The connection |
| `docs/GEO-56/copy-records.py` (new) | The one-time copy |
| `README.md`, the base design (`docs/GEO-1/GEO-1-geotiff-viewer-design.md`), the Docker design (`docs/GEO-49/GEO-49-docker-image-design.md`), `CLAUDE.md`, `build-plan`, `implementer.md` | The new container, volume, setting and commands |

---

### Task 1 (GEO-57): Start PostgreSQL together with the app and the Go checks

**Ticket.** Type Task. *PostgreSQL runs next to the app and next to the Go checks. The app does not use it yet.*

Acceptance criteria:

- `docker compose up` starts `database` and then `viewer`, which waits until PostgreSQL accepts connections.
- No port of PostgreSQL is open on the computer.
- Without `POSTGRES_PASSWORD`, nothing starts, and the message names the setting.
- A password with other characters than letters and digits is refused, and the message does not show it.
- `make test` starts a PostgreSQL of its own, stops it at the end, and still fails when a check fails.

**Files:** modify `compose.yaml`, `compose.test.yaml`, `Makefile`, `.env.example`, `internal/config/config.go`, `internal/config/config_test.go`, and the test command in `README.md`, `build-plan` and `implementer.md`.

**Interfaces, produces:**

- `config.Config.DatabasePassword string`
- For the Go tests, the variables `TEST_DATABASE_HOST=database` and `TEST_DATABASE_PASSWORD=testonly`.

- [x] **Step 1: Write the failing tests** in `config_test.go`:
  - Add `"POSTGRES_PASSWORD"` to `names`. `clean` sets it to `testonly` after it removed the other settings, and `defaults.DatabasePassword` is `"testonly"`. So the existing tests stay as they are.
  - `TestDatabasePassword`: `abcXYZ019` in the file is returned. For a missing setting, an empty one, `with space`, `a$b`, `a'b`, `ü`: an error of one line that starts with `POSTGRES_PASSWORD ` and does not contain the value.
  - `TestExample`: `.env.example` has the name with an empty value.
- [x] **Step 2: Run them:** `docker compose -f compose.test.yaml run --rm --build go go test -count=1 ./internal/config`. Expected: FAIL.
- [x] **Step 3: Read the setting** in `config.go`. Its fallback is empty. Message: `POSTGRES_PASSWORD must have only letters (a-z, A-Z) and digits, and at least one.`
- [x] **Step 4: Add the setting to `.env.example`,** empty, with a comment: choose any text of letters and digits; PostgreSQL takes it only at the first start; the README says how to change it.
- [x] **Step 5: Add the service `database` to `compose.yaml`:** image `postgres:18.7`, `POSTGRES_USER`, `POSTGRES_DB` and `POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:?Set POSTGRES_PASSWORD in .env, see .env.example}`, the volume `database` with the fixed name `geotiff-viewer-database`, and a health check with `pg_isready -h 127.0.0.1 -U viewer`. The `-h` matters: at the first start, PostgreSQL runs for a moment without the network, and must not count as ready then.
  - `viewer` gets `depends_on: database: condition: service_healthy`, and `POSTGRES_PASSWORD` in `environment`. So both containers always have the same value, also when a variable of the shell wins over `.env`.
- [x] **Step 6: Add `database` to `compose.test.yaml`,** with `tmpfs: ["/var/lib/postgresql:uid=999,gid=999,mode=0700"]` in place of a volume (tried, works with `user: postgres`) and the same health check. `go` waits for it and gets the two variables.
- [x] **Step 7: Change `make test`** to `docker compose -f compose.test.yaml up --build --force-recreate --no-log-prefix --attach go --exit-code-from go`. It stops the database at the end. The commands for one test stay `run --rm --build go go test ...`. They leave the test database running: write in the README that `docker compose -f compose.test.yaml down` stops it and keeps the caches.
- [x] **Step 8: Check `make test`.** Expected: `All checks passed.`, exit code 0, no running container of `geotiff-viewer-test`. Then break one test for a moment: exit code not 0. Undo it.
- [x] **Step 9: Check a test server:** both containers run, `docker compose ps` shows a port only for `viewer`, and the app works. Then an empty `POSTGRES_PASSWORD`: the message of step 5.
- [x] **Step 10: Commit:** `feat: PostgreSQL starts with the app and the Go checks`

---

### Task 2 (GEO-58): Keep the image details in PostgreSQL

**Ticket.** Type Story. *As the owner, I want the image details in PostgreSQL, so that the app uses a real database server.*

Acceptance criteria:

- Upload, list, map, displays, download and delete work as before, and all images are still there after a restart.
- An unknown id, also one that is not a UUID, gives "Image not found." (404).
- A name with a zero byte or bytes that are not UTF-8 can be uploaded.
- When PostgreSQL stops and comes back, the app works again without a restart.
- A wrong password stops the start with a clear message, without the password.
- `make test` passes, and `modernc.org/sqlite` is not in `go.mod`.

**Files:** modify `internal/store/store.go`, `store_test.go`, `internal/api/api_test.go`, `region_test.go`, `cmd/server/main.go`, `go.mod`, `go.sum`. Create `internal/store/storetest/storetest.go`.

**Interfaces.** Consumes: `config.Config.DatabasePassword`, the two test variables. Produces:

```go
package store

type Config struct {
	Host, User, Password, Database string
	Schema string // only for tests; empty: the normal one
}

var ErrPassword = errors.New("the database refused the password")

// Open connects, and creates the table when it is missing.
func Open(ctx context.Context, c Config) (*Store, error)
```

```go
package storetest

// Config returns the settings of a new, empty schema, which is removed when the test ends.
func Config(t testing.TB) store.Config
// New opens a store in a new, empty schema.
func New(t testing.TB) *store.Store
```

`Insert`, `List`, `Get`, `Hide` and `Close` keep their signatures.

The table:

```sql
CREATE TABLE IF NOT EXISTS images (
	id            uuid PRIMARY KEY,
	original_name text NOT NULL,
	uploaded_at   timestamptz NOT NULL,
	file_size     bigint NOT NULL,
	width         integer NOT NULL,
	height        integer NOT NULL,
	band_count    integer NOT NULL,
	band_names    jsonb NOT NULL,
	data_type     text NOT NULL,
	nodata        text,
	crs           text,
	pixel_size    jsonb,
	bands_assumed boolean NOT NULL,
	hidden        boolean NOT NULL DEFAULT false
)
```

- [x] **Step 1: Write `storetest`.** Each call makes a schema with a random name, and the connection uses it as its `search_path`. Without `TEST_DATABASE_HOST`, the test **fails** with a hint to `make test`. It is never skipped.
- [x] **Step 2: Change the existing store tests** to `storetest`, in the package `store_test` (an import circle otherwise). The ids become fixed UUIDs. `TestReopen` and `TestHide` open the same `Config` a second time. `TestHide` counts the rows with its own connection. What the tests check does not change.
- [x] **Step 3: Write the new failing tests:**
  - `TestIDThatIsNoUUID`: `Get` and `Hide` with `""`, `"nope"`, `"../x"`, a UUID in capital letters and one in `{}`, while the image exists: `domain.ErrNotFound`.
  - `TestTextThatPostgreSQLRefuses`: original name `"a\x00b\xffc.tif"` is read back as `"a�b�c.tif"`. The same for a band name, the data type, the NoData text and the CRS.
  - `TestTimeIsUTC`: `UploadedAt` has the location `time.UTC` and whole microseconds.
  - `TestLostConnection`: end the connections of the store with `pg_terminate_backend`. `List` works again within 5 seconds.
  - `TestWrongPassword`: `errors.Is(err, store.ErrPassword)`, and the text of the error does not contain the password.
  - `TestNoServer`: host `127.0.0.1`, where nothing listens: an error within 10 seconds, without the password.
- [x] **Step 4: Run them:** `docker compose -f compose.test.yaml run --rm --build go go test -count=1 ./internal/store/...`. Expected: FAIL.
- [x] **Step 5: Write `store.go`.**
  - Build the connection from the fields of a pgx configuration, not from a text with the password in it. Time limit to connect: 5 seconds. At most 10 connections. `SetMaxOpenConns(1)` and its comment go.
  - `Get` and `Hide` return `domain.ErrNotFound` for an id that is not a UUID in its normal form (`uuid.Parse`, then compare with `String()`), without asking the database.
  - `Insert` replaces zero bytes and bytes that are not UTF-8 with `�` in every text, **also in the band names before they become JSON**: PostgreSQL refuses `\u0000` in `jsonb`.
  - The order of the list stays: newest first, then the id.
- [x] **Step 6: Change `main.go`:** host `database`, user and database `viewer`. For `ErrPassword`: `POSTGRES_PASSWORD in .env is not the password of the database. See "Change the password" in the README.` The app no longer opens or makes `viewer.db`.
- [x] **Step 7: Change the API tests** to `storetest.New`. Then remove SQLite: `go mod tidy` in a container. Expected: `grep -c sqlite go.mod go.sum` gives 0 for both.
- [x] **Step 8: Run `make test`.** Expected: `All checks passed.`, and `git status` shows no change of `commands.golden`.
- [x] **Step 9: Check a test server** with an image of `testdata`: upload, thumbnail, map tile, download (same sha256), delete, `docker compose restart`. Then `docker compose stop database`: the list gives an error; `docker compose start database`: the list works without a restart of `viewer`. Then another password in `.env`: the message of step 6.
- [x] **Step 10: Commit:** `feat: image details in PostgreSQL`

---

### Task 3 (GEO-59): Copy today's image details, and back up both volumes

**Ticket.** Type Task. *The owner can take over the images of today, and make a backup that is complete.*

Acceptance criteria:

- One command copies all records of `viewer.db`, also the hidden ones, which stay hidden. It does not change `viewer.db`.
- A second run, a broken `viewer.db` or a stop halfway changes nothing in PostgreSQL.
- The backup has the files and the database. After a restore, all images are in the list and open.
- The backup refuses to run while the app or the database runs. The restore checks the backup file before it deletes anything.
- All commands work in Windows PowerShell 5.1 and in Git Bash.

**Files:** create `docs/GEO-56/copy-records.py`. Modify `README.md` ("Back up", "Restore", new: "Copy the image details from an older version", "Change the password").

**Interfaces.** Consumes: the table of task 2. Produces: `python3 -I copy-records.py FILE`, which writes SQL to the standard output.

- [x] **Step 1: Write the script.** It opens `FILE` read-only (`mode=ro`), and writes `BEGIN;`, one `INSERT` with named columns for each record, and `COMMIT;` as the last line. So a stop halfway saves nothing.
  - **The output has only ASCII characters,** because PowerShell 5.1 changes others in a pipe. Text is written as `U&'...'`:

    ```python
    def text(v):
        if v is None:
            return 'NULL'
        out = ''
        for c in v.replace('\0', '\ufffd'):
            if c == "'":
                out += "''"
            elif c == '\\':
                out += '\\\\'
            elif ' ' <= c <= '~':
                out += c
            else:
                out += '\\+%06X' % ord(c)
        return "U&'" + out + "'"
    ```

  - Text that is not UTF-8 is read with `�` in its place (`text_factory`). In the JSON of the band names, `\u0000` becomes `\ufffd`.
  - The time is `timestamptz 'epoch' + N * interval '1 microsecond'`.
- [x] **Step 2: Write the command in the README.** The new version has started once and is stopped, so the table exists. Then:

  ```powershell
  docker compose up -d --wait database
  docker run --rm --network none -v geotiff-viewer-data:/data:ro -v ./docs/GEO-56:/script:ro ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 python3 -I /script/copy-records.py /data/viewer.db | docker compose exec -T database psql -q -v ON_ERROR_STOP=1 -U viewer
  ```

  And one command that counts the records, to compare. Say that it is needed only one time.
- [x] **Step 3: Test the copy on a test server.** Make a `viewer.db` with the program of the commit before task 2 and three images of `testdata`, one of them hidden and one with the name `it's \ Đà.tif`. Then start the new version on the same volume and copy. Expected: two images in the list, both open, with the same names, sizes and times. A second run: an error, and the same number of records. A cut `viewer.db`: an error, no new record. Do it in PowerShell 5.1 and in Git Bash.
- [x] **Step 4: Change the backup.** One archive `backup\geotiff-viewer.tar` with both volumes: `files/` and `database/`. The rules of today stay: written under a temporary name, the older backup is kept, `DONE` at the end. New rules:
  - It stops if `postmaster.pid` is in the database volume: PostgreSQL runs, or did not stop correctly. The message says to start the app and stop it again.
  - The last entry of the archive is an empty file `COMPLETE`. The check of the restore needs it.
  - `viewer.db`, if it is there, is copied as a normal file.
- [x] **Step 5: Change the restore.** The check reads the whole archive and wants `COMPLETE`, a database and at least one `original.tif`, before anything is deleted. Then both volumes are emptied and filled. If it stops halfway, the app must not start with half of the images: the database folder comes last, under a temporary name first. Owners of the files are kept (10001 for the files, the user of PostgreSQL for the database). A backup of an older version is refused with `STOP`.
- [x] **Step 6: Write "Change the password":** start the database, `docker compose exec database psql -U viewer -c "\password"`, then the same password in `.env`, then a new start. Test it.
- [x] **Step 7: Test backup and restore on a test server,** in PowerShell 5.1 and in Git Bash: back up, upload one more image, restore, start. Expected: only the images of the backup, and all open. Then a cut archive, an archive without `COMPLETE`, and a backup while the app runs: `STOP`, and nothing changed.
- [x] **Step 8: Commit:** `docs: copy the image details, and back up both volumes`

---

### Task 4 (GEO-60): Describe PostgreSQL in the documents, and check the whole app

**Ticket.** Type Task. *The documents say how the app works now, and the whole app was checked once.*

Acceptance criteria:

- `README.md`, the base design, the Docker design, `build-plan` and `implementer.md` name the database container, its volume and `POSTGRES_PASSWORD`. `CLAUDE.md` names the volume as the owner's. No current document says that the app uses SQLite.
- The steps for a test server in `build-plan` work as they are written.
- The whole app was checked in the browser on a test server, and the large test image was uploaded.
- The last review of the branch has no open Critical or Important finding.

**Files:** modify `README.md`, `docs/GEO-1/GEO-1-geotiff-viewer-design.md`, `docs/GEO-49/GEO-49-docker-image-design.md`, `CLAUDE.md`, `.claude/skills/build-plan/SKILL.md`, `.claude/agents/implementer.md`.

- [x] **Step 1: README:** settings (`POSTGRES_PASSWORD`; the sentence that only `.env` sets the settings has a second exception now), "Start and stop" (a password is needed before the first start), "Where the images are" (two volumes that belong together), known limits. For the way back to an older version: images that were added after the change are not in `viewer.db`. The commands `docker compose run --rm viewer ...` also start the database and leave it running. In `.env.example`: Docker *changes* a value at `$`, and cuts it at ` #`.
- [x] **Step 2: The designs.** In the base design: the table of the designs gets a row for PostgreSQL, the technology rows for SQLite and the layers, and the image record if it differs. In the Docker design: a short note at the parts that changed (containers, volume, settings, `make test`), with a link to the new design. Do not rewrite its history.
- [x] **Step 3: CLAUDE.md:** add the volume `geotiff-viewer-database` to what belongs to the owner. Change nothing else there.
- [x] **Step 4: build-plan and implementer:** the password and the second volume of a test server. Then follow the steps as written.
- [x] **Step 5: Check:** `grep -rni sqlite README.md docs/GEO-1/GEO-1-geotiff-viewer-design.md CLAUDE.md .claude cmd internal` finds only the copy from the older version and the history of a decision.
- [x] **Step 6: Commit:** `docs: the image details are in PostgreSQL`

**Then the lead** follows part 4 of build-plan: all Go checks on the last commit, the check in the browser, the upload of the large image, the last review and the summary.

**With the owner, each only after a yes:**

1. The owner adds `POSTGRES_PASSWORD` to `.env`.
2. The lead copies the owner's records and checks that all images open. This comes before the merge, as for GEO-49.
3. The lead makes one backup with the new command, see "Back up" in the README.
4. Merge and push.
5. The lead deletes `viewer.db`, and `viewer.db-journal` if it is there, from the volume `geotiff-viewer-data`. The owner decided this on 30 December 2026. Before it, compare again: PostgreSQL has every id of `viewer.db`, and all images open. Ask one last time, because it cannot be undone and there is no way back to the old version after it. Delete only these files, by name. Then start the app and check the list.

The epic is Done only after step 5.
