# Layers sidebar, Task 7: put the viewer together

Branch `layers-sidebar`. I wrote this report after step 4, in one go, not after each step.

## Step 1 and 2: failing tests

New tests in `ImageView.test.tsx`, `ImagePage.test.tsx`, `ListPage.test.tsx`, `MapView.test.tsx` and `Sidebar.test.tsx`.
First run of `npm test`, before any code: `Test Files 5 failed | 11 passed (16)`, `Tests 36 failed | 304 passed (340)`. The failures were the missing sidebar, drop, request queue and first view.

Changes to old tests:

- `ImageView.test.tsx`: the view now gets `images`. A layer row can say the same text as the header or the frame, and its "?" mark is an image. So the old queries for badges, `Loading…` and the picture are now narrower. What they assert is the same.
- `ListPage.test.tsx`: the test for the click next to the dialog is replaced, as the brief says. Also one line in the helper `open()`: `findByText('No CRS detected')` now has `{ selector: '.note' }`, because the row says it too.
- `ImagePage.test.tsx`: the page now asks for the list and the settings. The default answers and the exact list of requests have them. Same `.note` selector.
- `App.test.tsx` (not in the brief): the exact list of requests of the image page is now `/api/images/abc`, `/api/images`, `/api/config`.

## Step 3: implementation

- `ImageView`: layers, sidebar, tab, zoom request, last answer for the header, dropped and chosen files, the table of the brief.
- `ImageDialog`: whole screen; the code for a click next to it is gone. `ImagePage` calls `useImages()`. `ListPage` gives its `useImages()` to the dialog.
- `MapView`: a zoom request waits for its layer; removing that layer ends it; the first view is the whole world (zoom 0).
- `LayersTab` gets `hidden`: menu and Properties close. `Sidebar` sets it.
- Opening animation: it changes only the opacity, so no change was needed for the menu. I added a comment in `styles.css`.

After the code: `Tests 4 failed | 336 passed (340)`.

- Two were faults in my new tests: the layer rows are hidden while the tab Images is open.
- `mapSetup.test.ts` expects no view before the first fit. So the whole-world view is set in `MapView`, not in `createLayerMap`. The old test is unchanged.
- `App.test.tsx`, see above.

Choices for small gaps:

1. A dropped file also opens a collapsed sidebar (new prop `reveal` of `Sidebar`), else the progress and the messages are not seen.
2. The clicked image is the only layer, is removed and added again: the table says `Loading…`, but that would make a new map. A map that is already shown stays while this layer loads.
3. `w-full`, not `w-screen`, for the dialog: the list page keeps the room of its scroll bar.

## Step 4: run everything

In `web/`:

- `npm test`: `Test Files 16 passed (16)`, `Tests 340 passed (340)`
- `npm run lint`: no findings
- `npm run build`: built. `index-*.js` is 12.70 kB; `ImageView-*.js` 65.87 kB and `MapView-*.js` 250.83 kB load later. A search of `index-*.js` for `DndContext`, `DndDescribedBy` and `ol-viewport` found nothing.

Not checked: Go tests (no backend change). No server and no browser (Task 8).

## Known gaps

- The clicked layer removed before its first answer: the request is aborted, so the header never gets the badge and notes. A second request is not allowed by the task.
- A zoom request for an image that then turns out to have no place, while the map was never fitted: the map stays at the whole world. "Fit" works.
- `Drop one file at a time.` stays until the next upload or choice of a file, also when a running upload ends well.
- No test fails without the "still mounted" check: React ignores an update after unmount.

## For the browser check (Task 8)

- The dialog covers the whole window, with no strip at the right for the scroll bar of the list.
- Drop files on the map, the sidebar and the Properties window.
- The layer menu is at the pointer. A narrow window: the open sidebar lies over the map and its buttons.

## Fixes after review

Tests first: `Tests 8 failed | 348 passed (356)` before the code.

- **I1.** The map now stays for a `loading` clicked image only when it had an answer before. The table of the plan has the row.
- **I2.** `useLayers` gives `firstPlacement`: the last real answer for the clicked image. A failure does not replace it. Removing the clicked layer no longer aborts its running request; the answer changes only the header. A layer added again during the request gets that answer. Closing the viewer still aborts it. `ImageView` no longer keeps its own copy.
  A test found a fault in my first version: a request that ended without its layer stopped the next one, and the new layer stayed `Loading…`. `add` now forgets an ended request.
- **M1.** New test with a spy on `add`. Checked: it fails when `mounted.current` is taken out of `ImageView`.
- **M2.** `ListPage` focuses its heading (`tabIndex -1`) when the clicked image is gone at closing.
- **M3.** Comment of `MapView.tsx` corrected.
- **M4.** `html:has(dialog[open])` now has `scrollbar-gutter: auto`. `ImageDialog` puts the list back at its scroll position after closing. Comments corrected.

Changed old tests: three tests in `layers.test.tsx` removed the **first** image and expected an abort. I2b changes that for the first image. They now do the same with a second layer, with the same assertions. New tests cover the first image.

After the code: `npm test`: `Test Files 16 passed (16)`, `Tests 356 passed (356)`. `npm run lint`: no findings. `npm run build`: built; no map or drag code in `index-*.js`.

Not checked: the look in the browser (M4: no strip, same scroll position; jsdom loads no styles). No Go tests.

This closes two of the "Known gaps" above: the header of a removed clicked layer, and the test of the "still mounted" check.
