# Tailwind for the web app: summary

28 December 2026. Branch `web-tailwind`, commits `dc60749` to `fe5f3ae`, after `main` (`5ce27c8`).

[Plan, Part 2](../GEO-2-web-structure-tailwind-plan.md) · [Summary of Part 1, the folders](../GEO-17/GEO-17-web-structure-summary.md)

## What was built

All components of the web app use Tailwind CSS 4. The app looks the same. `styles.css` went from 630 to 244 lines. It has only the theme colours, the base rules, four shared classes (`message`, `picture`, `zoom`, `picture-message`), the animation of the dialog and the rules for OpenLayers.

| Part | Commit | Report |
| --- | --- | --- |
| Add Tailwind, with the colours of the app | `dc60749` | [Task 3](GEO-18-web-tailwind-task-3-report.md) |
| Convert the list and the upload form | `b43d42b` | [Task 4](GEO-18-web-tailwind-task-4-report.md) |
| Convert the whole image: dialog, page, plain picture, map | `f267297` | [Task 5](GEO-18-web-tailwind-task-5-report.md) |
| Fixes after the last review | `fe5f3ae` | [Task 5, last section](GEO-18-web-tailwind-task-5-report.md) |

Commit `3cf558e` is also on this branch: the workflow now runs only the checks of the part that changed. The owner asked for it during the work.

## Checks

- **Same look:** a tool compared the app before Tailwind with `fe5f3ae` in 62 states (list, upload, errors, dialog, map, hover, focus, reduced motion; 1280 and 375 pixels wide). No element moved or changed its size. The pictures differ in at most 20 pixels, by 2 of 255 or less. Two runs of the same build differ as much.
- **Same behaviour,** old app against new: sharp picture over a transparent corner, drag and wheel, touch sizes, order of the Tab key, dropping a file.
- On `fe5f3ae`: 169 web tests, lint and build pass. No test changed. OpenLayers is only in the `MapView` file.
- **In a browser** on `fe5f3ae`: upload, list, zoom, double-click, Escape and a click outside the dialog, plain picture and map. The development server also shows the styles.
- Every task had an independent review, and the whole branch had one more. No Critical and no Important finding is open.
- No Go checks: no backend file changed.

**Not checked:** Firefox, Safari and a real phone. The upload bar and the file box are the parts to look at first there.

## What is different

| Difference | Why |
| --- | --- |
| The app needs Chrome 111, Safari 16.4 or Firefox 128, or later | Tailwind 4 needs them. It is in the README |
| The narrow layout starts below 640 pixels, not at 640 | Tailwind's own limit. Accepted in the plan |
| Hover styles of converted elements work only on devices that can hover | Tailwind's default. Accepted in the plan |
| Round corners grow with the text size of the browser | Tailwind measures them in `rem`. With the normal text size they are the same |
| The main style file has 15.4 kB in place of 7.5 kB (4.5 kB in place of 2.3 kB compressed) | Tailwind's base styles |

## Decisions made during the work

| Decision | Why | Cost if wrong |
| --- | --- | --- |
| Tailwind only, no CSS Modules | Decision of the owner | - |
| A tool compared the look, in place of screenshots by eye | It also finds differences that an eye misses, for example the colour of the upload bar | None. The tool is not in Git |
| Tailwind's reset is undone for links, the upload bar and two settings for phones | They looked or worked differently after the reset | A few rules to delete |
| The table of checks in the workflow does not name `Makefile`, `.env.example` and `.gitattributes`. The last review suggested it | The rule already says: when you are not sure, run both | One row in the table |

## Open points

- **A logo in the map credit covers the text.** This was so before Tailwind. The owner decided on 28 December 2026 to leave it: no logo is needed. The Task 5 report says how to change it.
- `geotiff-viewer-map.html` showed the old file paths. Done on 28 December 2026: it was made again from the new code.
