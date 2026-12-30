# GeoTIFF Viewer

A local web app for GeoTIFF images. You can:

- upload a `.tif` or `.tiff` file (5000 MB at most, you can change this),
- see a list of your images with thumbnails,
- open a whole image over the list (Ctrl+click opens it in a new browser tab),
- see where that image is, on a world map,
- zoom in and move around that image, down to single pixels of the original file,
- choose how the values of an image on the map become colours,
- adjust the opacity, brightness, contrast, gamma and saturation of a layer,
- put several images on top of each other as layers, hide them and change their order,
- download the original file,
- remove an image from the list.

A Go server uses the GDAL command-line tools to make WebP pictures. The web pages use React. [REQUIREMENTS.md](REQUIREMENTS.md) has the scope and the decisions.

## Install

The commands are for PowerShell on Windows. Run them in the project folder.

| Tool | Version | Check |
| --- | --- | --- |
| Go | 1.27.5 or newer | `go version` |
| Node.js (with npm) | tested with 26.15.1 | `node --version` |
| GDAL | 3.11 or newer; tested only with 3.13.4 from OSGeo4W | `gdalinfo --version` |
| GNU Make (optional) | tested with 4.4.1, from `winget install ezwinports.make` | `make --version` |

The server needs five GDAL tools on the PATH: `gdalinfo`, `gdal_translate`, `gdalwarp`, `gdaltransform` and `gdaldem`. It does not start without them. GDAL 3.11 or newer is needed, because the numbers of a band use the pixel function `reclassify`. It was tested with 3.13.4 only. If `gdalinfo --version` fails, find the `bin` folder of OSGeo4W, for example `C:\OSGeo4W\bin`. Add it to the `Path` variable in the Windows environment variables. Then open a new terminal.

## Build and run

```powershell
make
```

This is the same as `make start`. It builds the web pages and starts the Go server, which serves them. Open `http://127.0.0.1:8080`. Press Ctrl+C to stop the server.

The settings are in the file `.env`, see "Settings". Without this file, the server is open to this computer only.

| Command | Does |
| --- | --- |
| `make start` | Builds the web pages, then starts the server |
| `make build:client` | Only builds the web pages, into `web/dist` |
| `make server` | Only starts the server, with the pages of the last build |
| `make client` | Starts the web development server |

Without Make:

```powershell
npm --prefix web install
npm --prefix web run build
go run ./cmd/server
```

Uploads are saved in the `data` folder and stay there after a restart.

## Back up the images of Docker

The app in Docker keeps the images in the volume `geotiff-viewer-data`. These commands work in PowerShell, in the project folder. In Git Bash, run `export MSYS_NO_PATHCONV=1` first.

### Back up

Stop the app. If this shows an error, do not continue.

```powershell
docker compose stop
```

Then paste the whole command. For some GB it takes some minutes, without a sign of progress.

```powershell
docker run --rm --init --name geotiff-viewer-backup --network none -v geotiff-viewer-data:/data:ro -v ./backup:/backup ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 sh -c '
set -eu
[ -f /data/viewer.db ] && find /data/images -name original.tif | grep -q . || { echo STOP: the volume has no database or no image. Nothing was changed. >&2; exit 1; }
cd /backup
tar -C /data --exclude=./viewer.db -cf new.tar .
tar -C /data -rf new.tar ./viewer.db
[ ! -f geotiff-viewer.tar ] || mv geotiff-viewer.tar geotiff-viewer-older.tar
mv new.tar geotiff-viewer.tar
echo DONE
'
```

The backup is `backup\geotiff-viewer.tar`. The backup before it is now `backup\geotiff-viewer-older.tar`. **Without the line `DONE`, there is no new backup:** run the command again.

### Restore

**All images that were added after the backup are lost.** Stop the app and make sure that its volume is there:

```powershell
docker compose stop
docker compose create --build
```

Then check the backup file. **If it is good, this command deletes the images in the volume.** If not, it says `STOP` and changes nothing.

```powershell
docker run --rm --init --name geotiff-viewer-restore --network none -v geotiff-viewer-data:/data -v ./backup:/backup:ro ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 sh -c '
set -eu
stop() { echo STOP: $* >&2; exit 1; }
[ -f /backup/geotiff-viewer.tar ] || stop there is no file backup/geotiff-viewer.tar. Nothing was changed.
cat /backup/geotiff-viewer.tar | tar -t > /tmp/list || stop the backup file is broken. Nothing was changed.
tail -n 1 /tmp/list | grep -qx ./viewer.db || stop the backup file is not complete. Nothing was changed.
cd /data
rm -rf viewer.db viewer.db-journal images copy.tmp restore.tmp
echo OK
'
```

Only after `OK`, restore:

