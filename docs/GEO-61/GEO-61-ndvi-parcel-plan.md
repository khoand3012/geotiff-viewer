# NDVI of a Parcel Implementation Plan

> **For agentic workers:** built with the project skill [build-plan](../../.claude/skills/build-plan/SKILL.md), task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** a third tab, "NDVI", where the user draws parcels on the map and sees the NDVI of each one, for each image that was measured.

**Architecture:** OpenLayers draws the outline and gives it in EPSG:3857. The server turns it into pixels of the original image, cuts red and near infrared with GDAL, and calculates the numbers in Go. The page keeps the parcels and their results in its own state. Nothing is saved.

**Tech Stack:** Go, GDAL 3.13.4, React 19, OpenLayers 10.11, Tailwind, Vitest. No new package.

**Spec:** [NDVI of a parcel](GEO-61-ndvi-parcel-design.md)

Date: 30 December 2026. Status: **approved by the owner**.

## Tickets

All are under the epic GEO-61.

| Task | Ticket | Type | Title | Depends on |
| --- | --- | --- | --- | --- |
| 1 | GEO-62 | Task | Get 4-band Sentinel-2 images for NDVI | – |
| 2 | GEO-63 | Task | Calculate the NDVI of an outline on the server | – |
| 3 | GEO-64 | Task | Draw outlines on the map | – |
| 4 | GEO-65 | Story | Score the NDVI of a parcel in a new tab | 2, 3 |
| 5 | GEO-66 | Task | Check the NDVI tab and update the documents | 1–4 |

## Global Constraints

- Work on the branch `ndvi-parcel`, made from `main`. Do not touch the branch `postgresql` (GEO-56).
- No new package in Go or npm. No database change. Nothing about a parcel is saved.
- Only `internal/gdal` runs GDAL. Only `web/src/image/map` imports OpenLayers. The import rules of `web/.oxlintrc.json` stay.
- `internal/raster/testdata/commands.golden` does not change, and no display of today changes.
- Every command that opens the upload has `EMPTY_DIR`, and `-if GTiff` where the tool has that option. No text of the request goes into a command: only parsed numbers.
- Texts for the user are exactly those of the design.
- Class limits: below 0; 0 to below 0.2; 0.2 to below 0.5; 0.5 and above.
- At most 1,000 corners, and 4,000,000 pixels in the box around the parcel.
- Existing tests keep their assertions. Only a test that says "two tabs" may change, and the report names it.

## Review Focus

1. A pixel or a mask that is shifted by one, also past the west or north edge of the image (task 2).
2. An image with different NoData in red and near infrared, or with an alpha band (task 2).
3. Memory and time: one calculation at a time, and a cancelled request stops it (task 2).
4. The outline layer when an image layer has a filter, and with the vector basemap (task 3).
5. An old answer that arrives after new bands were chosen, or after the parcel or the layer was removed (task 4).
6. Escape while a drawing is active must not close the viewer, also when the focus is on the map or in a field (task 4).

## File Structure

| Path | Change |
| --- | --- |
| `internal/domain/ndvi.go` (new) | Outline, choice of bands, the numbers. No GDAL |
| `internal/gdal/transform.go`, `warp.go`, `translate.go` | `Inverse`, `Cutline`, and grey for each band |
| `internal/raster/ndvi.go` (new) | The GDAL steps |
| `internal/service/ndvi.go` (new), `service.go` | Checks, one calculation at a time |
| `internal/api/ndvi.go` (new), `api.go` | Both addresses and the errors |
| `web/src/image/map/mapSetup.ts`, `MapView.tsx` | Outlines and drawing |
| `web/src/shared/api.ts` | `getNdviBands`, `getNdvi` |
| `web/src/image/sidebar/parcels.ts` (new) | Parcels, results, requests |
| `web/src/image/sidebar/NdviTab.tsx` (new) | The tab |
| `web/src/image/sidebar/Sidebar.tsx`, `web/src/image/ImageView.tsx` | The third tab, and the connection to the map |

---

### Task 1 (GEO-62): Get 4-band Sentinel-2 images for NDVI

> **Ticket (Task).** Three areas of 20 x 20 km from the public Sentinel-2 archive, with the bands blue, green, red and near infrared.
> **Acceptance criteria:** see GEO-62.

Done by the session that leads the work. It changes no code.

