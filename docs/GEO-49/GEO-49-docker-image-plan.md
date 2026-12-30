# Docker Image Implementation Plan

> **For agentic workers:** built with the project skill [build-plan](../../.claude/skills/build-plan/SKILL.md), task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the app and its Go checks run in Docker on Linux, with one command each.

**Architecture:** one `Dockerfile` with several stages. `compose.yaml` runs the app with a volume for the data and the file `.env`. `compose.test.yaml` runs the Go checks with GDAL.

**Tech Stack:** Docker with Compose, `ghcr.io/osgeo/gdal:ubuntu-small-3.13.4`, `golang:1.27.5`, `node:26.15.1-slim`. No new Go module or npm package.

**Spec:** [Docker image on Linux](GEO-49-docker-image-design.md)

Date: 30 December 2026. Status: **approved by the owner.**

## Tickets

All are under the epic GEO-49.

| Task | Ticket | Type | Title | Depends on |
| --- | --- | --- | --- | --- |
| 1 | GEO-50 | Task | Run the Go checks on Linux with one command | – |
| 2 | GEO-51 | Story | Start the app with only Docker | 1 |
| 3 | GEO-52 | Task | Copy the existing images into the Docker volume | 2 |
| 4 | GEO-53 | Task | Describe Docker as the only way, and check the whole app | 1–3 |

## Global Constraints

- Work on the branch `docker-image`, made from `main`. Its first commit has the design and this plan.
- The pages, the API and the GDAL commands do not change. `commands.golden` does not change.
- Base images have fixed versions, as in "Tech Stack". Nothing else is downloaded, except the Go modules and npm packages of the lock files.
- `data/`, `.env` and port 8080 belong to the owner. **No task before task 3 reads them.** Tests of the app run in a copy of the project in a temporary folder, with a `.env` made from `.env.example`, on `127.0.0.1:8099`, with `-p geo49test` and `DATA_VOLUME=geo49test-data`.
- Remove only containers, volumes and images with names of this work. Never use `docker system prune` or `docker volume prune`: other programs of the owner run in Docker.
- The published port is always on the address of `ADDR`. Never publish a port without an address.
- Files in the image have LF line ends.

## Review Focus

1. `docker build` in a folder with `data/` and `.env`: neither is sent to Docker or is in the image (task 2).
2. `BASEMAP_URL=` with nothing after it, in `.env`: no basemap, for images with a sensitive location (task 2).
3. `.env` is missing: a clear message, and no folder with the name `.env` appears (task 2). Known exception: with `ADDR` set in the shell, Docker makes a folder `.env`. The README describes it.
4. An older `.env` that still has `DATA_DIR=data`: the data goes into the volume, not into the container, where it would be lost (task 2).
5. The copy stops halfway, or the volume has data already: nothing is overwritten without a word (task 3).

## File Structure

| Path | Change |
| --- | --- |
| `Dockerfile` (new) | Stages `web`, `build`, `checks`, `app`. `app` is the last one |
| `.dockerignore` (new) | Only what the build needs goes to Docker |
| `compose.yaml` (new) | The app |
| `compose.test.yaml` (new) | The Go checks |
| `Makefile` | `start`, `test`, `client`. `server` and `build:client` go |
| `.env.example` | Without `DATA_DIR` and `WEB_DIR` |
| `internal/gdal/client_test.go` | The three tests that fail on Linux |
| `internal/raster/display.go`, `rename_test.go`, `cmd/server/main.go`, `internal/service/display_tiles_test.go`, `internal/gdal/statistics.go` | The parts only for Windows go |
| `README.md`, `REQUIREMENTS.md`, `.claude/skills/build-plan/SKILL.md`, `.claude/agents/implementer.md` | Docker in place of the Windows way |

---

### Task 1 (GEO-50): Run the Go checks on Linux with one command

