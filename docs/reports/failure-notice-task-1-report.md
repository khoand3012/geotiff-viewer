# Failure notice, task 1: keep the downloads on the page

Plan: [failure notice](../superpowers/plans/2026-12-29-failure-notice.md). BASE `16d7307`.

## Steps 1 and 2: the hook tests

`web/src/shared/useDownloads.test.tsx`, the six tests of the brief.

`npm test -- src/shared/useDownloads.test.tsx`: `Test Files 1 failed (1)`, `Tests no tests`. The import of `./useDownloads.ts` does not resolve: the module did not exist.

## Steps 3 and 4: the hook

`web/src/shared/useDownloads.ts`. The ids that are being saved are in a ref too. The end of a save does nothing when its id is not there any more.

Same command: `Tests 6 passed (6)`.

## Step 7, done before step 5: the test of the bug

Written first, so that it could be seen to fail without the fix.

`npm test -- src/list/ListPage.test.tsx`: `Tests 1 failed | 54 passed (55)`. The failed one is `still says "Saving…" after the viewer is closed and opened again`: `Received element is not disabled`, `aria-busy="false"`.

## Steps 5 and 6: use it

- `useImages` returns `downloads` and `download`, and `remove` calls `forget`.
- `Row` in `ImagesTab.tsx` has no state. It gets `saving`, `failed` and `onDownload`.
- `downloadFailedText` is in `imageText.ts`.
- Test setups: the two new fields in the three fake `Images`. `ImagesTab.test.tsx` and the download test of `Sidebar.test.tsx` use the real `useDownloads()`. No assertion changed.

## Step 8: all checks

In `web/`, at the same time:

- `npm test`: `Test Files 18 passed (18)`, `Tests 390 passed (390)`
- `npm run lint`: `oxlint`, exit 0
- `npm run build`: `built in 518ms`, exit 0

## Not checked

- Go tests: no backend file changed.
- The browser: that is task 5.
- That `remove` calls `forget` has no test of its own yet. The hook test covers `forget`, and task 2 has `adds none when the image is deleted during the save`.

## Fixes after review

**1. No test failed without `forget(id)` in `useImages`.** New test in `useImages.test.tsx`, through the real `useImages` and `remove`: `ends the download of a deleted image, also when the save then fails`. With the line `forget(id)` removed for one run: `Tests 1 failed | 13 passed (14)`, `expected true to be false` at `downloads.has('1')`. With the line back: `Tests 14 passed (14)`. `useImages.ts` did not change.

**2. A rejected `saveImage` left "Saving…".** New test in `useDownloads.test.tsx`: `says "failed" when the save throws an error`. Before the fix: `expected 'saving' to be 'failed'`, and an unhandled rejection `broken`. The fix is `.catch(() => 'failed')` on the promise of `saveImage`, which is still called in the click itself. After: `Tests 7 passed (7)`.

All checks in `web/`, at the same time: `npm test` `Tests 392 passed (392)`, `npm run lint` exit 0, `npm run build` exit 0.

This replaces the third point of "Not checked": `forget` in `useImages` now has a test.
