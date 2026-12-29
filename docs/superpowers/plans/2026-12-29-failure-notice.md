# Failure Notice Implementation Plan

> **For agentic workers:** built with the project skill [build-plan](../../../.claude/skills/build-plan/SKILL.md), task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the user always sees when an upload or a "Save as" download fails, also when the tab Images is hidden or the viewer is closed.

**Architecture:** the state of the downloads moves from the row to the page, in a new hook that `useImages` uses. `useImages` also holds the failures that the user has not closed. One small component shows them, in the viewer and on the list page.

**Tech Stack:** React 19, TypeScript, Tailwind, Vitest with Testing Library. No new package.

**Spec:** [Notice for failed uploads and downloads](../specs/2026-12-29-failure-notice-design.md)

Status: **approved by the owner**, 29 December 2026. After tasks 3 and 4, the owner chose a toast at the bottom right for every failure. Task 6 builds that, and replaces the rules of tasks 2 to 4 about when a notice is left out. It is done before task 5.

## Global Constraints

- Work on the branch `failure-notice`, made from `main`. Its first commit has the design and this plan.
- No new package, no state library, no React context. No change to the server.
- `saveImage` is called in the click itself, with nothing awaited before it.
- Upload text: `{name} could not be uploaded.` and then the present message. Download text: `{name} could not be downloaded. Please try again.`
- The notice never moves the map, changes the tab or takes the focus, and it has no time limit.
- A refused file has no notice.
- The import rules of `web/.oxlintrc.json` stay: `shared` uses neither `list` nor `image`.
- Present tests keep their assertions. Only their setup may change, where state has moved. The one exception is the test of `reveal` in `Sidebar.test.tsx`, see task 3.
- Comments and texts are in short, simple English, as in the present code.
- Checks for each task: `npm --prefix web test`, `npm --prefix web run lint` and `npm --prefix web run build`.

## Review Focus

1. A toast is open when the user opens or closes the viewer: it stays, exactly once (task 6).
2. "Download" is pressed twice before React renders again: one download (task 1).
3. An image is deleted while it is saved, and the save then fails: no message and no notice (tasks 1 and 2).
4. A download fails while the viewer cannot be shown: the list page still shows the notice (task 4).
5. Two failures at once, one with a very long name: both can be read and closed, and nothing is wider than the window (tasks 2 and 5).

## File Structure

| Path | Change |
| --- | --- |
| `web/src/shared/useDownloads.ts`, `useDownloads.test.tsx` (new) | The state of each running or failed download |
| `web/src/shared/FailureNotice.tsx`, `FailureNotice.test.tsx` (new) | Shows the failures. Knows nothing about tabs |
| `web/src/shared/useImages.ts` | Uses `useDownloads`, and holds the failures that were not closed |
| `web/src/shared/imageText.ts` | The text of a failed download, used by the row and the notice |
| `web/src/image/sidebar/ImagesTab.tsx` | The row reads its download from `Images` |
| `web/src/image/sidebar/Sidebar.tsx` | `collapsed` comes from the viewer. No `reveal` |
| `web/src/image/ImageView.tsx` | Holds `collapsed`, and shows the notice |
| `web/src/list/ListPage.tsx` | Shows the notice while no viewer is open |

---

### Task 1: Keep the downloads on the page

**Files:**
- Create: `web/src/shared/useDownloads.ts`, `web/src/shared/useDownloads.test.tsx`
- Modify: `web/src/shared/useImages.ts`, `web/src/shared/imageText.ts`, `web/src/image/sidebar/ImagesTab.tsx`
- Test: `ImagesTab.test.tsx`, `Sidebar.test.tsx`, `ImageView.test.tsx` (setup), `ListPage.test.tsx`

**Interfaces:**
- Produces, in `useDownloads.ts`:

```ts
export interface Downloads {
  downloads: ReadonlyMap<string, 'saving' | 'failed'> // by image id; no entry: nothing to show
  download(image: ImageRecord): Promise<void>
  forget(id: string): void // of a deleted image; a save that is still running then says nothing
}
export function useDownloads(onFailed?: (image: ImageRecord) => void): Downloads
```

- Produces, in `imageText.ts`: `downloadFailedText(name: string): string`.
- `Images` gets `downloads` and `download` from it. `forget` stays inside `useImages`.

