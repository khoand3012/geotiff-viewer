# GEO-53: Describe Docker as the only way, and check the whole app (task 4 report)

Ticket **GEO-53**, epic GEO-49. Branch `docker-image`, BASE `5cae376`. Date: 30 December 2026.

This report covers steps 1 and 2. Steps 3 to 5 belong to the session that leads the work. The sections were written together at the end.

The owner's `data/`, `.env`, port 8080 and the volume `geotiff-viewer-data` were not used.

## Step 1: documents

- `README.md`: install (Docker Desktop, Git; Node.js only for web development), start and stop, settings without `DATA_DIR` and `WEB_DIR`, where the images are and the warning about `down --volumes`, web development, tests, office network, known limits. The backup section is byte for byte the same (compared by script); "Settings" now stands before it.
- `REQUIREMENTS.md`: the settings and network rows, a new table "Decided on 30 December 2026" (Docker), the technology table (Backend, Files, new row Run), `/data/images/…` in the map and display sections, one Docker time at the speed target, the test files in `testdata`, the definition of done without "including GDAL". The display rules, the API and the GDAL commands did not change.
- Skill `build-plan`: the Go check is `make test`, a new section "A test server", the volume belongs to the owner.
- Agent `implementer`: the same. Agents `task-reviewer` and `branch-reviewer`: the volume in "Limits"; `task-reviewer` also how to run one Go test.
- Design: status "Built". Old reports and summaries did not change.

Choices:

- The office network text names only what is known: on this computer, the program that listens on the published port is `com.docker.backend.exe` of Docker Desktop. The rules of Windows Firewall were not read.
- A test server removes its volume with `docker volume rm NAME-data`, not with `down --volumes`. The latter would delete the owner's volume if `DATA_VOLUME` was not set in that shell.
- `-update` of `commands.golden`: a second mount of `internal/raster/testdata`, for writing.
- The one-time copy of `data/` is not in the README, as the owner decided.

Found while trying the commands:

- **The old README command for one test was wrong:** `TestSelectBands` is in `internal/domain`, not in `internal/raster` (`no tests to run`). Corrected.
- **A missing `.env` with `ADDR` in the shell needs one step more** than "delete the folder". The old container still expects a folder, so the next `up` fails with `not a directory`. `docker compose down`, then `up`, works (200). The README says so.
- `Copy-Item .env.example .env` copies *into* a folder `.env` without a message. So the folder must be deleted first.

## Commands of the README, tried

In a copy (`git archive HEAD` plus the new README) with its own `.env` (`127.0.0.1:8099`), project `geo49docs`, volume `geo49docs-data`. Docker 29.10.2, Compose 5.8.1.

| Command or claim | Result |
| --- | --- |
| `Copy-Item .env.example .env` | File without a byte order mark |
| `docker compose up --build` (with `-d`), `make start` | `GeoTIFF viewer: http://[::]:8080`; `127.0.0.1:8099` answers 200; upload works |
| `docker compose stop`, `down`, `up` | The image is still listed |
| `make -j2 start client` | App and Vite start; `localhost:5173/api/config` 200. The processes were ended with `taskkill`, not Ctrl+C |
| `make test` | `All checks passed.` (without Make: the same command as in the Makefile) |
| One test | `ok geotiff-viewer/internal/domain` |
| `-update` with the second mount, after a changed golden file | `ok`; the file is the same as the committed one again |
| Large-file test with the 334 MB file | `PASS`: upload 1.71 s, end of upload to answer 0.84 s |
| `npm --prefix web test`, `run lint` | 701 tests passed; lint without a finding. `node_modules` was copied, not installed |
| `ls -l /data/images`, `rm -rf /data/images/FOLDER`, `rm -rf /data/images/*/map` with `docker compose run --rm viewer` | Work from PowerShell; `map` is gone after it |
| `BASEMAP_URL=` in `.env`, a `BASEMAP_URL` variable in the shell, stop and start | `"basemap_url":""`, no vector basemap |
| `.env` with a byte order mark | `Cannot read .env: it starts with a byte order mark.` |
| No `.env`, `ADDR` set in the shell | A folder `.env`, `Cannot read .env: read .env: is a directory.` |

All `geo49docs` containers, volumes, images and the copy were removed by name.

## Times of the 334 MB image

Measured by the lead on 30 December 2026 in Docker (image of 334 MB). The Windows times are from GEO-11 and GEO-32.

