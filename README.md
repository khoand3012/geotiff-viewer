# GeoTIFF Viewer

A local web app for GeoTIFF images. It runs in Docker. You can:

- upload a `.tif` or `.tiff` file (5000 MB at most, you can change this),
- see a list of your images with thumbnails,
- open a whole image over the list (Ctrl+click opens it in a new browser tab),
- see where that image is, on a world map,
- zoom in and move around that image, down to single pixels of the original file,
- choose how the values of an image on the map become colours,
- adjust the opacity, brightness, contrast, gamma and saturation of a layer,
- draw a parcel and get its NDVI (how green it is),
- put several images on top of each other as layers, hide them and change their order,
- download the original file,
- remove an image from the list.

Use only synthetic or open data. Do not upload client or operational data: there is no login.

A Go server uses the GDAL command-line tools to make WebP pictures, and keeps the image details in PostgreSQL. The web pages use React. [The base design](docs/GEO-1/GEO-1-geotiff-viewer-design.md) has the scope and links to the other designs.

## Install

The commands are for PowerShell on Windows. Get the project, then run all commands in its folder:

```powershell
git clone https://github.com/khoand3012/geotiff-viewer.git
cd geotiff-viewer
```

| Tool | Needed for | Tested with | Check |
| --- | --- | --- | --- |
| Docker Desktop | the app and the Go tests. It must run | Docker 29.10.2, Compose 5.8.1 | `docker compose version` |
| Git | getting the project | | `git --version` |
| Node.js (with npm) | only web development and the web tests | 26.15.1 | `node --version` |
| GNU Make (optional) | the short commands | 4.4.1, from `winget install ezwinports.make` | `make --version` |

You do not need Go, GDAL or PostgreSQL. They are in Docker images, and the versions are fixed in the [Dockerfile](Dockerfile) and in [compose.yaml](compose.yaml).

## Start and stop

The first time, make the settings file. The app does not start without it:

```powershell
Copy-Item .env.example .env
```

Open `.env` and write a password of your choice after `POSTGRES_PASSWORD=`, with only letters (a-z, A-Z) and digits. The database takes it at the first start. To change it later, see "Change the password". Without a password, every `docker compose` command of the app fails, also `docker compose stop`. So a `.env` from an older version needs this line too. If you have images from such a version, see "Copy the image details from an older version".

Then start the app:

```powershell
make
```

This is the same as `make start`. Without Make:

```powershell
docker compose up --build
```

It builds the image if something changed, then starts the database and the app. The first start downloads the base images and packages, so it needs the internet and takes some minutes.

Wait for the line with `GeoTIFF viewer:`, then open `http://127.0.0.1:8080`. That line says `http://[::]:8080`, which is the address inside the container. Open the address of `ADDR` in `.env`.

To stop the app, press Ctrl+C, or run this in a second terminal:

```powershell
docker compose stop
```

The app does not start by itself with Docker or with Windows.

| Command | Does |
| --- | --- |
| `make start` | Builds the image if something changed, then starts the app |
| `make test` | Runs the Go checks, see "Tests" |
| `make client` | Starts the web development server, see "Development" |

## Settings

All settings are in the file `.env` in the project folder. Git does not keep this file. Make it from the example, see "Start and stop".

| Name | Does | Default |
| --- | --- | --- |
| `ADDR` | Address of the app on this computer: an IP address and a port. It must be in the file | none |
| `POSTGRES_PASSWORD` | Password of the database: only letters (a-z, A-Z) and digits. It must be in the file. To change it later, see "Change the password": a new value in `.env` alone is not enough | none |
| `BASEMAP_URL` | Tile address of the basemap. Empty means no basemap | `https://tile.openstreetmap.org/{z}/{x}/{y}.png` |
| `BASEMAP_ATTRIBUTION` | Credit for the basemap, shown on the map. It can contain HTML | `© OpenStreetMap contributors`, with a link |
| `BASEMAP_VECTOR_URL` | Style address of the vector basemap. Empty means no button for it. An empty `BASEMAP_URL` turns it off too | `https://tiles.openfreemap.org/styles/liberty` |
| `MAX_FILE_MB` | Largest file of an upload, in MB (1 MB = 1,000,000 bytes) | `5000` |
| `GDAL_TIMEOUT` | Time limit of one GDAL command, such as `60s` or `2m` | `60s` |

