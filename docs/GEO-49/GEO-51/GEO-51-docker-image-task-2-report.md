# GEO-51: Start the app with only Docker (task 2 report)

Ticket **GEO-51**, epic GEO-49. Branch `docker-image`, BASE `9ba082a`.

The sections were written together after the work, not one after each step.

All tests of the app ran in a copy of the project (`git archive` plus the changed files) in the temporary folder, with a `.env` made from `.env.example`, `ADDR=127.0.0.1:8099`, project `geo49test` and `DATA_VOLUME=geo49test-data`. The owner's `data/`, `.env` and port 8080 were not used.

## The review findings of task 1 (commit `3229bc2`)

- `compose.test.yaml`: the comment says that a new top folder with Go code needs a mount. Plan, task 1 step 2: says what was built.
- `.gitattributes`: `* text=auto eol=lf`, `*.tif binary`. A clone with `core.autocrlf=true`: 0 files with CRLF in the working folder.
- The one CRLF file was `docs/GEO-32/GEO-37/GEO-37-code-colours-task-5-report.md`. No test or document reads it, so it is LF now. Only the line ends changed (`git diff --ignore-space-at-eol` is empty).
- Comments in `displays.go` and `upload.go` give reasons that are true on Linux. `filepath.ToSlash` in `place.go` is gone.
- New test `TestDisplayLimitFolderCannotBeRemoved`: the rename fails because a non-empty `old-<key>` folder without write rights has the new name. No code change. It needs a user that is not root, as in `make test`. It passed at once (the code exists), so it was checked with a temporary change (remove the display in place after a failed rename): `FAIL ... want all 11 displays`. With the real code: `PASS`.

## Step 1: `.dockerignore`

`*`, then `cmd`, `internal`, `go.mod`, `go.sum` and the files of `web/` that the build needs. A probe image that copies the whole context, with `data/x`, `.env`, `web/.env` and `web/node_modules` in the copy: none of them is in it.

## Steps 2 and 3: stages and `compose.yaml`

`Dockerfile` has the stages `web`, `build`, `checks`, `app` (last). The GDAL version is in one line (stage `gdal`). `compose.yaml` is as in the brief, plus `build: .`.

## Step 4: `.env.example` and `Makefile`

- **A test changed.** `TestExample` wanted every setting in `.env.example`, and the brief removes `DATA_DIR` and `WEB_DIR`. It now wants exactly all names without these two. Red first: `names = [... DATA_DIR ... WEB_DIR], want [...]`. The check that the example gives the defaults is unchanged.
- `.env.example`: the file is needed; `ADDR` is the address to open, not the one that the server prints; `ADDR` needs an IP address; the line about paths is gone (no path setting is left). The sentence "A real environment variable wins over .env" is gone: a variable of the computer does not reach the container (`ADDR` is the exception).
- `Makefile`: `start` is `docker compose up --build`; `build:client` and `server` are gone.

## Step 5: checks in the copy

| Criterion | Result |
| --- | --- |
| `make` builds and starts | Yes, at `127.0.0.1:8099` |
| Ctrl+C stops it | A real Ctrl+C to the console of `make`: `Compose Stopping Gracefully`, ended after 1.0 s with `make: *** Error 130`. `compose stop`: 0.6 s |
| Does not start with Docker | `restart=no` |
| Without `.env` | `make` and `docker compose up --build`: `required variable ADDR is missing a value: Copy .env.example to .env first`, exit not 0, no `.env` made. One exception, below |
| Empty `BASEMAP_URL` | `"basemap_url":"","basemap_vector_url":""` |
| Unknown name | `.env has an unknown setting "BASEMAP_ULR".`, container ends with exit 1 |
| Images stay | `down`, then `up` with `DATA_DIR=data` and `WEB_DIR=web/dist` added to `.env`: the image is listed, the download is the same, no `/app/data` |
| Normal user | `uid=10001 gid=10001`, `/app/server` is process 1, `cap_drop: ALL`, `no-new-privileges` |
| Image content | Without mounts: `/app` has `server` and `web`, `/data` is empty and belongs to 10001. No `go`, `node` or `npm`; no `.env` |
| `docker port` | `8080/tcp -> 127.0.0.1:8099` |

API with `testdata/scene_c_utm.tif`: upload 201, `/map` `placed:true`, tile 200 `image/webp`, thumbnail and preview 200, `/display` 200 and a tile of it 200, download 200 with the same SHA-256 (`c4de612e…`), `/` and `/images/{id}` 200, a file that is no TIFF 422.

## Step 6: the large image