| Step | Docker | Windows |
| --- | --- | --- |
| Upload | 2.07 s | 2.48 s |
| First `/map` | 0.22 s | 0.78 s |
| Tile, zoom 8 | 0.17 s | 0.29–0.36 s |
| Tile, zoom 11 | 0.08 s | 0.19 s |
| Tile, zoom 13 | 0.07 s | 0.17 s |
| Numbers of one band, first time | 3.9 s | 5.3 s |
| Prepare a display | 0.57–2.25 s | 1.3–3.4 s |
| 12 tiles at once | 0.24–0.44 s | 0.4–1.2 s |

The lead also checked in the browser: upload over the API, map, all five display types, opacity and saturation, two layers, the Reset dialog, no console errors. The download is not named in that list, and is one of the criteria of the ticket.

## Step 2: commit

Only documents changed, so no code tests are needed. `make test` and the web tests passed in the copy, see above.

## Not checked

- The backup and restore commands (a reviewer checks them).
- `docker compose stop` of an attached app with Ctrl+C (checked in task 2).
- The refused values of `ADDR` (checked in task 2).
- The office network from a second computer, and the rules of Windows Firewall.
- A Linux computer as host, also for `-update`.
- Pasting into an interactive PowerShell window.

## For the lead

- **`CLAUDE.md`, proposed, not made:** (1) it says that the plan `docs/GEO-1/…` has "the build and test commands". Those are the Windows commands. Proposal: "Build and test commands are in README.md." (2) Add to "Workflow" or a new line: "`data/`, `.env`, port 8080 and the Docker volume `geotiff-viewer-data` belong to the owner."
- `make test` in the project folder: Compose reads the project's `.env` for variables of the compose file. `compose.test.yaml` has none, and nothing of `.env` is in the container.

## Fixes after the review

From 7c7e6d6. The backup section and `CLAUDE.md` did not change.

| Finding | Fix |
| --- | --- |
| A test server was safe only when every command had `-p`, `DATA_VOLUME` and `ADDR` | The copy is made safe one time: `sed` changes the project name and the volume default in its `compose.yaml`, and its `.env` has the port 8099. Then the commands are short. `docker compose config` is checked before the first start. This replaces the choice about `-p` above |
| The project folder was protected only against `docker compose up` | `build-plan` and `implementer` forbid `make`, `make start`, every `docker compose` command with `compose.yaml`, and the server outside Docker. `make test` and `compose.test.yaml` are allowed |
| README: "Put this line in `.env`" added a second line | "Change the line `BASEMAP_URL=...`" and "Change the line `ADDR=...`" |
| README: how to get the project | `git clone` and `cd` in "Install" |
| README: how to close the network again | `ADDR=127.0.0.1:8080`, then stop and start |

The commands of "A test server" were tried word for word, with `NAME` = `geo49docs` and a folder in the temporary folder:

- `docker compose config`: name `geo49docs`, volume `geo49docs-data`, `127.0.0.1`, port `8099`.
- `up --build -d`: 200 on `127.0.0.1:8099`, and the only new volume is `geo49docs-data`.
- `down`, `volume rm`, `image rm`: no `geo49docs` object is left.

Only documents changed, so no code tests. Not checked: `git clone` from GitHub (the address is the one of `origin`).

## Fixes after the last review

From 274fade. `CLAUDE.md` did not change.

| Finding | Fix |
| --- | --- |
| Copy document: a backup cannot save images that were uploaded in Docker before a new copy | Download them in the app, and upload them again after the copy. New at the top: do the copy before the first start, and paste the command as it is |
| Design: `ADDR` does not work as before | The decisions say what is refused and by what. "Not tried yet" is up to date. 8 of 10 criteria are ticked |
| REQUIREMENTS: two decisions of the owner were missing | One-time copy by hand, and no start with Docker |
| `node:26-slim` is a moving tag | `node:26.15.1-slim`, the version of the image on this computer (same digest, `sha256:a74d6378…`). Also in the design and the plan |
| README: `rm -rf /data/images/FOLDER` without a name deletes all images | A form that stops without a name |
| Plan: the restore, and the exception of Review Focus 3 | Added |

Checks:

- `make test` in the project folder, after the change of the `Dockerfile`: `All checks passed.`
- In a copy (`geo49docs`, port 8099): `docker compose build --no-cache` with the new tag, `npm run build` in it, then 200 and an upload 201.
- The remove command, from PowerShell: without a name, and with `""`, it says `write the folder name` and both folders stay. With `unfinished`, only that folder is gone. Without a name it also stops from Git Bash.
- All `geo49docs` objects were removed by name. `node:26-slim` and `node:26.15.1-slim` stay on the computer.

Open in the design:

- "Upload, map, display settings and download work in the browser": the browser check of the lead, as given to this task, does not name the download. Over the API it was checked (task 2).
- "The existing images are in the volume": waits for the owner.
