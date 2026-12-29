# Layers and Images Sidebar Implementation Plan

Date: 28 December 2026

> **For agentic workers:** This project uses the skill [build-plan](../../.claude/skills/build-plan/SKILL.md) to implement this plan task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The viewer covers the whole screen and has a sidebar, where the user stacks, hides and orders images as layers, and uploads, downloads and deletes images.

**Architecture:** The server also makes tiles for images without a position, with the rules of QGIS. In the browser, one hook owns the list of images and the upload, so an upload survives the viewer. A reducer owns the layers. The map only draws the layers that it is given.

**Tech Stack:** Go, GDAL 3.13.4, React 19, TypeScript, Vitest, OpenLayers 10.11, `@dnd-kit/core` and `@dnd-kit/sortable`.

**Spec:** [Layers and images sidebar](GEO-1-layers-sidebar-design.md)

## Global Constraints

- New packages: only `@dnd-kit/core` `^6.3.1`, `@dnd-kit/sortable` `^10.0.0` and `@dnd-kit/utilities` (for its CSS helper). `ol` stays at `^10.11.0`.
- Only `internal/gdal` builds and runs GDAL commands. Paths are given as arguments, never through a shell.
- The commands for images that have a position now do not change. Their parts of `commands.golden` stay the same, byte for byte.
- The code of OpenLayers is not in the first file of the page.
- Everything works over plain HTTP from another computer, except the "Save as" window. Only relative addresses for our own server.
- Existing texts do not change. New texts are exact, as in this plan.
- Import rules: `web/.oxlintrc.json`. New folder `image/sidebar`: it may use `shared`, but not `list`, `image/picture`, `image/map` or files directly in `image`. `image/map` and `image/picture` may not use `image/sidebar`.
- Automated tests make no request to openstreetmap.org.
- `data/`, `.env` and port 8080 belong to the owner.

## Review Focus

1. **Escape while a menu, the properties or a keyboard drag is open:** only that one closes or stops. The viewer stays open. (Tasks 5, 7 and 8)
2. **The viewer closes, or another image is opened, while an upload runs:** the upload continues, the image is in the list, and nothing is added to the other viewer. (Task 7)
3. **A layer is removed or deleted while its position is still loading:** the late answer does not bring it back. (Task 5)
4. **A "Save as" that fails over a file that the user already had:** if the file is not available, no window opens and the old file is unchanged. A failure after the window loses the old file: a known limit that the owner accepted on 29 December. (Task 3)
5. **The user drops something that is not a file, such as selected text, or drops a file outside the button:** text does nothing, and the browser never leaves the page to open the file. (Task 6)

## File Structure

| Path | Responsibility |
| --- | --- |
| `internal/gdal/translate.go` (change) | Options to set the CRS and the corners |
| `internal/raster/place.go` (change) | The QGIS rules, and the version of `map.json` |
| `internal/service/service.go`, `internal/api/api.go`, `internal/api/tiles.go` (change) | `reason` for placed images, and the download |
| `web/src/shared/useImages.ts` (new) | The list of images, the size limit, one upload, delete |
| `web/src/shared/uploadRules.ts`, `UploadProgress.tsx` (new, moved from `UploadForm.tsx`) | Checks and progress for both upload buttons |
| `web/src/shared/saveImage.ts` (new) | "Save as", or a normal download |
| `web/src/image/map/mapSetup.ts`, `MapView.tsx` (change) | A map with many image layers |
| `web/src/image/sidebar/layers.ts` (new) | The layers: reducer and hook. No map |
| `web/src/image/sidebar/LayersTab.tsx`, `LayerMenu.tsx`, `PropertiesDialog.tsx` (new) | Rows, right-click menu, properties |
| `web/src/image/sidebar/ImagesTab.tsx`, `Sidebar.tsx` (new) | Images, upload button, tabs, collapse |
| `web/src/image/ImageView.tsx`, `ImageDialog.tsx`, `ImagePage.tsx`, `web/src/list/ListPage.tsx`, `UploadForm.tsx` (change) | Put it together |

---

