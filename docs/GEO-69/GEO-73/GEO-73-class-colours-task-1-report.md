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

## Fixes after review

The findings of the review and of the browser check by the coordinator. Where this section differs from the text above, this one is right.

| Finding | Fix |
| --- | --- |
| 1, critical: the first change added "Reset colours" above the list. The list moved, the popup was not beside its row, and a scrolled list could close it in a drag | The button is in the row of "Colour the parcels". The row is always as high as a button (`h-10`, `pointer-coarse:h-11`) |
| 2: after "Reset colours", the focus was lost | It goes to the switch |
| 3: a colour that was left again while it loaded was shown for a moment | A loaded picture is not put on the map when the colours of the layer are wanted again |
| 4: the browser storage was written with each move | `useClassColours` stores 300 ms after the last change, and at once on `pagehide` and when the viewer closes |
| 5: missing tests | Another image keeps the colour; the numbers stay the same |
| 6: documents | The design and the README |

**The ticket must be corrected.** Its criterion and the approved design said "Reset colours is below the opacity slider". The fix of finding 1, as asked, puts it above the slider, in the row of the switch. I changed the design; the owner should know. In my own test of the last commit, the assertion "after the opacity slider" became "in the row of the switch".

Tests first: the new tests of findings 1 to 4 failed (`6 failed, 256 passed`), then `262 passed`. The two tests of finding 5 describe what already worked, so they passed at once. To see them fail, I broke the code for a moment (`2 failed`) and put it back.

Popup close and storage: the popup has no save of its own. The 300 ms go on after it closes, and `pagehide` and the close of the viewer store at once. A test closes the popup and waits for the value.

Browser, headless Edge. The reviewer's `cdp.mjs`, in a copy with the top of the clicked row added. Three parcels, panel 500 pixels high:

| Scrolled to | Before the fix (row top, popup) | After |
| --- | --- | --- |
| 0, 100, 150, 250 | the row moved 48 px down at the first change; the popup stayed where it was | the row did not move |
| 450 (the end) | `scrollTop` 450 became 498 and the popup closed | `scrollTop` stays 450, the popup stays open |

After the fix, the row and `scrollTop` were also the same after the standard code was typed again.

With the real viewer page: at 1100 and 480 pixels wide, the row is 40 pixels high with and without the button, and 44 with a touch screen (emulated). The button is on the same line, and the list does not move. After "Reset colours" the focus is on the switch. A drag of 40 moves wrote to the storage once. A reload right after a change kept the colour.

Final checks in `web/`: `npm test` `Tests 917 passed (917)`, `npm run lint` no messages, `npm run build` passes (`ImageView` 40.08 kB gzip; before the feature 35.30). Not checked, as before: Firefox, Safari, a real phone, a screen reader, the real server.
