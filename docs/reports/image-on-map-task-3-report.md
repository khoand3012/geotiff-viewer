# Task 3 report: Map or plain picture

## Step 0: Let a phone zoom out to the whole world

Extra fix, asked for in the task text. Files: `web/src/mapSetup.ts`, `web/src/mapSetup.test.ts`.

The limit `maxResolution: resolutions[0]` showed the world as 512 pixels. It is now `2 * resolutions[0]`. `showFullExtent` stops the zoom at the world.

New test `can show the whole world on a phone` (map of 375 x 600), run before the fix with `npx vitest run src/mapSetup.test.ts`:

```
× can show the whole world on a phone
AssertionError: expected 78271.51696402048 to be close to 106866.71116154264
Tests  1 failed | 10 passed (11)
```

Expected: the zoom stopped at the 512-pixel world, not at the 375-pixel world.

After the fix, one existing value failed, because it depended on the old limit:

```
zooms by steps, between the whole world and max_zoom
AssertionError: expected 80150.03337115697 to be close to 78271.51696402048
```

The map in that test is 1000 x 500. Now the user can zoom out until the world fits the height of 500 pixels (before: 512 pixels, a little too large for the frame). I changed only this value to `(2 * 20037508.342789244) / 500`. Then all tests passed.

Inconsistencies or choices: None.

Note: the first full run had one uncaught error from `MapView.test.tsx` (`TypeError: Cannot read properties of null (reading 'canvas')`), with all tests passed. It is not caused by this change: with the old `mapSetup.ts` it happened in 3 of 15 runs of that file.

## Step 1: Write the failing tests

Files: `web/src/ImageView.test.tsx` (new), `web/src/ImagePage.test.tsx`, `web/src/ListPage.test.tsx`.

`ImageView.test.tsx` mocks `./MapView.tsx` with a simple element and counts how often its module is loaded. Each test imports a new `ImageView` (`vi.resetModules`), because `lazy` keeps a loaded module. It has all cases of the brief, plus: the map gets the same `placement` object on a new render, another placed image gets a new map, and all six reasons never load the map module.

In the two other test files the default answer of `fetch` is now `{"placed":false,"reason":"no_crs"}`, and the tests wait for the badge before they look at the picture. The expected request lists now have `/api/images/{id}/map`.

Inconsistencies or choices: the "list behind the modal is still there" case renders the real `ListPage` inside `ImageView.test.tsx`.

## Step 2: Run the tests and see them fail

`npm test` in `web/`:

```
Failed Tests 34
TestingLibraryElementError: Unable to find an element with the text: No CRS detected.
```

Expected: `ImageView` does not ask for the map position, so there is no badge, map or message.

Inconsistencies or choices: None.

## Step 3: Implement

Files:

- `web/src/ImageView.tsx`: asks for the position, then shows `MapView` (lazy, inside `Suspense` and its own `LoadBoundary`) or the plain picture. Badge, notes, messages and CRS as in the spec.
- `web/src/LoadBoundary.tsx`: optional `fallback`.
- `web/src/styles.css`: `.picture-wait` (the `Loading…` text) and `.view-message`. The badge and notes use `.note`.

`npm test`: `Test Files 8 passed (8)`, `Tests 142 passed (142)`.

I corrected one check in my new test: React writes the caught error with a format string first, so the test now reads the whole console call. It expects exactly one call, from `LoadBoundary`, and silences it only in this test.

Choices:

- The whole view has the key `image.id` (not only the picture), so the answer, the map, the CRS, the notes and the messages all start new for each image. `MapView` and `PictureViewer` get a new instance through this key.
- The message for a failed `/map` answer or failed map code is a line between the details and the picture, because `PictureViewer` stays unchanged.

Inconsistencies: None.

## Step 4: Run everything

`npm test`, `npm run lint` and `npm run build`, at the same time in `web/`. All three ended with exit code 0.

```
Test Files  8 passed (8)
Tests  142 passed (142)
> oxlint            (no findings)
✓ 181 modules transformed.
✓ built in 225ms
```

Sizes of the gzip files in `web/dist` (bytes):

| File | Before | After |
| --- | --- | --- |
| `index-*.js` (first file) | 3700 | 3753 |
| `react-*.js` (loaded with the first page) | 67138 | 67146 |
| `index-*.css` | 2227 | 2254 |
| `ImageView-*.js` | 2351 | 2947 |
| `MapView-*.js` (OpenLayers) | not built | 66717 |
| `MapView-*.css` | not built | 1353 |

The first page loads 88 bytes more (limit: 3 kB).

OpenLayers is only in `MapView-*.js` (the only script with `ol-viewport`). `index.html` loads `index-*.js` and `index-*.css`, and preloads only `react-*.js`. It does not name `MapView`. Only `ImageView-*.js` loads it, with `import()`.

Inconsistencies or choices: None.

## Step 5: Commit

`git add web` and this report, with the message `feat: show an image on the world map`.

## Self-review

- Every case in Step 1 of the brief has a test. The six badge texts, the two notes and the two failure messages are the same as in the spec.
- The `placement` object is kept in state, so a new render does not rebuild the map (tested).
- A change of image starts from an empty state, and a late answer is ignored (tested).
- On close, the `/map` request is aborted. `MapView` already aborts `/api/config` (tested in `MapView.test.tsx`).
- `PictureViewer.tsx` is unchanged.

## Open points

- The unstable test in `MapView.test.tsx` is fixed. See "Fix: unstable test" below.
- The layout was not checked in a real browser in this task.
- `lazy` keeps a failed load. After `The map could not be loaded.`, later placed images show the same message until the page is loaded again.

## Fix: unstable test

Asked for after Task 3. File: `web/src/MapView.test.tsx`. No product code changed, and no assertion changed.

Cause: when the frame had a size, OpenLayers drew the map in a later animation frame. The canvas mock returns no context for a layer canvas, so `CanvasTileLayerRenderer.useContainer` failed. It depended on timing.

Fix: in `beforeEach`, `vi.stubGlobal('requestAnimationFrame', () => 0)`, so no frame ever comes and OpenLayers does not draw. The canvas mock stays, because a failed tile still needs its blank one-pixel picture.

`web/src/mapSetup.test.ts` is unchanged: a temporary counter showed 0 drawn frames in 3 runs. Its tests are synchronous and dispose each map at once.

Proof:

| Check | Before | After |
| --- | --- | --- |
| `MapView.test.tsx`, 4 processes at a time, runs with the error | 8 of 24 | 0 of 48 (all 48 runs: 10 tests passed) |
| Frames drawn in one run of the file | 2 or 3 | 0 |

Whole `npm test`, three times: `Test Files 8 passed (8)`, `Tests 142 passed (142)`, no errors. `npm run lint` and `tsc -b`: no findings.

The temporary counter was removed after the check.

Inconsistencies or choices: None.