### Task 1: Place images as QGIS does

**Files:**
- Modify: `internal/gdal/translate.go`, `internal/raster/place.go`, `internal/domain/image.go` (comments)
- Test: `internal/gdal/translate_test.go`, `internal/raster/place_test.go`, `internal/raster/tile_test.go`, `internal/raster/testdata/commands.golden`

**Interfaces:**
- Produces: `gdal.TranslateOptions` gets `AssignCRS CRS` (`-a_srs`) and `Corners *[4]float64` (`-a_ullr`: west, north, east, south). `domain.Placement` with `Placed: true` can now have a `Reason`: `no_crs`, `local_crs` or `no_position`. `map.json` gets `"version": 2`.

The rules, for `Info.Reason` before the warp:

| Reason | Position in the file | `-a_srs` | `-a_ullr` | `Source` |
| --- | --- | --- | --- | --- |
| `no_crs`, `local_crs` | geotransform | EPSG:3857 | none | `geotransform` |
| `no_crs`, `local_crs` | only control points | EPSG:3857 | none | `control_points`, so `-tps` |
| `no_crs`, `local_crs` | none | EPSG:3857 | `0 0 WIDTH -HEIGHT` | `geotransform` |
| `no_position` | none | none, the file's own CRS | `0 0 WIDTH -HEIGHT` | `geotransform` |

- [x] **Step 1: Write the failing test for the two options**

In `translate_test.go`, in the style of the other cases: `AssignCRS: gdal.WebMercator, Corners: &[4]float64{0, 0, 400, -400}` adds `-a_srs EPSG:3857 -a_ullr 0 0 400 -400`. Without them, nothing is added.

- [x] **Step 2: Write the failing tests for the position**

`TestPrepareMapUnreferenced`. The numbers come from QGIS 3.44.17 in a project in EPSG:3857. Allow 1 metre, and for the row in degrees 0.0001. Each result has `Placed: true`, the reason and the source of the table, and passes `checkLevels` (change that helper: it now compares `base.vrt` with `level-0.vrt`, not with the original).

| File | Reason | Extent (west, south, east, north) |
| --- | --- | --- |
| `scene_a_no_crs.tif` | `no_crs` | 0, -400, 400, 0 |
| `scene_c_utm.tif` with `-a_srs none` | `no_crs` | 290110, 1632900, 292110, 1634900 |
| `scene_b_nodata.tif` with `-a_srs none` | `no_crs` | 120.95, 14.81, 120.99, 14.85. `MaxZoom` 32 |
| `scene_c_utm.tif` with `LOCAL_CS["site",UNIT["metre",1]]` | `local_crs`, CRS `site` | 290110, 1632900, 292110, 1634900 |
| `scene_a_no_crs.tif` with `EPSG:32651` | `no_position` | 13192612.68, -401.61, 13193011.61, 0 |
| `scene_a_no_crs.tif`, control points at 1000/5000, 2000/5000, 1000/4000, 2000/4000, no CRS | `no_crs`, `control_points` | 1000, 4000, 2000, 5000 |
| `scene_a_no_crs.tif` with `-a_gt 1000 4 1 5000 1 -4`, no CRS | `no_crs` | 1000, 3400.29, 2999.71, 5400 |

Also:
- An image without a CRS, wider than 2048 pixels, and one with a colour table: placed, and `checkLevels` passes.
- In `TestPrepareMapNotPlaced`, move the first four rows to the new test. Add `scene_a_no_crs.tif` with `EPSG:4326` and no position: not placed, reason **`no_position`**. A file that cannot be placed under these rules keeps its first reason, because "Crosses the 180° line" would confuse the user.

- [x] **Step 3: Write the failing tests for old folders**

- `map.json` with `{"placed":false,"reason":"no_crs"}` and no version: `PrepareMap` prepares the image again, returns it as placed, and the folder has the new files. The same for `local_crs` and `no_position`.
- With `"version":2` and `"placed":false`, and for the reasons `not_convertible`, `outside_map` and `crosses_180` without a version: only `map.json` is read (use the time limit of `TestMapFileFormat`).
- `TestMapFileFormat` stays as it is: an old placed image stays valid.
- If the second preparation fails, the old folder is still there.
- `TestMapFileKeys`: add `version`.

