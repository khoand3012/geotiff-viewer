# Folders for the web app: summary

28 December 2026. Branch `web-structure`, commits `e1eedf7` to `6de15c4`, after `main` (`ff89d22`).

[Plan](../GEO-2-web-structure-tailwind-plan.md). This summary covers Part 1. Part 2 (Tailwind) was built later: see [GEO-18-web-tailwind-summary.md](../GEO-18/GEO-18-web-tailwind-summary.md).

## What was built

The files of `web/src` are in folders by what the user sees, and lint blocks imports against the planned direction. The app looks and works the same.

| Folder | Holds |
| --- | --- |
| `shared/` | API calls, `LoadBoundary`, `bandCount`. Uses no other folder |
| `list/` | The start page and the upload form |
| `image/` | The whole image: details, dialog and page |
| `image/picture/` | The plain picture with zoom and pan |
| `image/map/` | The world map, the only part with OpenLayers |

| Part | Commits | Report |
| --- | --- | --- |
| Move the files. The type `Area` moved to `api.ts`, so the API code no longer depends on the zoom code | `0cbd972` | [Task 1](GEO-17-web-structure-task-1-report.md) |
| Lint checks the dependencies. README describes the folders | `af804dc`, `b020ab4` | [Task 2](GEO-17-web-structure-task-2-report.md) |
| Fixes after the reviews of Task 2 | `db66428`, `ae8890e` | [Task 2, fixes](GEO-17-web-structure-task-2-report.md) |
| Corrections after the last review | `6de15c4` | [Task 2, last section](GEO-17-web-structure-task-2-report.md) |

## Checks

- **Same tests:** the same 169 web tests, by name, pass before and after the move. No assertion changed.
- **Same style sheet:** the built CSS is the same, byte for byte, before and after the move.
- **The lint rule:** each forbidden import in the plan was tried and fails, and the allowed ones pass. The lead repeated this with other imports.
- On `ae8890e`: all Go tests, `go vet`, 169 web tests, lint and build pass.
- **In a browser,** with the same build and temporary data: the list opens, an image without a CRS shows the plain picture and loads no map code, and `scene_c_utm.tif` opens on the map.
- Each task had an independent review, and the whole branch had one more: no Critical and no Important finding is open.
- `6de15c4` changed only one comment, the plan and a report.

**Not checked:** the browser check had no basemap, no image with a sharp picture (over 2048 pixels) and no phone size. The code of these parts did not change, only their import paths.

## Decisions made during the work

| Decision | Why | Cost if wrong |
| --- | --- | --- |
| OpenLayers is also forbidden in the files directly in `src` and `image` | The plan says that only `image/map` uses it. The table of the plan had missed this | Two patterns to delete |
| Imports against the arrows are blocked too, for example `picture` using `ImageDialog` | The plan says that the dependencies go one way | Some patterns to delete |
| The files directly in `image` are matched by name, `Image...` | The first pattern was wrong for later subfolders | A new file there with another name needs its own pattern |

## Open points

- `geotiff-viewer-map.html` showed the old paths. Done on 28 December 2026: it was made again from the new code.
- Limits of the lint rule: it does not see `typeof import('...')`, a dynamic import with a template literal, or `import.meta.glob`. It does not check which file of `image` the list opens. The code uses the first one only in tests. README names these limits.
