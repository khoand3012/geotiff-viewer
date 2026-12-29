# Image on the World Map Implementation Plan

Date: 28 December 2026

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** An opened image is shown on a world map at its true place. An image without a position shows a badge and the plain picture, and no map is loaded.

**Architecture:** `ImageView` asks the server for the position. For a placed image it loads `MapView` (OpenLayers) as separate code. For the others it shows the present `PictureViewer`. The address of the basemap is a setting of the server.

**Tech Stack:** Go, React 19, TypeScript, Vite, Vitest, OpenLayers (`ol` 10.11).

**Spec:** [Image on the world map](GEO-11-image-on-map-design.md). Needs all tasks of [Map tiles on request](GEO-11-map-tiles-plan.md).

## Global Constraints

- One new package: `ol` `^10.11.0`. No `proj4`, no `ol-mapbox-style`, no React wrapper for OpenLayers.
- The code of OpenLayers loads only when an image is placed. It is not in the first file of the page.
- For an image that is not placed: no request for map code, tiles, basemap or `/api/config`.
- The pages work over plain HTTP from another computer. Only relative addresses for our own server.
- Do not set a referrer policy. The attribution of the basemap is always visible.
- Texts are exact, as in the spec: the six badges, the two notes and the four failure messages.
- `PictureViewer` and the region address stay unchanged.
- Automated tests make no request to openstreetmap.org.

## Review Focus

1. **No internet:** the image is still at its place, with a clear message. (Task 2)
2. **The user opens a placed image, closes it, and opens one without a CRS:** the second shows no map and no old badge or note. (Task 3)
3. **The modal opens with an animation, so the map has no size at first:** the whole image is still fitted. (Task 2)
4. **The user presses Escape while the map loads:** no error in the console, and no request continues. (Task 3)
5. **A very small image (a few metres wide):** "Fit" does not zoom closer than `max_zoom`. (Task 2)

## File Structure

| Path | Responsibility |
| --- | --- |
| `cmd/server/main.go`, `internal/api/api.go` (change) | The two flags and `GET /api/config` |
| `web/src/api.ts` (change) | `getPlacement`, `getConfig` and their types |
| `web/src/mapSetup.ts` (new) | Makes the OpenLayers map, layers and tile grid. No React |
| `web/src/MapView.tsx` (new) | The map in the page: buttons and messages |
| `web/src/ImageView.tsx` (change) | Chooses map or plain picture. Badge and notes |
| `web/src/LoadBoundary.tsx` (change) | Can show something else than its message |
| `web/src/styles.css` (change) | The map, the badge |

---

### Task 1: The basemap setting

**Files:**
- Modify: `internal/api/api.go`, `cmd/server/main.go`
- Test: `internal/api/api_test.go`

**Interfaces:**
- Produces: `GET /api/config` → 200 `{"basemap_url": "...", "basemap_attribution": "..."}`; `api.Config{MaxFileBytes int64; BasemapURL, BasemapAttribution string}` and `api.New(svc *service.Service, cfg Config) http.Handler` (the service layer removed the old `api.Config`; the basemap is a setting of the page, so it does not go through the service); flags `-basemap` and `-basemap-attribution` with the defaults of the spec, "Settings"

- [x] **Step 1: Write the failing test**

`TestConfig`: a handler with `BasemapURL: "https://tiles.test/{z}/{x}/{y}.png"` and `BasemapAttribution: "© Test"` returns exactly these two values. A handler without them returns two empty strings.

- [x] **Step 2: Run it and see it fail**

Run: `go test ./internal/api/ -run TestConfig`
Expected: FAIL, `Config` is not defined

- [x] **Step 3: Implement the address and the flags**

- [x] **Step 4: Run the tests**

Run: `go test ./...` and `go vet ./...`
Expected: `ok`

- [x] **Step 5: Commit**

```bash
git add internal cmd
git commit -m "feat: add a setting for the basemap"
```

### Task 2: The map

**Files:**
- Create: `web/src/mapSetup.ts`, `web/src/MapView.tsx`
- Modify: `web/package.json`, `web/package-lock.json`, `web/src/api.ts`, `web/src/styles.css`
- Test: `web/src/mapSetup.test.ts`, `web/src/MapView.test.tsx`

**Interfaces:**
- Consumes: `GET /api/images/{id}/map`, `GET /api/config`
- Produces:

