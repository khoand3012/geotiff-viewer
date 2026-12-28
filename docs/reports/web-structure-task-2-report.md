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

## Changes after the first commit

The lead decided to close the `ol` gap of the concern above: the plan says that `image/map` is the only part with OpenLayers, so the table was incomplete.

**Change in `web/.oxlintrc.json`:**

- The top-level `rules` now forbid `ol`. This covers the files that no override matches, such as `App.tsx` and `main.tsx`. No glob for the files directly in `src` is needed, so none can replace the patterns of a subfolder.
- The `src/image/**` override forbids `ol` too. The `src/image/map/**` override comes later and replaces it, so `ol` stays allowed there.

**Proof** (`ol/Map.js`; a line added to the real file for a moment, then the file restored):

| File | `import` | `import type` | `import()` |
| --- | --- | --- | --- |
| `src/App.tsx` | clean, then error | clean, then error | clean, then error |
| `src/main.tsx` | clean, then error | clean, then error | clean, then error |
| `src/image/ImageView.tsx` | clean, then error | clean, then error | clean, then error |

"Clean" is the run before the change (`exit=0`), "error" the run after it (`exit=1`). `import 'ol'` in `App.tsx` also fails now.

Still clean after the change: `ol` in `MapView.tsx`, `mapSetup.ts`, a new file in `image/map` and in a subfolder of it, and `App.test.tsx`.

The first probe ran again: all 12 pairs fail with `import`, `import type` and `import()`, the other forms and the allowed cases give the same results as before (`typeof import()` is still not seen).

**Documents:** the sentence in `README.md` about what lint does not check no longer names `ol`. The table of Task 2 in the plan has the two new rows. The "Concern for the owner" above is closed.

**Checks:** web tests `Tests 169 passed (169)`; lint exit 0, no warning; build exit 0 with `MapView-BIOFrP6o.js` separate and the only file with `ol-viewport`; `go test ./...` and `go vet ./...` exit 0; `gofmt -l cmd internal` no output.

**Not checked:** `web/vite.config.ts` is now also covered by the top-level rule; no probe was run on it.

## Fixes after review

**1. Imports against the arrows (Important).** More patterns in the same `no-restricted-imports` rule:

- `shared`, `list`, `image`, `picture` and `map` may not import `App` or `main`: `^\.\.?/(.*/)?(App|main)(\.[jt]sx?)?$`. Unlike the suggested pattern, it matches relative paths only, also without the ending.
- `picture` and `map` may not import a file directly in `image`: `^\.\./(\.\./image/)?[^./][^/]*$`. The suggested pattern needed a `.ts` or `.tsx` ending and missed `../../image/ImageView.tsx`.

A second probe script ran before and after the change, each case one file:

| Files | Forbidden import | `import`, `import type`, `import()` before | after |
| --- | --- | --- | --- |
| `picture`, `map` | `../ImageDialog.tsx`, `../ImageView.tsx`, `../ImagePage.tsx` | clean | error |
| `shared`, `list`, `image` | `../App.tsx`, `../main.tsx` | clean | error |
| `picture`, `map` | `../../App.tsx`, `../../main.tsx` | clean | error |

Also clean before and errors after (`import()` only): `../ImageView`, `../../image/ImageView.tsx` and `../App`. In total 51 cases went from `exit=0` to `exit=1`.

Still clean after the change: `../../styles.css`, `../../shared/...` and `./...` in `picture` and `map`; `./ImageView.tsx`, `../shared/api.ts` and `./picture/view.ts` in `image`; `App`, `ImagePage` and `ListPage` from a file directly in `src`; and a test file with forbidden imports.

The earlier runs again: the output of the first probe is the same as after the last commit (12 pairs fail with all three forms), the `ol` cases give the same results, and `npm run lint` on the real code is clean.

**2. The diagram (Minor).** `README.md` and the plan now show `App` loading `image` (`image/ImagePage`). `README.md` also says that no import goes against an arrow. The two new rows are in the table of Task 2 in the plan.

