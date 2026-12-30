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