> **Ticket (Task).** The Go tests need GDAL and until now ran only on Windows. They must run where the app will run.
> **Acceptance criteria**
> - `make test`, and the same command without Make, runs all Go tests, `go vet ./...` and `gofmt -l cmd internal` on Linux with GDAL 3.13.4. It fails if one of them fails.
> - All tests pass. Only the test that needs the 334 MB image is skipped.
> - It needs no Go and no GDAL on the computer, and no `.env`. It does not write into the project folder.
> - A second run does not download the modules again.
> - The code that only Windows needed is gone.

**Produces:** the stage `checks` and the user `10001:10001`, which task 2 uses too.

- [x] **Step 1:** Write the stage `checks`: the GDAL image, `/usr/local/go` copied from `golang:1.27.5`, a user with the number 10001, and folders of this user for the Go caches. `CGO_ENABLED=0`.
- [x] **Step 2:** Write `compose.test.yaml` (`name: geotiff-viewer-test`, service `go`): only what the checks read, each read-only below `/src`, and named volumes for the two caches. Its command runs all three checks, also when an earlier one fails, and ends with an error if one failed. `gofmt -l` always ends with 0, so its output must be tested.
- [x] **Step 3:** Run it: `docker compose -f compose.test.yaml run --rm --build go`. **Expected:** exactly `TestCancelWhileToolRuns`, `TestTimeLimitWhileToolRuns` and `TestCheckEachTool` fail.
- [x] **Step 4:** Correct these tests: the fake tools have no file extension. Run again: PASS.
- [x] **Step 5:** Remove `renameRetry`, `renameWaits` and `rename_test.go` (`PrepareDisplay` uses `os.Rename`), `wsaeAddrInUse`, and the `runtime.GOOS == "windows"` part of `TestDisplayLimitFolderInUse`. That test must now expect what Linux does: the folder in use is removed at once, and ten are left. Correct the NaN comment in `statistics.go`; its code stays.
- [x] **Step 6:** Add `make test`. Check that the command gives an error for a wrong format, a `go vet` finding and a failing test, one after the other, and undo each.
- [x] **Step 7:** Run all. **Commit:** `test: run the Go checks on Linux in Docker`

### Task 2 (GEO-51): Start the app with only Docker

> **Ticket (Story).** As a user, I want to start the app with one command and only Docker, so that I do not install Go, Node.js or GDAL.
> **Acceptance criteria**
> - `make`, or `docker compose up --build`, builds and starts the app at the address `ADDR` of `.env`. Ctrl+C stops it. It does not start by itself with Docker.
> - Without `.env`, it stops with `Copy .env.example to .env first`, and makes no file or folder.
> - All other settings of `.env` work as today: an empty `BASEMAP_URL` turns the basemap off, and an unknown name stops the start with today's message.
> - The images stay when the container is removed and made again, also with an older `.env` that has `DATA_DIR`.
> - The server runs as a normal user. The image has no `data/`, `.env`, source code, Go or Node.js.
> - The API, upload and download work as before.

**Interfaces:** environment of the stage `app`: `ADDR=0.0.0.0:8080`, `DATA_DIR=/data`, `WEB_DIR=/app/web`. Working folder `/app`. The server reads `/app/.env`, and the environment wins over it.

- [x] **Step 1:** `.dockerignore`: ignore everything (`*`), then allow only what the stages copy. Check with a file `data/x` and a `.env` in the temporary copy that they are not in the build.
- [x] **Step 2:** Stage `web`: `npm ci` from the two package files first, then the source and `npm run build`. Stage `build`: `go mod download` first, then `go build -trimpath ./cmd/server`. Stage `app`: the server, `/app/web`, and `/data` that belongs to the user 10001. `USER 10001:10001`.
- [x] **Step 3:** `compose.yaml` (`name: geotiff-viewer`, service `viewer`):

