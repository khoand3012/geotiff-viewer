# Image on the world map, task 4: documents and check in the browser

Order: step 3 (browser check) was done first, so that the documents say only what is true. Step 4 (the owner's files) was not done.

Screenshots are in `C:\Users\Admin\.claude\projects\E--geotiff-viewer\d0aae41a-f10c-403b-8a7d-6720f6fd0563\tool-results\`. The tool gives each the name `mcp-Claude_Browser-blob-<number>.jpg`; only the number is written below. This folder is outside the repository and can be cleaned up.

## Step 3: Check in a real browser

**Files changed:** none (only this report).

**Setup**
- `npm run build` in `web/`: OK (`MapView-CE6YXXSF.js` 228.19 kB, 67.59 kB compressed; `index-DfOrU_s7.js` 8.82 kB).
- `go build -o <scratchpad>/t4/server.exe ./cmd/server`: OK.
- Server 1: `-addr 127.0.0.1:8099 -data <scratchpad>/t4/data1 -web web/dist`. Server 2: port 8098, `data2`, restarted for the `-basemap` values. All stopped by task id at the end.
- The six files of `testdata/` were uploaded with `curl` to server 1; `scene_c_utm.tif` and `multispectral_4band.tif` also to server 2.
- Browser: the built-in browser pane. It was **hidden** the whole time. In this state it draws a frame only when a screenshot is taken. So tiles, the fade-in of tiles and the `close` event of the dialog arrived only after one or more screenshots. Screenshots that show a half-drawn page are from this. Each result below was read after the page finished drawing.

### Point 1: place on the map, and badge: PASS

`/map` answers: the two `multispectral_4band*` files, `scene_b_nodata.tif` and `scene_c_utm.tif` are placed; `scene_a_no_crs.tif` and `multispectral_bad_no_crs.tif` give `no_crs`.

| File | Modal | Page `/images/{id}` | What the screenshots show |
| --- | --- | --- | --- |
| `multispectral_4band.tif` | 1798442542468-tus90x | 1798442835596-0iimuj | Image on the street map near 121.00 E, 14.80 N, whole image with map around it, empty corner shows the map, blue river, no badge |
| `multispectral_4band_cog.tif` | 1798442669951-y23izn | 1798443129604-3je83h | Same place, "Band order assumed", dark red river |
| `scene_b_nodata.tif` | 1798442669951-8a7rv2 | 1798443129605-xsjy6r | Near 120.97 E, 14.83 N. Top and right NoData edges show the map |
| `scene_c_utm.tif` | 1798442669951-8hlafp | 1798442724367-igcuzr | Near 121.06 E, 14.77 N |
| `scene_a_no_crs.tif` | 1798442559953-2qb5fd | 1798442713232-7nktno | "No CRS detected", CRS "No CRS", plain picture |
| `multispectral_bad_no_crs.tif` | 1798442587210-9n33in | 1798442713232-xr8q64 | "No CRS detected" and "Band order assumed", plain picture |

The first fit while the modal opens was correct in every case (whole image with 40 pixels or more around it). The attribution "© OpenStreetMap contributors" is readable on its dark background, bottom right.

### Point 2: network list for `scene_a_no_crs.tif`: PASS

After a reload, opening it in the modal loaded only `ImageDialog`, `ImageView`, `/map` and `/preview`. No `MapView`, tile, `/api/config` or openstreetmap.org. The page `/images/{id}`, from the resource list:

```
/assets/index-DfOrU_s7.js, /assets/react-Bw-NiJ2T.js, /assets/index-B43NY6tj.css,
/assets/ImagePage-CXvnS443.js, /assets/ImageView-D8P5qHjN.js,
/api/images/7e6dd0ac-..., /api/images/7e6dd0ac-.../map, /api/images/7e6dd0ac-.../preview
```

The same for `multispectral_bad_no_crs.tif`.

### Point 3: position of `scene_c_utm.tif` with numbers: PASS (0.62 m at most)

GDAL, corners in EPSG:3857:

```
gdaltransform -t_srs EPSG:3857 -output_xy testdata/scene_c_utm.tif   (pixels 0 0, 400 0, 0 400, 400 400)
UL 13475222.18083    1663854.02651191
UR 13477289.8038754  1663872.01260942
LL 13475240.1274874  1661773.47266788
LR 13477307.5798528  1661791.4343114
```

Extent used by the page: `13475222.180829955, 1661772.0603113915, 13477306.577925771, 1663872.012609416`. Against the bounding box of the four GDAL corners: west 0.0 m, south 1.4 m, east 1.0 m, north 0.0 m.

Where the picture really is: read from the alpha values of the map canvas (server 2 with `-basemap ""`, so that the canvas can be read), converted with the view of the map, at the closest zoom (1.194 m per screen pixel), 60 screen pixels inside each corner:

```
UL xErr -0.62 yErr -0.03
UR xErr  0.58 yErr  0.02
LL xErr -0.58 yErr -0.03
LR xErr  0.61 yErr  0.02      (metres in EPSG:3857)
```

The measurement is exact to one screen pixel (1.2 m). At the "Fit" view (3.35 m per pixel) the same method gave 3.0 m at most. Screenshots: 1798442754292-absrgt (Fit), 1798442791783-1yehep (upper left corner).

### Point 4: zoom, "Fit", dragging, back to a place: PASS, with one part not checked

On the page of `multispectral_4band.tif`, with real mouse input:
- Wheel: 8.5 to 4.25 m per pixel. The point under the mouse stayed. The page did not scroll.
- Drag: the centre moved. Rotation stayed 0.
- Double-click: 2.389 m per pixel, the closest zoom. Single image pixels are clear blocks (1798442857680-z5u8lw).
- "Fit" returned to 8.5 m per pixel and the first centre. "+" and "−" moved one zoom level each.
- Zoom out stops when the whole world fills the map (1798443060713-ern64c).
- Going back to places seen before: the number of tile requests stayed 14 after "Fit", "+", "−", "+", "Fit".
- The tile answer has `Cache-Control: private, max-age=31536000, immutable`.

**Not checked:** reuse from the browser's HTTP cache after a reload. The built-in browser does not use an HTTP cache: a `fetch` with `cache: 'only-if-cached'` failed for a tile that was just loaded, and also for a CSS file. So the reuse above is from the memory of the open map only.

Two fingers on a touch screen were not checked (no touch device).

### Point 5: no thin lines between tiles: PASS

Server 2, `multispectral_4band.tif`, zoom 14.4 (3.62 m per pixel), centre on a corner where four zoom-14 tiles meet (tiles 13698/13699 x 7510/7511). 200,000 canvas pixels around it: 0 not fully opaque, lowest alpha 255. No line in the screenshot (1798442815174-r66j4b).

### Point 6: the two `-basemap` values: PASS

- `-basemap http://127.0.0.1:9/{z}/{x}/{y}.png`: image at its place on a plain background, "The basemap could not be loaded." (1798442948105-hc10e0). The message is bottom left, the attribution bottom right; they do not overlap.
- `-basemap ""` (given from Git Bash): image, no message, no request to another host, attribution not shown (1798442923237-dlwacu).

**Found:** in Windows PowerShell 5.1, `-basemap ""` does not work. The shell drops the empty value:

```
server.exe ... -basemap ""     -> flag needs an argument: -basemap   (exit 2)
server.exe ... -basemap=       -> starts, the flag is empty
```

The product code is correct. The documents use `-basemap=`.

### Point 7: window of 375 pixels: PASS

No sideways scroll (`scrollWidth` 375). Screenshots: modal with a map (1798442967468-p1omh5), page with a map and the basemap message (1798442948105-vz3q12), page without a CRS (1798442967468-v18eoe). The details wrap; buttons, message and attribution do not overlap. The plain picture fills the frame width (375 x 375 for the 400 x 400 image).

### Other checks

- **Escape while the map loads: PASS, no error in the console.** Three cases: (a) real loading, map element present and no tile yet: after Escape no tile was requested; (b) `/map` held back by a `fetch` wrapper: its signal was aborted; (c) `/api/config` held back: its signal was aborted. The console had no error from these. It had two `ERR_CACHE_MISS` lines from my own cache test above.
- **`/map` fails:** with a rejecting `fetch`: "The map position could not be loaded.", no badge, the plain picture (1798442994052-x0t7n8). With the server stopped after the list opened: the same message, and the picture itself is a broken image, as expected with no server (1798443014214-x8f3uw).
- **Map code cannot be loaded** (server stopped, `/map` faked as placed): "The map could not be loaded.", the list and the modal stay (1798443049282-ibzj8o).
- **Image tiles cannot be loaded** (server stopped after the map opened, then zoom): "Some parts of the image could not be loaded." below the basemap message; the map still works (1798443034328-plw0em).

**Inconsistencies or choices:** `-basemap ""` in PowerShell (point 6).

## Step 1: Update `REQUIREMENTS.md`

**File:** `REQUIREMENTS.md`.

- Section 2: the decisions of both designs (map, basemap setting and privacy, map library, images without a position). The assumption about a map is now a decision, so its row is removed. "Zoom method" and "Whole image" now say that tiles are used on the map.
- Section 2, "Network access": added that `make start` and `make server` listen on `0.0.0.0:8080` (see below).
- Section 3: the map is in phase 1. Two fingers in phase 2 is now only for the plain picture.
- Section 4: story 3 says "No CRS detected" with no map. Story 5 is for the plain picture. New story 6 with unticked boxes.
- Section 6: OpenLayers, and `GET /api/config` in the API table. Section 7: location privacy.
- Section 9: the six files on the map. Section 10: "All acceptance criteria in section 4 pass" is unticked, because story 6 is unticked.

Command: a Python script that replaces each text exactly once, then `git diff --stat`. No tests: documents only.

**Inconsistencies or choices**
- The `Makefile` target `server` uses `--addr=0.0.0.0:8080` (commit `368e8be`, on purpose). The documents said only that the default is this computer. The code wins, so the documents now say both.
- **Not changed, pre-existing:** section 2 has two rows that disagree: "Colour table: show the file's own colours" and "Colour tables: no special handling ... wrong greys". The code shows the colours. The second row is old.

## Step 2: Update `README.md`

**File:** `README.md`. The map, the options table with the two new flags, the privacy warning with `-basemap=`, the internet connection, the known limits of both designs, the list "Not included", the `make` network warning. The line about the server's start message no longer gives an exact address, because with `make` the address is different.

**Choices:** `-basemap=` in place of `-basemap ""` (step 3, point 6). The same correction is in the privacy text of the image-on-map design, and its status line now says "Built", with the open owner check.

**Not proven in the browser:** "two fingers" comes from the default interactions of OpenLayers. No touch device was used.

## Step 4: Check with the owner's files

Skipped, as told. It needs the owner's permission. The box stays unticked. The folder `data/` was not opened.

## Step 5: Tick the boxes and commit

**File:** `docs/GEO-1/GEO-11/GEO-11-image-on-map-plan.md`: tasks 1 to 3 ticked (done and reviewed, as told), task 4 steps 1, 2, 3 and 5 ticked. Step 3 is ticked although reuse from the HTTP cache after a reload could not be checked (point 4).

## Self-review

- Read the full diff. Searched both documents and the design for text that says there is no map.
- The code checks (gofmt, go vet, lint) were not run: no code file changed. `npm run build` and `go build` passed at the start of step 3.
- Both test servers are stopped and my browser tabs are closed. Temporary data is only in the scratchpad.

## Open points

1. Step 4: the check with a Sentinel-1 file of the owner.
2. Reuse of tiles from the browser cache after a reload: not checked. To check it, open a placed image in a normal browser, reload, and look at the network list.
3. Two fingers on a touch screen: not checked.
4. `make start` opens the app to the office network and uses the OpenStreetMap basemap. There is no way to give `-basemap=` through `make`. The owner may want to change this.
5. The old "Colour tables" row in `REQUIREMENTS.md`, section 2.
6. Browser pane: before the check it had one tab on `http://127.0.0.1:8090` that was not mine. Opening my address moved that tab. I closed it at the end. I did not call port 8090.
7. In task 4 the plain picture was not seen when the map code failed: the server was stopped, so the picture was broken. `Loading…` and a disappearing tile message were not seen in the browser. All three were seen later: see `GEO-11-image-on-map-final-fixes-report.md`.

## Step 4, later: the check with the Sentinel-1 file

Step 4 passed on 28 December 2026. The controller did the check, with the permission of the owner. It replaces "Skipped" above and open point 1 below. The writer of this section did not repeat the check and did not open the folder `data/`.

- Code of commit `7c6b6a6`, on port 8097.
- One file: `S1A_IW_GRDH_..._VH_VV_COG.tif`, 25718 x 16733 pixels, 1.2 GB, uploaded on 25 December, before the map was built.
- `GET /map`: 200 in 0.74 s the first time and in 0.001 s the second time. Source `control_points`, not approximate. Extent 106.13 to 108.86 E and 19.56 to 21.50 N.
- `gdaltransform -tps` gives 107.50 E, 20.54 N for the image centre. The plan expected about 107.5 E, 20.5 N.
- The page shows "Position from control points". The coast at Hai Phong and Ha Long Bay matches the street map by eye. The console was clean.
- Only a `map` folder was added. The size and the time of `original.tif` did not change.