```ts
// api.ts
export type NotPlacedReason =
  | 'no_crs' | 'no_position' | 'local_crs' | 'not_convertible' | 'outside_map' | 'crosses_180'
export interface Placed {
  placed: true
  crs: string
  source: 'geotransform' | 'control_points'
  approximate: boolean
  extent: [number, number, number, number] // west, south, east, north, EPSG:3857
  min_zoom: number
  max_zoom: number
  tiles: string // address with {z}, {x} and {y}
}
export type Placement = Placed | { placed: false; reason: NotPlacedReason }
export interface Config { basemap_url: string; basemap_attribution: string }
export function getPlacement(id: string, signal: AbortSignal): Promise<Placement>
export function getConfig(signal: AbortSignal): Promise<Config>

// mapSetup.ts
export function imageTileGrid(placement: Placed): TileGrid
export interface ImageMap {
  map: Map                // of ol
  imageSource: XYZ
  addBasemap(config: Config): XYZ | null // null for an empty address
  fit(): void             // the whole image, with 40 pixels around it
  zoomBy(steps: number): void
}
export function createImageMap(target: HTMLElement, placement: Placed): ImageMap

// MapView.tsx
export default function MapView({ placement }: { placement: Placed })
```

- [x] **Step 1: Add the package**

Run in `web/`: `npm install ol@^10.11.0`

- [x] **Step 2: Write the failing tests for `mapSetup.ts`**

OpenLayers runs in jsdom when `ResizeObserver` is a class with `observe`, `unobserve` and `disconnect`. This was tested. Nothing is drawn there, so test the objects. `placement` is the example of the spec: extent `[13467426.9, 1663470.9, 13472436.1, 1668511.3]`, zooms 12 to 15.

```ts
const grid = imageTileGrid(placement)
expect(grid.getOrigin(12)).toEqual([-20037508.342789244, 20037508.342789244])
expect(grid.getTileSize(12)).toBe(512)
expect(grid.getMinZoom()).toBe(12)
expect(grid.getMaxZoom()).toBe(15)
expect(grid.getResolution(13)).toBeCloseTo(9.554628535647032, 9)
// The tile in the middle of the image, in the numbering of the server.
expect(grid.getTileCoordForCoordAndZ([13469931.5, 1665991.1], 13)).toEqual([13, 6849, 3755])
```

- The address that `imageSource` makes for `[13, 6849, 3755]` is `/api/images/abc/tiles/13/6849/3755?v=1`. For a tile outside the extent there is none.
- The view: its projection is EPSG:3857, its smallest resolution is `78271.51696402048 / 2 ** 15`, and it cannot rotate.
- `fit()` on a map of 1000 × 500 pixels: the whole extent is visible. For an extent of 2 × 2 metres, the resolution is not smaller than the smallest one.
- `addBasemap`: the layer is below the image, has the attribution, 256-pixel tiles and a largest zoom of 19. An empty address returns `null` and adds nothing.

- [x] **Step 3: Implement `mapSetup.ts`**

- Make the grid with `new TileGrid({ origin, extent, minZoom, resolutions, tileSize: 512 })`. **Do not use `createXYZ({ extent })`:** it moves the origin to the image. `resolutions` has one entry for each zoom from 0 to `max_zoom`.
- The image source has `wrapX: false`. The basemap repeats around the world.
- Set limits of the view with `minResolution` and `maxResolution`, not with zoom numbers: OpenLayers counts zooms for 256-pixel tiles, so its numbers are one higher than ours.
- Controls: only the attribution, not collapsible. Interactions: the defaults, without rotation.

- [x] **Step 4: Write the failing tests for `MapView`**

Mock `./mapSetup.ts` with a wrapper around the real module, so that the test can reach the sources. Stub `fetch` for `/api/config`.

- The buttons are named `Zoom in`, `Zoom out` and `Fit`, and call `zoomBy(1)`, `zoomBy(-1)` and `fit()`.
- The first fit happens at the first `change:size` with a width and a height, not before. A later change of size does not move the user's view.
- `tileloaderror` of the basemap source shows `The basemap could not be loaded.` The next `tileloadend` removes it. The same for the image source with `Some parts of the image could not be loaded.`
- `/api/config` fails: the basemap message, and the image layer is there.
- `basemap_url` is empty: no message and no basemap.
- Removing the component aborts the request for the settings and disposes the map.

- [x] **Step 5: Implement `MapView.tsx`**

Import `ol/ol.css` here, so that it loads with the map code. Use the classes `picture` and `zoom` for the frame and the buttons, and one shared class for the messages (`sharp-failed` has the right look: give it a general name). The attribution must be readable on the dark page and must not be under a message. Clean up in the effect: `map.setTarget(undefined)` and `map.dispose()`. It must work in StrictMode, which runs the effect twice.

- [x] **Step 6: Run the tests, the code check and the build**

Run in `web/`: `npm test`, `npm run lint`, `npm run build`
Expected: all pass

- [x] **Step 7: Commit**

```bash
git add web
git commit -m "feat: add a map view for one image"
```

### Task 3: Map or plain picture

