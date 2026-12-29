# Tailwind, Task 5: the whole image

## What changed

- `ImageView`, `ImageDialog`, `ImagePage`, `PictureViewer` and `MapView` have Tailwind classes. No new component, no new package, no test changed.
- Component classes that stay in `styles.css`: `.message`, `.picture`, `.zoom` with its buttons, `.picture-message`. Also the keyframes `appear`.
- `note`, `sharp`, `loaded`, `pixelated`, `movable`, `image-page` and `map-target` stay on their elements. The class `placed` is removed: nothing uses it now.
- The place of a message at the bottom of the plain picture (`.picture > .picture-message`) is now utilities on the element: only that viewer uses it.
- Where the default of Tailwind differs, an arbitrary value keeps the old one: the backdrop (`rgb`, not a mix in `oklab`), the animation, the note (999px), the font sizes.
- `motion-safe:` turns the animation of the dialog off with reduced motion.
- `README.md` says where styles belong.

### A rule for an `img` logo in the map credit

The old rule `.picture img` also matched an `img` logo of `BASEMAP_ATTRIBUTION`, because the credit is inside the frame. So the logo lay over the text, in the middle of the credit. Without the rule, the logo moved into the line of text: the browser check found this. That is a visible change that the plan does not accept. So `styles.css` now has a rule for this logo alone, and it looks as before (0 other pixels).

For the same reason, `img` is removed from the `display: inline` rule: it had no effect on a positioned image.

The old look seems to be a fault: the logo covers text. The default credit has no logo. **For the owner:** to put the logo in the line of text, change `web/src/styles.css` like this:

1. In the rule `.map-target .ol-attribution img` in `@layer base`, delete `position`, `inset`, `margin` and `object-fit`. Keep `height: revert-layer`, and correct the comment above the rule.
2. At the end of the file, without a layer, add `.map-target .ol-attribution img { display: inline; }`. Do not add `img` to the `svg` rule: that rule changes `vertical-align`, and a logo keeps the `middle` of `ol.css`.

### Three findings of the Task 4 review

1. The line about `border` in the Task 4 report is corrected.
2. The comment about the `svg` logo is corrected.
3. `text-[1rem]` on the `h2` is removed. The comparison shows no difference.

## `styles.css` as a whole

Every class that it names is used in `web/src` or by OpenLayers (`ol-attribution`, `ol-uncollapsible`). Every theme colour is used.

## Checks

- `npm --prefix web test`: `Test Files 8 passed (8)`, `Tests 169 passed (169)`
- `npm --prefix web run lint`: exit 0, no warning
- `npm --prefix web run build`: exit 0, `MapView-*.js` is a separate file and the only one with `ol-viewport`. The CSS has no `url(` and no `@import`
- No Go checks: nothing in the backend changed.
- No new test: only styles changed, and jsdom does not load them.

### Comparison tool (62 states)

| Compared with | Pictures with other pixels | Boxes moved | Missing | Kinds of style differences |
| --- | --- | --- | --- | --- |
| `before` (before Tailwind) | 5, by 1 of 255: noise | 0 | 0 | 155 |
| `lead4` (after Task 4) | 4, by 1 of 255: noise | 0 | 0 | 18 |

The differences against `lead4`:

| Kinds | Difference | Reason |
| --- | --- | --- |
| 2 | New custom properties `--tw-numeric-spacing`, `--tw-leading` | Tailwind's variables. Only names |
| 16 | Border style and colour of the dialog on the phone size | `max-sm:border-0` sets only the width, the old `border: 0` also the style and colour. The width is 0 |

A run before the last change of `styles.css` had `wide-state-zoom-focus` with 20 pixels by 12 of 255, the known noise.

### Own browser check, old app against new

`tmp/t5/check.mjs` in the folder of the plan (not in Git) runs the same steps in headless Chrome on the build before Tailwind and on the new build, with its own server on port 8099 and a new data folder, and compares what it reads and the pictures.

