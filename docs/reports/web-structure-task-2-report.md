# Web folders, Task 2: lint checks the dependencies

## Step 1: the rule

`web/.oxlintrc.json` now has `no-restricted-imports` as an error in `overrides`, with `regex` patterns (oxlint 1.99.0). The patterns match relative paths and `ol`, so a package with `list` or `map` in its name does not match.

- One override for each row of the table. A later override replaces an earlier one for the same file, so `image/picture` and `image/map` repeat `list`.
- Test files: a last override turns the rule off for `**/*.test.ts` and `**/*.test.tsx`.

## Step 2: proof

A probe script (in the temporary folder, not committed) writes one file at a time into a folder of `web/src`, runs `oxlint` on it and removes it. It tries each of the 12 forbidden pairs of the table with `import`, `import type` and `import()`.

Before the rule, every case was clean (`exit=0`). With the rule:

| Files | Forbidden import | `import` | `import type` | `import()` |
| --- | --- | --- | --- | --- |
| `shared` | `../list/ListPage.tsx` | error | error | error |
| `shared` | `../image/ImageView.tsx` | error | error | error |
| `shared` | `ol/Map.js` | error | error | error |
| `image` | `../list/ListPage.tsx` | error | error | error |
| `image/picture` | `../../list/ListPage.tsx` | error | error | error |
| `image/picture` | `../map/mapSetup.ts` | error | error | error |
| `image/picture` | `ol/Map.js` | error | error | error |
| `image/map` | `../../list/ListPage.tsx` | error | error | error |
| `image/map` | `../picture/view.ts` | error | error | error |
| `list` | `../image/picture/view.ts` | error | error | error |
| `list` | `../image/map/mapSetup.ts` | error | error | error |
| `list` | `ol/Map.js` | error | error | error |

Also errors: `export { } from`, `export * from`, `import 'ol/ol.css'`, `from 'ol'`, and a `.tsx` file.

Also clean, as they must be: the two test files (`.test.ts`, `.test.tsx`) with forbidden imports, the lazy `import('../image/ImageDialog.tsx')` in `list`, the two viewers in `image`, `ol` in `image/map`, `shared` in `image/picture`, and `npm run lint` on the real code (`exit=0`, no warning).

**Limit:** the rule does not see the type `typeof import('...')` (`exit=0`). `README.md` says so. The code uses it only in one test file, which is not checked anyway.

## Step 3: documents

- `README.md`: a section "Web folders" under "Development", with the folder tree, the dependency rule and the limit.
- First plan: the paths in the four `web/src` rows of the file table. Its task sections keep the old paths, because they describe the past.
- Task 1 report: "21 files moved" corrected to 19 (from the review of Task 1).

The README text first said more than lint checks. A second probe gave `exit=0` for `ol` in `src/image/zzprobe.ts` and `src/zzprobe.ts`, and for `import('../image/ImagePage.tsx')` in `list`. The README now names these gaps.

## Step 4: tests, lint and build

- `npm --prefix web test`: `Test Files 8 passed (8)`, `Tests 169 passed (169)`
- `npm --prefix web run lint`: exit 0, no warning (run again after the last README change)
- `npm --prefix web run build`: exit 0, `dist/assets/MapView-BIOFrP6o.js` is a separate file; it is the only file with `ol-viewport`
- `go test ./...` (CGO_ENABLED=0): exit 0. `go vet ./...`: exit 0. `gofmt -l cmd internal`: no output

## Concern for the owner

The table of the plan does not forbid `ol` in the files directly in `src/image` (or in `src`), but the plan calls `image/map` "the only part with OpenLayers". I built the table as it is. One more pattern in the `src/image/**` override would close the gap. It needs `image/map` to keep its own override, which it has.

## Not checked

- No check in a real browser. The server was not started. No source file of the app changed.
- The rule covers relative paths and `ol`. The code has no other import form (no path alias).

## Step 5: commit

`chore: check the dependencies between the web folders`, only the files of this task. `CLAUDE.md` and `.claude/` stay uncommitted.
