# Layers sidebar, task 3: images, upload and download outside the list page

## Steps 1 to 3: failing tests

Added `web/src/shared/useImages.test.tsx` and `web/src/shared/saveImage.test.ts`.

`npm test` in `web/`, before the code:

```
FAIL  src/shared/useImages.test.tsx
Error: Failed to resolve import "./useImages.ts" from "src/shared/useImages.test.tsx". Does the file exist?
Test Files  2 failed | 8 passed (10)
     Tests  169 passed (169)
```

The second failed file is `saveImage.test.ts`, for the same reason (`./saveImage.ts` is missing).

## Step 4: code, and the list page on the hook

New in `web/src/shared/`: `useImages.ts`, `uploadRules.ts`, `UploadProgress.tsx`, `saveImage.ts`.
Changed: `ListPage.tsx` and `UploadForm.tsx` use the hook. `api.ts` has `UnreferencedReason`, `Placed.crs` can be null, and `Placed.reason` is new.

Choices:

- The running upload is checked with a ref, so two calls before a new render send only once.
- `ListPage` still loads the dialog code early, now in an effect on `loaded`.
- `startUpload` returns `null` for a refused and for a failed file. `UploadForm` calls `problemWith` again, so that it empties the file input only after a failed or good upload, as before.
- `saveImage`: a picker error other than `AbortError` gives `failed`. If `getFile()` fails, the file is not removed.
- The temporary download link has `download` = the original name.

## Step 5: all checks

`npm test`, `npm run lint`, `npm run build` in `web/`:

```
Test Files  10 passed (10)
     Tests  190 passed (190)
> oxlint            (no findings)
✓ built in 155ms
```

`ListPage.test.tsx` passes without a change.

The new tests also fail when a rule is broken on purpose (each change was then undone):

```
running check by state, not by ref  -> 1 failed: refuses a second upload in the same moment
an await before the picker          -> 1 failed: asks before any request, and writes the original as a stream
remove the file at any size         -> 4 failed: never removes a file with content ..., keeps the file when its size cannot be read
```

## Not checked

- Go code: not changed, so no Go checks.
- No real browser. The "Save as" window and the download are tested with stubs only.

## Open points

- **Check in a real browser (Task 8), Review Focus 4.** I am not sure that Chrome and Edge leave an existing file as it is when the user chooses it in "Save as". If the browser empties it at that moment, our code cannot keep the old content, and would then remove the empty file after a failed save. To check: save over a file with content, with the server stopped.
- **For Task 6.** The message "Wait until the running upload is finished." stays after the running upload succeeds, until the next choice or upload. The list page cannot show it, because its file input is disabled during an upload. A dropped file in the viewer can.

## Fixes after review

1. `useImages.ts`: a good upload now takes back "Wait until the running upload is finished.". A failed upload replaces it with its own error, as before. Another message stays. Three new tests in `useImages.test.tsx`.
2. New `web/src/list/UploadForm.test.tsx`: the file input keeps a refused file, and is empty after a failed request. The code of `UploadForm.tsx` did not change.

Before the fix:

```
× takes back the wait message when the running upload succeeds
     Tests  1 failed | 12 passed (13)
```

The other two new hook tests passed already: they guard what must stay.

With the `problemWith` branch of `UploadForm.tsx` removed for a moment:

```
× keeps a refused file
AssertionError: expected FileList{} to have a length of 1 but got +0
     Tests  1 failed | 1 passed (2)
```

After the fix, in `web/` (with Task 4 at 83090ee):

```
Test Files  11 passed (11)
     Tests  216 passed (216)
> oxlint            (no findings)
✓ built in 135ms
```

The open point "For Task 6" above is now solved. `saveImage.ts` and its test are unchanged: the reviewer confirms that Chrome empties an existing file when it is chosen, and the owner decides about the download. No Go checks and no real browser.
