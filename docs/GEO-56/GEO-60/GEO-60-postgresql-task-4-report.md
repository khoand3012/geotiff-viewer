# GEO-60: Describe PostgreSQL in the documents, and check the whole app

Task 4 of the [plan](../GEO-56-postgresql-plan.md). Date: 31 December 2026. Branch `postgresql`, base 79cd466.

This report covers the documents. The lead does the check in the browser, the large upload and the last review.

## Step 1: README and `.env.example`

- PostgreSQL in the introduction and under "Install". "Start and stop": write the password before the first start. `POSTGRES_PASSWORD` in the settings table and as the second exception. "Where the images are": two volumes that belong together.
- The case "`.env` is missing" needs both variables in the shell now, and the password must be written into the new file.
- Known limits: `docker compose run --rm viewer` also starts the database; the way back to an older version; the 8 seconds after a restart.
- The limit "cancel an upload while the server saves the record" was no longer true: `Insert` ignores a cancel after its start (`internal/store/store.go`). The limit about a lost answer of the database takes its place.
- The sections "Back up", "Restore", "Copy the image details" and "Change the password" are not changed. I saw no problem in them; I did not run them again.
- `.env.example`: only the comment changed.

## Step 2: the designs

- Base design: a row for the PostgreSQL design, the two technology rows, one exception at "the record is last", and `�` in texts.
- Docker design: one note under "Start, settings and data" and two sentences in the list below it. The history stays.

## Steps 3 and 4: CLAUDE.md, build-plan, agents

- CLAUDE.md: only the second volume, as in the brief. So CLAUDE.md itself does not name the container or `POSTGRES_PASSWORD`; build-plan and the base design, which it links, do.
- build-plan: the password, the second volume in the check of the config and in the clean-up, and `docker compose logs viewer` to see that the app is ready.
- implementer, task-reviewer, branch-reviewer: the second volume. task-reviewer also says how to stop the test database that `run` leaves.

## Following the test server steps

Copy from `git archive HEAD` with the changed files, `NAME` = `geo60test`, 127.0.0.1:8099. The commands ran in Git Bash as written.

- `docker compose config`: name `geo60test`, volumes `geo60test-data` and `geo60test-database`, `127.0.0.1` port `8099`, password `testonly`.
- `up --build -d`, then `logs viewer`: `GeoTIFF viewer: http://[::]:8080`.
- Upload of `testdata/scene_c_utm.tif`: 201; it is in the list; thumbnail 200.
- `down`, `volume rm`, `image rm`: done. No container, volume, network or image of `geo60test` is left.

The steps needed no correction after this run.

## README claims, tried on the same server

| Claim | Result |
| --- | --- |
| Without a password, `docker compose stop` fails | `required variable POSTGRES_PASSWORD is missing a value` |
| No `.env`, both variables in the shell | Docker made a folder `.env`; the viewer did not start |
| The recovery from it (PowerShell) | `down`, `up -d`: the app started, the image was in the list |
| `run --rm viewer ls -l /data/images` with the app stopped (PowerShell) | one folder; the database kept running |
| `run --rm viewer sh -c 'rm -rf /data/images/*/map'` | exit 0 |
| Remove one folder: no name, then a real name | `STOP: write one folder name`, exit 1; then exit 0 |
| One Go test with `run` | `ok .../internal/domain` |
| `TestCommands -update` (in the copy) | `ok`; `commands.golden` unchanged |

In Git Bash, the `ls` command needs `MSYS_NO_PATHCONV=1`. The README is for PowerShell, so it is not changed.

## Step 5: check

`grep -rniE sqlite README.md docs/GEO-1/GEO-1-geotiff-viewer-design.md CLAUDE.md .claude cmd internal`: no match. The other current designs (not GEO-56 and GEO-49) have no SQLite either.

## Checks

`.env.example` is read by a Go test, so `make test` ran after the last change of it: gofmt, vet and all packages `ok`, `All checks passed.` No Go or YAML file changed. No web checks: `web/` did not change.

## Not checked

- The Sentinel test command and the large upload (the lead does the upload).
- `make client`, the web commands, the office network.
- The 8 seconds after a restart and the lost answer of the database: taken from the code and from the brief, not tried.
- The two claims about an older version: taken from the code (`config.go` refuses unknown names) and the design, not tried with an older version.

## Open for the lead

The PostgreSQL design still says "Not built yet" at its top. It is not in the files of this task.