A synthetic GeoTIFF of 10980 x 10980 x 3 (361,747,452 bytes): upload 201 in 1.8 s, one tile 200 in 0.06 s, download the same in 1.3 s. `/data` 346 MB, `/tmp` 4 kB after it, server 129 MiB of memory. Docker sets no limit on the upload; the upload goes into the volume, and `/tmp` gets only the pictures of a request. The disk of Docker has 945 GB free. The image has one value in all pixels, so these are not the times of a real image. The test with the 334 MB file is for the lead.

## Step 7: Go checks

`make test` after all changes: exit 0, all packages `ok`, `All checks passed.`

## For the lead to decide

1. **`.env` missing, but `ADDR` set in the shell:** the check of compose passes, Docker makes a folder `.env`, and the server stops. Tried `bind: { create_host_path: false }`: no effect here; Docker Desktop makes a missing source also with `docker run --mount`. Not kept. Suggestion: accept it, as it needs both a missing file and the variable.
2. **Corrected after the review.** `ADDR=:8080`, `8080` and a range such as `8000-8098` published on all addresses without a message. The first report named only `:8080` and said that Compose cannot solve it. The container can: see "Fixes after the review".
3. **`ADDR=localhost:8080`** worked before and now fails: `invalid IP address: localhost`. Said in `.env.example`.
4. **`.env` without an `ADDR` line** had the default before. Now it stops with `Copy .env.example to .env first`. This follows from the line of the brief.
5. **Commit lines:** the first commit has `Claude Opus 5.6`, as in the task message. The second has `Claude Sonnet 5.6`, the model that did the work, as the session asks.

## Fixes after the review

- **An address without a host is refused.** `compose.yaml` gives `ADDR` to the container as `PUBLISHED_ADDR`. Without `host:port` in it, the container prints `ADDR must be an IP address and a port, ...` and ends with exit 1. Else `exec` starts the server, which stays process 1. The server did not change.
- **Message without `ADDR`:** `Copy .env.example to .env first, and set ADDR in it`. This replaces the text in point 4 and in the table above. `"${ADDR:-}"` in `environment` keeps a warning of Compose out of the output.
- `.env.example`: only this file sets the settings, except `ADDR`. `.dockerignore`: one comment line.
- The `.env` folder of point 1 goes into the README (task 4). Nothing built for it.
- **Second review:** `ADDR=[]:8098` passed the check, and Docker publishes it on all addresses. `compose.yaml` now refuses a text that starts with `[]`.
- Checked with `docker compose run --rm`, no ports: before the fix `[]:8099` and `[]:8000-8099` started the server; now they, `8099` and `:8099` end with the message and exit 1; `[::1]:8099` and `127.0.0.1:8099` start. A normal `up` on `127.0.0.1:8099` answered 200. `make test` not run: no Go file changed.

Checked in a new copy:

| Case | Result |
| --- | --- |
| `ADDR=8097`, `:8097`, `8097-8097` | The message, `Exited (1)`, then `curl` gets no connection and nothing listens |
| `ADDR=localhost:8097`, `8097:8097` | Docker refuses: `invalid IP address` |
| The test of the text, in a container without ports | Starts with `127.0.0.1:8099`, `0.0.0.0:8099`, `[::1]:8099`; refuses `:8099`, `8099`, `8000-8098`, empty |
| Normal start | `127.0.0.1:8099`, `/app/server` is process 1 as user 10001, upload 201, download the same |
| Stop, Ctrl+C on `make` | 0.6 s; 1.0 s |
| No `.env`; `.env` without `ADDR` | The new message, exit not 0, no `.env` made |
| Empty `BASEMAP_URL` | No basemap. With `BASEMAP_URL` set in the shell too: still none. Empty in the shell, set in `.env`: the value of `.env` |

`make test`: exit 0, `All checks passed.`

**Known limit:** Docker opens the port before the container checks the address. So the port is open until the container ends, but no server listens. In one of the runs with `:8097`, a request just after the end still got a connection with an empty reply. It was gone in the next four runs.

## Not checked

- `make client` and the web tests and lint: `web/` did not change. `npm run build` ran in the image.
- The pages in a browser.
- A Linux computer as host. There, `.env` must be readable for the user 10001.
- `README.md` and `REQUIREMENTS.md` still describe the old way: task 4.

## Left on the computer

- The image `geotiff-viewer-test-go` and the two cache volumes of `make test`.
- In the temporary folder, `d2/big.tif` and `d2/bigdl.tif` (362 MB each): a safety check refused the removal, so they stay. Some small helper files of the first step are in `/tmp` of Git Bash, not in the temporary folder.