- [x] **Step 4: Write the failing tile test**

In `tile_test.go`: a tile of `scene_a_no_crs.tif` has the colour of the preview at the same place (`checkSameColour`). A tile at zoom 32 of the image in degrees is not completely transparent.

- [x] **Step 5: Run the tests and see them fail**

Run: `go test ./internal/gdal/ ./internal/raster/`
Expected: FAIL, `AssignCRS` is not defined

- [x] **Step 6: Implement**

- For the four rows of the table, write a VRT of the original with the new options in the temporary folder. `WarpVRT` reads this VRT. Remove it afterwards.
- `writeVRTs` and `writeBase` use the same options on the level files, the `expanded-K.vrt` files and `position.vrt`. All of them must agree.
- When an old folder is replaced, remove it only after the new one is complete, just before the rename. It has only `map.json`.

- [x] **Step 7: Run the tests, then update the golden file**

Run: `go test ./internal/raster -run TestCommands`
Expected: FAIL only in `no CRS: PrepareMap`. Read the difference. Then run it with `-update`, and check with `git diff` that no other section changed.

Run: `go test ./...`, `go vet ./...`, `gofmt -l cmd internal`
Expected: `internal/api` fails only in `TestMap/not_placed` (Task 2 changes it). All others pass, no output from the last two.

- [x] **Step 8: Commit**

```bash
git add internal
git commit -m "feat: place images without a position as QGIS does"
```

### Task 2: The API for layers and downloads

**Files:**
- Modify: `internal/service/service.go`, `internal/api/api.go`, `internal/api/tiles.go`
- Test: `internal/api/api_test.go`, `internal/api/tiles_test.go`

**Interfaces:**
- Produces:
  - `GET /api/images/{id}/map` for a placed image: `crs` is `null` when there is none, and `reason` is present only for `no_crs`, `local_crs` and `no_position`.
  - `GET /api/images/{id}/file` → 200 with the original, 404 `Image not found.`
  - `func (s *Service) Original(img domain.Image) (*os.File, error)`

- [x] **Step 1: Write the failing tests**

- `TestMap/without a CRS`: `scene_a_no_crs.tif` gives `placed` true, `reason` `no_crs`, `crs` null, and `tiles`. The keys of a normal image are the same as now, without `reason`.
- `TestMap/not placed`: use a file that crosses 180° (`-a_srs EPSG:4326 -a_ullr 179 -10 181 -12`, made with `gdaltest`).
- `TestDownload`:
  - The body has the same bytes as the uploaded file. `Content-Type` is `image/tiff`.
  - `Content-Disposition`, read with `mime.ParseMediaType`, is `attachment` with the original name. Test `scene.tif`, `Ảnh vệ tinh.tif` and `a"b;c.tif`.
  - `Range: bytes=0-3` gives 206 and four bytes.
  - An unknown and a hidden image give 404 `Image not found.`

- [x] **Step 2: Run them and see them fail**

Run: `go test ./internal/api/ -run "TestMap|TestDownload"`
Expected: FAIL

- [x] **Step 3: Implement**

Use `mime.FormatMediaType` for the header and `http.ServeContent` for the body, as `picture` does. Share the code with `picture`.

- [x] **Step 4: Run everything**

Run: `go test ./...`, `go vet ./...`, `gofmt -l cmd internal`
Expected: all pass, no output from the last two

- [x] **Step 5: Commit**

```bash
git add internal
git commit -m "feat: add the download and the reason of a placed image"
```

### Task 3: Images, upload and download outside the list page

**Files:**
- Create: `web/src/shared/useImages.ts`, `web/src/shared/uploadRules.ts`, `web/src/shared/UploadProgress.tsx`, `web/src/shared/saveImage.ts`
- Modify: `web/src/list/ListPage.tsx`, `web/src/list/UploadForm.tsx`, `web/src/shared/api.ts`
- Test: `web/src/shared/useImages.test.tsx`, `web/src/shared/saveImage.test.ts`, `web/src/list/ListPage.test.tsx`

