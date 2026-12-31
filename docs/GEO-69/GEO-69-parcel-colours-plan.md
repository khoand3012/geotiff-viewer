# Colour the Land Classes of a Parcel Implementation Plan

> **For agentic workers:** built with the project skill [build-plan](../../.claude/skills/build-plan/SKILL.md), task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the NDVI tab colours each pixel of a parcel by its land class, with one switch and one opacity slider.

**Architecture:** the loop that counts the classes also writes the class of each pixel. GDAL moves these to EPSG:3857, Go makes a PNG with a palette, and the NDVI answer brings it. OpenLayers shows it below the outlines.

**Tech Stack:** Go, GDAL, React 19, OpenLayers 10.11, Vitest. No new package.

**Spec:** [Colour the land classes of a parcel](GEO-69-parcel-colours-design.md)

Date: 31 December 2026. Status: **approved by the owner**.

## Tickets

All are under the epic GEO-69.

| Task | Ticket | Type | Title | Depends on |
| --- | --- | --- | --- | --- |
| 1 | GEO-70 | Story | Return a picture of the land classes with the NDVI | – |
| 2 | GEO-71 | Story | Show the land classes on the map, with a switch and an opacity slider | 1 |
| 3 | GEO-72 | Task | Check the parcel colours and update the documents | 1, 2 |

## Global Constraints

- Work on the branch `parcel-colours`, made from `main`.
- No new package in Go or npm. No change of the database. Nothing about a parcel is saved.
- The numbers of the NDVI do not change. Existing tests keep their assertions. Only the count of fields in `TestNDVI` of the API may change.
- Only `internal/gdal` runs GDAL. Only `web/src/image/map` imports OpenLayers.
- `internal/raster/testdata/commands.golden` does not change.
- The server runs only in Docker. Test first.

## Review Focus

1. A picture that is shifted, also by half a pixel, or turned north to south (task 1).
2. Picture and counts that do not agree (task 1).
3. Memory and time for the largest parcel (task 1).
4. A picture that stays on the map after its parcel is removed, or an old one after another image is chosen (task 2).
5. A slider that loads the pictures again, or an image filter that changes the colours (task 2).

---

### Task 1 (GEO-70): The server returns a picture of the classes

Files: `internal/domain/ndvi.go`, `internal/raster/ndvi.go`, `internal/api/ndvi.go` and their tests. `internal/service/ndvi.go` only passes the result on.

Interfaces:

- `domain.NDVI(...)` returns `(NDVIResult, []byte)`: the class of each pixel, 0 to 4.
- `domain.NDVIResult` gets `Picture *NDVIPicture` with `PNG []byte` and `Extent [4]float64`. It is a pointer, because the tests compare results with `==`.
- `domain.NDVIColors [4]string`: used by the palette and by the API.
- New `Renderer.classPicture(ctx, tmp, meta, window, classes)` in `internal/raster/ndvi.go`. It uses `Translate` (`AssignCRS` with `meta.WKT`, `Corners`), `Transform` for the grid, and `Warp`. (Changed after the first review: before, GDAL suggested the grid.)

Tests first:

- Domain: the bytes at the class limits (0, 0.2, 0.5), outside and without data. The count of each byte equals `Classes`.
- Raster, on the 4 x 4 image of `small()`, which is already in EPSG:3857: exact size, extent and colour of every pixel, also past an edge. This proves the position without a shift.
- Raster, on the UTM image and the one in degrees: the extent holds the parcel; pixels at known places have the right class; only the four colours and transparent.
- No valid pixel: no picture. A side above 4096 is made smaller. The temporary folder is empty at the end, also after a cancel.
- API: `picture` is there, or `null`. The present numbers stay the same.
- Measure time, memory and answer size for 4,000,000 pixels. Today: 0.9 s and 323 MB.

Acceptance criteria:

- The answer has `picture` as described, and `null` without valid pixels or at the 180° line.
- Every parcel that got numbers before still gets them.
- The picture has only the four class colours and transparent pixels, at the right place.
- All numbers are the same as before.
- Nothing is saved, and `make test` passes.

- [x] Tests written and seen to fail
- [x] Code written, all tests of the part pass
- [x] Checks, report and commit

Commit: `feat: the NDVI answer has a picture of the classes`

### Task 2 (GEO-71): Show the colours, with a switch and an opacity slider

"As a user, I want to see the land classes in colour on the map and change their opacity, so that I know where each class is." Depends on task 1.

Files in `web/src/`, with their tests:

- `shared/api.ts`: `Ndvi.picture`.
- `image/map/mapSetup.ts`: new `setPictures(pictures, opacity)` on `LayerMap`. One `ol/layer/Image` with `ol/source/ImageStatic` for each parcel, `interpolate: false`, added with `setMap(map)` as `outlineLayer` is. Its `zIndex` is one below the outlines, and it has a class name of its own, so that filters of image layers do not reach it. A new opacity only calls `setOpacity` and loads no picture again.
- `image/map/MapView.tsx`: props `pictures` and `pictureOpacity`, with an effect beside the one for `setParcels`.
- `image/ImageView.tsx`: holds `{ on, opacity }`, and makes the list with `useMemo` from `parcels.shapes`, `parcels.results` and `parcels.chosen`. The address is `data:image/png;base64,…`.
- `image/sidebar/NdviTab.tsx`: the switch, the present `Slider`, and a colour square before each class. Move `Swatch` out of `Legend.tsx` into its own file and use it in both.

Tests first:

- The switch adds and removes the pictures. The slider changes the opacity without a new source or request.
- Another chosen image changes the pictures. A removed parcel takes its picture away. Loading, outside, failed and no data give none.
- Order on the map: image layers, pictures, outlines.
- A result with numbers and `picture: null` has the note `This parcel cannot be coloured.`, only while the switch is on.
- The controls work with the keyboard and have names. They are not there without parcels.

Acceptance criteria:

- With the switch on, each parcel with a result for the chosen image is coloured inside its outline.
- The slider changes all parcels at once, from 0 to 100%, without a request.
- The colour squares match the map.
- The outlines and numbers stay readable above the colours.
- Web tests, lint and build pass.

- [ ] Tests written and seen to fail
- [ ] Code written, all tests of the part pass
- [ ] Checks, report and commit

Commit: `feat: colour the land classes of a parcel`

### Task 3 (GEO-72): Check the colours and update the documents

Depends on tasks 1 and 2.

- `README.md`: the steps of the NDVI part, and the limits.
- GEO-61 design: a note at "The parcel is not coloured" and at the API, with a link to the new design.
- Base design: a row for the new design.
- Browser check, last review and summary.

Acceptance criteria: the documents describe the colours, the check below is done, and no critical or important finding is open.

- [ ] Documents updated and committed
- [ ] Checked in the browser
- [ ] Last review, fixes and summary

Commit: `docs: the colours of the land classes`

## Verification

1. `make test` for Go. In `web/`: `npm test`, `npm run lint`, `npm run build`.
2. On a test server (port 8099, a copy of the project, as in `build-plan`; never the owner's data or port 8080), in the browser:
   - Both Luzon images, with the parcel from the GEO-61 summary: change the image and see the colours change. The numbers still match that summary (April 0.4499, November 0.4950).
   - Zoom in: water and fields have the right colour, and the colours lie on the right pixels.
   - The Italy image: the empty part is transparent.
   - Slider at 0, 70 and 100%; switch off and on; both basemaps; a layer with changed colours; a hidden layer; two parcels, then remove one; a window of 480 pixels.
3. Remove the test server, its volumes and its image by name.
