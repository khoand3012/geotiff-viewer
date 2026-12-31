# Choose the colours of the land classes: design

Date: 31 December 2026. Status: **approved by the owner**. Ticket GEO-73.

It adds to the [design of the parcel colours](GEO-69-parcel-colours-design.md). There, the four colours are fixed.

## Goal

The user clicks a category in the NDVI tab, a colour wheel opens, and the user gives this class any colour. The map and the list show it at once.

Not in this work: names for sets of colours, colours for each parcel or image, colours that are shared between users, and other class limits.

## What the user sees

```
 v S2B_...20241127   0.56          +----------------------+
     [blue]  Water 0%        --->  | Water                |
     [tan]   Bare soil... 4%       |     ( wheel )        |
     [lime]  Thin... 28%           | Brightness ----o--   |
     [green] Dense plants 68%      | Code  [#2563eb]      |
                                   +----------------------+
```

- Each category with a colour square is a button. Its name for a screen reader says what it does, for example "Change the colour of Water".
- The popup has the wheel (hue and saturation), a slider for the brightness, and a field for the code of the colour. A code that is not complete or not valid changes nothing.
- A click outside, Escape or a second click on the category closes the popup. Escape closes only the popup, not the viewer. The focus goes back to the category.
- The popup also closes when Tab leaves it at either end, when the list scrolls, when its row goes away (a removed parcel, for example), and when the tab or the sidebar is hidden.
- A colour is for that class in **all** parcels and images.
- The map changes while the user drags.
- "Reset colours", in the row of the switch "Colour the parcels", brings back the four standard colours. It is there only when a colour was changed. The row has room for it at all times: a list that moves would leave the popup beside the wrong row, or close it.
- The browser remembers the colours for the next visit, as it does for the basemap. If the browser refuses to store them, they last until the viewer closes.

## The library

The owner chose a real colour wheel in place of the picker of the browser.

| | `@uiw/react-color-wheel` | React Aria (`ColorWheel`) | `@jaames/iro` |
| --- | --- | --- | --- |
| Form | A filled wheel | A ring for the hue, with a square inside | A filled wheel |
| Added to the page, compressed | 3 kB | 48 kB | 10 kB |
| Keyboard | No | Yes | No |
| Last release | December 2026 | December 2026 | 2022 |
| Licence | MIT | Apache 2.0 | MPL 2.0 |

**Choice: `@uiw/react-color-wheel`.** It is the wheel that the owner asked for, and it is small. It was tested with React 19. Built, the whole feature adds about 5 kB compressed to the page: the wheel is about 3 kB of it.

Its limits, and what we do:

- **The wheel does not work with the keyboard.** The code field and the brightness slider do, so every colour can be reached without a mouse. The wheel itself is left out of the order of the Tab key, because it would do nothing there.
- It has new releases almost every day. We take a version that is at least two weeks old, and fix the exact version, also of its helper packages.
- It needs `@babel/runtime`, a small helper package.

**Rejected:** React Aria is the better choice if the wheel itself must work with the keyboard. It costs 45 kB more, and it is a ring.

## How it works

1. **The server does not change.** It still sends the standard colours in `picture.colors`.
2. The picture is a PNG with a table of 5 colours: transparent and the four classes. A new function in `web/src/image/map/` replaces the four colours in the table and its check number (CRC). The pixels are not touched, so no class can move or mix.
3. `ImageView` holds the changed colours, only those that differ from the standard. The list and the map use the same values, so they cannot differ.
4. When only the colours of a picture change, the old picture stays on the map until the new one is ready. Without this, the parcel would blink. While one picture is made ready, only the newest colour waits; the ones between are left out.
5. The popup uses the `popover` attribute of the browser. The viewer is a `<dialog>`, and a popup outside it could not be clicked.
6. The popup keeps hue and saturation by itself while it is open. Else a brightness of 0 (black) would lose them.

**Rejected:**

- Send the colours to the server: each change would calculate the parcel again.
- Paint each pixel again in the browser: more code, and four times more memory for the work.

Measured in Chromium, for one change: under 1 ms for the table; about 35 ms to show a picture of 2000 x 2000 pixels, and 100 ms for the largest one (4096 x 4096).

## Known limits

- The user can choose colours that are alike, or white on a bright image. The app does not stop this. The names of the classes stay next to the colours.
- With many large parcels, the map can follow the wheel with a delay.
- The colours are kept in one browser. Another computer has the standard ones.

## Ticket

One Story under GEO-69: **Choose the colour of a land class**

"As a user, I want to choose the colour of each land class, so that I can see the classes well on my image."

Acceptance criteria:

- A click on a category opens the popup with its present colour. The wheel, the slider and the code each change it.
- The square and the map show the new colour in every parcel and for every image, without a request.
- The parcel does not blink during a change, and the numbers do not change.
- "Reset colours" brings back the four standard colours.
- The colours are still there after the page is loaded again. Stored values that are not valid are ignored.
- Every colour can be set with the keyboard only. Escape closes the popup and not the viewer.
- It works in a window of 480 pixels.
- Web tests, lint and build pass. README and the design of the parcel colours are updated.

Tests first: the colour table (exact pixels before and after, and a PNG without the expected table stays as it is); the stored colours; the popup; no blink in `setPictures`. Then a check in the browser and a review.

Commit: `feat: the user chooses the colours of the land classes`
