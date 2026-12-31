# PostgreSQL: design

Status: **Approved** by the owner, 30 December 2026. Built. The owner's records were copied on 31 December 2026. Epic: GEO-56.

## Intent

The image details move from SQLite to PostgreSQL. The files stay in the Docker volume. For the user of the app, nothing changes.

## Decisions

Decided by the owner on 30 December 2026:

| Topic | Decision |
| --- | --- |
| Image details | PostgreSQL, on the owner's computer |
| Files | They stay in the Docker volume `geotiff-viewer-data`. No storage program now |
| The old file `viewer.db` | It is deleted at the end: after the copy, the check that all images open, and the merge. Until then it is the way back to the old version |

Proposed in this design:

| Topic | Proposal | Reason | Cost if wrong |
| --- | --- | --- | --- |
| Images of today | Their details are copied one time only, by hand, with a command in the README. The app never looks for the old database | The files stay in the volume. Without their details, about 6 GB would lie there and nobody could see them | One section of the README |
| Version | `postgres:18.7` | The version of the trial. Fixed, as the others | One line. A new main version, such as 19, needs more work |
| Go library | `github.com/jackc/pgx/v5`, through `database/sql` as today | Maintained, needs no C code, and was tried | One file |
| Password | `POSTGRES_PASSWORD` in `.env`. No default: the app does not start without it | No password in Git | Small |
| Network | No port of PostgreSQL is open on the computer | Only the app needs it | One line, if you want to use a database program |

## Approaches

- **A. PostgreSQL only, files in the volume.** Chosen. Small and fast.
- **B. Also SeaweedFS, with cloud-optimised GeoTIFFs.** As real systems do it. Not now: a larger change, and the download would not be the identical file.
- **C. Also SeaweedFS, with working copies on the disk.** Not chosen: on one computer, the files would be stored twice with little gain.

### For later: what the trial with SeaweedFS showed

30 December 2026, SeaweedFS 4.59 and GDAL 3.13.4, with one Sentinel-2 image of about 300 MB:

| | Normal file | Directly from SeaweedFS |
| --- | --- | --- |
| Tiled GeoTIFF, one map tile | 0.07 to 0.08 s | 0.08 to 0.10 s |
| Tiled GeoTIFF, 12 map tiles, 8 at once | 0.22 s | 0.31 s |
| Striped GeoTIFF, one map tile | 0.15 s | 3.2 to 3.3 s, 830 MB loaded |
| Striped GeoTIFF, 12 map tiles, 8 at once | 0.36 s | Failed: "Failed to connect" |

So B needs the conversion of each upload. Its time, the size of the files and many tiles at once were not tried.

## What runs

`make` starts two containers. The app waits until PostgreSQL is ready.

| Container | Keeps | Volume |
| --- | --- | --- |
| `viewer` (the app) | All files, as today | `geotiff-viewer-data`, as today |
| `database` (PostgreSQL) | Image details | `geotiff-viewer-database`, new |

- PostgreSQL runs as a normal user, with `cap_drop: ALL` and `no-new-privileges`, as the app does.
- In the trial it was ready after about 1 second and used 58 MB of memory.
- `docker compose down --volumes` deletes all images and their details.

## The database

One table `images` with the same fields, now with real types: `uuid`, `timestamptz` (it also keeps microseconds), `boolean` and `jsonb`. The app makes the table when it is missing, as today. No migration tool: there is only one table and no old version.

PostgreSQL refuses text that SQLite accepts: a zero byte, or bytes that are not UTF-8. File names can have them. The app replaces them with `�` before it saves a text.

**When PostgreSQL cannot be reached:**

| Case | Result |
| --- | --- |
| Not ready at the start | The app waits. If PostgreSQL fails, `make` shows its error |
| Wrong password | The app stops with a clear message. The password is not in the message |
| It stops while the app runs | Requests about images show the general error message. They work again when PostgreSQL is back, without a restart of the app |
| It stops during an upload | The upload fails and its folder is removed, as today |

Rules added while it was built:

| Rule | Reason |
| --- | --- |
| Each method of the store has 10 seconds, with the wait for a free connection | A server that is stuck must not keep a request without an end |
| `Insert` goes on after a cancel | The caller deletes the files after an error, so a saved record must not give one |
| At the start, the app tries for 8 seconds to reach PostgreSQL | After `docker compose restart`, PostgreSQL can be ready later than the app |
| The `database` container checks the characters of the password too | A wrong one would stay in the new volume |
| If an answer of the database is lost at the end of an upload, a record can stay without its files | The app cannot know whether it was saved. It is very rare, and the delete button removes it |

## Settings

New in `.env`: `POSTGRES_PASSWORD`, any text of letters and digits. Only these, because Docker and the app read special characters in `.env` in different ways.

- PostgreSQL takes the password only when its volume is new. The README says how to change it later.
- The owner's `.env` needs this line before the next start. I tell the owner what to add and do not change the file.

## Copying the details of today

One command, run one time by hand while the app is stopped:

1. It reads `viewer.db` in the volume, without changing it. Python in our GDAL image can do this, so the app needs no SQLite any more.
2. It writes all records into PostgreSQL in one step: all or nothing.

A second run fails and changes nothing. Hidden images are copied too and stay hidden. In the trial with two made-up records, all values arrived the same, except that a zero byte in a name became `�`, as planned.

I ask before I run it with the owner's volume.

## Changes in the code

| Part | Change |
| --- | --- |
| `internal/store` | PostgreSQL in place of SQLite. The interface `Records` stays the same |
| `internal/config`, `cmd/server` | The new setting and the connection |
| `compose.yaml`, `compose.test.yaml`, `.env.example` | The new container and setting |
| `README.md`, the base design, the Docker design, `CLAUDE.md` | The new container, volume, setting, copy, backup and restore |
| `api`, `service`, `raster`, `gdal`, `domain`, `web` | No change |

`modernc.org/sqlite` is removed.

**Backup:** the commands in the README save only the files and `viewer.db`. They must also save the new volume, so they change in this work. The two volumes belong together: a backup always holds both. GEO-55 can later make one short command from them.

## Tests

- `make test` starts its own PostgreSQL, without the owner's volumes and without an open port. The tests of `store` run against the real program, each with its own empty table.
- New tests: a name with a zero byte or with bytes that are not UTF-8, several requests at once, and a lost connection.
- By hand, in a test copy of the app: upload, map, download, delete; restart; stop PostgreSQL while the app runs; the copy command; backup and restore.

## Acceptance criteria

1. `make` starts both containers, and the app works with only `.env` and Docker.
2. Upload, list, map, displays, download and delete work as before.
3. After a restart, all images are still there.
4. After the copy command, the images of today are in the list and open. Hidden images stay hidden.
5. A second run of the copy command changes nothing.
6. At the end, `viewer.db` is not in the owner's volume any more.
7. When PostgreSQL stops and comes back, the app works again without a restart.
8. No port of PostgreSQL is open on the computer, and no password is in Git.
9. A backup and restore with the README commands brings back images and details.
10. `make test` passes, and SQLite is no longer in `go.mod`.

## Not in this work

- A storage program for the files.
- One short command for backup and restore (GEO-55).
- Search by location (PostGIS), several servers, and a login.
