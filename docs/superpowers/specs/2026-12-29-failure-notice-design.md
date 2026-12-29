# Notice for failed uploads and downloads: design

Status: **approved by the owner**, 29 December 2026. **Built.** The plan is [Failure notice](../plans/2026-12-29-failure-notice.md). The owner chose the notice over opening the tab Images again.

**Changed by the owner on 29 December 2026, after the reviews of tasks 3 and 4:** a toast at the bottom right of the screen for every failed upload and download. Later that day, after the merge, the owner added the failed delete. Before, the notice was in the middle and was left out when the tab Images or the upload form showed the message. But that message can be scrolled out of view, and then nothing visible said that something failed.

## Intent

The user always sees when an upload or a download fails, also when the tab Images is hidden or the viewer is closed.

Today there are two silent failures:

- **Upload:** the message is only in the tab Images. A user who works in the tab Layers, or has collapsed the sidebar, does not see it.
- **Download:** the state is in the row of the tab Images. It is lost when the viewer closes, while the browser goes on writing the file. A failure then has no message, and a second download of the same image can start.

**It has failed if** an upload or a "Save as" download fails and nothing visible says so, or the notice moves the map or changes the tab.

## What the user sees

```
┌───────────────────────────────────────────────────────────┐
│ river.tif   Size  Bands  Data type  CRS  Pixel size   [X] │
├───────────────────┬───────────────────────────────────────┤
│ [Layers] [Images] «│                       [+] [−] [Fit]  │
│ ⠿ ☑ river.tif    ×│              world map                │
│                   │ ┌───────────────────────────────────┐ │
│                   │ │ new.tif could not be uploaded.    │ │
│                   │ │ The image data in this file …  [×]│ │
│                   │ └───────────────────────────────────┘ │
└───────────────────┴───────────────────────────────────────┘
```

- The notice is a toast at the bottom right of the window. It lies over the page and moves nothing.
- It stays until the user closes it with "×". It does not disappear after a time, because the user can be away during a long upload.
- Each failure has its own notice. Several are stacked, with the newest at the bottom. If they do not fit, the newest is in view and the user can scroll to the others.
- A screen reader reads it when it appears. It does not take the focus.

### Texts

| Failure | Text |
| --- | --- |
| Upload | `{name} could not be uploaded.` and then the present message, for example the server's reason |
| Download | `{name} could not be downloaded. Please try again.` (the present text) |
| Delete | `{name} could not be removed. Please try again.` |

### When it appears

For every failed upload, download and delete, wherever the user is: in the viewer with any tab, with a collapsed sidebar, on the page `/images/{id}`, and on the list page. The present messages in the tab Images and on the list page stay. So the user can see the same failure in two places, and a screen reader can read it twice.

A toast that is open when the viewer opens or closes stays on the screen.

### When it goes away

- The user presses "×".
- A new download or delete of the same image starts, or any new upload starts.
- The image is deleted. This keeps the present rule: a failed download of a deleted image shows nothing.

A refused file ("Drop one file at a time.", a wrong file type, a running upload) has no notice. The viewer already opens the tab Images at that moment.

## Approaches

**Showing the failure**

| Approach | For and against |
| --- | --- |
| **A toast at the bottom right of the window (chosen by the owner)** | Does not interrupt the work. One component for the viewer and the list page |
| Open the tab Images again | Smallest change, but it changes the tab while the user works, and does not help after the viewer closes |

**The component**

| Approach | For and against |
| --- | --- |
| **A small component of our own (chosen)** | About one short file, in the style of the other messages. The rules above are about our own state, so a library would not replace them |
| A toast library, such as `sonner` | Has animation and stacking. But it is a new package, and the viewer is a modal `<dialog>`: a notice outside it is covered and cannot be pressed, so it needs its own place inside the dialog in any case |

## For the builder

**State in `web/src/shared/useImages.ts`**

- `download(image)`, and the state of each download by image id: `saving` or `failed`. A second call for an image that is being saved does nothing.
- `download` calls `saveImage` directly, with nothing awaited before it. The browser allows the "Save as" window only for some seconds after the click.
- The list of failures that the user has not closed: kind, image id for a download, name and text. A function removes one.
- No state library and no context. The state goes the same way as the rest of `Images`.

**The tab Images**

- The row reads the state of its download from `Images`. It has no state of its own any more. The present behaviour stays: "Saving…", the disabled button and the message in the row.

**The viewer**

- `collapsed` moves from `Sidebar` to `ImageView`, next to `tab`. A dropped file then opens the sidebar directly, and the prop `reveal` is not needed any more.
- It always shows the notice.

**The notice**

- A new file in `web/src/shared/`, because `list` and `image` both use it. It gets the failures and the function to remove one, and knows nothing about tabs.
- In the viewer, it must be inside the `<dialog>`. Nothing outside an open modal can be seen above it or pressed.
- The list page shows it while no viewer is on the screen: also while the code of the viewer loads, and when the viewer cannot be shown. So there is never a second copy behind the dialog.
- It is above the credit of the basemap, which must stay visible. Its "×" is an `IconButton`.

**Tests**

- Download: the viewer is closed and opened again during a download. The button still says "Saving…" and a second download cannot start.
- Download: it fails after the viewer is closed. The list page shows the notice.
- Upload: it fails with the tab Layers open, and with a collapsed sidebar. The viewer shows the notice.
- The notice also with the tab Images visible, and on the list page for a failed upload.
- No notice for a refused file, for a cancelled "Save as", and for a deleted image.
- Each way in which a notice goes away, and two failures at once.
- The present tests for the download, the tabs and the collapsed sidebar still pass. Only their setup may change, where the state has moved.

## Known limits

- Leaving or reloading the page stops an upload and a "Save as" download, without a notice.
- Without the "Save as" window (Firefox, Safari, and other computers over plain HTTP), the browser does the download. The page cannot know if it fails.
- A failed "Save as" can still lose a file that the user replaces. See [the layers and sidebar design](2026-12-28-layers-sidebar-design.md).
- The notice can cover a message of the map until it is closed, and in a narrow window also a part of the sidebar.
- A screen reader can read an open notice again when the viewer opens or closes, because the notice then moves to another place in the page.
- When a failure is shown and the user then drops a refused file, the message in the tab Images changes, but the notice of the failure stays.
- While "Properties" is open, a notice is behind it and can be closed only afterwards.

**Not included:** a notice for success, a button "Try again", and a history of failures.

## Finished when

- An upload that fails shows a notice at the bottom right, in the viewer with each tab and with a collapsed sidebar, and on the list page, with the name and the reason.
- A download that fails after the viewer is closed shows a notice on the list page.
- A running download still says "Saving…" after the viewer is closed and opened again, and cannot be started twice.
- The notice does not move the map, change the tab or take the focus.
- `REQUIREMENTS.md` (story 8) describes the new behaviour.
- The web tests, lint and build pass, and both failures were seen in the browser.