| Check | How | Result |
| --- | --- | --- |
| Sharp picture over the transparent corner, page and dialog | `large.tif`: zoom, drag the corner into the frame, compare a 500 × 500 square that holds the diagonal edge | See "Fixes after the last review": the first sample could not fail |
| Sharp picture before `loaded`, and while a newer one loads | The script holds the `load` event back from React | Before: opacity 0, no background. Newer one: the old one stays, the new one is invisible. Same pixels |
| Cursor, drag and wheel, mouse and touch | Made taller by a test element, so that the page can scroll | `auto`, then `grab`, `grabbing` while pressed. Drag and wheel over the picture: `scrollY` stays 0, no text is selected. A wheel over the details scrolls (300) |
| Animation of the dialog, 1280 and 375 pixels | Computed style and `getAnimations()` | `appear`, 0.2 s, `ease-out`, from opacity 0. With reduced motion: none. Backdrop equal |
| Touch screen at 320, 639, 640, 641 and 768 pixels, map and plain picture, page and dialog | Boxes of all elements | Buttons 44 × 44 pixels. Boxes equal, except at 640 pixels: the accepted exception |
| Credit with an `img` and an `svg` logo, 1280 and 375 pixels | Boxes, styles and pixels | Equal |
| Tab key in the dialog, fitted and zoomed, map and plain | Order and focus outline | Equal. The picture of the focus differs in 5 pixels by 2: noise |

## Size of the CSS

| `index-*.css` | Bytes | gzip |
| --- | --- | --- |
| Before Tailwind | 7546 | 2.26 kB |
| After Task 4 | 15558 | 4466 bytes |
| After Task 5 | 15434 | 4485 bytes |

## Not checked

- Only Chrome, headless. Not Firefox, Safari or a real phone.
- Touch drag and mouse drag were made with Chrome's debug protocol, not by hand.
- Escape, a click outside the dialog and double-click: no code of them changed.
- `npm run dev`.

## Fixes after the last review

- `README.md` and `REQUIREMENTS.md` name the oldest browsers of Tailwind 4. `README.md` also names the keyframes of the dialog and the five classes without a style (checked: none has a selector in `styles.css` or in the built CSS, and tests read each one).
- `main` is narrow below 640 pixels (`width < 40rem`), like `max-sm:`.
- All declarations of the `img` logo are in the one rule in the base layer.
- The comment of the `svg` rule is corrected.
- `GEO-17-web-structure-summary.md` no longer says that Part 2 waits, also not in its open points.

### Checks

- `npm --prefix web test`: `Test Files 8 passed (8)`, `Tests 169 passed (169)`
- `npm --prefix web run lint`: exit 0, no warning
- `npm --prefix web run build`: exit 0, `index-*.css` 15414 bytes (4.46 kB gzip)
- No Go checks.

| Comparison tool, 62 states, against | Pictures with other pixels | Boxes moved | Missing | Kinds of style differences |
| --- | --- | --- | --- | --- |
| `before` | 3 (at most 20 pixels, by 1 of 255): noise | 0 | 0 | 155, as above |
| `lead5` | 4 (at most 20 pixels, by 2 of 255): noise | 0 | 0 | 0 |

Own check (`tmp/t5/check2.mjs`), on the build before Tailwind, the build of `f267297` and the new build:

| Check | Result |
| --- | --- |
| Padding of `main` at 639, 640, 641 pixels | Old and `f267297`: 20 16, 20 16, 32 24. New: 20 16, 32 24, 32 24. At 640 this is the accepted exception |
| Credit with an `img` and an `svg` logo, 1280 and 375 pixels | Boxes, styles and pixels equal to the old app and to `f267297` |
| Corner edge, old app against new, page and dialog | 0 of 250000 pixels differ |
| Control: the same square with the grey of the loaded picture switched off | 346 pixels differ on the page and 304 in the dialog, by up to 92 of 255, the same in the old app and the new. So the check can fail, and without the grey the blurry edge shows |

The instruction for the owner was tried once in a build that is not committed: the logo is in the line of text, after the `©`, and 12 × 12 pixels, as its `height="12"` says. `styles.css` was restored after that build.