- After a change, stop the app and start it again.
- Only `.env` sets the settings. A variable of the computer has no effect. So a `BASEMAP_URL` variable of the computer does not turn the basemap off.
- `ADDR` and `POSTGRES_PASSWORD` are the exceptions: Docker takes these variables of the shell before the lines in `.env`.
- `ADDR` needs an IP address and a port, such as `127.0.0.1:8080`. `8080`, `:8080` and `localhost:8080` are refused. For the network, write `0.0.0.0:8080`, see "Open the app to the office network".
- A setting that is not in `.env` has its default. `ADDR` and `POSTGRES_PASSWORD` have none.
- A wrong value stops the start, with a message that names the setting.
- An unknown name in `.env` also stops the start.
- `DATA_DIR` and `WEB_DIR` are not settings in Docker. An older `.env` that has them still works, but they have no effect.
- Put a value with `$` or ` #` in single quotes.
- Put a comment on its own line.
- Save `.env` as UTF-8 without a byte order mark. `Copy-Item` keeps this. In Windows PowerShell 5.1, `>` and `Set-Content -Encoding utf8` add the mark.
- If `.env` is missing and `ADDR` and `POSTGRES_PASSWORD` are set in the shell, Docker makes a folder with the name `.env`, and the app does not start. Delete the folder, copy the example and write the password of the database in it. Then run `docker compose down`, which keeps the images, and start the app again. Without this, the old container still expects a folder.

If you change `BASEMAP_URL`, change `BASEMAP_ATTRIBUTION` too.

## Where the images are

The files of the images are in the Docker volume `geotiff-viewer-data`. The image details are in PostgreSQL, in the volume `geotiff-viewer-database`. The two belong together. Neither is in the project folder, and you cannot see them as normal files in the Windows Explorer. They stay when you stop the app, build it again or run `docker compose down`.

**Warning: `docker compose down --volumes` deletes both volumes: all images and their details.** So does removing the volumes in Docker Desktop. There is no undo. Make a backup first.

## Back up the images of Docker

The app keeps the files in the volume `geotiff-viewer-data` and the image details in the volume `geotiff-viewer-database`. The two belong together, so a backup always holds both. The commands in this part work in PowerShell, in the project folder. In Git Bash, run `export MSYS_NO_PATHCONV=1` first.

### Back up

Stop the app. If this shows an error, do not continue.

```powershell
docker compose stop
```

Then paste the whole command. For some GB it takes some minutes, without a sign of progress.

```powershell
docker run --rm --init --name geotiff-viewer-backup --network none -v geotiff-viewer-data:/v/files:ro -v geotiff-viewer-database:/v/database:ro -v ./backup:/backup ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 sh -c '
set -eu
stop() { echo STOP: $* >&2; exit 1; }
[ $# -eq 0 ] || stop the app or the database runs. Run docker compose stop first. Nothing was changed.
cd /v
[ ! -e database/restore.unfinished ] || stop a restore did not finish. Run the restore again. Nothing was changed.
[ ! -e database/18/docker/postmaster.pid ] || stop the database runs, or it did not stop correctly. Start the app and stop it again. Nothing was changed.
[ -f database/18/docker/PG_VERSION ] && find files/images -name original.tif | grep -q . || stop the volumes have no database or no image. Nothing was changed.
tar --exclude=files/restore.tmp --exclude=files/copy.tmp --exclude=database/restore.tmp --exclude=database/old.tmp -cf /backup/new.tar files database
touch /tmp/COMPLETE
tar -C /tmp -rf /backup/new.tar COMPLETE
cd /backup
[ ! -f geotiff-viewer.tar ] || mv geotiff-viewer.tar geotiff-viewer-older.tar
mv new.tar geotiff-viewer.tar
echo DONE
' sh $(docker ps -q --filter volume=geotiff-viewer-data --filter volume=geotiff-viewer-database)
```

