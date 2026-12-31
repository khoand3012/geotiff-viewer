# PostgreSQL: summary

Branch `postgresql`, 31 December 2026. [Design](GEO-56-postgresql-design.md), [plan](GEO-56-postgresql-plan.md).

## What was built

- The image details are in PostgreSQL 18.7, in a second container `database` with its own volume `geotiff-viewer-database`. The files of the images stay in `geotiff-viewer-data`. SQLite is gone from the app.
- `POSTGRES_PASSWORD` is a new setting in `.env`. Only the app can reach the database.
- `make test` starts a PostgreSQL of its own.
- A one-time copy of the records of an older version, a backup and a restore of both volumes, and "Change the password": all in the [README](../../README.md).

The API and the pages did not change.

| Ticket | Commits |
| --- | --- |
| GEO-57: PostgreSQL starts with the app and the Go checks | 91b56c1, c2a59d0, 7db194f, 34aaaf4 |
| GEO-58: the store uses PostgreSQL | b283041, dba65e8, b7f9edf |
| GEO-59: copy, backup, restore | 790a5bc, 79cd466 |
| GEO-60: documents | ca0ba3c |
| Last fixes | b24cf76 |

The branch was rebased on `main` on 31 December 2026. Commit IDs in the reports of GEO-57 and GEO-58 are from before that.

## Checks

| Check | Result |
| --- | --- |
| All Go checks on the last commit | Passed on b24cf76. After it, only documents changed |
| Upload of the 334 MB image | 2.5 s on a test server, and the download is identical. `TestSentinelUpload` passes |
| Browser, on a test server | List, map, NDVI of a parcel, hillshade with "Apply", full page, delete |
| PostgreSQL stopped | Error at once. The app works again when it is back |
| PostgreSQL paused | Error after 10 s |
| `docker compose restart` | The app comes back with the same list |
| Copy from the version with SQLite, with made-up and test images | All fields and files identical, in PowerShell 5.1 and Git Bash |
| Backup and restore of 386 MB with the README commands, PowerShell 5.1 | 11 s and 6 s. A deleted image is back, the list and the file are identical |
| Restore stopped after each of its lines | The backup refuses, and a second restore works |
| Password in the logs | Not found |
| Copy of the owner's records, 31 December 2026 | 23 records, 3 of them hidden, before and after. For the 20 images in the list: all fields, thumbnails, large pictures and map positions are identical. All files open, with the same size and the same first MB. `viewer.db` is not changed |
| Backup of the owner's two volumes (7.3 GB) | 166 s. Compared byte by byte with both volumes: identical. A restore of it was not tried |

The reviews found three important faults, which are fixed: two runs of the checks could share a container and hide a failure, a refused password stayed in a new volume, and a backup after an unfinished restore said `DONE`.

The web checks were not run: `web/` is the same as on `main`.

## Not checked

- The prompt of `\password` in a window. In Git Bash, it may need `winpty`.
- Ctrl+C or a full disk during a backup or restore, and a restore of several GB.
- The way back to the version with SQLite.

## Decisions during the work

| Decision | Reason | Cost if it is wrong |
| --- | --- | --- |
| At the start, the app tries for 8 seconds to reach PostgreSQL | After `docker compose restart`, PostgreSQL is ready later | A slower PostgreSQL stops the app, and someone must start it again |
| 10 seconds for each database command | A stuck database must not block the app | A very slow database gives errors |
| A cancel no longer stops the saving of a record | The files would be deleted, and the list would show a broken image | An upload that is cancelled in the last moment is in the list |
| Restore is one command, not two | Nobody can start the app between them | No pause between the check and the delete |
| `DATA_VOLUME` is removed | It moved only one of the two volumes, so a test could write into the owner's database | None known: nothing used it |

## Finished with the owner

On 31 December 2026, the branch was merged into `main`. Then `viewer.db` was deleted from the volume, after a comparison: PostgreSQL has all 23 ids. After a restart, all 20 images in the list open. The backup of that day still has a copy of the file.

## Open points

- The app uses the administrator of PostgreSQL. This is fine for the demo. Before real use, it should have a user with fewer rights.
- After an upload of a name with a zero byte, the answer still shows this byte, and the list shows `�`. It has no effect on the page.
- No restart policy: after a crash, or when PostgreSQL needs more than 8 seconds, the app stays stopped.
