# Tailwind, Task 3: add Tailwind without a visible change

## Step 1: pictures of the old app

Done before this task, by the comparison tool in the folder of the plan (`.superpowers/sdd/…/visual`, not in Git). It has 62 states of the app, 1280 and 375 pixels wide, with pictures, boxes and computed styles. The same build of `5ce27c8` compared with itself: 3 pictures with up to 8 other pixels (by 1 of 255), no box and no style difference. That is the noise of the tool.

## Step 2: install

`npm --prefix web install --save-dev tailwindcss@^4.3.5 @tailwindcss/vite@^4.3.5`: `added 12 packages`, `found 0 vulnerabilities`. Both are at 4.3.5. No other package was added to `package.json`. `vite.config.ts` has the plugin.

## Step 3: `styles.css`

- `@import 'tailwindcss'`, then `@theme` with the colours of the plan and `--font-sans`. Every old variable is replaced. `--radius` is now `--radius-xl`, and `--radius-small` is `--radius-lg`.
- Element rules are in `@layer base`, class rules in `@layer components`.
- The three `.map-target .ol-attribution` rules have no layer, with a comment.
- The rules for `*` (box sizing) and `button, input` (`font: inherit`) are removed: Tailwind's reset has both.
- The `@keyframes` stay next to the rules that use them.

No class rule changed except for the variable names and `margin: auto` on the dialog.

## Step 4: what the reset removes

In the base layer, or on the dialog:

| Rule | Reason |
| --- | --- |
| `p { margin: 1em 0 }` | Space around messages (in the plan) |
| `.image-dialog { margin: auto }` | The dialog stays in the middle (in the plan) |
| `progress { border: revert; vertical-align: revert }` | Found by the comparison: the bar lost the look of the browser and became green on grey, not blue |
| `a { color: revert; text-decoration: revert }` | The text of a missing thumbnail keeps the link colour and underline |
| `html { -webkit-text-size-adjust: revert }` | The size of text on a turned phone stays as before |
| `html { -webkit-tap-highlight-color: revert }` | The flash on a tap stays as before |

The last three are not in the plan. The tool has no state that shows them.

## Step 5: documents

`REQUIREMENTS.md` section 6 has the row `Styles | Tailwind CSS 4`.

## Step 6: checks

- `npm --prefix web test`: `Test Files 8 passed (8)`, `Tests 169 passed (169)`
- `npm --prefix web run lint`: exit 0, no warning
- `npm --prefix web run build`: exit 0, `MapView-Dx4VfKnx.js` is a separate file and the only one with `ol-viewport`
- `go test ./...` (CGO_ENABLED=0): exit 0. `go vet ./...`: exit 0. `gofmt -l cmd internal`: no output
- The built CSS has no `url(...)` and no `@import`. The only address is `https://tailwindcss.com` in the licence comment, so nothing is loaded from another server.

### Comparison with the old app

First run: 8 pictures with other pixels. 5 of them were the progress bar (fixed, see Step 4), 3 were noise. Last run:

`62 pictures, 3 with other pixels, 0 boxes moved, 0 missing, 135 kinds of style differences`

The 3 pictures differ in 2 to 8 pixels, by 1 of 255: noise. The dialog is in the middle, messages keep their space and the credit on the map looks the same.

The 135 kinds of style differences that are left. None has a visible or usable effect:

| Kinds | Difference | Why it has no effect |
| --- | --- | --- |
| 36 | Custom properties: the old names are gone, the theme names are new | Only names. The colours are the same |
| 8 | `border-*-style: none` to `solid` | The reset sets `border: 0 solid`. The width is 0 |
| 1 | `tab-size: 8` to `4` | The app shows no tab characters |
| 2 | `font-family` on `html`; `line-height` on `html` and on the button inside the file input | `body` sets both, as before. The file input is invisible |
| 1 | `vertical-align: baseline` to `middle`, mostly on images, also on `svg` | The thumbnails are blocks, the viewer pictures are positioned and each icon is in a flex box. There this does nothing |
| 2 | `max-width: none` to `100%` on images | The thumbnails are already `width: 100%`. The viewer pictures have their own rules |
| 1 | `box-sizing` of the dialog backdrop | It has no size, padding or border of its own |
| 1 | `list-style-type: disc` to `none` on the list of the map credit | Its items already have `list-style: none` |
| 1 | `appearance: auto` to `button` on the buttons of the app and on the button inside the file input | The buttons of the app have their own border and background. The pictures are the same |
| 65 | The button inside the file input: size, border, padding, colours, font | The input has `opacity: 0` and covers the whole box. Its box did not change, so a click or a drop works as before |
| 17 | Text and border colour of the disabled file input | The same: it is invisible |

### Size of the CSS

| File | Before (`5ce27c8`) | After |
| --- | --- | --- |
| `index-*.css` | 7546 bytes (gzip 2.26 kB) | 12753 bytes (3697 bytes gzip) |
| `MapView-*.css` (OpenLayers) | 5263 bytes | 5263 bytes |

The growth is Tailwind's reset and theme. Tailwind also reads words in the source files as class names, so the file has 6 utilities that no element uses (`visible`, `static`, `grid`, `hidden`, `rounded`, `border`). None of them has the name of a class of the app.

## To know

- The corner radius is now in `rem` (0.75rem and 0.5rem), as the plan says. It is 12 and 8 pixels as before, but it grows if the user sets a larger text size in the browser.

## Not checked

- Only Chrome, headless. Not Firefox, Safari or a real phone. So the text size and the tap flash were not seen.
- Drag and drop of a file, keyboard order, a sharp picture over a transparent corner, widths other than 1280 and 375.
- A missing thumbnail (the `a` rule): no state of the tool shows it.
- `npm run dev`.