**Interfaces:**
- Produces:

```ts
// api.ts
export type UnreferencedReason = 'no_crs' | 'local_crs' | 'no_position'
// Placed: `crs: string | null`, and new: `reason?: UnreferencedReason`

// uploadRules.ts
export function problemWith(file: File, maxBytes: number | null): string | null
export function fileSize(bytes: number): string
export function limitText(bytes: number): string

// useImages.ts
export interface Upload { file: File; sent: number } // sent: 0 to 1
export interface Images {
  images: ImageRecord[]                // newest first
  loaded: boolean
  loadFailed: boolean
  maxFileBytes: number | null
  upload: Upload | null                // null when none runs
  uploadMessage: string | null
  // Checks and sends. null: refused or failed, and uploadMessage says why.
  startUpload(file: File): Promise<ImageRecord | null>
  setUploadMessage(message: string | null): void
  removeFailed: boolean
  remove(image: ImageRecord): Promise<boolean> // asks first; true when it is gone
}
export function useImages(): Images

// saveImage.ts
export function saveImage(image: ImageRecord): Promise<'saved' | 'started' | 'cancelled' | 'failed'>
```

- [x] **Step 1: Write the failing tests for `useImages`**

- A second `startUpload` during an upload sends nothing, returns `null`, and `uploadMessage` is `Wait until the running upload is finished.`
- A wrong file returns `null` with the text of `problemWith`, and sends nothing.
- A good upload returns the record, and it is first in `images`.
- `remove`: "no" gives `false` and sends nothing. A 404 gives `true`. A 500 gives `false` and `removeFailed`.

- [x] **Step 2: Write the failing tests for `saveImage`**

`window.showSaveFilePicker` is stubbed with a fake handle that has `createWritable`, `getFile` and `remove`.

- With the picker: first a `HEAD` request. If it fails, or has no answer after 4 seconds: `failed`, and no window. Then the picker is called, with `suggestedName` = the original name. The body of `/api/images/{id}/file` goes to the writable as a stream. The result is `saved`.
- The picker throws an `AbortError`: `cancelled`, and no `GET` request.
- The request fails, or breaks in the middle: `failed`, and the writable is aborted, not closed. The file is removed only when `getFile()` says that its size is 0. **A file with content is never removed.**
- Without the picker: a click on a temporary link with `href="/api/images/{id}/file"` and the attribute `download`. The result is `started`.

- [x] **Step 3: Run them and see them fail**

Run in `web/`: `npm test`
Expected: FAIL, the new files are missing

- [x] **Step 4: Implement, and move the list page to the hook**

`ListPage` calls `useImages()`. `UploadForm` gets the needed parts of `Images` as props and keeps its own chosen file. TypeScript may not know `showSaveFilePicker`: declare only the used part in `saveImage.ts`.

- [x] **Step 5: Run everything**

Run in `web/`: `npm test`, `npm run lint`, `npm run build`
Expected: all pass. The tests in `ListPage.test.tsx` pass **without a change**: the list page behaves as before.

- [x] **Step 6: Commit**

```bash
git add web
git commit -m "refactor: share the images, the upload and the download"
```

### Task 4: A map with many layers

**Files:**
- Modify: `web/src/image/map/mapSetup.ts`, `web/src/image/map/MapView.tsx`, `web/src/image/ImageView.tsx`
- Test: `web/src/image/map/mapSetup.test.ts`, `web/src/image/map/MapView.test.tsx`, `web/src/image/ImageView.test.tsx`

**Interfaces:**
- Produces:

```ts
// mapSetup.ts
export interface MapLayer { id: string; placement: Placed; visible: boolean }
export interface LayerMap {
  map: Map
  setLayers(layers: MapLayer[]): void // the first one is on top
  sourceOf(id: string): XYZ | undefined
  addBasemap(config: Pick<Config, 'basemap_url' | 'basemap_attribution'>): ImageTileSource | null
  fitLayer(id: string): void          // also a hidden layer; 40 pixels around it
  fitTop(): void                      // the first visible layer; none: does nothing
  zoomBy(steps: number): void
}
export function createLayerMap(target: HTMLElement): LayerMap // replaces createImageMap

// MapView.tsx. A new `zoom` object zooms to that layer once.
export interface ZoomRequest { id: string }
interface Props { layers: MapLayer[]; zoom: ZoomRequest | null }
```