- [x] **Step 1: Write the failing tests** in `useDownloads.test.tsx`, with `saveImage` mocked as in `ImagesTab.test.tsx`:
  - `says "saving" until the end, then nothing after "saved", "started" and "cancelled"`: `downloads.get('a')` is `'saving'`, then `undefined`. `onFailed` is not called.
  - `says "failed" and tells it once`: `downloads.get('a')` is `'failed'`, and `onFailed` was called exactly once with the image.
  - `starts one download for two calls in the same moment`: two calls in one `act`; `saveImage` was called once.
  - `keeps two images apart`: `a` fails while `b` is still `'saving'`.
  - `removes "failed" at the next try`: the state is `'saving'` again.
  - `says nothing about an image that was forgotten during the save`: `forget('a')`, then the save ends with `'failed'`. No entry, and `onFailed` is not called.
- [x] **Step 2: Run them.** `npm --prefix web test -- src/shared/useDownloads.test.tsx`. Expected: FAIL, the module does not exist.
- [x] **Step 3: Implement `useDownloads`.** Keep the ids that are being saved in a ref as well as in the state, because two calls can come before React renders. `forget` takes the id out of the ref, and the end of a save changes nothing when its id is not there any more.
- [x] **Step 4: Run them again.** Expected: PASS.
- [x] **Step 5: Use it.** `useImages` calls `useDownloads()` and returns `downloads` and `download`. `remove` calls `forget(id)` when the image is gone. `Row` in `ImagesTab.tsx` gets `saving`, `failed` and `onDownload` as props and has no `useState`.
- [x] **Step 6: Adapt the setups.** Add `downloads: new Map()` and `download: vi.fn()` to the fake `Images` of the three test files. In `ImagesTab.test.tsx` and in the download test of `Sidebar.test.tsx`, render through a small component that takes `downloads` and `download` from the real `useDownloads()`, so that the present download tests still check the whole way.
- [x] **Step 7: Write the test of the first bug** in `ListPage.test.tsx`, with `saveImage` mocked: `still says "Saving…" after the viewer is closed and opened again`. Open `river.tif`, press `Download river.tif` in the tab Images, close the viewer, and open it again. The button is disabled, has `aria-busy="true"`, and `saveImage` was called once.
- [x] **Step 8: Run all checks.** Expected: PASS.
- [x] **Step 9: Commit:** `fix: keep a running download when the viewer closes`

### Task 2: The failures and the notice

**Files:**
- Create: `web/src/shared/FailureNotice.tsx`, `web/src/shared/FailureNotice.test.tsx`
- Modify: `web/src/shared/useImages.ts`
- Test: `web/src/shared/useImages.test.tsx`, and the fake `Images` of the three other test files

**Interfaces:**
- Consumes: `useDownloads(onFailed)` and `downloadFailedText(name)` from task 1.
- Produces, in `useImages.ts`:

```ts
export interface Failure {
  kind: 'upload' | 'download'
  id: string // of the image; empty for an upload
  name: string // of the file
  text: string // the whole message, with the name
}
// New in Images:
failures: Failure[] // not seen yet, newest last
dismissFailure(failure: Failure): void
dismissFailures(kind?: Failure['kind']): void // without a kind: all
```

- Produces, in `FailureNotice.tsx`:

```ts
export default function FailureNotice(props: { failures: Failure[]; onClose(failure: Failure): void })
```

- [x] **Step 1: Write the failing tests** in `useImages.test.tsx`, with `saveImage` mocked:
  - `adds a failure for an upload that fails`: after the answer 422 with `Bad file.`, `failures` equals `[{ kind: 'upload', id: '', name: 'a.tif', text: 'a.tif could not be uploaded. Bad file.' }]`. `uploadMessage` is still `Bad file.`
  - `adds no failure for a refused file`: a wrong type, an empty file, a file that is too large, and a second upload. `failures` stays `[]`.
  - `removes the failure of the upload when a new one starts`, and `keeps it when the new file is refused`.
  - `adds a failure for a download, newest last, and removes it when that image is saved again`: the text is `old.tif could not be downloaded. Please try again.`
  - `removes the failure of a deleted image`, and `adds none when the image is deleted during the save`.
  - `dismisses one, one kind, or all`.
- [x] **Step 2: Run them.** `npm --prefix web test -- src/shared/useImages.test.tsx`. Expected: FAIL, `failures` is undefined.
- [x] **Step 3: Implement the failures in `useImages`.** At most one failure for each kind and id. `dismissFailures` returns the same list from its state change when there is nothing to remove, so that an effect that calls it cannot repeat for ever.
- [x] **Step 4: Run them again.** Expected: PASS.
- [x] **Step 5: Write the failing tests** in `FailureNotice.test.tsx`:
  - `shows nothing without a failure`: the container is empty.
  - `shows each failure as an alert, in the given order`: two `role="alert"` elements with the two texts.
  - `closes the one that was pressed`: the button `Close the message for b.tif` calls `onClose` once with that failure.
  - `does not take the focus`: `document.body` still has it after the notice appears.
