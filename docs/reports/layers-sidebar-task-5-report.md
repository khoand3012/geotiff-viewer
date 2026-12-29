# Layers sidebar, task 5: the tab Layers

The tab is not in the page yet. Tasks 6 and 7 put it there.

## Step 1: packages and import rule

`npm install @dnd-kit/core@^6.3.1 @dnd-kit/sortable@^10.0.0 @dnd-kit/utilities` in `web/`:

```
added 5 packages, and audited 149 packages in 2s
found 0 vulnerabilities
```

Installed: `core` 6.3.1, `sortable` 10.0.0, `utilities` 3.2.2, and `accessibility` 3.1.1, which `core` needs.

`web/.oxlintrc.json`: a new override for `src/image/sidebar/**`, and `map` and `picture` may not use `sidebar`. The message about files directly in `image` now says "The folders in image", because it also serves `sidebar`.

Checked with `oxlint` on a copy of the rules in the temporary folder. From `sidebar`, the imports of `list`, `map`, `picture`, `ImageView.tsx` and `ol` are errors, and `shared` and a file of `sidebar` are not. `map` and `picture` cannot import `sidebar`.

## Steps 2 and 3: failing tests

New: `layers.test.tsx` and `LayersTab.test.tsx`. Before the code, `npx vitest run src/image/sidebar`:

```
Error: Failed to resolve import "./LayersTab.tsx" from "src/image/sidebar/LayersTab.test.tsx". Does the file exist?
Test Files  2 failed (2)
     Tests  no tests
```

All tests passed on the first run with the code (42). So I broke the code on purpose, one thing at a time. Each time the matching test failed (1 failed, 41 passed):

- no `stopPropagation` in the properties window: "keep their close and cancel events from the viewer". So React does pass `close` and `cancel` on to an outer dialog.
- no Escape guard during a drag: "stops with Escape" (pointer). The keyboard drag passes without it, because dnd-kit handles that case.
- no `preventDefault` for Escape in the menu: "closes with Escape".
- no abort in `remove`: "aborts the request of a removed layer".
- no clamp of the menu: "stays inside the window".

Later I added one assertion (no menu during a drag). Without that line of code it failed. The run then had 2 failures: the second one, "zooms to a layer", followed from the drag that the first test left open.

## Step 4: code

- `shared/imageText.ts`: `BADGES` and `bandText`, moved from `ImageView.tsx`. `ImageView.tsx` only imports them.
- `sidebar/layers.ts`: reducer and `useLayers`. Also `placedOf` and `statusText`, used by the rows and the properties.
- `sidebar/LayersTab.tsx`, `LayerMenu.tsx`, `PropertiesDialog.tsx`.

Choices:

- Escape during a drag with the pointer: dnd-kit stops the drag but does not call `preventDefault`, so the viewer would also close. The tab does that while any drag runs.
- A long press on the handle during a drag opens no menu.
- The menu opens at the bottom left of the row when the point of `contextmenu` is not on the row (keyboard).
- "Zoom to layer" that cannot be used has `aria-disabled`, not `disabled`, so it can have the focus as the first entry.
- Tab closes the menu. A press on the edge of the menu keeps the focus in it, so that Escape still closes only the menu.
- The properties window has a "Close" button, for touch screens without Escape. "Uploaded" and "File size" have the format of the list and of the upload.
- A layer that is loading or failed shows that text as its "Position".
- A dragged row moves only up and down.
- The two notes "Position from control points" and "Approximate position" are written in `ImageView.tsx` and again in `PropertiesDialog.tsx`, because this task moves only `BADGES` and `bandText`.

## Step 5: all checks

In `web/`:

```
npm test        Test Files  13 passed (13), Tests  258 passed (258)
npm run lint    oxlint, no output, exit 0
npm run build   ✓ built in 337ms, exit 0
```

Not checked: the Go part (not changed). Nothing was checked in a real browser, because the tab is not in the page yet: the look, dragging with mouse and finger, the menu key and Shift+F10, Escape with the two dialogs, and the focus after the properties window closes (jsdom does not do that).

## Concerns

- For tasks 6 and 7: the menu has `position: fixed`. A parent with `transform` or `filter` would move it to a wrong place.

## Fixes after review

### B and C: tests for the download (commit 3d76c09)

- `TestDownload`: HEAD of a known image gives 200 with no body, of a hidden or unknown one 404. To see it fail, I let `download` refuse HEAD: `HEAD = 405 with 0 bytes, want 200 with none`.
- `saveImage.test.ts`: the GET has no signal. With `AbortSignal.timeout` on the GET, that test failed (1 failed, 15 passed). `saveImage.ts` is not changed.

### The tab

New tests first. Against the old code, 8 failed: M1 (2), M2 (2), M5 (3), and one that was wrong itself (it found the name twice with the window open).

- I1, I2, M3: tests only. The code was right.
- M1: the menu and the properties are cleared when their layer is gone.
- M2: clearing the flag was not enough. With a keyboard drag, the sensor of dnd-kit still listens when the row is gone, and takes the next Escape. When the dragged layer disappears, the tab sends Escape to the document. That is the cancel key of dnd-kit, so it ends the drag itself. A key from a script does not close a dialog. dnd-kit then calls `onDragCancel`, which clears the flag.
- M4: `CONTROL_POINTS_NOTE`, `APPROXIMATE_NOTE`, `crsText` and `pixelSizeText` are in `shared/imageText.ts`. The existing tests of the header pass.
- M5: `accessibility.announcements` of `DndContext`, with the texts of the review. One detail: dnd-kit reports "over itself" together with the start, which replaced "Picked up" before it could be heard. So "over" speaks only when the row is over another place than before.
- A: the comment of `BADGES`.

Then I broke the matching line for each new test, and each time the test failed: the guard in `layers.ts`, the reset in `drop`, `preventDefault` of `onMouseDown`, the two clears of M1, the cancel key of M2 (3 tests), the focus before the properties, the focus on a press outside, `Math.max`, the announcements, the silent "over" at the start, an id as the name, and each of the four moved texts.

### Checks

```
npm test                        Test Files  13 passed (13), Tests  277 passed (277)
npm run lint                    oxlint, no output, exit 0
npm run build                   exit 0
go test ./internal/api          ok
go vet ./...                    exit 0
gofmt -l cmd internal           no output
```

Not checked: the other Go packages (only a test file of `api` changed), and nothing in a real browser.

For task 6: if the whole tab is removed during a keyboard drag (a click on the other tab), the sensor of dnd-kit can stay and take one Escape. I did not test this. It does not happen if the tab stays in the page and is only hidden.
