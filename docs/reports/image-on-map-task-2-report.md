# Image on the world map, Task 2: the map

## Step 1: Add the package
Ran `npm install ol@^10.11.0` in web/. Changed web/package.json and web/package-lock.json.

```
added 23 packages, and audited 126 packages in 14s
found 0 vulnerabilities
```
Installed version: ol 10.11.0. Nothing else was asked to be installed (the 23 packages are ol and its dependencies).

Inconsistencies or choices: None

## Step 2: Failing tests for mapSetup.ts
Added web/src/mapSetup.test.ts.

`npx vitest run src/mapSetup.test.ts`:
```
Failed to resolve import "./mapSetup.ts" from "src/mapSetup.test.ts". Does the file exist?
Test Files  1 failed (1)
     Tests  no tests
```
Expected: mapSetup.ts does not exist yet.

Inconsistencies or choices: two tests more than the brief lists (only the attribution control, and no rotating interaction), and one for `zoomBy`. The `zoomBy` test also checks "the user can zoom out to the whole world" from the spec.

## Step 3: Implement mapSetup.ts
Added web/src/mapSetup.ts. Added the types `NotPlacedReason`, `Placed`, `Placement`, `Config` and the functions `getPlacement`, `getConfig` to web/src/api.ts.

`npx vitest run src/mapSetup.test.ts`:
```
Test Files  1 passed (1)
     Tests  10 passed (10)
```
What happened on the way:
- My first tests set the size with `map.setSize`. That does not tell the view its size (OpenLayers uses `updateSize` for that), so the view stayed at 100 x 100 and the fit tests passed without checking much. The tests now give the frame a layout size and call `updateSize`.
- The view has `showFullExtent: true`, which the brief does not name. Without it, OpenLayers limits the zoom out so that the world fills the frame, and part of the world is never visible. The spec says "The user can zoom out to the whole world". With the line removed, the test fails: `expected 40075.016685578485 to be close to 78271.51696402048`.
- `zoomBy` uses `view.setZoom`, not `view.adjustZoom`: `adjustZoom` remembers a zoom beyond the limit, so the next click the other way can do nothing.

Inconsistencies: None

## Step 4: Failing tests for MapView
Added web/src/MapView.test.tsx.

`npx vitest run src/MapView.test.tsx`:
```
Failed to resolve import "./MapView.tsx" from "src/MapView.test.tsx". Does the file exist?
Test Files  1 failed (1)
     Tests  no tests
```
Expected: MapView.tsx does not exist yet.

Inconsistencies or choices: the tile tests end the loading of a real OpenLayers tile with a `load` or `error` event on its picture (jsdom loads no pictures). This is the same path as an answer 404 or 500.

## Step 5: Implement MapView.tsx
Added web/src/MapView.tsx. Changed web/src/styles.css (`.map-target`, `.map-messages`, the attribution) and renamed the CSS class `sharp-failed` to `picture-message`, also in web/src/PictureViewer.tsx (only the class name).

`npx vitest run src/MapView.test.tsx`:
```
Test Files  1 passed (1)
     Tests  10 passed (10)
```
On the way, the tests needed a stub for `HTMLCanvasElement.getContext`: for a failed tile OpenLayers draws a blank picture of 1 x 1 pixel, and jsdom cannot draw.

Choices:
- The messages are stacked at the bottom left, above the attribution, so that both messages and the attribution stay visible.
- If the frame already has a size when the map is made, the first fit happens at once. OpenLayers then sends no later `change:size` for it.
- The buttons are never disabled. The brief does not ask for it.
- The attribution has the dark colours of the page.

Inconsistencies: None

## Step 6: Tests, code check and build
`npm test`, `npm run lint` and `npm run build`, run at the same time in web/:
```
Test Files  7 passed (7)
     Tests  121 passed (121)
exit 0

> oxlint
exit 0

> tsc -b && vite build
✓ 27 modules transformed.
✓ built in 214ms
exit 0
```
The first build run failed with `TS18049: 'target' is possibly 'null' or 'undefined'` in the two new test files. I added `!` and ran all three again. The CSS selector of the attribution was made stronger after that (ol.css loads after the app styles), and all three passed again.

## Step 7: Commit
`git add web docs/reports/image-on-map-task-2-report.md`, with the message of the brief.

## Self-review
- All interfaces of the brief are there. Nothing uses MapView yet; ImageView.tsx and LoadBoundary.tsx are not changed.
- Clean-up: the request for the settings is aborted, the tile listeners are removed, and the map is disposed. A test runs the effect twice (StrictMode) and finds one map.
- No test makes a request to openstreetmap.org or draws a picture.
- Test output is clean.

## Open points
- Not seen in a real browser. jsdom has no layout and draws nothing, so the look (attribution, messages, buttons), the drag and wheel, and the fit in the opening modal need a check after Task 3.
- Removing the map does not cancel tile pictures that the browser is already loading. OpenLayers starts no new ones. Task 3 has the Review Focus line "no request continues"; decide there if tiles count.
- `getPlacement` has no test of its own. Task 3 uses it.
- The map does not move with the keyboard (the frame cannot get focus). The buttons work with the keyboard.