- [x] **Step 1: Write the failing tests for `mapSetup.ts`**

- `setLayers([a, b])`: `a` is above `b`, and both are above the basemap, also when the basemap is added later.
- A new order, or a changed `visible`: the source of each layer is the **same object** as before, so no tile loads again. A removed layer is gone from the map. A new one is added.
- The smallest resolution of the view is `78271.51696402048 / 2 ** (largest max_zoom of all layers)`, also hidden ones. When it changes, the centre and the zoom of the user stay. With no layer, the largest zoom is 19.
- `fitLayer` for a hidden layer shows its whole extent. `fitTop` ignores hidden layers. With no visible layer, the view does not move.
- The tests about tile addresses, controls, rotation and the basemap stay.

- [x] **Step 2: Write the failing tests for `MapView`**

- The first view fits the layer of `zoom`, once the frame has a size.
- A new `zoom` object for the same id zooms again. A change of `layers` alone never moves the view.
- `zoom` and its new layer arrive in the same render: the map zooms to it.
- "Fit" calls `fitTop()`. It is disabled when no layer is visible.
- `Some parts of the image could not be loaded.` shows while any visible layer has a failed tile. It goes when that layer loads a tile, is hidden or is removed.
- The tests of the basemap, StrictMode and clean-up stay.

- [x] **Step 3: Implement**

- Keep the OpenLayers layers by id. Use `setZIndex` and `setVisible` for order and visibility.
- The limits of a view are fixed when it is made. When they change, use `map.setView` with a new view that has the old centre and resolution.
- For now, `ImageView` gives one layer and one `zoom` to `MapView`, so that the app works after this task. It shows the badge when a placed answer has a `reason`. Change the tests of `ImageView` for this: an image without a CRS now shows the map **and** `No CRS detected`.

- [x] **Step 4: Run everything**

Run in `web/`: `npm test`, `npm run lint`, `npm run build`
Expected: all pass

- [x] **Step 5: Commit**

```bash
git add web
git commit -m "feat: let the map show several layers"
```

### Task 5: The tab Layers

**Files:**
- Create: `web/src/image/sidebar/layers.ts`, `LayersTab.tsx`, `LayerMenu.tsx`, `PropertiesDialog.tsx`, `web/src/shared/imageText.ts`
- Modify: `web/package.json`, `web/package-lock.json`, `web/.oxlintrc.json`, `web/src/image/ImageView.tsx`
- Test: `web/src/image/sidebar/layers.test.tsx`, `web/src/image/sidebar/LayersTab.test.tsx`

**Interfaces:**
- Consumes: `getPlacement`, `ImageRecord`, `Placement`
- Produces:

```ts
// layers.ts
export interface Layer {
  image: ImageRecord
  visible: boolean
  placement: Placement | 'loading' | 'failed' | 'not found'
}
export interface Layers {
  layers: Layer[]                       // top first
  add(image: ImageRecord): void         // on top; does nothing when it is a layer
  remove(id: string): void
  setVisible(id: string, visible: boolean): void
  move(id: string, overId: string): void // id takes the place of overId
}
export function useLayers(first: ImageRecord): Layers

// imageText.ts, moved from ImageView.tsx
export const BADGES: Record<NotPlacedReason, string>
export function bandText(image: ImageRecord): string

// LayersTab.tsx
interface Props { layers: Layers; onZoom(id: string): void }
```

- [x] **Step 1: Add the packages and the import rule**

Run in `web/`: `npm install @dnd-kit/core@^6.3.1 @dnd-kit/sortable@^10.0.0 @dnd-kit/utilities`

Add an override for `src/image/sidebar/**`, and block `sidebar` for `map` and `picture`.

