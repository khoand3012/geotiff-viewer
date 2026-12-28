# Folders for the web app: summary

28 December 2026. Branch `web-structure`, commits `d31ea55` to `3dfe934`, after `main` (`ba5bc49`). Not merged and not pushed.

[Plan](../superpowers/plans/2026-12-28-web-structure-tailwind.md). Only Part 1 is built. Part 2 (Tailwind) waits for the decision of the owner.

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
| Move the files. The type `Area` moved to `api.ts`, so the API code no longer depends on the zoom code | `9c390ba` | [Task 1](web-structure-task-1-report.md) |
| Lint checks the dependencies. README describes the folders | `453f3d7`, `d00aecb` | [Task 2](web-structure-task-2-report.md) |
| Fixes after the reviews of Task 2 | `9218424`, `4b4d891` | [Task 2, fixes](web-structure-task-2-report.md) |
| Corrections after the last review | `3dfe934` | [Task 2, last section](web-structure-task-2-report.md) |

## Checks

- **Same tests:** the same 169 web tests, by name, pass before and after the move. No assertion changed.
- **Same style sheet:** the built CSS is the same, byte for byte, before and after the move.
- **The lint rule:** each forbidden import in the plan was tried and fails, and the allowed ones pass. The lead repeated this with other imports.
- On `4b4d891`: all Go tests, `go vet`, 169 web tests, lint and build pass.
- **In a browser,** with the same build and temporary data: the list opens, an image without a CRS shows the plain picture and loads no map code, and `scene_c_utm.tif` opens on the map.
- Each task had an independent review, and the whole branch had one more: no Critical and no Important finding is open.
- `3dfe934` changed only one comment, the plan and a report.

**Not checked:** the browser check had no basemap, no image with a sharp picture (over 2048 pixels) and no phone size. The code of these parts did not change, only their import paths.

## Decisions made during the work

| Decision | Why | Cost if wrong |
| --- | --- | --- |
| OpenLayers is also forbidden in the files directly in `src` and `image` | The plan says that only `image/map` uses it. The table of the plan had missed this | Two patterns to delete |
| Imports against the arrows are blocked too, for example `picture` using `ImageDialog` | The plan says that the dependencies go one way | Some patterns to delete |
| The files directly in `image` are matched by name, `Image...` | The first pattern was wrong for later subfolders | A new file there with another name needs its own pattern |

## Open points

- `geotiff-viewer-map.html` still shows the old paths. The owner decides: make it again, keep it as an old picture, or delete it.
- Limits of the lint rule: it does not see `typeof import('...')`, a dynamic import with a template literal, or `import.meta.glob`. It does not check which file of `image` the list opens. The code uses the first one only in tests. README names these limits.
- Part 2 of the plan (Tailwind).
