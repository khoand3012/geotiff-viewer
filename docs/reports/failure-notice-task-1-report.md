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
