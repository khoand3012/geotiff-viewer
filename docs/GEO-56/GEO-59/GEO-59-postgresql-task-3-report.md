# GEO-59: Copy today's image details, and back up both volumes

Task 3 of the [plan](../GEO-56-postgresql-plan.md). Date: 31 December 2026. Branch `postgresql`, base b7f9edf.

All tests ran on test copies of the project (`geo59test`, 127.0.0.1:8099, `POSTGRES_PASSWORD=testonly`), with images from `testdata`. The README commands were taken from the README with `geotiff-viewer` replaced by `geo59test`, and run in Windows PowerShell 5.1.26100 and in Git Bash.

## Steps 1 and 2: script and README command

- New `docs/GEO-56/copy-records.py`, as in the brief.
- Small additions: it runs `PRAGMA integrity_check` first, because a file that is cut inside a page can give wrong values without an error. It reads all records before it writes the first line. It writes the number of records, and of hidden ones, to the error output, to compare with the count in PostgreSQL.
- There is no automatic test for the script: it is a one-time script, and the plan asks for tests on a test server. So no test was seen to fail before the code.
- README: new section "Copy the image details from an older version".

## Step 3: the copy on a test server

`viewer.db` was made by the app of `main`: three images of `testdata`, one hidden, one with the name `it's \ Đà.tif`. Then this branch was built on the same volume.

| Check | PowerShell 5.1 | Git Bash |
| --- | --- | --- |
| Copy | 3 records, 1 hidden | the same |
| List, pictures and download of the 2 images, against the old app | identical | identical |
| Second run | `ERROR: duplicate key`, exit 3, still 3 and 1 | the same |
| `viewer.db` cut to 8192 bytes | `database disk image is malformed`, 0 records | the same |
| `viewer.db` cut inside the last page | `STOP: the file is damaged`, 0 records | not run |
| `viewer.db` afterwards | sha256 `507f8c4a…`, not changed | the same |

Identical means: all fields of the list, also the times to the microsecond, status 200 for thumbnail, preview and download, and the same sha256 of the download.

In Git Bash, also:

- Stop halfway: the output without `COMMIT;`, and the output cut in the middle of a line, into `psql`: 0 records. The first gives exit 0 without a message, so the README has the count command.
- The output has only ASCII characters.
- A made-up `viewer.db` with a zero byte, an emoji, a quote, a backslash, a line break, bytes that are not UTF-8, a literal `\u0000` in a band name, band names `null` and SQL in the CRS: all values arrived, with `�` for the zero byte and the bad byte.

## Steps 4 and 5: backup and restore commands

- One archive with `files/` and `database/`, and the empty file `COMPLETE` last. The other rules are as in the brief.
- **The app or the database runs:** `postmaster.pid` shows only the database. So both commands also get the running containers of the two volumes: `sh $(docker ps -q --filter volume=... --filter volume=...)`. It works the same in both shells. The restore has this check too, so that it never empties a volume in use.
- **Restore is one command now,** not a check and then a restore. It checks, then deletes, then fills, and can always run again. So there is no state between two commands.
- The database folder is first renamed, then the files and the database are deleted. It is filled from `database/restore.tmp`, last, with one rename. Owners come from the archive.
- README: two new notes. A restored database has the password of the time of the backup (tried). A backup needs the same main version of PostgreSQL, 18.

## Steps 6 and 7: tests of password, backup and restore

| Check | PowerShell 5.1 | Git Bash |
| --- | --- | --- |
| Backup while app and database run | `STOP` | `STOP` |
| Backup while only the database, or only the app, runs | `STOP` | not run |
| Backup after `docker kill` of the database | `STOP: the database runs, or it did not stop correctly` | not run |
| Backup, then upload, then restore | `DONE`, `DONE`; list, pictures and downloads as at the backup | the same |
| Restore while the app runs | `STOP` | `STOP` |
| Restore with: cut archive, no `COMPLETE`, cut between two files, older version, no database, no image, a text file, an empty file, no file | `STOP` each time; checksum of both volumes not changed | the same |

