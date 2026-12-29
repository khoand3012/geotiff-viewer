# Failure notice, task 5: documents and check in the browser

Built page, port 8099, temporary `DATA_DIR`, two files of `testdata/`. The toast of task 6 (3bb8350) was checked.

| Check | Result |
| --- | --- |
| A broken file is dropped, tab Layers | Toast at the bottom right with the name and the reason. The tab and the focus stay. The map has the same place, size and picture |
| Tab Images, and a collapsed sidebar | The toast is there, once |
| The viewer closes with an open toast | The toast stays, on the list page |
| A download fails after the viewer is closed | Second toast, below the first |
| Credit of the basemap, 1280 and 375 pixels wide | Visible, below the toast |
| Three toasts at 375 × 667, one with a name of 200 characters | Nothing is wider than the window. The stack opens at the newest, and the mouse wheel scrolls it |
| Keyboard | Enter on "×" closes the toast, Tab then goes to the next one. Escape closes the viewer, and the open toasts stay |

**Not checked**

- The real "Save as" window: `showSaveFilePicker` was replaced in the page by a fake that fails.
- The upload failed because of the server's answer 422. It was not stopped in the middle by ending the server.
- A real tile server: the basemap address was a local one without tiles, so that no position left the computer.
- A real screen reader, and a touch screen.
