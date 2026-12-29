# Failure notice, task 2: the failures and the notice

Written after the steps were done, not one section between each.

## Steps 1 and 2: tests of the failures

Added `describe('failures')` to `useImages.test.tsx`, and a `mockReset` of `saveImage` in `beforeEach`.

`npm test -- src/shared/useImages.test.tsx`: `Tests 9 failed | 14 passed (23)`, because `failures` was undefined.

## Steps 3 and 4: `useImages`

`failures`, `dismissFailure` and `dismissFailures`. The same command: `Tests 23 passed (23)`.

## Steps 5 to 7: the notice

`FailureNotice.test.tsx` first failed: the module did not exist (`no tests`, 1 file failed). Then added `FailureNotice.tsx`.

## Steps 8 and 9: fake `Images` and all checks

Three new fields in the fake `Images` of `ImageView.test.tsx`, `ImagesTab.test.tsx` and `Sidebar.test.tsx`.

- `npm test`: `Test Files 19 passed (19)`, `Tests 405 passed (405)`, exit 0
- `npm run lint`: exit 0, no findings
- `npm run build`: `built in 484ms`, exit 0

## Choices

- A download that fails while the server deletes the image: `remove` also drops that failure. Extra test: `removes one that was added while the server deleted the image`.
- `adds none when the image is deleted during the save` and the test above use the real `useImages.remove`.
- `download` in `Images` is now a wrapper: it removes the old failure, then calls the download of `useDownloads` with nothing awaited.
- `role="alert"` is on the text, not on the box, so the close button is not read as part of the message.
- The notice is 3rem above the bottom (`bottom-12`).

## Not checked

- The look in a browser: the notice is not on the screen before tasks 3 and 4. This includes the height above the credit, long names, narrow windows and scrolling of a high stack. Task 5 checks these.
- As only the messages take the pointer, a high stack scrolls with the wheel or a finger on a message, or with the keyboard. Its scroll bar probably cannot be dragged.
- No backend checks: only `web/` changed.
