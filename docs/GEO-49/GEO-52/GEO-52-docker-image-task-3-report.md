# GEO-52: copy the existing images into the Docker volume (task 3)

Ticket: **GEO-52**. Branch `docker-image`, from e6bf70b.

The owner's `data/`, `.env`, port 8080 and the volume `geotiff-viewer-data` were not used. **Step 4, the copy of the real data, is not done.**

## Step 1: the commands

- One-time copy: [GEO-52-docker-image-copy-data.md](GEO-52-docker-image-copy-data.md). Backup and restore: `README.md`, "Back up the images of Docker". No code in `Dockerfile`, `compose.yaml`, `Makefile` or the server.
- **The volume** is made by `docker compose create --build`, so that Compose knows it. Then `docker run` with the GDAL image writes into it.
- **The whole folder is copied**, as the criterion wants the same number and sizes: `viewer.db`, `images/`, also `viewer.db-journal` (the database uses a rollback journal, no `-wal` or `-shm`; a journal of a crash must go with its database) and leftovers of a crash (unfinished uploads, `map-*`).
- **Halfway:** the files go to `copy.tmp` in the volume. After the compare they are renamed, `viewer.db` last. A new run removes `copy.tmp` and `images`, but only when the volume has no `viewer.db`: the app cannot see images without it.
- **Rights:** `cp --no-preserve=mode,ownership`, then `chown` to 10001.
- **A running server** cannot be seen from the container. Step 1 of the document tries to open `viewer.db` alone, in PowerShell. A change of a file name or size during the copy also stops it in the compare.
- The script has no quote characters, so PowerShell 5.1 passes it on unchanged.
- **Backup** is one `tar` file in `backup/`, which keeps the owner of the files. A new backup is written as `new.tar` and renamed when it is complete.
- Added `/backup/` to `.gitignore`, so that a backup is not committed. `.dockerignore` already leaves it out.

## Step 2: tries

Docker 29.10.2, Compose 5.8.1, Windows PowerShell 5.1. A copy of the project (`git archive HEAD`) with its own `.env` (`127.0.0.1:8099`), `-p geo49copy`, volume `geo49copy-data`. The commands were taken out of the two documents by a script, with these names in place of the real ones.

Source: the server of `main`, built for Windows, with GDAL of this computer. Uploaded: the six files of `testdata`, one with a name in Vietnamese, one then removed from the list. Then band numbers, displays of every type and tiles. Added by hand: an unfinished upload, a `map-123` folder, an empty folder, an empty `viewer.db-journal`.

| Case | Result |
| --- | --- |
| Check of step 1 | Server running: `being used by another process`. Stopped: no output |
| Empty volume, PowerShell | `DONE: 190 files, 14194831 bytes`. `Get-ChildItem ... \| Measure-Object`: `Count 190, Sum 14194831` |
| Same command typed into `powershell -Command -` | `DONE` |
| Owner and rights after the copy | 0 files or folders not of 10001, folders 755, files 644 |
| Source | `diff -r` with a saved copy: unchanged |
| List, details, map, thumbnail, preview, download, region, band numbers, automatic tiles, displays and their tiles | **155 of 155 answers are the same** (status, length, SHA-256) from the Windows server and from Docker |
| App after the copy | Upload, a new display and new band numbers work. After stop and start: still there. No warning of Compose about the volume |
| Volume with a database, app running or stopped | `STOP: the volume has a database already. Nothing was changed.`, exit 1; checksums of the volume unchanged |
| No folder `data`, or without `viewer.db` | `STOP: there is no viewer.db ...`, exit 1, volume empty. With no folder, Docker Desktop makes an empty `data` |
| Real Ctrl+C during the copy | The command ended after 1.0 s, no container stayed, only `copy.tmp` in the volume |
| `docker kill` during the copy | Exit 137, only `copy.tmp` |
| Next start of the app after that | Empty list |
| Command again after `docker kill`, the app not started | `Removing the files of an earlier try.`, then `DONE` |
| Command again after the app was started | `STOP: the volume has a database already`. `down --volumes`, `compose create`, copy: `DONE`, the app lists the images |
| A file added during the copy | The compare prints the line, `STOP: the copy differs ...`, only `copy.tmp` |
| A second copy at the same time | `The container name ... is already in use` |
| The command with CRLF line ends | Stops at line 2 (`set: Illegal option`), nothing done |
| Git Bash with `MSYS_NO_PATHCONV=1` | Copy, backup (twice) and restore work |
| Backup, `down --volumes`, restore into a new volume | Owner and rights as before, same names and sizes as the source, **155 of 155 answers the same** |

**Speed**, with 20 added files of 280 MB (210 files, 5,614,194,831 bytes): copy 26 s, backup 140 s, restore under 1 minute. The added files have only zeros, and a real folder has more small files, so the real times can be longer.

A first try of Ctrl+C did nothing: the tool that started the test had Ctrl+C turned off. The test was repeated with it turned on.

At the end, the containers, network, volume and image `geo49copy*` were removed by name, and the server of `main` was stopped by its process id.

## Step 3: commit

Only documents and `.gitignore` changed, so no tests of the code were run.

## Not checked

- The copy of the real `data/` (step 4).
- Pasting into an interactive PowerShell window: the command was run from a variable and from standard input.
- A full disk, and closing Docker Desktop during a copy.
- The pages in a browser: only the API was compared.