**Files:**
- Modify: `web/src/ImageView.tsx`, `web/src/LoadBoundary.tsx`, `web/src/styles.css`
- Test: `web/src/ImageView.test.tsx` (new), `web/src/ImagePage.test.tsx`, `web/src/ListPage.test.tsx`

**Interfaces:**
- Consumes: `getPlacement`, `Placement`, `MapView`, `PictureViewer`, `LoadBoundary`

- [x] **Step 1: Write the failing tests**

`ImageView.test.tsx`, with `./MapView.tsx` mocked by a simple element:

- Before the answer: the details and `Loading…`. No picture and no badge.
- Placed: the map, no plain picture, no badge. The CRS in the details is the `crs` of the answer, also when the `crs` of the record is `null`.
- `source: 'control_points'`: the note `Position from control points`. `approximate: true`: the note `Approximate position`. Both can be there together.
- Each of the six reasons: its badge text from the spec, the plain picture, no map. For `no_crs`, `Band order assumed` can be there too.
- `no_crs`: `fetch` was called only for `/map`, never for `/api/config`, and the module of `MapView` was not loaded.
- `/map` fails with 500 or without a connection: the plain picture, `The map position could not be loaded.`, no badge.
- The module of `MapView` fails to load: the plain picture and `The map could not be loaded.` The list behind the modal is still there.
- The image changes from a placed one to one with `no_crs`: the map and its notes are gone, and the badge is there. A late answer for the first image changes nothing.
- Removing the component aborts the request, and nothing is written to the console.

Change the tests that count the requests of the image page and the modal: `/api/images/{id}/map` is now one of them. The default answer in those tests is `{"placed":false,"reason":"no_crs"}`, so that the tests of the plain picture stay the same.

- [x] **Step 2: Run the tests and see them fail**

Run in `web/`: `npm test`
Expected: FAIL, no badge `No CRS detected`

- [x] **Step 3: Implement**

`const MapView = lazy(() => import('./MapView.tsx'))`, inside `Suspense` with the same `Loading…`, and inside its own `LoadBoundary`. `LoadBoundary` gets an optional `fallback?: ReactNode`; without it, it shows its present message. Give the part that asks for the position the key `image.id`, so that no old answer stays. The badge uses the look of `.note`.

- [x] **Step 4: Run everything**

Run in `web/`: `npm test`, `npm run lint`, `npm run build`
Expected: all pass. The build shows a separate file for the map code. The size of the first file changes by less than 3 kB (gzip); compare it with the build before this task.

- [x] **Step 5: Commit**

```bash
git add web
git commit -m "feat: show an image on the world map"
```

### Task 4: Documents and check in the browser

**Files:**
- Modify: `REQUIREMENTS.md`, `README.md`

- [x] **Step 1: Update `REQUIREMENTS.md`**

- Section 2: replace the assumption "No basemap" with the decisions of both specs. Correct "No tiles" in "Zoom method", and "No map library".
- Section 3: add the map to the scope.
- Section 4, story 3: the CRS line now says "No CRS detected", with no map. New story 6, with unticked boxes: *As a user, I want to see an image at its true place on a world map, so that I know where it was taken.* Its criteria are the lines of the spec, "Finished when" and "When something fails".
- Section 9: the expected results of the six test files on the map.

- [x] **Step 2: Update `README.md`**

The map, the two flags, a **privacy warning** (an opened image tells the basemap provider its location; `-basemap ""` stops this), the internet connection, and the known limits of both specs. Remove "map view" from the list "Not included".

- [x] **Step 3: Check in a real browser**

Use a temporary data folder and `-addr 127.0.0.1:8099`. Upload the six files of `testdata`. In the modal and at `/images/{id}`, check and take a screenshot of each point:

1. The files of the spec, "Finished when": place on the map, and badge.
2. The network list for `scene_a_no_crs.tif`: no map code, no tile, no openstreetmap.org.
3. Position with numbers, not by eye: in the console, compare the corners of `scene_c_utm.tif` on the map with `gdaltransform`. At most one image pixel (5 m) of difference.
4. Zoom to single pixels, "Fit", dragging, and going back to a place: the tiles come from the cache.
5. No thin lines between the tiles, at a zoom between two levels.
6. Start with `-basemap http://127.0.0.1:9/{z}/{x}/{y}.png`: the image and the message. Start with `-basemap ""`: the image and no message.
7. The page is clear in a window of 375 pixels width.

- [x] **Step 4: Check with the owner's files**

Ask the owner before you use the real `data` folder, because the first opening of an image writes a `map` folder there. Then open one Sentinel-1 file: `Position from control points`, on the coast of northern Vietnam (about 107.5° east, 20.5° north).

- [x] **Step 5: Tick the boxes that are true, and commit**

```bash
git add REQUIREMENTS.md README.md
git commit -m "docs: describe the image on the world map"
```
