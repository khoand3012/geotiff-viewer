# GEO-73: Choose the colour of a land class

Report of task 1. Branch `class-colours`, base `7e6baba`. The brief is [the design](../GEO-69-class-colours-design.md). There is no plan file for this ticket, so there are no steps to tick.

## What was built

| File | What it does |
| --- | --- |
| `web/src/image/map/recolour.ts` | Replaces the four colours and the CRC in the PNG table. A picture that is not as expected stays as it is |
| `web/src/image/sidebar/classColours.ts` | The changed colours: load, save, set one |
| `web/src/image/sidebar/ColourPopup.tsx` | The popup: wheel, brightness slider, code field |
| `web/src/image/sidebar/NdviTab.tsx` | A button over each category, "Reset colours", the popup |
| `web/src/image/ImageView.tsx` | Holds the colours and recolours the pictures |
| `web/src/image/map/mapSetup.ts` | `setPictures` keeps the old picture until the recoloured one is loaded. Only the newest colour waits |
| `web/src/image/sidebar/Sidebar.tsx` | Tells the tab when it is hidden, so that the popup closes |
| Documents | README, a note in the design of the parcel colours, a row in the base design, the status of the design |

Packages: `@uiw/react-color-wheel`, `@uiw/color-convert` and `@uiw/react-drag-event-interactive` 2.10.9, and `@babel/runtime` 7.29.20, all exact (`npm install --save-exact --ignore-scripts`). 2.10.9 is from 16 December 2026; 2.10.12 and later are less than two weeks old. The lockfile has the three new entries, and `@babel/runtime` lost its `"dev": true`. Nothing else changed in it. npm: `found 0 vulnerabilities`.

## Tests first

| Step | Seen failing | After the code |
| --- | --- | --- |
| Colour table and storage (with empty functions) | `5 failed, 10 passed` (the 10 expect "unchanged") | `15 passed` |
| `setPictures` | `5 failed, 80 passed` | `85 passed` |
| Popup, list and viewer | `32 failed, 136 passed` | `168 passed` |
| The bug below | `1 failed, 69 passed` | `70 passed` |

Two new `setPictures` tests passed before the code: a removed parcel does not come back, and a picture of other pixels does not stay. The old code did both by replacing at once. They guard the new code.

Existing tests: no assertion changed. Test data got the new fields (`pixels` of a picture, `classColours` and `onClassColours` of the tab).

## A check in a real browser, and one bug it found

jsdom has no popover, so the tests stub `showPopover`. I built the real `ImageDialog` with a stubbed `fetch` into one page in the temporary folder, and drove it in headless Edge from a `file://` address. No server, no Docker.

**Found:** the popup closed as soon as it opened. The button got `popovertarget` during its own click, and the browser then ran "hide". All tests passed with this bug. Fix: `onClick` calls `preventDefault()`, with a test.

**Also found:** in a window 300 pixels high, the popup had a horizontal scroll bar. It is now `w-56` (was `w-52`).

Seen in Edge after the fixes:

- Open, second click, switch to another category, click outside: as designed.
- A press on the wheel, then Escape: the popup closes, the viewer stays, the focus is on the category. A second Escape closes the viewer.
- Enter opens with the focus on the slider. Tab goes to the code field, then out of the popup to the next category. Shift+Tab goes back to the category.
- A drag on the wheel: 61 different colours in 172 frames of a picture of 2000 x 2000 pixels, and no frame without colour.
- "Reset colours" empties the stored colours.
- 480 x 800: the popup is inside the window. 900 x 300: it fills the height and scrolls inside, and stays open. A scroll of the list closes it.
- No error or warning in the console.

## Final checks (in `web/`)

- `npm test`: `Test Files 29 passed (29)`, `Tests 909 passed (909)`
- `npm run lint`: no messages
- `npm run build`: passes

| File of the build | Before | After |
| --- | --- | --- |
| `ImageView-*.js` | 105.54 kB (35.30 gzip) | 117.13 kB (39.94 gzip) |
| `index-*.css` | 25.87 kB (6.42) | 26.24 kB (6.49) |
| `MapView-*.js` | 383.95 kB (111.95) | 384.42 kB (112.11) |

The script grew by 4.6 kB compressed: the wheel, its helpers and the new code together. The design said 3 kB for the wheel.

The backend tests were not run: nothing of the server changed.

## Decisions, and their cost if wrong

| Decision | Cost if wrong |
| --- | --- |
| The storage is in `sidebar/`, not in `map/classColours.ts` as the brief proposed: the lint rule forbids `sidebar` to import `map` | Move two files |
| The button lies over the line of the category, so that a screen reader still reads the name and the percentage | A change of the row's markup |
| Escape is taken by the popup itself, before the other listeners, as `ConfirmDialog` does. During a drawing, the first Escape closes the popup, the second ends the drawing | A few lines |
| Tab out of either end closes the popup, as the menu of a layer does | A few lines |
| A click outside leaves the focus where the browser puts it. Only Escape, Tab and a scroll bring it back to the category | A few lines |
| The popup opens with the focus on the slider, not the code field: a phone would open its keyboard | One line |
| "Reset colours" is also there with the switch off: the squares can be changed then too | One condition |
| The popup also closes when the tab or the sidebar is hidden, and when its category goes | A few lines |

## Not checked

- Firefox, Safari, a phone or touch. On a phone, the on-screen keyboard can cover the popup while the code is typed.
- A screen reader.
- The real server: the PNG of the tests and of the browser page is made with Node's zlib in the layout of Go's, not by Go.
- Many large parcels during a drag (the delay, and the memory of the browser). Only one picture of 2000 x 2000 pixels was tried.
- "Reset colours" removes itself when pressed, so the focus goes to the page, as with "Remove parcel".