- [x] **Step 6: Run them.** Expected: FAIL, the module does not exist.
- [x] **Step 7: Implement `FailureNotice`.** The layout is `fixed`, in the middle at the bottom, above the credit of the basemap, with `z-20`: below the text for a dragged file (`z-30`) and the tooltips (`z-50`). Only the messages take pointer events, not the space around them. A long name breaks (`wrap-anywhere`). The stack is at most half of the window high, and then it scrolls. Use the class `message` for the text, and `IconButton` with the icon `X` and the tooltip `Close`.
- [x] **Step 8: Add the new fields** to the fake `Images` of the other test files: `failures: []`, `dismissFailure: vi.fn()`, `dismissFailures: vi.fn()`.
- [x] **Step 9: Run all checks.** Expected: PASS.
- [x] **Step 10: Commit:** `feat: remember failed uploads and downloads, and add a notice for them`

### Task 3: The notice in the viewer

**Files:**
- Modify: `web/src/image/ImageView.tsx`, `web/src/image/sidebar/Sidebar.tsx`
- Test: `web/src/image/ImageView.test.tsx`, `web/src/image/sidebar/Sidebar.test.tsx`

**Interfaces:**
- Consumes: `FailureNotice`, `failures`, `dismissFailure` and `dismissFailures` from task 2.
- Produces: `Sidebar` takes `collapsed: boolean` and `onCollapsed(collapsed: boolean): void`. `reveal` is gone.

- [x] **Step 1: Move `collapsed` without a new behaviour.** `OneImage` holds it next to `tab`, and `upload()` calls `setCollapsed(false)` in place of `setReveal({})`. In `Sidebar.test.tsx`, hold `collapsed` in the test components. Replace the test `opens again when the viewer asks to see it` with `is open or closed as the viewer says`. The test `opens a collapsed sidebar for a dropped file` in `ImageView.test.tsx` stays as it is.
- [x] **Step 2: Run all web tests.** Expected: PASS.
- [x] **Step 3: Commit:** `refactor: hold the collapsed sidebar in the viewer`
- [x] **Step 4: Write the failing tests** in `ImageView.test.tsx`. The fake `Images` has one failure of an upload with the text `new.tif could not be uploaded. Bad file.`:
  - `shows a failure over the tab Layers`: the alert is visible and inside the viewer. The tab Layers is still chosen, and `mapMounts` is still 1.
  - `shows a failure with a collapsed sidebar`: also when the chosen tab is Images.
  - `shows no notice while the tab Images is visible, and counts it as seen`: no such alert, and `dismissFailures` was called without a kind.
  - `counts it as seen when the user opens the tab Images`: `dismissFailures` is called only after the click on the tab.
  - `closes one failure`: `dismissFailure` was called with it.
- [x] **Step 5: Run them.** Expected: FAIL, there is no alert.
- [x] **Step 6: Implement it.** The tab Images is visible when `tab === 'images' && !collapsed`. While it is visible and there are failures, an effect calls `dismissFailures()`. Otherwise, `FailureNotice` is shown inside the element that takes the dropped files, so that it is inside the `<dialog>`.
- [x] **Step 7: Run all checks.** Expected: PASS.
- [x] **Step 8: Commit:** `fix: show a failed upload or download over the viewer`

### Task 4: The notice on the list page

**Files:**
- Modify: `web/src/list/ListPage.tsx`
- Test: `web/src/list/ListPage.test.tsx`

**Interfaces:**
- Consumes: everything from tasks 1 to 3.

- [x] **Step 1: Write the failing tests**, with the real `useImages` and `saveImage` mocked:
  - `says that a download failed after the viewer is closed`: start it in the viewer, close, then end it with `'failed'`. One alert has the text `river.tif could not be downloaded. Please try again.` Its close button removes it.
  - `says it only once while the viewer is open`: with the tab Layers open, the text is in the document once, and inside the dialog.
  - `shows an upload that failed after the viewer is closed only in the form`: exactly one alert, in the form.
  - `does not repeat a failed upload of the form in the viewer`: the upload fails on the list page, then an image is opened. There is no alert in the dialog.
  - `shows a failed upload over the tab Layers`: drop a file in the viewer, choose the tab Layers, answer 422. The alert is in the dialog and has the name and the reason.
  - `still shows a failed download when the viewer cannot be shown`: a stand-in dialog that starts a download for one image and throws for another.
