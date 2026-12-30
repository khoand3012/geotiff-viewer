# GEO-57: Start PostgreSQL together with the app and the Go checks

Task 1 of the [plan](../GEO-56-postgresql-plan.md). Date: 30 December 2026. Branch `postgresql`, base 773a23b.

## Step 1 and 2: failing tests

Changed `internal/config/config_test.go` as in the brief: the new name, `clean` sets `testonly`, `TestDatabasePassword` (each wrong value from the file and from a variable), and `TestExample` wants an empty value.

One small gap: `TestFile` asserts that no name of `names` is in the environment after `Load`, and `clean` now puts `POSTGRES_PASSWORD` there. So `TestFile` alone unsets it, and `full` has the line `POSTGRES_PASSWORD=testonly`. No assertion changed or removed.

`a$b` is in single quotes in the test file, because godotenv would read it as `a`.

`docker compose -f compose.test.yaml run --rm --build go go test -count=1 ./internal/config`

```
internal/config/config_test.go:27:2: unknown field DatabasePassword in struct literal of type Config
FAIL	geotiff-viewer/internal/config [build failed]
```

Then with only the empty field added, to see the behaviour:

```
--- FAIL: TestNoFileGivesDefaults
--- FAIL: TestFile   (.env has an unknown setting "POSTGRES_PASSWORD")
--- FAIL: TestDatabasePassword/missing   (Load() error = nil)
--- FAIL: TestDatabasePassword/with_space_in_the_variable   (Load() error = nil)
--- FAIL: TestExample   (names = [... MAX_FILE_MB], want [... POSTGRES_PASSWORD])
FAIL	geotiff-viewer/internal/config
```

## Steps 3 to 7: the setting, Compose and `make test`

- `config.go`: `DatabasePassword`, empty fallback, only `[A-Za-z0-9]+`, with the message of the brief.
- `.env.example`: the empty setting with its comment. The header now names `POSTGRES_PASSWORD` next to `ADDR` as a variable that Docker takes from the shell first.
- `compose.yaml`, `compose.test.yaml`, `Makefile`: as in the brief.
- Choice: health check with `interval: 2s`, `retries: 30`. Without an interval, the first check comes after 30 seconds.
- README, build-plan and implementer: the new full test command. README also says how to stop the test database.

## Step 8: `make test`

```
== gofmt
== vet
== test
ok  	geotiff-viewer/internal/api	14.004s
ok  	geotiff-viewer/internal/config	0.043s
ok  	geotiff-viewer/internal/store	0.284s
All checks passed.
EXIT=0
```

(The other packages passed too.) `docker ps -a` showed `go` and `database` of `geotiff-viewer-test` as `Exited (0)`.

With a test that fails on purpose (a temporary file, removed after): `FAILED: test`, `go-1 exited with code 1`, `make: *** [Makefile:17: test] Error 1`, exit code 2, no running container. This was a second run on the same containers, and it showed no old output.

One test with `run`: passed, `geotiff-viewer-test-database-1` stayed `Up (healthy)`, and `docker compose -f compose.test.yaml down` removed it. The cache volumes are still there.

## Step 9: test server (`geo57test`, 127.0.0.1:8099)

`docker compose config` showed the name `geo57test`, the volumes `geo57test-data` and `geo57test-database`, and `127.0.0.1:8099`.

`docker compose up --build -d`:

```
Container geo57test-database-1 Healthy
Container geo57test-viewer-1 Starting

geo57test-database-1   Up 5 seconds (healthy)   5432/tcp
geo57test-viewer-1     Up 2 seconds             127.0.0.1:8099->8080/tcp
```

`5432/tcp` is inside Docker only: `PortBindings=map[]`. The database has `User=postgres CapDrop=[ALL] SecOpt=[no-new-privileges:true]`.

The app: page 200, upload of `testdata/scene_c_utm.tif` 201, list 200, thumbnail 200, download 200 with the same sha256. PostgreSQL 18.7 answers in the container.

Empty and missing `POSTGRES_PASSWORD`, each: exit code 1, no container.

```
error while interpolating services.database.environment.POSTGRES_PASSWORD: required variable POSTGRES_PASSWORD is missing a value: Set POSTGRES_PASSWORD in .env, see .env.example
```

`with space` on a new database volume: `viewer` exited with

```
POSTGRES_PASSWORD must have only letters (a-z, A-Z) and digits, and at least one.
```

All test containers, the network, both volumes and the image `geo57test-viewer` were removed by name.

## Concerns

