# Web folders, Task 1: move the files

The sections were written together after the checks, not one after each step.

## Step 1: `Area` moved to `api.ts`

`Area` is now in `api.ts`. `view.ts` and `PictureViewer.tsx` import the type from it. `api.ts` imports nothing from the project.

## Step 2: tests before the move

`npm test`: `Tests 169 passed (169)`. `npx tsc -b`: no error.

## Step 3: files moved

21 files moved with `git mv` into `shared/`, `list/`, `image/`, `image/picture/` and `image/map/`, as in the plan. Paths corrected with `sed`, also in `App.tsx` and `App.test.tsx`. In the test files, only lines with a module path changed (checked with a filter on `git diff -M`: no other line).

## Step 4: tests, lint and build

- `npm --prefix web test`: `Test Files 8 passed (8)`, `Tests 169 passed (169)`
- `npm --prefix web run lint`: exit 0, no warning
- `npm --prefix web run build`: exit 0, `dist/assets/MapView-BIOFrP6o.js` is a separate file
- Test names (`fullName`, sorted) compared with the list from before the move: the same 169
- `go test ./...` (CGO_ENABLED=0): all packages ok. `go vet ./...`: exit 0. `gofmt -l cmd internal`: no output

## Step 5: the start file

`grep -l "ol-viewport" web/dist/assets/*.js` gives only `web/dist/assets/MapView-BIOFrP6o.js`.

## The mocks still take effect

A temporary script (not committed) did three checks.

1. All 12 literal paths in `vi.mock`, `vi.doMock`, `vi.doUnmock`, `import()` and `typeof import()` point to a file that exists.
2. One mock path at a time was set to a wrong path (the old one). The tests of that file then failed, so each mock is what the tests use. With the new path they pass.

| Mock | With the wrong path |
| --- | --- |
| `doMock` MapView in `beforeEach` | 14 passed, 7 failed |
| `doMock` MapView with a load error | 20 passed, 1 failed |
| `doMock` ImageDialog | 43 passed, 1 failed |
| `vi.mock` mapSetup | 0 passed, 10 failed |

3. No test depends on `vi.doUnmock`, so a wrong path there is silent. A temporary probe imported `ImageDialog.tsx` again after it: with the new path 44 passed; with the old path 1 failed (the mock stayed). So the new path removes the mock.

The files were restored after each run. The last `npm test` above ran on the restored files.

## Not checked

- No check in a real browser. The server was not started.

## For Task 2

`image/ImageView.test.tsx` imports `../list/ListPage.tsx`. The plan already leaves test files out of the lint rule.