- [x] **Step 1:** Cut the three areas of the design with GDAL and save each as a GeoTIFF with four named bands and NoData 0.
- [x] **Step 2:** Read the source a second time and compare every pixel of every band.
- [x] **Step 3:** Add the rows, links and the credit to the README of the folder. Write the report.

### Task 2 (GEO-63): Calculate the NDVI of an outline on the server

> **Ticket (Task).** The server says which bands of an image can be used for NDVI, and calculates the numbers of the pixels inside an outline.
> **Acceptance criteria**
> - `GET /api/images/{id}/ndvi` says if NDVI is available, or why not, the usable bands, the suggested red and near infrared band, and if the user must confirm them. It works for old uploads too.
> - `POST /api/images/{id}/ndvi` with the two bands and an outline answers with mean, min, max, standard deviation, the number of pixels, the number with data, and four class counts. It saves nothing.
> - Three outlines on the test image give the known numbers: inside, past the edge, and on an image in degrees.
> - A pixel without data in one of the two bands is not counted in the score.
> - Each wrong request has the status and message of the design. A parcel on another continent is "outside the image", not a server error.
> - A cancelled request stops the calculation. One calculation runs at a time.
> - The GDAL commands and the display of today do not change.

**Interfaces, produces:**

```go
// domain/ndvi.go
type Point struct{ X, Y float64 }
type Outline []Point // open: the last corner is not the first one again
const MostCorners, MostNDVIPixels = 1000, 4_000_000
var ErrOutline, ErrCrosses, ErrOutsideParcel, ErrNDVIBand, ErrNoNDVI error
type TooLargeError struct{ Hectares int } // the limit for this image
func (o Outline) Check() error // 3 to MostCorners corners, finite, in the world of EPSG:3857, an area, no crossing

const ReasonOneBand, ReasonNoNIR = "one_band", "no_nir" // and ReasonNoPosition, which is there
type NDVIChoice struct {
	Reason   string // empty: available
	Bands    []int  // that can be used, from 1
	Red, NIR int    // 0: the user must choose
	Confirm  bool
}
func ChooseNDVIBands(bands []Band) NDVIChoice

type NDVIResult struct {
	Mean, Min, Max, StdDev float64 // only when Valid > 0
	Pixels, Valid          int
	Classes                [4]int
}
func NDVI(red, nir, redMask, nirMask, inside []float64) NDVIResult

// gdal
TransformOptions.Inverse bool // from positions in To to pixels: -i
WarpOptions.Cutline string    // a GeoJSON file: outside it, the alpha band is 0
TranslateOptions.Gray         // now "gray" for each band in Bands, at least one

// raster/ndvi.go
func (r Renderer) NDVIChoice(ctx, src string) (domain.NDVIChoice, error)
func (r Renderer) NDVI(ctx, src string, red, nir int, o domain.Outline) (domain.NDVIResult, error)

// service/ndvi.go
func (s *Service) NDVIChoice(ctx, img) (domain.NDVIChoice, error)
func (s *Service) NDVI(ctx, img, red, nir int, o domain.Outline) (domain.NDVIResult, error)
```

**API answers:** `GET` gives `{"available","reason","bands","red","nir","confirm"}`; `reason`, `red` and `nir` can be null. `POST` gives `{"mean","min","max","stddev","pixels","valid","classes"}`; the first four are null when `valid` is 0.

**Rules for the bands,** in this order. Alpha bands and bands with a colour table are never usable. The label of a band is its name, or else its colour tag (GDAL can also write a near infrared tag, `NIR`), without case.

1. The file has one band: `one_band`.
2. Labels `red` and `nir` are there: both, no confirmation.
3. Fewer than 2 usable bands, or the usable bands are exactly red, green and blue: `no_nir`.
4. Some usable band has the label red, green or blue, or any name: marked. Red is filled in if it is known, NIR is 0, with confirmation.
5. Not marked: with 4 usable bands or more, 3 and 4; with fewer, 0 and 0. With confirmation.

After the bands: `no_position` when the file has no geotransform that places it (`Info.Source` is not `geotransform`), or when the geotransform has a rotation.

**The calculation:**

