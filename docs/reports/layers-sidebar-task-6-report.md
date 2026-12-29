# Layers sidebar, task 6: the tab Images and the sidebar

The sidebar is not in the page yet. Task 7 puts it there.

## One change to the brief

The chosen tab is a prop: `Sidebar` gets `tab` and `onTab(tab)`, and `ImageView` holds it in Task 7, because a dropped file must show the tab Images. `Sidebar` holds only if it is collapsed. So "it starts on Layers" is now a start value of Task 7. The interface text of the plan says this.

## Steps 1 and 2: failing tests

New: `useFileDrop.test.tsx`, `ImagesTab.test.tsx`, `Sidebar.test.tsx`. Before the code, `npx vitest run` on the three:

```
Error: Failed to resolve import "./useFileDrop.ts" from "src/image/sidebar/useFileDrop.test.tsx". Does the file exist?
Test Files  3 failed (3)
     Tests  no tests
```

## Step 3: code

- `sidebar/useFileDrop.ts`, `ImagesTab.tsx`, `Sidebar.tsx`.
- Moved to `shared`, used by the list page and the tab: the texts of an empty list, a list that could not be loaded and a failed delete (`imageText.ts`), and the line about the file type and the limit (`fileHint` in `uploadRules.ts`). The list page shows the same as before. `ListPage.test.tsx` is unchanged.

With the code, one test failed: `1 failed | 305 passed (306)`. The fault was in the test. jsdom has no `DragEvent`, so testing-library makes a plain `Event` and drops `relatedTarget`. The test now sets it on the event.

The tests passed with the code, so I broke the code on purpose, one thing at a time. Each time `1 failed | 84 passed (85)` in `src/image/sidebar`: no child check on leave, a drop that takes text, an `await` before `saveImage`, a file input that is not emptied, `onRemoved` also after `false`, a thumbnail that can be dragged, and a tab Layers that is not kept.

Choices:

- The line under the upload button is the one of the list page: `GeoTIFF file (.tif or .tiff, up to 5000 MB)`.
- The thumbnail and the name are one button. Its name is the file name.
- Thumbnails have `draggable={false}`: a dragged picture of the page has `Files` in its types, so a drop would upload the thumbnail.
- The end of a drag is found with `relatedTarget`, not by counting. A count goes wrong when an element is removed during the drag.
- The message of a failed download goes away at the next try of that image.
- The collapse button shows `«` or `»`. It stays in place, so it keeps the focus.
- Below 40rem, the sidebar is `absolute`. Its parent must be `relative` (Task 7). Collapsed, it is only the button.

## Step 4: all checks

In `web/`:

```
npm test       Test Files 16 passed (16), Tests 306 passed (306)
npm run lint   oxlint, exit 0
npm run build  built; ImageView 8.04 kB, MapView 250.63 kB
```

Not checked:

- The Go code: nothing there changed.
- No browser: the sidebar is not in the page. So the look, the width below 40rem, the real "Save as" window and real dragged files are not checked. jsdom has no layout and no `DataTransfer`.

## For Task 7

- The row of sidebar and map needs `relative` (and `min-h-0`).
- **A file dropped while `Properties` is open.** Its window is inside the tab Layers. If the drop then shows the tab Images, the panel is `hidden` while the window is still modal. By the rules of HTML, the window is then not shown, but the page stays blocked until Escape. Not checked in a browser. Task 7 should test a drop in this state.

## Faults in the files of Task 5

None found that this task depends on. The point above comes from the two tasks together.