The backup is `backup\geotiff-viewer.tar`. The backup before it is now `backup\geotiff-viewer-older.tar`. **Without the line `DONE`, there is no new backup:** run the command again.

### Restore

**All images that were added after the backup are lost.** Stop the app and make sure that its volumes are there:

```powershell
docker compose stop
docker compose create --build
```

Then paste the whole command. **It checks the backup file first. If the file is good, it deletes the images and their details, and puts those of the backup in their place.** If not, it says `STOP` and changes nothing.

```powershell
docker run --rm --init --name geotiff-viewer-restore --network none -v geotiff-viewer-data:/v/files -v geotiff-viewer-database:/v/database -v ./backup:/backup:ro ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 sh -c '
set -eu
stop() { echo STOP: $* >&2; exit 1; }
[ $# -eq 0 ] || stop the app or the database runs. Run docker compose stop first. Nothing was changed.
[ -f /backup/geotiff-viewer.tar ] || stop there is no file backup/geotiff-viewer.tar. Nothing was changed.
cat /backup/geotiff-viewer.tar | tar -t > /tmp/list || stop the backup file is broken. Nothing was changed.
! grep -qx ./viewer.db /tmp/list || stop the backup file is from an older version of the app. Nothing was changed.
tail -n 1 /tmp/list | grep -qx COMPLETE || stop the backup file is not complete. Nothing was changed.
grep -qx database/18/docker/PG_VERSION /tmp/list || stop the backup file has no database. Nothing was changed.
grep -q ^files/images/.*/original.tif$ /tmp/list || stop the backup file has no image. Nothing was changed.
cd /v
touch database/restore.unfinished
rm -rf database/restore.tmp database/old.tmp
[ ! -e database/18 ] || mv database/18 database/old.tmp
find database files -mindepth 1 ! -path database/restore.unfinished -delete
tar -xf /backup/geotiff-viewer.tar files || stop the restore failed. See the message above, then run this command again.
mkdir database/restore.tmp
tar -C database/restore.tmp -xf /backup/geotiff-viewer.tar database || stop the restore failed. See the message above, then run this command again.
chown --reference=database/restore.tmp/database database
chmod --reference=database/restore.tmp/database database
mv database/restore.tmp/database/18 database/
rm -rf database/restore.tmp
rm database/restore.unfinished
echo DONE
' sh $(docker ps -q --filter volume=geotiff-viewer-data --filter volume=geotiff-viewer-database)
```

After `DONE`, start the app. If it says `Nothing was changed`, your images are as before: solve the problem in the message first. **If it stops before `DONE` in any other way, run it again.** Until it says `DONE`, do not use the app, even if it shows images. Until then, the backup refuses with `STOP`. If it says that the app or the database runs, run `docker compose stop` first.

- The restored database has the password of the time of the backup. If you changed the password after it, follow "Change the password".
- The database in a backup only works with the same main version of PostgreSQL, which is 18.
- A backup of an older version of the app cannot be restored with this command. Use the README of that version.

To restore the older backup, move `geotiff-viewer.tar` to another folder and give `geotiff-viewer-older.tar` its name.

## Copy the image details from an older version

Older versions kept the image details in the file `viewer.db`, in the volume `geotiff-viewer-data`. This version does not read it, so its list is empty at first. Copy the details **one time**. The files stay where they are, and `viewer.db` is not changed.

1. Add `POSTGRES_PASSWORD` to `.env`, see `.env.example`.
2. Start this version once with `make`, wait for the line `GeoTIFF viewer:`, then press Ctrl+C. This makes the table.
3. Run these commands in PowerShell, in the project folder. In Git Bash, run `export MSYS_NO_PATHCONV=1` first.