## Choice for the owner

If the app is started after a copy that stopped halfway, it makes an empty database. The copy then refuses, as the ticket says for a volume with a database, and the owner must run `docker compose down --volumes` first (in the document). The other way, to replace a database that has no images, was not built.

## Fixes after the review

From f00891d. Only `README.md` (backup section), the copy document and this report changed.

| Finding | Fix |
| --- | --- |
| I1: an empty volume replaced a good backup | The backup stops before `tar` when the volume has no `viewer.db` or no `original.tif`. The backup before is kept as `geotiff-viewer-older.tar` |
| I2: the restore deleted before it checked | `docker compose down --volumes` is gone. One command reads the whole archive and only then deletes the images in the volume (`OK`). The next command refuses a volume with a database, extracts into `restore.tmp` and gives `viewer.db` its place last. So pasting everything cannot delete without a good archive, with the same text in PowerShell 5.1 and in Git Bash |
| Also I2 | The backup writes `viewer.db` as the **last** file of the archive, and the check wants it last. So an archive that was cut between two files is found too, which `tar -t` alone does not see |
| M1: a failed `cp` gave no `STOP` | `STOP: the copy failed`, and a row in the table |
| M2: another `DATA_DIR` | `Select-String -Path .env -Pattern DATA_DIR` in step 1 |
| M3: `down --volumes` in the table | First check `data\viewer.db`, and back up images that were uploaded in Docker |
| M4 | No `DONE` means no new backup. Containers have the names `geotiff-viewer-backup` and `geotiff-viewer-restore` |
| M5: backup of a running app | `docker compose stop` is in its own block: "If this shows an error, do not continue" |

One difference from the finding: the check of the archive is not a block without effect. It is the same command as the delete, which is the safer order that the finding asked to think about.

The backup section of the README is now long (five blocks, about 75 lines). A script would make it shorter; none was added without the owner's yes.

Tries: the same setup as in step 2, with the blocks taken from the two documents. "Both" means PowerShell 5.1 and Git Bash.

| Case | Result |
| --- | --- |
| Backup, empty volume (both), and a database without images (Git Bash) | `STOP`, the earlier backup file unchanged |
| Backup, normal, twice (both) | `DONE`; `geotiff-viewer.tar` and `geotiff-viewer-older.tar`; the last file in the archive is `./viewer.db` |
| Backup stopped with `docker kill` | No `DONE`, both earlier files unchanged, a partial `new.tar`; the next run gives `DONE` |
| A second backup at the same time | `The container name ... is already in use` |
| Archive missing, cut in the middle, cut before its last file, empty, not a tar (both; also the three restore blocks pasted into PowerShell) | `STOP`, then the restore says `the volume has a database already`; checksums of the volume unchanged |
| Restore command on a volume with a database (both) | `STOP`, unchanged |
| Restore, normal (both) | `OK`, `DONE`; same files as at the backup, an image added after it is gone |
| Restore with no volume at all (PowerShell); all five blocks pasted together (both) | `DONE`, same files |
| Restore stopped with `docker kill`, run again | Only `restore.tmp` after the stop; then `DONE`, same files |
| The same, with the app started in between | Empty list; the restore refuses; check again, restore: `DONE`, same files |
| After the restores | **155 of 155 answers** the same as from the Windows server, a new display works |
| Copy into a volume of 2 MB (both) | `cp: ... No space left on device`, `STOP: the copy failed` |
| Copy, normal (both) | `DONE: 190 files, 14194831 bytes` |

All `geo49copy*` objects were removed by name. Only documents changed, so no tests of the code were run.

Not checked: pasting into an interactive window (standard input was used), a failing `docker compose stop`, Ctrl+C during a backup or a restore (`docker kill` was used).

## Fixes after the second review

From f5341f7. Only the backup section of `README.md` and this report changed.

| Finding | Fix |
| --- | --- |
| N1: an archive with `restore.tmp` made every restore fail, after the delete | The backup leaves out `./restore.tmp` and `./copy.tmp`. The restore removes `restore.tmp/restore.tmp` and `restore.tmp/copy.tmp` after it extracted, for archives that have them already |
| N2: "run the check again" while the app runs | The text says to stop the app first, and to start it after `DONE` |
| N3: an archive without images passed the check | The check wants a line that ends with `/original.tif`, before the delete |

Tries, in PowerShell 5.1 and in Git Bash, with the blocks taken from `README.md`:

| Case | Result |
| --- | --- |
| Restore killed, app started, upload, backup, check, restore | Only `restore.tmp` after the kill. No `.tmp` entry in the new archive. `OK`, `DONE`, no `.tmp` folder left, the app lists the uploaded image |
| An archive made the old way, with `restore.tmp`, `restore.tmp/restore.tmp` and `copy.tmp` | `OK`, `DONE`; the volume has only `images`, `viewer.db` and its journal |
| An archive with only `./viewer.db` | `STOP: the backup file has no image`, the volume unchanged |
| Normal backup and restore | `DONE`, `OK`, `DONE`; same files as before |

A first run of the first case failed to upload: the test gave `curl` a path that it could not read. The backup then said `STOP` (no image) and kept the earlier file. It was run again with the right path.

All `geo49copy*` objects were removed by name. Only documents changed, so no tests of the code were run.