- [x] **Step 2: Write the failing tests for `useLayers`**

- It starts with the first image, visible, `loading`, and asks for its position once.
- `add` puts a new image at index 0. A second `add` of the same image changes nothing and sends nothing, except for a `failed` layer: it asks again, at the same place.
- `move('c', 'a')` on `[a, b, c]` gives `[c, a, b]`. `move('a', 'c')` gives `[b, c, a]`.
- `remove` during `loading` aborts the request, and a late answer changes nothing. Except for the clicked image, whose request goes on for the header. If the image is added again, its layer gets the answer too.
- 404 gives `not found`, any other failure `failed`.
- Removing the component aborts all requests, and nothing is written to the console.

- [x] **Step 3: Write the failing tests for the tab**

- Rows are in the order of `layers`. Each has a drag handle `Move {name}`, a checkbox `Show {name}` and a button `Remove {name} from the layers`.
- A placed layer with a `reason` has a "?" with the badge text as its accessible name and tooltip.
- A layer that is not placed: its checkbox is off and disabled, and its row shows the badge text. `failed`: `The map position could not be loaded.` `not found`: `Image not found`. `loading`: `Loading…`
- Keyboard: focus on the handle, Space, arrow down, Space moves the row down. (jsdom has no layout: give the rows a stubbed `getBoundingClientRect`.) Escape during the drag puts it back, and the event is `defaultPrevented`.
- With no layers: `No layers. Add an image from the tab Images.`
- `contextmenu` on a row: the browser's menu is prevented, and a `menu` with exactly `Zoom to layer` and `Properties` opens, with the focus on the first. The arrow keys move. Escape is `defaultPrevented`, closes the menu and gives the focus back to the row. A press outside or a scroll closes it. It stays inside the window at the right and bottom edges.
- `Zoom to layer` calls `onZoom` with the id, also for a hidden layer. It is disabled for a layer that is not placed.
- `Properties` opens a `dialog` with the name as its label, and these terms: `Name`, `Uploaded`, `File size`, `Size`, `Bands`, `Data type`, `NoData`, `CRS`, `Pixel size`, `Position`. Without a value: `Not declared` for NoData, `No CRS`, `Not known` for the pixel size. `Position` has all notes that apply, or `From the file`.

The menu must also open with the keyboard: a row can have the focus, and the browser sends `contextmenu` for the menu key and Shift+F10. Then the menu is at the row, not at 0,0.

- [x] **Step 4: Implement**

Use a reducer for the layers and `arrayMove` of `@dnd-kit/sortable`. Sensors: `PointerSensor` and `KeyboardSensor` with `sortableKeyboardCoordinates`. Only the handle starts a drag, and it has `touch-action: none`. `PropertiesDialog` uses the browser's `<dialog>` with `showModal()`, as `ImageDialog` does. Its `close` and `cancel` events must not reach the viewer's dialog.

- [x] **Step 5: Run everything**

Run in `web/`: `npm test`, `npm run lint`, `npm run build`
Expected: all pass

- [x] **Step 6: Commit**

```bash
git add web
git commit -m "feat: add the tab for layers"
```

### Task 6: The tab Images and the sidebar

**Files:**
- Create: `web/src/image/sidebar/ImagesTab.tsx`, `web/src/image/sidebar/Sidebar.tsx`, `web/src/image/sidebar/useFileDrop.ts`
- Test: `web/src/image/sidebar/ImagesTab.test.tsx`, `web/src/image/sidebar/Sidebar.test.tsx`, `web/src/image/sidebar/useFileDrop.test.tsx`

**Interfaces:**
- Consumes: `Images`, `saveImage`, `UploadProgress`, `limitText`, `LayersTab`, `Layers`
- Produces:

```ts
// ImagesTab.tsx
interface Props {
  images: Images
  onOpen(image: ImageRecord): void   // add as a layer, or zoom to it
  onFiles(files: File[]): void       // from the upload button
  onRemoved(image: ImageRecord): void
}
// Sidebar.tsx. It holds only if it is collapsed. The chosen tab is a prop:
// ImageView holds it, because a dropped file must show the tab Images.
interface Props extends Omit<ImagesTabProps, 'images'> {
  tab: 'layers' | 'images'
  onTab(tab: 'layers' | 'images'): void
  images: Images
  layers: Layers
  onZoom(id: string): void
}
// useFileDrop.ts: handlers for the whole viewer
export function useFileDrop(onFiles: (files: File[]) => void): {
  dragging: boolean
  handlers: Pick<DOMAttributes<HTMLElement>, 'onDragEnter' | 'onDragOver' | 'onDragLeave' | 'onDrop'>
}
```

- [x] **Step 1: Write the failing tests**

`ImagesTab`:
- The button `Upload a GeoTIFF` opens the file chooser. Choosing a file calls `onFiles` at once. The same file can be chosen again after a failure. The button is disabled during an upload. The limit is shown.
- During an upload: `UploadProgress` with the file name. `uploadMessage` is shown as an alert.
- One row for each image, newest first: thumbnail, name, `Download {name}`, `Delete {name}`. A click on the thumbnail or name calls `onOpen`.
- `Download`: while it saves, the button is disabled and says `Saving…`. For `failed`: `{name} could not be downloaded. Please try again.` For `cancelled`: no message.
- `Delete`: calls `onRemoved` only when `remove` gave `true`. `removeFailed` shows the present text.
- The texts for an empty list and a list that could not be loaded are those of the list page.

`Sidebar`: it shows the given tab. The tabs are a `tablist`; a click and the arrow keys call `onTab`. `Hide the sidebar` and `Show the sidebar` collapse and open it. The chosen tab stays.

`useFileDrop`:
- A dropped file calls `onFiles` with all files, and the event is `defaultPrevented` on `dragover` and `drop`.
- Selected text (no `Files` in `types`): nothing happens and `dragging` stays false.
- `dragging` stays true when the pointer moves over a child element, and ends after `drop` and after leaving the viewer.

- [x] **Step 2: Run them and see them fail**

Run in `web/`: `npm test`
Expected: FAIL, the new files are missing

- [x] **Step 3: Implement**

The sidebar is 20rem wide next to the map. Below 40rem of window width, it lies over the map. Long names wrap or are cut, with the full name as a tooltip.

- [x] **Step 4: Run everything**

Run in `web/`: `npm test`, `npm run lint`, `npm run build`
Expected: all pass

- [x] **Step 5: Commit**

```bash
git add web
git commit -m "feat: add the tab for images and the sidebar"
```

### Task 7: Put the viewer together

**Files:**
- Modify: `web/src/image/ImageView.tsx`, `ImageDialog.tsx`, `ImagePage.tsx`, `web/src/list/ListPage.tsx`, `web/src/styles.css`
- Test: `web/src/image/ImageView.test.tsx`, `ImagePage.test.tsx`, `web/src/list/ListPage.test.tsx`

**Interfaces:**
- Consumes: everything of Tasks 3 to 6
- Produces: `ImageView({ image, images, children })`, `ImageDialog({ image, images, onClose })` with `images: Images`. `ImagePage` calls `useImages()` itself. `ImageView` holds the chosen tab of the sidebar; it starts on `layers`.

- [x] **Step 1: Write the failing tests**

What the area next to the sidebar shows, first match wins:

| State | Shows |
| --- | --- |
| The code of the map cannot be loaded | The plain picture of the clicked image, `The map could not be loaded.` |
| At least one layer is placed, or the clicked image is no longer a layer | The map |
| The map is shown, and the clicked image had a position answer, was added again and is `loading` | The map stays, so that the view is kept |
| The clicked image is `loading` | `Loading…` |
| It is `not found` | `Image not found` |
| It is `failed` | The plain picture, `The map position could not be loaded.` |
| It is not placed | The plain picture |