1. Corners to pixels with `Transform` and `Inverse`. `gdal.ErrNotConverted` is `ErrOutsideParcel`.
2. The window goes from the rounded-down smallest to the rounded-up largest corner, at least 1 × 1. It can go past the image. No common pixel with the image: `ErrOutsideParcel`. More than `MostNDVIPixels`: `TooLargeError`. Check the size with floats before the conversion to whole numbers, so that nothing overflows.
3. `Translate`: Float64, bands red, nir and their masks (the alpha band for a band when `alphaFor` says so), the window, `RemoveNoData`, `Gray`.
4. `Warp` with `Cutline`, the extent and size of the window, `Alpha`, `Nearest`. No other CRS. The GeoJSON has the member `crs` with `EPSG:3857`, and the ring is closed.
5. `readValues`, then `skipNoData` for both bands, then `domain.NDVI`.

The limit in hectares is `MostNDVIPixels` × the ground area of one pixel. Its side is `Placement.Resolution` × the cosine of the latitude of the image centre. Round to two digits. Files are in the temporary folder of the system, never in the data folder.

**Known numbers** for `testdata/multispectral_4band.tif`, bands 3 and 4 (population standard deviation):

| Outline, EPSG:3857 | Pixels | Valid | Mean |
| --- | --- | --- | --- |
| `13467837.006 1668050.045, 13469082.842 1667952.044, 13469203.217 1666507.865, 13467951.041 1666397.723` | 17,980 | 17,711 | 0.5116765629 |
| `13467213.544 1668044.388, 13469082.842 1667952.044, 13469203.217 1666507.865, 13467124.982 1666390.236` | 28,424 | 23,976 | 0.5160823771 |
| The second outline, on the image made with `gdalwarp -t_srs EPSG:4326 -tr 0.0001 0.00013 -r near` | 18,352 | 15,491 | 0.5159682707 |

The first one also has: standard deviation 0.6148239386, min −0.994012, max 0.972077, classes 4668, 44, 4, 12995. The corners here are rounded to a millimetre. If a count differs because of that, stop and report it: do not change the expected number.

- [x] **Step 1: Failing tests of `domain`:** `Check` for 2 and 1,001 corners, NaN, a point outside the world, a line without an area, a bow tie, a shape that touches itself, a concave shape (good), and both directions (good). `ChooseNDVIBands` for every row of the design's band table, and for alpha, colour table, `NIR` as a colour tag, names such as `B04`, and grey plus alpha. `NDVI` for masks, NaN, infinite, negative, 0 + 0, each class limit exactly, none valid and none inside.
- [x] **Step 2: Implement, run:** `docker compose -f compose.test.yaml run --rm --build go go test -count=1 ./internal/domain`. PASS.
- [x] **Step 3: Failing tests of `gdal`:** the arguments of the three options, and that `Gray` with one band is unchanged. Implement, run: PASS.
- [x] **Step 4: Failing tests of `raster`:** the three known results; NoData in only one band; an alpha band; a window past each of the four edges; too large; outside; another continent; one smaller than a pixel (`Pixels` is 0); control points, no CRS and rotation give `no_position`; no file is left in the temporary folder.
- [x] **Step 5: Implement, run:** PASS. `commands.golden` has no change.
- [x] **Step 6: Failing tests of `service`:** a band that is not there is `ErrNoBand`; the same band twice or a band that is not usable is `ErrNDVIBand`; an image without NDVI is `ErrNoNDVI`; one calculation at a time, a second one waits and can be cancelled; places are given back after a failure. Add both methods to `Renderer` and to `fakeRenderer`. Implement, run: PASS.
- [x] **Step 7: Failing tests of `api`:** both answers; every status and message of the design; a body that is not JSON, too long (over 100 KB) or has text after the JSON is 400 `This parcel is not valid.`; a hidden image is 404; over a real HTTP connection, a client that goes away cancels the context of the calculation. The body is read to its end before the calculation, because Go notices a closed connection only then.
- [x] **Step 8: Implement. Run all Go checks. Commit:** `feat: the NDVI of an outline`

### Task 3 (GEO-64): Draw outlines on the map

> **Ticket (Task).** The map can draw a new outline with the mouse or a finger, and shows outlines with their numbers. Nothing is visible for the user yet.
> **Acceptance criteria**
> - A finished drawing gives its corners in EPSG:3857 and its area in square metres on the ground.
> - Outlines and numbers stay above all image layers and basemaps, also after a new order or another basemap.
> - The filter and opacity of an image layer do not change the outlines.
> - The double-click that finishes a drawing does not zoom the map. A double-click later zooms as before.
> - Ending a drawing early leaves nothing on the map.
> - The map can zoom to one outline, and says when it is ready.