```yaml
ports: ["${ADDR:?Copy .env.example to .env first}:8080"]
volumes:
  - data:/data
  - { type: bind, source: .env, target: /app/.env, read_only: true }
security_opt: ["no-new-privileges:true"]
cap_drop: [ALL]
# at the top level
volumes: { data: { name: "${DATA_VOLUME:-geotiff-viewer-data}" } }
```

  `DATA_VOLUME` is only for tests and is not described in `.env.example`: the server would refuse it there. No `restart`.
- [x] **Step 4:** `.env.example`: remove `DATA_DIR` and `WEB_DIR`. Say that the file is needed, and that `ADDR` is the address on this computer. `Makefile`: `start` is `docker compose up --build`. `client` stays.
- [x] **Step 5:** Check in the temporary copy, and put the output in the report: each criterion of the ticket; `docker port` shows `127.0.0.1`; `id` in the container; upload, `/map`, one tile, `/display`, and a download with the same checksum; `docker compose down`, then `up`, and the image is there; an `.env` with `DATA_DIR=data`.
- [x] **Step 6:** Check that the large image fits: Docker's own limits for an upload of 334 MB and the temporary folder. The session that leads the work runs the test with the real file.
- [x] **Step 7:** Run the Go checks. **Commit:** `feat: run the app in Docker`

### Task 3 (GEO-52): Copy the existing images into the Docker volume

> **Ticket (Task).** The images of today are in the Windows folder `data/` (5.6 GB). They must be in the volume.
> **Acceptance criteria**
> - The copy is done one time only, with a separate command that is run by hand. It only reads the folder.
> - The start of the app never looks for `data/`. The Dockerfile, `compose.yaml`, the Makefile and the server have no code for the copy.
> - It stops with a message if the volume already has a database. It changes nothing then.
> - After the copy, the files have the same number and the same sizes, and belong to the user of the server.
> - A second documented command makes a backup of the volume into a folder of the computer, and another one restores it.
> - It was tried with synthetic images first. **The copy of the real `data/` is done only after the owner said yes and stopped the server.**

- [x] **Step 1:** Write the backup command for the README, and the one-time copy command for `docs/GEO-49/GEO-52/GEO-52-docker-image-copy-data.md`, not for the README. They use the GDAL image, which is on the computer already. The data folder is read-only. The copy goes to a temporary name in the volume first, so that a copy that stopped halfway is not taken for a finished one.
- [x] **Step 2:** Try it with a data folder that the Windows server of `main` made from the files in `testdata`: list, map, display, tiles and download give the same answers from both. Try a volume with data, and a copy that is stopped halfway.
- [x] **Step 3:** **Commit:** `docs: how to copy and back up the images`
- [ ] **Step 4:** By the session that leads the work, after the owner's yes: copy, compare the number and the sizes of the files, and open some images.

### Task 4 (GEO-53): Describe Docker as the only way, and check the whole app

> **Ticket (Task).** The documents and the workflow must agree with the new way, and the whole app is checked in Docker.
> **Acceptance criteria**
> - `README.md` and `REQUIREMENTS.md` describe Docker as the only way to run the app: install, start, settings, data, backup, the warning about `down --volumes`, the office network, the tests, and the known limits of the design.
> - The skill `build-plan` and the agent `implementer` name the new command for the Go checks.
> - The app was checked in the browser: upload, map, each display type, sliders, download, two layers.
> - The 334 MB image was uploaded and shown. Its times are next to those of Windows.
> - The last review has no open Critical or Important finding, or the owner accepted it.

- [x] **Step 1: Documents,** as in the criteria. The design gets the status "Built". Old reports and summaries stay as they are.
- [x] **Step 2: Commit:** `docs: describe the app in Docker`
- [x] **Step 3: Browser check and times,** by the session that leads the work.
- [x] **Step 4: Last review, fixes and summary,** as in the skill, part 4.
- [ ] **Step 5: After the merge,** close GEO-40 and GEO-43 as obsolete, with a comment that names GEO-49.