- The header always shows the clicked image, its badge and notes, also after other layers are added, and after it is removed or deleted.
- `onOpen`: adds a layer on top and zooms to it when its position is here. For an image that is a layer already, it only zooms. A layer whose position could not be loaded asks again.
- One dropped or chosen file: it is uploaded, becomes the top layer, and the map zooms to it. The tab Images opens, so that the progress is seen.
- Two files: nothing is sent, and `Drop one file at a time.` is shown in the tab Images. During an upload: `Wait until the running upload is finished.`
- Close the modal during an upload: the upload continues, and the image is in the list. Open another image before it ends: the new image is in the tab Images, but it is **not** a layer.
- An upload that was started with the form of the list page never becomes a layer.
- Delete in the tab: the layer is gone too, and the card is gone from the list behind the modal.
- While a file is dragged over the viewer: `Drop the file to upload it`.
- The modal has the size of the whole screen. A click at its edge does not close it: remove the test and the code for "next to it". "Close" and Escape still close it.
- Escape in `Properties` closes only `Properties`.

- [x] **Step 2: Run them and see them fail**

Run in `web/`: `npm test`
Expected: FAIL

- [x] **Step 3: Implement**

`ImageView` has the key `image.id`, as now, so that each opened image starts with one layer. Give `MapView` stable `layers` and `zoom` objects (`useMemo`, state): a new `zoom` object moves the map. Check that the viewer is still mounted before it adds an uploaded image.

- [x] **Step 4: Run everything**

Run in `web/`: `npm test`, `npm run lint`, `npm run build`
Expected: all pass. OpenLayers and `@dnd-kit` are not in the first file of the page.

- [x] **Step 5: Commit**

```bash
git add web
git commit -m "feat: show the viewer with layers on the whole screen"
```

### Task 8: Documents and check in the browser

**Files:**
- Modify: `REQUIREMENTS.md`, `README.md`

- [x] **Step 1: Update `REQUIREMENTS.md`**

- Section 2: a new table "Decided on 28 December 2026 (layers)" with the decisions of the spec and `@dnd-kit`. Correct the decisions "Where the whole image opens" and "Images that cannot be placed".
- Section 3: layers and download are in the scope. "A list or map of all images" becomes "A map of all images at once".
- Section 4: correct stories 3, 5 and 6. New story 7 (layers) and story 8 (images in the viewer), with unticked boxes from the spec, "Finished when".
- Section 6: the GDAL commands of Task 1, the two API changes. Section 9: the new places of the two files without a CRS.

- [x] **Step 2: Update `README.md`**

The features, the sidebar, the rule for images without a CRS (with a clear note that the place is not real), the known limits of the spec, the folder `image/sidebar` in "Web folders", and "Not included".

- [x] **Step 3: Check in a real browser**

Use a temporary `DATA_DIR` and `ADDR=127.0.0.1:8099`. Upload the six files of `testdata`. Check and take a screenshot of each point:

1. `scene_c_utm.tif` over `multispectral_4band.tif`: the order on the map follows a drag with the mouse and with the keyboard. In the network list, no tile loads again.
2. `scene_a_no_crs.tif`: "?", the badge, and the corners 0,0 and 400,-400, read in the console.
3. The menu: both options, also at the bottom edge of the window. Escape in the menu, in `Properties` and during a keyboard drag does not close the viewer.
4. Drop a real file on the map and on the button. Drop two files. Drop a file on the header: the browser does not leave the page.
5. Start an upload with a slow network, close the viewer: the image comes into the list.
6. Download in Chrome or Edge: the window asks for the place, and the SHA-256 of the file is that of the original. Cancel it: no message.
7. `/images/{id}` after a reload. Collapse the sidebar: the map fills the space without a stretched picture.
8. A window of 375 pixels width.
9. No errors in the console.

The "Save as" window belongs to the browser, so an agent may not be able to use it. If so, ask the owner to do point 6.

- [x] **Step 4: Check an old image**

In the temporary folder, change the `map.json` of `scene_a_no_crs.tif` to `{"placed":false,"reason":"no_crs"}` and restart. The image opens on the map. Ask the owner before you use the real `data` folder.

- [x] **Step 5: Tick the boxes that are true, and commit**

```bash
git add REQUIREMENTS.md README.md
git commit -m "docs: describe the layers and the sidebar"
```