**Interfaces, produces:**

```ts
// map/mapSetup.ts
export type Outline = [number, number][] // EPSG:3857, open
export interface Parcel { id: number; outline: Outline } // the id is the number on the map
export interface Drawn { outline: Outline; area: number } // square metres on the ground
// new in LayerMap
setParcels(parcels: Parcel[]): void
fitParcel(id: number): void // as fitLayer; an unknown id does nothing
startDrawing(onDrawn: (drawn: Drawn) => void): () => void // returns how to end it early

// map/MapView.tsx: new props, all optional, so that nothing changes without them
parcels?: Parcel[]
drawing?: boolean
onDrawn?(drawn: Drawn): void // the parent then sets drawing to false
parcelZoom?: { id: number } | null // a new object zooms once
onReady?(ready: boolean): void // true when the map is there, false when it goes
```

- [ ] **Step 1: Failing tests of `mapSetup.ts`:** the layer of the outlines has its own class name, which contains `ol-layer` and is not that of an image layer; its z-index is above any number of layers after `setLayers`; `setParcels` replaces features, and each has its number as text; `fitParcel` fits the outline with the padding of a layer; the area of a square of 1,000 m on the ground near Manila is right within 1%, and not that of EPSG:3857.
- [ ] **Step 2: Failing tests of the drawing,** with events or with the methods of `Draw` (`appendCoordinates`, `finishDrawing`): the result is open, with no corner twice in a row; the interaction is removed after the end and after an early end; an early end does not call `onDrawn` and leaves no sketch; starting twice leaves one interaction; the double-click zoom is off while drawing and on again after the event of the finishing double-click.
- [ ] **Step 3: Implement.** `Draw` with type `Polygon`, a `VectorSource` and a `VectorLayer`, `getArea` of `ol/sphere.js`. The line has a dark edge below a light line, so that it can be seen on every image. Run: PASS.
- [ ] **Step 4: Failing tests of `MapView`:** the props reach the map; `drawing` false or unmounting ends a drawing; `onReady(true)` once and `onReady(false)` at the end, also in StrictMode; without the props, everything is as before.
- [ ] **Step 5: Implement. Run all web checks. Commit:** `feat: draw outlines on the map`

### Task 4 (GEO-65): Score the NDVI of a parcel in a new tab

> **Ticket (Story).** As a user, I want to draw a parcel and see its NDVI, so that I know how green it is and how it changed.
> **Acceptance criteria**
> - The sidebar has a third tab, "NDVI", with the image, its two bands, "Draw a parcel" and the list of parcels. The arrow keys reach all three tabs.
> - A layer that cannot be measured is greyed out with its reason.
> - Bands named red and nir are used at once. Otherwise nothing is calculated before "Use these bands".
> - Each parcel shows its hectares, a zoom button, a remove button, and one result for each measured image. The newest is open.
> - A result has the average with its class, lowest, highest, spread, the share of pixels with data, and the share of each class. Below 80% with data, there is a warning.
> - New bands replace only the results of that image. An old answer never replaces a newer one.
> - A parcel that does not touch the image shows "Outside this image" and is not sent.
> - Escape, another tab, a dropped file, collapsing the sidebar or removing the image cancels only the drawing.
> - In a narrow window, the sidebar collapses while I draw.
> - A failure shows in its parcel. "Try again" is there only when trying again can help.

**Interfaces, consumes** those of tasks 2 and 3. **Produces:**

```ts
// shared/api.ts
export interface NdviBands {
  available: boolean
  reason: 'one_band' | 'no_nir' | 'no_position' | null
  bands: number[]; red: number | null; nir: number | null; confirm: boolean
}
export interface Ndvi {
  mean: number | null; min: number | null; max: number | null; stddev: number | null
  pixels: number; valid: number; classes: [number, number, number, number]
}
export async function getNdviBands(id: string, signal: AbortSignal): Promise<NdviBands>
export async function getNdvi(id: string, red: number, nir: number, outline: [number, number][], signal: AbortSignal): Promise<Ndvi>

// sidebar/parcels.ts
export function useParcels(layers: Layer[]): Parcels // held by OneImage, so that another tab keeps it
```

