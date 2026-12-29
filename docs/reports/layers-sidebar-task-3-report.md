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

## Download: check first

The owner decided on 29 December 2026 (design, commit 0048bf2): check first, then ask.

`saveImage.ts`, with the "Save as" window: a `HEAD` request first, with a limit of 4 seconds. When it fails, the result is `failed` and no window opens. Then the window, the download and the write, as before. Without the window, nothing changed. The comments now say that the browser empties an existing file when the user confirms the window. `removeIfEmpty` stays.

This replaces the brief's rule "the picker is called before any fetch", and the open point on Review Focus 4 above. A download that breaks partway still loses a replaced file (design, "Known limits").

Test first, on the old code:

```
× checks the file, then asks, then writes the original
× opens no window when the check fails: the request fails
× opens no window when the check fails: the server answers with an error
× opens no window when the check has no answer after 4 seconds
× does not download when the user cancels
× fails when the browser refuses the window
     Tests  6 failed | 10 passed (16)
```

The stream test (review finding) and the long download test are guards, so the code was broken on purpose and then restored:

```
read response.blob() first       -> 3 failed, among them: writes each part as it arrives
4 second limit on the GET too    -> 1 failed: does not stop a long download with the time limit of the check
```

After the change, in `web/` (with Task 5 at 55671e9):

```
Test Files  13 passed (13)
     Tests  263 passed (263)
> oxlint            (no findings)
✓ built in 159ms
```

Not checked: no real browser. So the window after a slow check, and the emptied file, are not tried. No Go checks (no Go change). That the server answers `HEAD` follows from Go's router, where a `GET` pattern also matches `HEAD`; no test here shows it.