```powershell
docker run --rm --init --name geotiff-viewer-restore --network none -v geotiff-viewer-data:/data -v ./backup:/backup:ro ghcr.io/osgeo/gdal:ubuntu-small-3.13.4 sh -c '
set -eu
cd /data
stop() { echo STOP: $* >&2; exit 1; }
[ ! -e viewer.db ] || stop the volume has a database already. Nothing was changed.
rm -rf viewer.db-journal images restore.tmp
mkdir restore.tmp
tar -C restore.tmp -xf /backup/geotiff-viewer.tar || stop the restore failed. See the message above.
find restore.tmp -mindepth 1 -maxdepth 1 ! -name viewer.db -exec mv -t . {} +
mv restore.tmp/viewer.db .
rmdir restore.tmp
chown 10001:10001 .
echo DONE
'
```

If it stops before `DONE`, run it again. If it says that the volume has a database, the app was started in between: run the check again, then this command.

To restore the older backup, move `geotiff-viewer.tar` to another folder and give `geotiff-viewer-older.tar` its name.

## Settings

All settings are in the file `.env` in the project folder. Git does not keep this file. Make it from the example:

```powershell
Copy-Item .env.example .env
```

| Name | Does | Default |
| --- | --- | --- |
| `ADDR` | Address of the server | `127.0.0.1:8080` |
| `DATA_DIR` | Folder for the database and the images | `data` |
| `WEB_DIR` | Folder with the built web pages | `web/dist` |
| `BASEMAP_URL` | Tile address of the basemap. Empty means no basemap | `https://tile.openstreetmap.org/{z}/{x}/{y}.png` |
| `BASEMAP_ATTRIBUTION` | Credit for the basemap, shown on the map. It can contain HTML | `© OpenStreetMap contributors`, with a link |
| `BASEMAP_VECTOR_URL` | Style address of the vector basemap. Empty means no button for it. An empty `BASEMAP_URL` turns it off too | `https://tiles.openfreemap.org/styles/liberty` |
| `MAX_FILE_MB` | Largest file of an upload, in MB (1 MB = 1,000,000 bytes) | `5000` |
| `GDAL_TIMEOUT` | Time limit of one GDAL command, such as `60s` or `2m` | `60s` |

- `make` and `go run ./cmd/server` read the same file. Run them in the project folder. Restart the server after a change.
- An environment variable with the same name wins over `.env`. A setting that is in neither has its default.
- A wrong value stops the start, with a message that names the setting.
- An unknown name in `.env` also stops the start.
- Write paths in the Linux form, with `/`: `DATA_DIR=D:/maps/images`. Do not use `\`: in double quotes it is removed.
- Put a value with `$` or ` #` in single quotes.
- Put a comment on its own line.
- Save `.env` as UTF-8 without a byte order mark. `Copy-Item` keeps this. In Windows PowerShell 5.1, `>` and `Set-Content -Encoding utf8` add the mark.

If you change `BASEMAP_URL`, change `BASEMAP_ATTRIBUTION` too.

## Image on the world map

An image with a position in its file opens on a street map, at its true place. You can zoom and pan with the mouse, two fingers or the buttons "+", "−" and "Fit". The map cannot be rotated.

The button to the right of "Fit" changes the street map between raster (ready-made pictures) and vector (drawn by the browser, sharp at every zoom). The browser remembers your choice. The images do not change.

**An image without a CRS or a position is also on the map, but its place is not real.** As in QGIS, the numbers of the file are used as metres on the map. An image with no CRS and no position starts at 0,0, in the sea near Africa, with one metre for each pixel. A local coordinate system is read the same way. A file with a CRS but no position uses pixel numbers as coordinates of that CRS. A badge says why the place is not real, and the layer has a "?".

Some images are not drawn: the map cannot convert their position, or their CRS is in degrees and they have no position. Such an image shows a badge with the reason. Alone, it is shown as the plain picture.

