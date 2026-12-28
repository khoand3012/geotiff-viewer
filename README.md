# GeoTIFF Viewer

A local web app for GeoTIFF images. You can:

- upload a `.tif` or `.tiff` file (5000 MB at most),
- see a list of your images with thumbnails,
- open a whole image over the list (Ctrl+click opens it in a new browser tab),
- zoom in and move around that image, down to single pixels of the original file,
- remove an image from the list.

The server can also say where an image is on a world map, and make map tiles of it. The web pages do not show a map yet.

A Go server uses the GDAL command-line tools to make WebP pictures. The web pages use React. [REQUIREMENTS.md](REQUIREMENTS.md) has the scope and the decisions.

## Install

The commands are for PowerShell on Windows. Run them in the project folder.

| Tool | Version | Check |
| --- | --- | --- |
| Go | 1.27.5 or newer | `go version` |
| Node.js (with npm) | tested with 26.15.1 | `node --version` |
| GDAL | tested with 3.13.4 from OSGeo4W | `gdalinfo --version` |
| GNU Make (optional) | tested with 4.4.1, from `winget install ezwinports.make` | `make --version` |

The server needs four GDAL tools on the PATH: `gdalinfo`, `gdal_translate`, `gdalwarp` and `gdaltransform`. It does not start without them. If `gdalinfo --version` fails, find the `bin` folder of OSGeo4W, for example `C:\OSGeo4W\bin`. Add it to the `Path` variable in the Windows environment variables. Then open a new terminal.

## Build and run

```powershell
make
```

This is the same as `make start`. It builds the web pages and starts the Go server, which serves them. Open `http://127.0.0.1:8080`. Press Ctrl+C to stop the server.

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

Uploads are saved in the `data` folder and stay there after a restart. Options: `-addr` (address), `-data` (data folder) and `-web` (built web files).

## Development

Start the server and the web development server together:

```powershell
make -j2 server client
```

Wait for the line `GeoTIFF viewer: http://127.0.0.1:8080`, then open `http://localhost:5173`. The pages change as you edit them. Press Ctrl+C to stop both.

Without Make, run `go run ./cmd/server` in one terminal and `npm --prefix web run dev` in a second one.

The web development server sends API calls to `127.0.0.1:8080`.

## Tests

```powershell
go test ./...
npm --prefix web test
```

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

```powershell
go run ./cmd/server -addr 0.0.0.0:8080
```

1. Run `ipconfig` and find the IPv4 address of this computer.
2. If Windows Firewall asks, allow the program on **private networks only**.
3. On the other computer, open `http://<IPv4 address>:8080`.

## Known limits

- The delete button only hides an image. It does not free disk space. There is no restore. A browser can keep map tiles of a removed image in its cache.
- On the map, an image that crosses the 180° line is not placed. An image that is partly north or south of about 85° is cut there. A wrong CRS in the file gives a wrong place.
- If the server stops during an upload, the unfinished folder stays in `data/images`. Remove it by hand. A stop during the first map request of an image can leave a `map-*` folder in the folder of that image. The server does not clean up.
- If you cancel an upload while the server saves the record, the list can show an entry without files. This is very rare. Remove it with the delete button.
- A web page open in your browser can add files to the app. This is not blocked. Add a check before any production use.
- There is no limit on the number of pixels. A small harmful file can use much time or memory. Each GDAL command stops after 60 seconds.
- Zoom with two fingers on a touch screen (pinch zoom) is not included. Use the "+" and "−" buttons.
- 8-bit values are shown as they are. A low-contrast image stays low-contrast.
- If the file does not say which bands are red, green and blue, the app uses the first three.
- An image with a colour table that was uploaded before colour tables were supported stays grey. Upload the file again to see its colours.
- NaN ("not a number") values that the file does not declare as NoData appear black, not transparent.
- Files with complex numbers are rejected.
- Upload one file at a time.
- Not included: login, a map view in the web pages (planned), editing or analysis, search, and formats other than GeoTIFF and TIFF.