1. **Docker changes some passwords before the app can check them.** `docker compose config` with these lines in `.env`:

   | Line in `.env` | Password that both containers get |
   | --- | --- |
   | `POSTGRES_PASSWORD=a$b` | `a` (accepted) |
   | `POSTGRES_PASSWORD=abc #x` | `abc` (accepted) |
   | `POSTGRES_PASSWORD='a$b'` | `a$b` (refused) |

   So a `$` without single quotes, or ` #`, is not refused. The app works, with a shorter password than written. A check of the raw line would need our own reading of `.env`, so it was not added.
2. **A refused password is already the password of a new database.** `database` starts before `viewer` checks it: with `with space` on a new volume, `psql` logged in with `with space`. After the owner corrects `.env`, the database still has the old one. Task 2 then shows "not the password of the database", and "Change the password" (task 3) fixes it. Options: keep it and say this in the README (suggested), or check the value in the `database` service too.
3. **The owner's folder on this branch.** Until `.env` has `POSTGRES_PASSWORD`, every `docker compose` command with `compose.yaml` stops with the message above, also `docker compose stop` (tried on the test copy). The running app is not touched. The other way round: the app of `main` refuses a `.env` with this new name ("unknown setting").

## Not checked

- The web part: nothing in `web/` changed.
- The browser.
- Ctrl+C in an attached `make` or `make test`.
- A computer without the image `postgres:18.7`: it was there already.
- The README backup and restore commands with the second container. Task 3 changes them.

## Proposed tickets

None.

## Addition before the review: the database checks the password too

Decided by the lead, for concern 2, which is now closed. The sections above show the state of the first commit.

- `compose.yaml`: the `command` of `database` checks the password, then `exec docker-entrypoint.sh postgres`. Only `a-z`, `A-Z` and `0-9`, tested with `LC_ALL=C` in a subshell. Same message as the server, without the password.
- `.env.example`: the comment says that other characters are refused or cut. Concern 1 stays as it is, by the decision of the lead.

Test server `geo57test`, new volumes, `docker compose up --build -d`:

| `POSTGRES_PASSWORD` in `.env` | Result | Files in the database volume |
| --- | --- | --- |
| `with space` | exit 1 | none |
| `'a$b'` | exit 1 | none |
| `ü` | exit 1 | none |

```
dependency failed to start: container geo57test-database-1 exited (1)
database-1  | POSTGRES_PASSWORD must have only letters (a-z, A-Z) and digits, and at least one.
```

A `docker compose up` in the foreground, as `make` does, shows the message too. After `up -d`, it is in `docker compose logs database`.

Then `testonly` on the same volume: both containers started, the list answered 200. PID 1 of `database` is `postgres`, without `LC_ALL`, and the server encoding is `UTF8`.

`docker compose stop`: `database exit 0`, log `database system is shut down`, no `postmaster.pid` in the volume.

All test containers, the network, both volumes and the image `geo57test-viewer` were removed by name.

Not run: `make test`, because no Go file changed. With Compose, the database now refuses such a password first, so only the Go tests check the same message of the server.

## Fixes after review

**I1, two runs of `make test` at once.** Reproduced first: run A on good code, after 12 s a test was broken and run B started. B attached to the container of A and ended with exit 0, "All checks passed."

`--force-recreate` is now in the `up` command: `Makefile`, `README.md`, `compose.test.yaml`, build-plan, implementer and step 7 of the plan. The README says not to run the checks two times at once. The same trial after the change (B with the broken test):

| Start of B after A | Run A | Run B |
| --- | --- | --- |
| 0 s | exit 2, its own checks (`FAILED: test`) | exit 2, "No such container" |
| 0.5 s | exit 2, "dependency database failed to start" | exit 2, its own checks (`FAILED: test`) |
| 1, 5, 12, 30 s | exit 2, code 143 | exit 2, code 143 |
| 75 s (A had finished) | exit 0, "All checks passed." | exit 2, its own checks (`FAILED: test`) |

So a run that is cut off does not end with 0. Two runs that overlap can both fail. These timings were tried, not every possible one.

Then one normal `make test`: all packages `ok`, "All checks passed.", exit 0. The broken test file was removed.

**I2, Docker changes the line of `.env`.** Not preventable without another approach. By the decision of the lead, the comment in `.env.example` describes it: Docker cuts a value at `$` or ` #`, and can print the line when it cannot read it. The printing of the line is from the review; I did not try it.

**M3.** The comment in `TestDatabasePassword` names `loadOnlyFile`.

M1 and M4 go to GEO-60.
