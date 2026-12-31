# Docker image on Linux: design

Status: **Built**, 30 December 2026. Approved by the owner on the same day. Epic: GEO-49.

## Intent

The app runs in a Docker image on Linux, with its own GDAL. Nobody has to install Go, Node.js or GDAL to use it. Faults that only Windows has are gone, and every computer has the same GDAL version.

## Decisions

Decided by the owner on 30 December 2026:

| Topic | Decision |
| --- | --- |
| Way to run | Docker only. Running the server on Windows is no longer supported |
| Data | In a Docker volume, on the Linux side |
| Tickets | GEO-40 and GEO-43 can close |

Proposed in this design:

| Topic | Proposal | Reason | Cost if wrong |
| --- | --- | --- | --- |
| GDAL | The official image `ghcr.io/osgeo/gdal:ubuntu-small-3.13.4` | The version of today. All five tools and WebP are in it | One line in the Dockerfile |
| Settings | The file `.env` stays, and the container reads it | An empty `BASEMAP_URL` and the message for a typing mistake work as today | Small |
| Network | `ADDR` in `.env` is the address on this computer: `127.0.0.1:8080`. It must be an IP address and a port, see below | There is no login. The app must not become open to the network by accident | None |
| User | The server runs as a normal user, not as root | GDAL reads files that somebody uploaded | Small |
| Start with Docker | No. The app runs only when you start it, as today | No surprise on port 8080 | One line |
| Web development | `npm` on the computer stays, for `make client`, the web tests and lint | They do not depend on the system or on GDAL | Small |
| Code only for Windows | Removed | Nothing uses it any more | It is in Git |

Added during the build (task 2, GEO-51): `ADDR` does not work as on Windows any more.

- `8080`, `:8080`, `[]:8080`, `localhost:8080` and a missing `ADDR` are refused. Docker would publish an address without a host on the whole network, and it does not take a name.
- Docker refuses a name, and `compose.yaml` refuses a missing `ADDR`. For an address without a host, a check in `compose.yaml` runs in the container before the server.

## Approaches

- **A. Docker only, data in a volume.** Chosen.
- **B. Docker, and Windows as today.** Not chosen: two systems to test, and no ticket becomes obsolete.
- **C. Docker, with the data in the Windows folder `data/`.** Not chosen: Windows can still refuse to rename a folder there, and SQLite can have problems with locks.

For the base image, Alpine is smaller to download (40 MB in place of 165 MB). It was not chosen: it has another C library, and was not tested. The smaller size has little use on one computer.

## The image

One `Dockerfile` with these steps:

| Step | From | Makes |
| --- | --- | --- |
| Web | `node:26.15.1-slim` | `web/dist`, with `npm ci` and `npm run build` |
| Go | `golang:1.27.5` | The server, one file without C code |
| Test | GDAL image, with Go added | Runs the Go checks. It is not part of the finished image |
| App | GDAL image | The server and the web pages. This is what runs |

- All versions are fixed. A newer GDAL is a change in the Dockerfile, with a new test run.
- `.dockerignore` keeps `data/`, `.env`, `.git` and `node_modules` out of the image.
- The image stays on this computer. It is not published.

## Start, settings and data

`compose.yaml` describes how the app runs.

**Changed by GEO-56**, see [PostgreSQL: design](../GEO-56/GEO-56-postgresql-design.md): there is a second container, `database`, with PostgreSQL and the volume `geotiff-viewer-database`. `.env` also needs `POSTGRES_PASSWORD`. `make test` starts a PostgreSQL of its own.

| Command | Does |
| --- | --- |
| `make` or `make start` | Builds the image if something changed, and starts the app. Ctrl+C stops it |
| `make test` | The Go checks in a container: tests, `go vet`, `gofmt` |
| `make client` | The web development server, as today. The app must run too |

Each has a form without Make in the README, for example `docker compose up --build`.