**3. The limits (Minor).** The sentence in `README.md` now also names a dynamic import with a template literal and `import.meta.glob`. I did not probe these two; they come from the review.

**Checks:** web tests `Tests 169 passed (169)`; lint exit 0, no warning; build exit 0 with `MapView-BIOFrP6o.js` separate and the only file with `ol-viewport`; `go test ./...` and `go vet ./...` exit 0; `gofmt -l cmd internal` no output.

**Not checked:** paths that no code here uses, such as `/src/App.tsx` or `./../ImageView.tsx`, are not matched by the patterns.

## Fixes after review, second round

**Finding (Important):** the pattern `^\.\./(\.\./image/)?[^./][^/]*$` read every `../x` as a file directly in `image`, which is wrong in a subfolder of `picture` or `map`.

**Fix (decision of the lead):** both overrides now match these files by name at any depth: `^(\.\./)+(image/)?Image[A-Z]\w*(\.[jt]sx?)?$`. A new file directly in `image` needs a name like `ImageXyz`, or its own pattern. The config comment and the limits sentence of `README.md` say so.

**Proof**, with probe files in `src/image/map/layers/` and `src/image/picture/parts/`, each with `import`, `import type` and `import()`:

| From the subfolder | Import | Must | Before | After |
| --- | --- | --- | --- | --- |
| `map/layers` | `../mapSetup.ts` | pass | error | clean |
| `picture/parts` | `../view.ts` | pass | error | clean |
| `map/layers` | `../../ImageView.tsx` | fail | clean | error |
| `picture/parts` | `../../ImageView.tsx` | fail | clean | error |

Also clean before and errors after, from both subfolders (`import()` only): `../../ImageDialog.tsx`, `../../ImagePage.tsx`, `../../ImageView` and `../../../image/ImageView.tsx`.

Clean before and after: `../../shared/api.ts` from `picture` and `map`, and `../../../shared/api.ts` from both subfolders. `../imageGrid.ts` passes after the change, so the match respects case.

**Earlier runs again:** the output of the first and of the second probe is the same as after the last commit, so all earlier allowed and forbidden pairs behave as before. The `ol` run gives 10 errors and the same 5 clean cases.

**Cleanup:** the probe files and folders are deleted. `git status` showed only `README.md`, `web/.oxlintrc.json` and the owner's `CLAUDE.md` and `.claude/`.

**Checks:** web tests `Tests 169 passed (169)`; lint exit 0, no warning; build exit 0 with `MapView-BIOFrP6o.js` separate and the only file with `ol-viewport`; `go test ./...` and `go vet ./...` exit 0; `gofmt -l cmd internal` no output.

**Limit, not probed:** a file inside `picture` or `map` with a name like `ImageXyz`, imported with `../` from a subfolder of it, would be blocked. There is no such file today.

## Fixes after the branch review

Four text corrections. No pattern and no code changed.

1. `web/.oxlintrc.json`: the comment above `overrides` now also says that a file named like `ImageXyz` inside `picture` or `map` is blocked when a subfolder imports it with `../`.
2. Plan, table of Task 2: the row for `picture` and `map` says that the files directly in `src/image` are matched by name, `Image*`.
3. Plan: "What gets better" is now about the state before Part 1 (23 files in `src`, counted at `d31ea55`). `api.ts` has 131 lines (`wc -l`), not 126.
4. Plan, Task 4 "Files": `LoadBoundary.tsx` removed. Checked: its only class is `message`, which Step 2 keeps.

**Only comments and text changed:** `git diff` of the commit's files shows one added comment line in the config and four changed lines in the plan, besides this section.

**Checks:** web tests `Tests 169 passed (169)`; lint exit 0, no warning; build exit 0 with `MapView-BIOFrP6o.js` separate; `go test ./...` and `go vet ./...` exit 0; `gofmt -l cmd internal` no output.