- [x] **Step 2: Run them.** `npm --prefix web test -- src/list/ListPage.test.tsx`. Expected: FAIL. The two tests about the viewer with the tab Layers can already pass.
- [x] **Step 3: Implement it.** The list page shows only failures of the kind `download`, while `opened` is null and also in the fallback of the dialog's `LoadBoundary`. While `opened` is null, an effect calls `dismissFailures('upload')`, because the form shows that message.
- [x] **Step 4: Run all checks.** Expected: PASS.
- [x] **Step 5: Commit:** `fix: show a failed download on the list page`

### Task 6: A toast for every failure

**Files:**
- Modify: `web/src/shared/FailureNotice.tsx`, `web/src/shared/useImages.ts`, `web/src/image/ImageView.tsx`, `web/src/list/ListPage.tsx`
- Test: the test files of these four, and the fake `Images` of the other test files

**Interfaces:**
- `FailureNotice` keeps its props. `Images` loses `dismissFailures`, which nothing outside `useImages` needs any more.

- [x] **Step 1: Change the tests first.** The tests that expect no notice, or a failure that counts as seen, state the old rule. Replace them:
  - `ImageView.test.tsx`: `shows a failure over the tab %s` for Layers and Images, and with a collapsed sidebar. `keeps the failure when the user changes the tab`. A failure that arrives while the viewer is open is shown on each tab, and leaves the focus, the tab, `mapMounts` and the `zoom` object of the map unchanged.
  - `ListPage.test.tsx`: `shows an upload that failed after the viewer is closed`: one toast with `new.tif could not be uploaded. Bad file.`, and the form still says `Bad file.` `shows a failed upload of the form as a toast`. `keeps the toast when the viewer opens and closes`: exactly one toast each time, inside the dialog while it is open. `shows the toast while the viewer is loading`. The test of the fallback also has a failed upload.
  - `FailureNotice.test.tsx`: both alerts are there, and the newest is the first in the document, because the stack is reversed on the screen.
  - `useImages.test.tsx`: `dismisses one`. The tests that a new upload or download removes its own old failure stay.
- [x] **Step 2: Run them.** Expected: FAIL.
- [x] **Step 3: Implement it.** `FailureNotice` is at the bottom right, above the credit of the basemap. It uses `flex-col-reverse` with the newest first in the document, so that a stack that is too high opens at the newest. `ImageView` always shows it, without the effect. `ListPage` shows all failures while `opened` is null, as the fallback of `Suspense`, and in the fallback of `LoadBoundary`, without the effect.
- [x] **Step 4: Run all checks.** Expected: PASS.
- [x] **Step 5: Commit:** `feat: show every failure as a toast at the bottom right`

### Task 5: Documents and check in the browser

**Files:**
- Modify: `REQUIREMENTS.md`, the design and this plan. `README.md` only if a sentence is no longer true.

- [x] **Step 1: Look at it in the browser.** Use the built page, a port other than 8080 and a temporary `DATA_DIR`. Never use the owner's `data/` or `.env`.
  - An upload fails with the tab Layers open and with a collapsed sidebar: stop the server during the upload.
  - The map does not move when the notice appears. The credit of the basemap stays visible.
  - The notice can be closed with the mouse and the keyboard, and Escape still closes the viewer.
  - Two notices, one with a name of 200 characters, in a window 375 pixels wide.
  - A download that fails after the viewer is closed. The "Save as" window belongs to the system and cannot be used by an agent. So replace `window.showSaveFilePicker` in the page with a fake that fails while it writes, and say in the report that the real window was not used.
- [x] **Step 2: Update `REQUIREMENTS.md`, story 8.** Add these criteria:
  - `- [x] An upload or a "Save as" download that fails shows a message, also when the tab Images is hidden or the viewer is closed.`
  - `- [x] A running download still says "Saving…" after the viewer is closed and opened again, and cannot be started twice.`
  
  Below the rules of the tab Images, add one rule about the notice: where it is, that it stays until it is closed, and what removes it.
- [x] **Step 3: Set the status** of the design to "Built", and tick the boxes of this plan.
- [x] **Step 4: Commit:** `docs: describe the notice for failed uploads and downloads`
