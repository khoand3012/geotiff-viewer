# GEO-64: Draw outlines on the map (task 3)

Ticket: GEO-64. Branch `ndvi-parcel`, base 65eed22. Only `web/src/image/map/` changed. No new package.

## Step 1: tests of `mapSetup.ts`

Added tests for the layer of the outlines (class name, z-index, numbers as text, two lines), `fitParcel`, and the area near Manila.

`npx vitest run mapSetup` before the code: `14 failed | 46 passed (60)`, for example `TypeError: layerMap.startDrawing is not a function`.

## Step 2: tests of the drawing

- With the methods of `Draw` (`appendCoordinates`, `finishDrawing`): open result, no corner twice in a row, fewer than 3 corners, early end, two starts.
- With real pointer events, so that OpenLayers makes its own clicks and double-clicks: a double-click on a new corner and on the first corner finishes without a zoom, a later double-click zooms.
- jsdom cannot draw. The test helper `drawFrame` fakes the canvas context, `CanvasPattern`, `CanvasGradient` and `createImageBitmap`, so that OpenLayers draws one frame.

The same red run as in step 1. Some failures after the code were faults of the test helper (no frame, no fake canvas). I fixed the helper, not the assertions.

## Step 3: `mapSetup.ts`

`npx vitest run mapSetup`: `60 passed (60)`.

Checks that the tests can fail:

- `Draw` without `stopClick`: `2 failed`, `expected "animate" to not be called at all`.
- Outline layer with the class name `ol-layer`: `2 failed` (class name, own element).

Choices:

- **Double-click zoom:** `Draw` has `stopClick: true`. No click or double-click event comes from the clicks of a drawing, so nothing zooms, also after the interaction is removed in `drawend`. No timer, and `DoubleClickZoom` is not switched off by us. A double-click on the first corner is covered too.
- **Outline layer:** added with `layer.setMap`, not to `map.getLayers()`. That list stays the image layers and basemaps, and the existing tests that count it hold. Its z-index is `Number.MAX_SAFE_INTEGER`, below the sketch of `Draw`.
- **Fewer than 3 corners** after the double ones are removed: `onDrawn` is not called, the drawing mode stays on for a new try, and nothing is added to the map.
- The sketch while drawing has the default style of OpenLayers.

## Step 4: tests of `MapView`

`npx vitest run MapView` before the code: `7 failed | 29 passed (36)`. The eighth new test (no props) passed at once: it guards what was there.

## Step 5: `MapView.tsx` and the web checks

- `onReady(true)` comes from a microtask of the map effect. So StrictMode, which removes its first map at once, gives one `true`. A state in the effect did the same, but oxlint warns about it.
- `fitParcel` does not wait for the size of the frame, unlike the zoom to a layer. A parcel can only be drawn on a map with a size.

The last run of the checks in `web/`:

- `npm test`: `Test Files 25 passed (25)`, `Tests 723 passed (723)`.
- `npm run lint`: no message.
- `npm run build`: `built`, no error.

No existing assertion changed. In the old tests only imports and the map mock (three new spies) changed.

## Not checked

- A real browser and a touch screen. jsdom has no layout and draws nothing, so the look of the lines and numbers is not seen. Nothing uses the new props yet (task 4).
- The Go code: not changed by this task.

## Fixes after review

Made with task 4, in their own commit. Only `web/src/image/map/` changed.

1. **Shift + drag drew freehand.** `Draw` now has `freehandCondition: never`. Test: a drag with Shift gives no drawing. Red: `expected "vi.fn()" to not be called at all`.
2. **`fitParcel` on a map without a size** used up the request. A zoom to a parcel now waits for the size, as a zoom to a layer does. Both share one waiting request, so the latest one wins. This replaces the note in step 5. Red: `expected "fitParcel" to not be called at all, but actually been called 1 times`.
3. **A, B, A, B gave an outline with area 0.** The different corners are counted now. Red: `expected "vi.fn()" to not be called at all`.
4. **Double tap:** the double-click test also runs with `pointerType: 'touch'`. It passed at once, so no code changed.
5. **The test "above the image and the basemap"** now also checks that a filtered element is below the outlines. It passed at once.

A fault in one of my new tests (it made a second zoom request by mistake) was fixed. No existing assertion changed.

Red run: `4 failed | 98 passed (102)`. After the code, in `web/`: `npm test` `729 passed (729)`, `npm run lint` no message, `npm run build` `built`.

Not checked: a real browser and a touch screen.
