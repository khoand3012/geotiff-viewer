# Image on the world map: fixes after the final review

This report was written after all parts were done, from the output of each part.

## Fix 1: a basemap that hangs must not stall the image tiles

**Files:** `web/src/mapSetup.ts`, `web/src/mapSetup.test.ts`. Commit `d9e9075`.

- The basemap source has its own `tileLoadFunction`. After `BASEMAP_TIMEOUT` (10 seconds) it sets the tile to `ERROR`, so the source sends `tileloaderror`, and sets `src = ''`, which stops the request. Any change of the tile clears the timer.
- The map has `maxTilesLoading: 64`.
- The image source loads as before.

Failing tests first (`npx vitest run src/mapSetup.test.ts`): `Tests 3 failed | 16 passed (19)`.

- "fails after 10 seconds and frees its place": the tile was still loading after 10 seconds.
- "takes a late load without a new message": the events were `['load']`, not `['error']`, because there was no time limit.
- "cannot take every place": `expected 16 to be 64`.

The other new tests are guards and passed before the change (no limit for image tiles, nothing thrown after dispose, late error). "leaves no timer" also passed before, so it was checked by removing `clearTimeout`:

```
FAIL  ... leaves no timer after an early load
FAIL  ... leaves no timer after an early error
AssertionError: expected 1 to be +0
Tests  2 failed | 17 passed (19)
```

With the code: `Tests 19 passed (19)`. Before the commit, run at the same time: `npm test` (`Tests 150 passed (150)`), `npm run lint` (exit 0), `npm run build` (exit 0).

**Choice:** disposing the map does not cancel the timers. A timer that fires later only fails its tile and stops the request; nothing is thrown.

## Fix 2: documents

- `REQUIREMENTS.md` section 2: the old "Colour tables: no special handling" row is removed. The code shows the file's colours (`expandArgs` in `internal/raster/place.go` and `region.go`).
- `REQUIREMENTS.md` story 6: ticked all lines except the Sentinel-1 line. Section 10 "All acceptance criteria" stays unticked. Evidence for the files, documents and `/map` failure is in the task 4 report; for the rest see the browser check below.
- Task 4 report: the missing screenshot is removed, and open point 7 is new.
- Design, "When something fails": the 10-second limit is in the basemap row. The README has no sentence that became wrong, so it is not changed.

## Browser check

Built-in browser, only `http://127.0.0.1:8099`. New empty data folder; `multispectral_4band.tif` and `scene_c_utm.tif` uploaded with `curl`. The pane drew frames only for screenshots, so for measurements `requestAnimationFrame` was replaced by a 16 ms timer in the page.

### 1. Hanging basemap

`-basemap=http://127.0.0.1:8098/{z}/{x}/{y}.png`, a local server that accepts connections and never answers. In the modal of `multispectral_4band.tif`, "Zoom in" was clicked about 1.1 s after opening. Old code: a build of `ab7df23` from a `git worktree` in the scratchpad, removed afterwards.

| | Image tiles of the new zoom | Basemap message |
| --- | --- | --- |
| Before (`ab7df23`) | none requested in 117 s after the zoom | none |
| After (`d9e9075`) | 4 tiles, loaded 203 to 218 ms after the zoom | 10.7 s after opening |

The log of the hanging server shows that the browser closed the stopped requests, for example `closed 14:40:02 GET /14/13698/7510.png after 10.0 s`.

### 2. `Loading…`

`/map` held back by a `fetch` wrapper. The modal showed the name and all details, `Loading…` in the place of the picture, and no map element. Seen in a screenshot.

### 3. The code of the map cannot be loaded

Server running with a copy of `web/dist` without `MapView-*.js` (the request answered 404). Seen: `The map could not be loaded.` and the plain picture (480 x 480, loaded). Closing the modal showed the list; `scene_c_utm.tif` then opened in the modal with its picture and the same message.

### 4. A tile message disappears

- Basemap: a local server that answered 404, then a grey tile. The basemap message showed; after the server was changed and "−" clicked, it was gone.
- Image: the app server was stopped, then "+" clicked twice: `Some parts of the image could not be loaded.` After a restart, zooming out to tiles that were already loaded kept the message (nothing new loaded). Zooming in to zoom 15 loaded new tiles (status 200), and the message was gone.

All servers and the browser tab are closed.

## Self-review

- Read `ol/ImageTile.js`, `Tile.js`, `TileQueue.js`, `source/UrlTile.js` and `Image.js` (10.11.0). A late event after the limit sends no second source event and does not change the queue count.
- `tileLoadFunction` of `XYZ` is marked deprecated in OpenLayers 10.11 (it points to the `ImageTile` source). The brief asked for it, and it works.

## Open points

1. The 10 seconds start when OpenLayers asks for the tile, not when the browser sends it. With an HTTP/1.1 basemap the browser sends only 6 requests at a time to one host, so a very slow (but working) server could lose tiles that still waited. OpenStreetMap uses HTTP/2, not measured here.
2. A failed basemap tile is not asked again while OpenLayers keeps it in its cache (the same as any failed tile).
3. The check with a Sentinel-1 file of the owner is still open.