- The backup of new, empty volumes: `STOP`, the earlier backup files not changed (Git Bash).
- Restore into new volumes made by `create`: `DONE`, the same list and downloads, no error in the database log (Git Bash).
- Restore stopped with `docker kill` just before the database gets its place (a `sleep` added in a test copy): the database volume had only `restore.tmp`, the app started with an empty list, the restore refused while it ran, and after a stop it gave `DONE` with the same list (Git Bash).
- **Change the password:** started with a wrong password in `.env` (clear message), then the README commands, with the new password given on the standard input of `\password`: the app started and the list answered 200. In both shells.

## Step 8: checks

Only the README, a one-time script in `docs/` and the plan changed, so no Go or web checks ran.

## Not checked

- The prompt of `\password` in an interactive window: this session has no terminal. In the Git Bash window, the typed password may be visible, or Docker may ask for `winpty`. To try once by hand.
- Pasting the blocks into an interactive window.
- Ctrl+C during a backup or restore, a full disk, a backup of several GB (the test archive has 68 MB).
- A restore that stops while it deletes or extracts the files.

## Test server and cleanup

- All containers, volumes, the network and the image of `geo59test` are removed. The volumes of the computer are the same as before. `data/`, `.env`, port 8080 and the owner's volumes were not used.
- One slip: the last cleanup used `docker compose down -v` in the test copy, which build-plan forbids. The test volumes were already removed by name before, and it could only reach volumes of `geo59test`.
- One command with test fixtures was refused by the safety check of Claude Code, because its script ended with `rm -r` of its own scratch folder. It did not run. It was written again without any removal.

## Fixes after review

One Important and four Minor findings. All are fixed in `README.md` and `copy-records.py`.

| Finding | Fix |
| --- | --- |
| I1: the backup accepted a restore that did not finish | The restore makes `database/restore.unfinished` before its first change, keeps it through the delete and removes it before `DONE`. The backup stops with `STOP: a restore did not finish. Run the restore again. Nothing was changed.` |
| M1: tracebacks, also with a journal left by a crash | The script copies `viewer.db` and its `-journal` to a temporary folder in the container and reads the copy, so SQLite can roll back. A missing or damaged file gives one `STOP` line |
| M2: a failed copy could look like a success | The README lists what you must see: the line `The old database has ... records`, no `ERROR` or `STOP`, the same numbers in the table |
| M3: the password rule came after the commands | It is before them now |
| M4: "start this version once" | Start with `make`, wait for `GeoTIFF viewer:` (the text in `cmd/server/main.go`), press Ctrl+C |

**Seen to fail first, with the committed commands and script:**

- I1: a restore was stopped with `docker kill` after part of the files. After a start and a stop of the app, the backup said `DONE` and moved the good backup to `-older.tar`.
- M1: a made-up `viewer.db` with a hot journal (500 committed records, then 300 pages of an unfinished change in the file): `attempt to write a readonly database`. A cut file, a text file and a missing file also gave tracebacks.

**Tests after the fix** (new test copy `geo59test`, README commands as before). To stop the restore during the extraction, a test copy of the command got only the first 1.5 MB of the archive for the files, then waited, and was killed.

| Check | PowerShell 5.1 | Git Bash |
| --- | --- | --- |
| (a) After the stopped restore: part of the files, only the marker in the database volume; the app and PostgreSQL start, the list is empty | yes | yes |
| (a) Backup then | `STOP`, both backup files unchanged | the same |
| (a) Restore again | `DONE`; list, downloads and checksum of the files as before; marker gone | the same |
| (a) New backup | `DONE`, no marker in the archive | the same |
| (b) Copy with a hot journal | 500 records; sha256 of `viewer.db` and the journal unchanged | the same, and all 500 names are the committed ones |
| (c) Cut file, missing file | one `STOP` line, 0 records | the same, also a text file |
| (d) Normal copy (2 records, 1 hidden), backup, restore | works | works |

Not checked: a restore stopped during the delete (the marker is made before it, and `find` is told to keep it), and the waiting step of M4 by hand in a window. The other points under "Not checked" above still apply.

**Cleanup:** the containers, volumes, network and image of `geo59test` were removed by name. Nothing is left running.
