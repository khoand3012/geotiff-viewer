# Tailwind, Task 4: the list and the upload form

## What changed

- `ListPage.tsx` and `UploadForm.tsx` have Tailwind classes. The sections "Upload" and "List" of `styles.css` are removed, also their parts in the media queries. `.message` stays.
- The three lines under the name on a card share one constant, `detail`. No new component, no new package, no test changed.
- The comment about the invisible file input is now on the element.
- Where the default of Tailwind differs, an arbitrary value keeps the old one: the transitions (0.2 s with `ease`), the font sizes (`text-sm` would also set the line height), the spinner (`rounded-[50%]`, 0.8 s and 3 s).

Three findings of the Task 3 review:

1. The credit of the basemap with a logo (`BASEMAP_ATTRIBUTION`). Checked in the browser with four images and one `svg`: the reset put each on its own line, made `height="12"` 19.2 pixels high and moved the `svg`. Fixed. `display: inline` and `vertical-align: baseline` for `svg` have no layer. `height: revert-layer` for images is in `@layer base`, because only there it brings the attribute back. `vertical-align` and `max-width` of images need no rule: `ol.css` sets both. All boxes and styles of the credit are now as before Tailwind, at 1280 and 375 pixels.
2. Three rows of the difference table in the Task 3 report are corrected.
3. The status line of the plan says that Part 2 is approved.

## Checks

- `npm --prefix web test`: `Test Files 8 passed (8)`, `Tests 169 passed (169)`
- `npm --prefix web run lint`: exit 0, no warning
- `npm --prefix web run build`: exit 0, `MapView-*.js` is a separate file and the only one with `ol-viewport`
- No Go checks: nothing in the backend changed.

### Comparison tool (62 states)

| Compared with | Pictures with other pixels | Boxes moved | Missing | Kinds of style differences |
| --- | --- | --- | --- | --- |
| `before` (before Tailwind) | 4, by 1 of 255: noise | 0 | 0 | 147 |
| `lead3` (after Task 3) | 3 (see below) | 0 | 0 | 12 |

The 3 pictures against `lead3`: two differ by 1 of 255. `wide-state-zoom-focus` differs in 20 pixels by up to 12 of 255. It is in the dialog, which this task did not change, and the same state shows no difference against `before`.

The differences against `lead3` (147 against `before` are these 12 and the 135 of the Task 3 report):

| Kinds | Difference | Reason |
| --- | --- | --- |
| 11 | New custom properties (`--spacing`, `--tw-*`, `--font-weight-*`, `--leading-snug`, `--animate-spin`) | Tailwind's variables. Only names |
| 1 | `background-position: 0px 0px` to `0% 0%` on the delete button | `bg-transparent` sets only the colour. The button has no background picture |

### Own browser check, old app against new

A script in headless Chrome ran the same steps on a build of `5ce27c8` and on the new build.

| Check | Result |
| --- | --- |
| Boxes of all elements at 320, 375, 639, 640, 641, 800 and 1920 pixels, with the list and during an upload | Equal, except at 640 pixels: the Upload button does not fill the row. This is the accepted exception. The box of the turning spinner differs by its angle |
| Tab key, without and with a chosen file: order and focus outline, also of the file box | Equal |
| Drop a file on the middle and near two corners of the box; drop during an upload | Equal. The file name shows; during an upload nothing changes |
| Transitions and spinner, with and without reduced motion | Equal. Spinner 0.8 s, 3 s with reduced motion; no transitions with reduced motion |
| Button heights with a touch screen at 375 pixels | 44 pixels, as before |

## Size of the CSS

| `index-*.css` | Bytes | gzip |
| --- | --- | --- |
| Before Tailwind | 7546 | 2.26 kB |
| After Task 3 | 12753 | 3697 bytes |
| After Task 4 | 15558 | 4466 bytes |

The class rules of the whole image are still there, next to the new utilities. Task 5 removes most of them. Tailwind also makes utilities from words in the source files: `invisible` (from the comment about the file input), `visible`, `static`, `hidden` and `rounded` are used by no element. `border` is used by the list.

## Not checked

- Only Chrome, headless. Not Firefox, Safari or a real phone.
- The drop was made with the drag events of Chrome's debug protocol, not with a mouse from the desktop.
- Hover on a real touch screen. Tailwind applies hover only on devices that can hover (accepted exception).
- `npm run dev`.