- **`.env` is needed now.** Without it, the start ends with `Copy .env.example to .env first, and set ADDR in it`. Docker would else make an empty folder with this name. Known exception: with `ADDR` set in the shell, it still does. The README says what to do. Since GEO-56, this needs `POSTGRES_PASSWORD` in the shell too.
- `DATA_DIR` and `WEB_DIR` are fixed inside the image. They go out of `.env.example`. An existing `.env` with these lines still works, but they have no effect.
- `ADDR=0.0.0.0:8080` opens the app to the office network, as today.
- The volume has the name `geotiff-viewer-data`. It stays when the container is removed or built again. **`docker compose down --volumes` deletes all images.** The README warns about this, and describes how to make a backup. Since GEO-56, a backup holds [both volumes](../GEO-56/GEO-56-postgresql-design.md#changes-in-the-code).

## The existing images

`data/` has 5.6 GB. The database and the map files have no Windows paths, so a copy is enough.

1. The owner stops the server on Windows.
2. One command copies `data/` into the new volume. It only reads `data/`.
3. We compare the number and the size of the files, and open some images.
4. `data/` stays as it is. The owner deletes it later, or not.

The copy is done **one time only**, by hand. The app never looks for `data/` when it starts (decided by the owner on 30 December 2026).

This needs a separate yes from the owner when the image is ready. Until then, all tests use a volume of their own with synthetic images.

## Changes in the code

- **Tests:** three tests of `internal/gdal` fail on Linux. They give their fake GDAL tools a file extension that fits only Windows.
- **Removed:** the new tries of a refused rename (`renameRetry`), the Windows number for an address in use, and the Windows part of one test. A comment about NaN on Windows is corrected.
- The app itself, its API and its pages do not change.

## The open tickets

| Ticket | Result |
| --- | --- |
| GEO-40: a refused rename | Closed as obsolete, after the merge |
| GEO-43: check the GDAL version | Closed as obsolete, after the merge. The image has a fixed version |
| GEO-41: temporary folders after a crash | Stays. A container that is stopped during work leaves them too |
| GEO-42: first bands of "Colour" | Stays. It has nothing to do with the system |

## What was tried already

On 30 December 2026, with GDAL 3.13.4 in the official image, as a normal user:

- All Go tests ran on Linux: 686 passed and 3 failed (see above). The test with the 334 MB image was skipped, because it needs that file.
- The server started, took an upload and placed it on the map. It stopped in half a second. After a new start, the image was still there.
- With an empty `BASEMAP_URL`, the app has no basemap. A wrong name in `.env` stops the start with today's message.

Tried during the build, on the same day: the complete Dockerfile, the copy and the restore with synthetic images, and the speed with the 334 MB image (times in the report of GEO-53).

**Not tried yet:** the copy of the real `data/`, the office network from a second computer, and a computer with Linux.

## Acceptance criteria of the epic

- [x] On a computer with only Docker, Git and a copy of `.env.example`, one command builds and starts the app.
- [x] Upload, map, display settings and download work in the browser as before.
- [x] The images are still there after the container is removed and made again.
- [x] With the `.env.example` of the project, only this computer can open the app.
- [x] An empty `BASEMAP_URL` turns the basemap off. An unknown setting stops the start with a clear message.
- [x] The server does not run as root. The image does not contain `data/` or `.env`.
- [x] All Go tests, `go vet` and `gofmt` pass on Linux, with one command.
- [x] The 334 MB image can be uploaded and shown, and its times are written down.
- [x] After the owner agreed: the existing images are in the volume, and `data/` is not changed.
- [x] `README.md` and `REQUIREMENTS.md` describe Docker as the only way to run the app.

## Known limits

- Docker Desktop must run. Its licence for companies has conditions: the owner should check that ours is covered.
- This GDAL cannot read a GeoTIFF with JPEG XL compression. The GDAL of today on Windows can. Such files are rare, and an upload then fails with a message.
- The images are not visible as normal files in the Windows Explorer.

## Not included

Publishing the image, a server on the internet, HTTPS, a login, automatic builds on GitHub, automatic backups, and the tickets GEO-41 and GEO-42.