**Privacy warning: opening an image on the map tells the basemap provider (by default openstreetmap.org) where the image is, and your network address.** The image itself is not sent. The vector map has another provider, openfreemap.org, which learns the same, but only while you use that map. This also applies to images without a CRS: they now load the basemap too, and a file whose numbers are real web map metres shows its true place. For images with a sensitive location, use no basemap. Put this line in `.env`, with nothing after the `=`, and restart the server. It turns off both maps:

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
- The palette button of a row, "Display", chooses how a layer looks: colour of 3 bands, grey, a colour ramp or classes, a colour for each code, or hillshade. "Automatic" is how it looks at first. The settings are lost when the viewer closes. See [Story 9](REQUIREMENTS.md#story-9-choose-how-a-layer-looks).
- The same panel has sliders for the opacity, brightness, contrast, gamma and saturation of the layer.
- The map changes only when you click "Apply". "Reset" gives the start values at once. The page asks before "Reset" changes the image, and before "←" or Escape drop a change that is not applied.

**Images** lists your uploaded images.

- "Add to the layers" adds an image as the top layer and zooms to it. An image that is a layer already keeps its place.
- "Upload a GeoTIFF", or drop a file anywhere on the viewer. The upload starts at once, one file at a time. It continues when you close the viewer.
- "Download" saves the original file under its original name. In Chrome and Edge, on `localhost` or over HTTPS, the browser asks for the place. In other cases it is a normal download, and the browser's settings decide.
- "Delete" hides the image and removes its layer.

## Colours

| Colours | Source |
| --- | --- |
| Ramps viridis, magma and cividis | [Matplotlib](https://matplotlib.org/) |
| Ramps RdBu and BrBG, and the start colours of codes (Dark2) | [ColorBrewer](https://colorbrewer2.org/), Apache License 2.0 |

## Development

Start the server and the web development server together:

```powershell
make -j2 server client
```

Wait for the line that starts with `GeoTIFF viewer:`, then open `http://localhost:5173`. The pages change as you edit them. Press Ctrl+C to stop both.

Without Make, run `go run ./cmd/server` in one terminal and `npm --prefix web run dev` in a second one.

The web development server sends API calls to `127.0.0.1`, at the port of `ADDR`.

### Web folders

```
web/src/              start of the app: main.tsx, App.tsx and the styles
  shared/             used by every part: API calls and small helpers
  list/               the start page with the upload form
  image/              one whole image: details, dialog and page
    picture/          the plain picture with zoom and pan
    map/              the world map
    sidebar/          the tabs Layers and Images, and the layers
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

```powershell
go test ./...
npm --prefix web test
```

`TestCommands` compares the GDAL commands with `commands.golden`. Some numbers in them come from GDAL, so another GDAL version can change them. Read the difference first. Only when it is expected, run `go test ./internal/raster -run TestCommands -update`.

One test:

```powershell
go test ./internal/raster -run TestSelectBands
```

Code checks:

```powershell
go vet ./...
npm --prefix web run lint
```

The six files in `testdata` are small synthetic images.

The large-file test is skipped unless you give it a file. It expects a 10,980 x 10,980 pixel Sentinel-2 image (334 MB). This file is not in Git. Change the path to your copy:

```powershell
$env:SENTINEL_TIF = "C:\path\to\S2A_51PTS_20240416_0_L2A_TCI.tif"
go test -count=1 -v -run Sentinel ./internal/api
```

If you publish a screenshot of this image, add the credit: `Contains modified Copernicus Sentinel data 2024`.

## Open the app to the office network

**Warning: the app has no login. Anyone on the network can see, upload and remove images. Never open it to the internet.**

Put this line in `.env`, then start the server:

```
ADDR=0.0.0.0:8080
```

1. Run `ipconfig` and find the IPv4 address of this computer.
2. If Windows Firewall asks, allow the program on **private networks only**.
3. On the other computer, open `http://<IPv4 address>:8080`.

## Known limits

- The delete button only hides an image. It does not free disk space. There is no restore. A browser can keep map tiles of a removed image in its cache.
- On the map, an image that crosses the 180° line is not placed. A world image with longitudes from 0° to 360° that reaches the poles is not placed either. An image that is partly north or south of about 85° is cut there.
- A wrong CRS in the file gives a wrong place. The app cannot know this.
- A file that has only RPC data is treated as a file without a CRS: "No CRS detected", at a place that is not real. Companion files such as `.tfw` are not read.
- "Save as": when you replace an existing file, the browser empties it at once. If the download then fails, the old file is lost. A new name has no such risk.
- Layers are not remembered after the viewer closes or the page reloads.
- Before you go back to an older version of the app, delete the folders `map` in `data/images/*/`. They are made again. Otherwise the older version shows images that have no real place, for example without a CRS, on the map without a badge.
- Many visible layers load more slowly: the server makes at most 8 tiles at a time.
- On an iPhone or iPad, a long press may not open the menu of a layer.
- You can delete an image while it is being saved.
- The basemap can be some metres wrong. A correct image can then look moved.
- On screens with a high pixel density, the image can look slightly soft between zoom levels.
- On a very large file without built-in small copies, the middle zoom levels of the map can be slow.
- For a file with control points, the accuracy between the points depends on the file.
- Each image on the map needs the internet for its basemap.
- If the server stops during an upload, the unfinished folder stays in `data/images`. Remove it by hand. A stop during the first map request of an image can leave a `map-*` folder in the folder of that image. The server does not clean up.
- If you cancel an upload while the server saves the record, the list can show an entry without files. This is very rare. Remove it with the delete button.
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
- The app needs Chrome 111, Safari 16.4 or Firefox 128, or later. In an older browser, the layout can be wrong.
- Not included: login, choosing a CRS, a map of all images at once, renaming, groups, saved projects, several uploads at once, satellite or offline basemaps, editing or analysis, search, and formats other than GeoTIFF and TIFF.