```powershell
docker compose up -d --wait database
docker run --rm --network none -v geotiff-viewer-data:/data:ro -v ./docs/GEO-56:/script:ro ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 python3 -I /script/copy-records.py /data/viewer.db | docker compose exec -T database psql -q -v ON_ERROR_STOP=1 -U viewer
docker compose exec -T database psql -U viewer -c 'SELECT count(*) AS images, count(*) FILTER (WHERE hidden) AS hidden FROM images'
```

**The copy worked only if you see all of these:**

- the line `The old database has ... records`,
- no `ERROR` and no `STOP`,
- the same numbers in the table as in that line, plus the images that you uploaded in this version before the copy.

The table appears also after a failed copy.

- All records are copied, or none. After an error, nothing was saved: read the message.
- A second run says `duplicate key` and changes nothing.

Then start the app with `make`.

## Change the password

PostgreSQL takes `POSTGRES_PASSWORD` only when its volume is new. To change it later, choose a new password with only letters (a-z, A-Z) and digits. Stop the app, then start the database alone and type the new password two times:

```powershell
docker compose stop
docker compose up -d --wait database
docker compose exec database psql -U viewer -c "\password"
```

Then write the same password in `.env`, and start the app with `make`. This also helps when the app says that the password in `.env` is not the password of the database: give the database the password of `.env`.

## Image on the world map

An image with a position in its file opens on a street map, at its true place. You can zoom and pan with the mouse, two fingers or the buttons "+", "−" and "Fit". The map cannot be rotated.

The button to the right of "Fit" changes the street map between raster (ready-made pictures) and vector (drawn by the browser, sharp at every zoom). The browser remembers your choice. The images do not change.

**An image without a CRS or a position is also on the map, but its place is not real.** As in QGIS, the numbers of the file are used as metres on the map. An image with no CRS and no position starts at 0,0, in the sea near Africa, with one metre for each pixel. A local coordinate system is read the same way. A file with a CRS but no position uses pixel numbers as coordinates of that CRS. A badge says why the place is not real, and the layer has a "?".

Some images are not drawn: the map cannot convert their position, or their CRS is in degrees and they have no position. Such an image shows a badge with the reason. Alone, it is shown as the plain picture.

**Privacy warning: opening an image on the map tells the basemap provider (by default openstreetmap.org) where the image is, and your network address.** The image itself is not sent. The vector map has another provider, openfreemap.org, which learns the same, but only while you use that map. This also applies to images without a CRS: they now load the basemap too, and a file whose numbers are real web map metres shows its true place. For images with a sensitive location, use no basemap. Change the line `BASEMAP_URL=...` in `.env` to this, with nothing after the `=`, then stop the app and start it again. It turns off both maps:

```
BASEMAP_URL=
```

The basemap needs an internet connection, on the computer with the browser. Without it, or without a basemap, the image is still shown at its place, on a plain background.

## Layers and sidebar

The viewer covers the whole screen. Close it with "Close" or Escape. It has a sidebar on the left, which you can collapse. The page `/images/{id}` has it too. The buttons are icons: hold the mouse over one, or reach it with the Tab key, to see what it does.

**Layers** starts with the image that you opened. The top row is the top layer.

- The checkbox shows or hides a layer. "×" removes the layer and keeps the image.
- Drag a row by its handle to change the order, with the mouse, a finger or the keyboard.
- A right-click on a row, the menu key or Shift+F10 opens "Zoom to layer", "Display" and "Properties". A double-click on a row also zooms to its layer.
- "Fit" shows the whole top layer that is switched on.
- The palette button of a row, "Display", chooses how a layer looks: colour of 3 bands, grey, a colour ramp or classes, a colour for each code, or hillshade. "Automatic" is how it looks at first. The settings are lost when the viewer closes. See [the design](docs/GEO-32/GEO-32-display-settings-design.md).
- The same panel has sliders for the opacity, brightness, contrast, gamma and saturation of the layer.
- The map changes only when you click "Apply". "Reset" gives the start values at once. The page asks before "Reset" changes the image, and before "←" or Escape drop a change that is not applied.

**Images** lists your uploaded images.

