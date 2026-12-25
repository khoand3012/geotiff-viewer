# Task 10 report: zoom and pan on the image page

## Step 1: Write the failing tests for `view.ts`

- Created `web/src/view.test.ts`. It tests `fitView`, `zoomAt`, `moveBy`, `visibleArea` and `needsSharp` with the cases in the brief.
- I added one case: zoom in three times and out three times gives exactly `fitView` again (rounding of numbers must not keep "Fit" active).
- Command: none in this step. The tests run in step 3.
- Inconsistencies or choices: None.

## Step 2: Write the failing tests for the component

- Created `web/src/PictureViewer.test.tsx` with the cases in the brief and in the task text: wheel (also line and page distances), drag, buttons, double-click, two fast clicks on "+", region requests (one request, cancel, late answer, error message, StrictMode), object URLs and a 480-pixel image.
- The test file has small fakes for `ResizeObserver`, `setPointerCapture`, `URL.createObjectURL` and `URL.revokeObjectURL`. The app code has no fakes.
- Changed `web/src/ImagePage.test.tsx`: added a `ResizeObserver` fake and one test that the three buttons are on the page. The old tests are not changed.
- Command: none in this step. The tests run in step 3.
- Inconsistencies or choices: None.

## Step 3: Run the tests and see them fail

- Command (in `web/`): `npm test` (with `NO_COLOR=1`, filtered to the failure lines).
- Real output:

```
 FAIL  src/PictureViewer.test.tsx
Error: Failed to resolve import "./PictureViewer.tsx" from "src/PictureViewer.test.tsx". Does the file exist?
 FAIL  src/view.test.ts
Error: Failed to resolve import "./view.ts" from "src/view.test.ts". Does the file exist?
 FAIL  src/ImagePage.test.tsx > the image page > has the zoom buttons over the picture
TestingLibraryElementError: Unable to find an accessible element with the role "button" and name "Zoom in"
 Test Files  3 failed | 2 passed (5)
      Tests  1 failed | 45 passed (46)
```

- This is expected: `view.ts` and `PictureViewer.tsx` do not exist yet, and the image page has no zoom buttons.
- Inconsistencies or choices: None.

## Step 4: Implement

Files:

- Created `web/src/view.ts` (the calculations) and `web/src/PictureViewer.tsx` (the component).
- Changed `web/src/ImagePage.tsx`: it now shows `PictureViewer` in place of the plain picture.
- Changed `web/src/api.ts`: added `getRegion`, which uses the existing `send` function and its error handling.
- Changed `web/src/styles.css` and `README.md` (one feature line added, one known limit replaced).

How transparent areas of the sharp picture are handled: the sharp picture has the same grey background (`#e5e5e5`) as the frame. Its transparent areas look like the frame, and the blurry picture below is covered. The sharp picture has `opacity: 0` until the browser has read it (`onLoad`). Without this, the grey box would hide the blurry picture for a moment. For the same reason the older sharp picture stays until the newer one is read.

Choices that the brief left open:

- Names: the private helpers in `view.ts`, the `.zoom` panel, the `placed`, `sharp`, `loaded`, `movable` and `pixelated` classes.
- "One image pixel is larger than one screen pixel" means a scale above 1 (CSS pixels, as in the `View` comment).
- When the zoom needs no sharp picture, an old error message is also removed, because it is about a picture that is not needed now.
- The error message lies over the bottom of the frame. It does not change the size of the frame (a change of size would start a new request).
- A scale within a very small rounding distance of the fit scale or of 8 is set to that exact value.
- A wheel with the Ctrl key (touchpad pinch on a laptop) is handled as a wheel, so it zooms the picture.

- Command: none in this step.
- Inconsistencies: None.

## Step 5: Run the tests and the build

- Commands (in `web/`): `npm test`, `npm run lint`, `npm run build`.
- First run: the tests passed (90 of 90). `npm run lint` gave two warnings (an unused constant in the test, and `set-state-in-effect` in `PictureViewer.tsx`). `npm run build` failed: `error TS6133: 'fit' is declared but its value is never read.`
- Fix: removed the constant. The removal of the sharp picture moved from the effect to the render of the component.
- Second run, real output:

```
 Test Files  5 passed (5)
      Tests  90 passed (90)

> oxlint
(no warnings)

vite v8.4.6 building client environment for production...
✓ 23 modules transformed.
dist/index.html                   0.39 kB │ gzip:  0.27 kB
dist/assets/index-1olZNUR5.css    2.41 kB │ gzip:  0.95 kB
dist/assets/index-D-GBN7vx.js   227.54 kB │ gzip: 71.75 kB
✓ built in 147ms
```

- Inconsistencies or choices: None.

## Route check with the request format of the page (after step 5)

- I built the server with `go build` into a temporary folder (not `go run`, so that I had the process id of the server itself). I started it on port 8097 with `-data` in that temporary folder, outside the repository.
- I uploaded `testdata/multispectral_4band.tif` with curl and asked for one region with `/api/images/{id}/region?x=&y=&width=&height=`, the form that `getRegion` makes. The area was chosen by hand: the page asks for no region on this 480-pixel image.
- Real output:

```
GeoTIFF viewer: http://127.0.0.1:8097
(upload) HTTP 201
(region x=100&y=120&width=200&height=160) HTTP 200 image/webp 7118 bytes
gdalinfo: Driver: WEBP/WEBP, Size is 200, 160, bands Red, Green, Blue
```

- I stopped only that server, by its process id. After that, curl could not connect to port 8097.
- Not checked in a browser.
- Inconsistencies or choices: None.

## Step 6: Commit

- Command: `git add web README.md docs/reports/task-10-report.md`, then `git commit` with the message of the brief and the co-author line. The report is added because the implementer rules ask for it.
- The untracked `.claude` folder is not added or changed.
- Inconsistencies or choices: None.

## Self-review

- Every case in steps 1 and 2 of the brief has a test. All 90 tests, the lint and the build pass.
- The wheel listener is added with `{ passive: false }` and removed on cleanup. Timers and requests are cancelled on each movement and on unmount. Each object URL is freed when its picture is removed and on unmount.
- No packages were installed. All addresses are relative. No function that needs HTTPS is used.

## Open points

- Not checked in a browser: the real look, pointer capture, touch dragging, the focus outline, the page fit at 1280 x 900 and 375 x 812, and the sharp picture on a large image.
- If the browser receives a region answer that it cannot read as a picture, no message is shown and the blurry picture stays.
- Story 5 check boxes in `REQUIREMENTS.md` and the plan check boxes are not ticked.
