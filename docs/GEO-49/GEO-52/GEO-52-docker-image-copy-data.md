# Copy the folder `data` into the Docker volume

Ticket: GEO-52. This is done **one time only**, by hand. The app never looks for the folder `data` when it starts. The command only reads the folder, which stays as it is.

**Do the copy before the first start of the app (`make` or `docker compose up`) in the project folder.** A start makes an empty database, and then the copy refuses.

**Paste the command of step 3 as it is.** If it stops at once, without a line that starts with `STOP` or `DONE`, nothing was copied. Read the message. `set: Illegal option` means that the line ends of the pasted text are wrong: copy the command again from this file. For other messages, see the table at the end.

Run the commands in PowerShell, in the project folder. The folder must have `data` and `.env`, and Docker Desktop must run.

## 1. Stop the server on Windows

First check that the images are in the folder `data`:

```powershell
Select-String -Path .env -Pattern DATA_DIR
```

No output, or `DATA_DIR=data`, is right. A line that starts with `#` does not count. If it names another folder, use that folder in place of `data` in steps 1, 3 and 4.

Press Ctrl+C in its window. Then check that no program uses the database:

```powershell
[IO.File]::Open("$PWD\data\viewer.db", 'Open', 'Read', 'None').Close()
```

No output means that the database is free. An error with "used by another process" means that the server still runs: stop it first.

## 2. Make the volume

```powershell
docker compose create --build
```

This builds the app and makes its volume, but starts nothing. Do not leave this step out: the volume must be made by Docker Compose. Do not start the app before step 3 has ended. A start makes an empty database, and then the copy refuses.

## 3. Copy

Paste the whole command:

```powershell
docker run --rm --init --name geotiff-viewer-copy --network none -v ./data:/from:ro -v geotiff-viewer-data:/data ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 sh -c '
set -eu
cd /data
stop() { echo STOP: $* >&2; exit 1; }
[ -f /from/viewer.db ] || stop there is no viewer.db in the folder data. Nothing was changed.
[ ! -e viewer.db ] || stop the volume has a database already. Nothing was changed.
[ ! -e copy.tmp ] && [ ! -e images ] || echo Removing the files of an earlier try.
rm -rf copy.tmp images viewer.db-journal
mkdir copy.tmp
echo Copying $(du -sh /from | cut -f1). Wait for the line that starts with DONE.
cp -R --no-preserve=mode,ownership /from/. copy.tmp &
while kill -0 $! 2>/dev/null; do sleep 5; echo copied $(du -sh copy.tmp | cut -f1); done
wait $! || stop the copy failed. See the message above.
chown -R 10001:10001 .
echo Comparing the number and the sizes of the files.
(cd /from && find . -type f -printf %s_%p\\n | sort) > /tmp/from
(cd copy.tmp && find . -type f -printf %s_%p\\n | sort) > /tmp/copy
diff /tmp/from /tmp/copy || stop the copy differs from the folder. Is the server still running
[ ! -e viewer.db ] || stop the app made a database during the copy. The copy is not used.
find copy.tmp -mindepth 1 -maxdepth 1 ! -name viewer.db -exec mv -t . {} +
mv copy.tmp/viewer.db .
rmdir copy.tmp
bytes=0
for n in $(cut -d_ -f1 /tmp/from); do bytes=$((bytes + n)); done
echo DONE: $(wc -l < /tmp/from) files, $bytes bytes, the same as in the folder data.
'
```

For 5.6 GB it can take some minutes. A line `copied …` comes every few seconds.

The files go to the folder `copy.tmp` in the volume first. The database gets its place last, after the compare. So the app never takes a copy that stopped halfway for a finished one.

## 4. Check, then start

The line `DONE` has the number of the files and their size. This gives the same two numbers for the folder:

```powershell
Get-ChildItem data -Recurse -File -Force | Measure-Object Length -Sum
```

Then start the app with `docker compose up` and open some images.

## When something goes wrong

| What you see | What to do |
| --- | --- |
| `there is no viewer.db` | You are in the wrong folder, or `data` is not there. Docker then makes an empty folder `data`: remove it if it is new |
| `The container name "/geotiff-viewer-copy" is already in use` | A copy still runs. Wait, or stop it with `docker stop geotiff-viewer-copy` |
| The copy stopped halfway (Ctrl+C, or Docker was closed) | Run the command of step 3 again |
| `the copy failed` | The line above it says why, for example that the disk is full. Remove the cause, then run step 3 again |
| `the copy differs from the folder` | Stop the server, then run step 3 again |
| `the volume has a database already` | The copy was done, or the app was started. To copy again, the volume must be deleted. First check that `data\viewer.db` is still there. If you uploaded images in Docker, download them in the app first, and upload them again after the copy. A backup does not help here: a restore cannot put two sets of images together. Then `docker compose down --volumes`, which **deletes all images in the volume**, and steps 2 and 3 again |

In Git Bash, run `export MSYS_NO_PATHCONV=1` first. Step 1 and the check of step 4 work in PowerShell only.