**Texts and behaviour that the design leaves open:**

- The class names are those of the design, for the average and for the shares: `Water`, `Bare soil, buildings or cloud`, `Thin or stressed plants`, `Dense plants`.
- Numbers have 2 decimals. Shares are whole percents; a share above 0 and below 1 is `<1%`. "Pixels with data" is rounded down, so that 99.6% is not 100%. Hectares have 1 decimal, and 2 below 10.
- Warning below 80%: `Only N% of this parcel has data.` Below the bands, always: `Cloud counts as bare soil and lowers the score.`
- Reasons in the list: the two band texts of the design, `NDVI needs an exact position on the map.` for `no_position`, and `statusText` of a layer that is not on the map. A failed request for the bands: `The bands could not be loaded.`, with "Try again".
- "Draw a parcel" is `aria-disabled` with a text: `The map is not ready.`, `Choose the bands first.` or `No layer can be measured.` While drawing it is `Cancel the drawing`, with the text `Click the corners. Double-click to finish.`
- A parcel has the next number, never one that was used before. With no parcel: `Draw a parcel to see its NDVI.`
- The map shows the outlines also when another tab is open.
- Bands are asked for only when the tab was opened once, so that a viewer without NDVI sends no new request.
- "Narrow" is the `max-sm` of the sidebar, below 640 px: `matchMedia('(width < 40rem)')`.

- [ ] **Step 1: Failing tests of `parcels.ts`,** with a fake server: the choice of the image (top one that can be measured, stays after a new layer, the next one after a removal); the request after a new parcel, another image and new bands; nothing before the confirmation; nothing for a parcel that does not touch `placement.extent`; results of two images side by side; a late answer of old bands, of a removed parcel and of a removed layer changes nothing; results of a removed layer stay with its name; 400 without "Try again", 500 and a network error with it; unmounting ends all requests.
- [ ] **Step 2: Implement, run:** `npm test -- parcels`. PASS.
- [ ] **Step 3: Failing tests of `NdviTab`:** each row of the band table; each text above; the result with its numbers, warning, no data and smaller than a pixel; open and close a result with the keyboard; the class shares have a text, not only a bar.
- [ ] **Step 4: Implement** in the style of the other tabs: `IconButton`, the classes of `styles.css`, both pointer sizes. Run: PASS.
- [ ] **Step 5: Failing tests of `Sidebar`:** three tabs; Right and Left go around all three. The panels of the other tabs stay mounted.
- [ ] **Step 6: Failing tests of `ImageView`:** a drawn outline becomes a parcel and a request; Escape while drawing calls `preventDefault`, ends the drawing and keeps the viewer, and Escape without a drawing is not taken; each other way to cancel; the collapse in a narrow window does not cancel, and the sidebar opens again at the end; no map, no drawing.
- [ ] **Step 7: Implement. Run all web checks. Commit:** `feat: a tab for the NDVI of parcels`

### Task 5 (GEO-66): Check the NDVI tab and update the documents

> **Ticket (Task).** The documents describe the NDVI tab, and the whole branch is checked with the real images.
> **Acceptance criteria:** see GEO-66.

- [ ] **Step 1:** `REQUIREMENTS.md`: the decisions of 30 December 2026 (NDVI), scope (analysis with NDVI of a parcel is included; other analysis is not), story 10, both addresses, the GDAL commands, the known numbers in section 9. `README.md`: the tab, its privacy (nothing new is sent to others), known limits, and "Not included". Commit: `docs: the NDVI of a parcel`
- [ ] **Step 2 (session that leads):** the checks of "Verification" below, on a test server.
- [ ] **Step 3 (session that leads):** last review, fixes, summary.

## Verification

1. All Go and web checks on the last commit.
2. On a test server at port 8099, with the images of task 1:
   - One parcel on Luzon, April and then November: both results are there.
   - The same parcel with GDAL outside the app: the same pixels, and the mean to 4 decimals.
   - A parcel across the empty part of Italy: a lower share and the warning. The Luzon parcel: `Outside this image`.
   - `multispectral_4band_cog.tif`: nothing before "Use these bands". A true-colour file: greyed out, with its reason.
   - A crossing outline, Escape while drawing, a hidden layer, a layer with changed colours, the vector basemap, a narrow window.