- "Add to the layers" adds an image as the top layer and zooms to it. An image that is a layer already keeps its place.
- "Upload a GeoTIFF", or drop a file anywhere on the viewer. The upload starts at once, one file at a time. It continues when you close the viewer.
- "Download" saves the original file under its original name. In Chrome and Edge, on `localhost` or over HTTPS, the browser asks for the place. In other cases it is a normal download, and the browser's settings decide.
- "Delete" hides the image and removes its layer.

**NDVI** shows how green a parcel is, from −1 to 1. The image needs a red and a near infrared band.

1. Choose the image. A layer that cannot be measured is grey, with the reason.
2. Check the bands. If the file does not name them, click "Use these bands" first. A wrong choice gives a wrong score.
3. Click "Draw a parcel", then click the corners on the map. Finish with a double-click or a click on the first corner. Escape cancels.
4. The parcel is coloured by land class: water, bare soil (also buildings and cloud), thin plants, dense plants. The class list of a result shows which colour is which. "Colour the parcels" switches the colours off and on, and "Opacity" lets the image show through.
5. To change a colour, click its class in the list. A colour wheel opens, with a slider for the brightness and a field for the code, such as `#2563eb`. The wheel needs a mouse or a finger. The slider and the code also work with the keyboard. The colour is for that class in all parcels and images, and this browser keeps it. "Reset colours", beside "Colour the parcels", brings back the four standard colours.
6. To compare two dates, add the second image as a layer and choose it. The parcel keeps both results, and the colours change to the chosen image.

The parcels and results are lost when the viewer closes. They are calculated on your server, and are not sent to anyone else. See the designs of [the numbers](docs/GEO-61/GEO-61-ndvi-parcel-design.md) and [the colours](docs/GEO-69/GEO-69-parcel-colours-design.md), and of [your own colours](docs/GEO-69/GEO-69-class-colours-design.md).

## Colours

| Colours | Source |
| --- | --- |
| Ramps viridis, magma and cividis | [Matplotlib](https://matplotlib.org/) |
| Ramps RdBu and BrBG, and the start colours of codes (Dark2) | [ColorBrewer](https://colorbrewer2.org/), Apache License 2.0 |

## Development

Web development needs Node.js. Start the app and the web development server together:

```powershell
make -j2 start client
```

Wait for the line with `GeoTIFF viewer:`, then open `http://localhost:5173`. The pages change as you edit them. A change of the Go code needs a new start. Press Ctrl+C to stop both.

Without Make, run `docker compose up --build` in one terminal. In a second one:

```powershell
npm --prefix web install
npm --prefix web run dev
```

`make client` installs the packages only when `web/node_modules` is missing. After a change in `package.json`, run `npm --prefix web install`.

The web development server sends API calls to `127.0.0.1`, at the port of `ADDR`.

### Web folders

```
web/src/              start of the app: main.tsx, App.tsx and the styles
  shared/             used by every part: API calls and small helpers
  list/               the start page with the upload form
  image/              one whole image: details, dialog and page
    picture/          the plain picture with zoom and pan
    map/              the world map
    sidebar/          the tabs Layers, Images and NDVI, the layers and the parcels
```

The dependencies go one way:

```
App ──> list ──> image ──> image/picture ──> shared
 │                ^ ├────> image/map ──────> shared
 │                │ └────> image/sidebar ──> shared
 └────────────────┘
```

- No import goes against an arrow. `App` also loads `image/ImagePage`.
- Every folder may use `shared`. `shared` uses no other folder.
- `list` uses `image` only to open the dialog. It does not use `picture` or `map`.
- `picture`, `map` and `sidebar` do not use each other. No folder in `image` uses the files directly in `image`.
- Only `image/map` uses OpenLayers (`ol`).

`npm --prefix web run lint` checks these rules, except in test files. The rule is in `web/.oxlintrc.json`. It does not see the type `typeof import('...')`, a dynamic import with a template literal, or `import.meta.glob`. It also does not check which file of `image` the list opens, and `picture`, `map` and `sidebar` can import a new file directly in `image` unless its name is like `ImageXyz`.

Styles are Tailwind classes on the element. `web/src/styles.css` has only the theme, the base rules, the classes that several folders or both viewers share, the keyframes of the dialog, and the rules for OpenLayers. The classes `note`, `sharp`, `loaded`, `pixelated` and `movable` have no style of their own: tests read them.

## Tests

The Go checks run in Docker on Linux: the tests, `go vet` and the format check `gofmt`.

```powershell
make test
```

Without Make:

```powershell
docker compose -f compose.test.yaml up --build --force-recreate --no-log-prefix --attach go --exit-code-from go
```

The checks start a PostgreSQL of their own, without an open port and without your images, and stop it at the end. Do not run the checks two times at the same time. The commands below with `run` leave it running. This stops it and keeps the caches:

```powershell
docker compose -f compose.test.yaml down
```

The web tests and the code check of the web pages run on the computer:

```powershell
npm --prefix web install
npm --prefix web test
npm --prefix web run lint
```

One Go test:

```powershell
docker compose -f compose.test.yaml run --rm --build go go test -count=1 ./internal/domain -run TestSelectBands
```

`TestCommands` compares the GDAL commands with `commands.golden`. Some numbers in them come from GDAL, so another GDAL version can change them. Read the difference first. Only when it is expected, write the file again. The checks can only read the project, so this command also mounts the folder of the file for writing:

```powershell
docker compose -f compose.test.yaml run --rm --build -v ./internal/raster/testdata:/src/internal/raster/testdata go go test -count=1 ./internal/raster -run TestCommands -update
```

The six files in `testdata` are small synthetic images.

The large-file test is skipped unless you give it a file. It expects a 10,980 x 10,980 pixel Sentinel-2 image (334 MB). This file is not in Git. Change the folder and the file name to your copy:

```powershell
docker compose -f compose.test.yaml run --rm --build -v "C:\path\to\folder:/big:ro" -e SENTINEL_TIF=/big/S2A_51PTS_20240416_0_L2A_TCI.tif go go test -count=1 -v -run Sentinel ./internal/api
```

If you publish a screenshot of this image, add the credit: `Contains modified Copernicus Sentinel data 2024`.

## Open the app to the office network

**Warning: the app has no login. Anyone on the network can see, upload and remove images. Never open it to the internet.**

Change the line `ADDR=...` in `.env` to this, then stop the app and start it again:

```
ADDR=0.0.0.0:8080
```

1. Run `ipconfig` and find the IPv4 address of this computer.
2. On the other computer, open `http://<IPv4 address>:8080`.

With Docker Desktop, the program that listens on the port is a program of Docker, not this app. So a rule of Windows Firewall for it is a rule for Docker, not only for this app. If Windows Firewall asks, allow **private networks only**. It may not ask, when it has a rule for Docker already. Such a rule can also allow public networks: check it before you open the app.

To close the app to the network again, change the line back to `ADDR=127.0.0.1:8080`, then stop the app and start it again.

## Known limits

- Docker Desktop must run. Its licence for companies has conditions: check that yours is covered.
- The GDAL of the Docker image cannot read a GeoTIFF with JPEG XL compression. Such files are rare. The upload then fails with a message.
- The images are not visible as normal files in the Windows Explorer.
- The delete button only hides an image. It does not free disk space. There is no restore. A browser can keep map tiles of a removed image in its cache.
- On the map, an image that crosses the 180° line is not placed. A world image with longitudes from 0° to 360° that reaches the poles is not placed either. An image that is partly north or south of about 85° is cut there.
- A wrong CRS in the file gives a wrong place. The app cannot know this.
- A file that has only RPC data is treated as a file without a CRS: "No CRS detected", at a place that is not real. Companion files such as `.tfw` are not read.
- "Save as": when you replace an existing file, the browser empties it at once. If the download then fails, the old file is lost. A new name has no such risk.
- Layers are not remembered after the viewer closes or the page reloads.
- Before you go back to an older version of the app, delete the folders `map` of all images, with the command below. They are made again. Otherwise the older version shows images that have no real place, for example without a CRS, on the map without a badge.
  `docker compose run --rm viewer sh -c 'rm -rf /data/images/*/map'`
  Like every `docker compose run --rm viewer` command, this also starts the database and leaves it running. If the app did not run, run `docker compose stop` after it.
- An older version that keeps the image details in `viewer.db` does not see what changed after the move to PostgreSQL: new images are not in its list, and images that you removed are back. Without `viewer.db`, its list is empty. It also refuses a `.env` with `POSTGRES_PASSWORD`, as an unknown setting: delete that line, after the command above.
- Many visible layers load more slowly: the server makes at most 8 tiles at a time.
- On an iPhone or iPad, a long press may not open the menu of a layer.
- You can delete an image while it is being saved.
- The basemap can be some metres wrong. A correct image can then look moved.
- On screens with a high pixel density, the image can look slightly soft between zoom levels.
- On a very large file without built-in small copies, the middle zoom levels of the map can be slow.
- For a file with control points, the accuracy between the points depends on the file.
- Each image on the map needs the internet for its basemap.
- If the server stops during an upload, the unfinished folder stays in `/data/images` of the volume. Remove it by hand: `docker compose run --rm viewer ls -l /data/images` lists the folders, and `docker compose run --rm viewer sh -c 'case x${1:-} in x|*[!a-zA-Z0-9-]*) echo STOP: write one folder name; exit 1;; esac; rm -rf /data/images/$1' sh FOLDER` removes one. Keep this form: without a correct folder name, it stops, but a plain `rm -rf /data/images/` deletes all images. A folder has the name of its image, as in `/images/{id}`. A removed image has a folder too, so check the time of the folder. A stop during the first map request of an image can leave a `map-*` folder in the folder of that image. The server does not clean up.
- If the answer of the database is lost at the end of an upload, the upload fails, but the list can still show the image, without its files. This is very rare. Remove it with the delete button.
- If PostgreSQL needs more than about 8 seconds after a restart of both containers (`docker compose restart`), the app stops. Start it again.
- A web page open in your browser can add files to the app. This is not blocked. Add a check before any production use.
- There is no limit on the number of pixels. A small harmful file can use much time or memory. Each GDAL command stops after 60 seconds (`GDAL_TIMEOUT`).
- On the plain picture, zoom with two fingers on a touch screen (pinch zoom) is not included. Use the "+" and "−" buttons.
- At first, 8-bit values are shown as they are. A low-contrast image stays low-contrast until you choose a range in "Display".
- If the file does not say which bands are red, green and blue, the app uses the first three. You can choose others in "Display".
- The display settings have limits of their own, see [the design](docs/GEO-32/GEO-32-display-settings-design.md#known-limits).
- The sliders change the finished colours, so they cannot bring back detail that the range cut off. They were tested in Chromium only, not in Firefox or Safari. See [the design](docs/GEO-44/GEO-44-layer-rendering-design.md#known-limits).
- An image with a colour table that was uploaded before colour tables were supported stays grey. Upload the file again to see its colours.
- NaN ("not a number") values that the file does not declare as NoData appear black, not transparent.
- Files with complex numbers are rejected.
- Upload one file at a time.
- NDVI: cloud counts as bare soil and lowers the score. Not for images with control points, a rotated image, an image without a real position, an image that cannot be put on the map (for example of another planet), or an image in degrees that reaches past -180 or 180 (for example with longitudes from 0 to 360). One calculation runs at a time. See [the design](docs/GEO-61/GEO-61-ndvi-parcel-design.md#known-limits).
- Colours of a parcel: the percentages are exact, but the colours are moved to the nearest pixel of the map. A parcel at the 180° line can have numbers without colours. See [the design](docs/GEO-69/GEO-69-parcel-colours-design.md#known-limits).
- The app needs Chrome 111, Safari 16.4 or Firefox 128, or later. In an older browser, the layout can be wrong.
- Not included: login, choosing a CRS, a map of all images at once, renaming, groups, saved projects, several uploads at once, satellite or offline basemaps, editing, analysis other than the NDVI of a parcel, saved parcels, search, and formats other than GeoTIFF and TIFF.
