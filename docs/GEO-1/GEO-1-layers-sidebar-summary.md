# Layers and images sidebar: summary

29 December 2026. Branch `layers-sidebar`, commits `e80dd83` to `952520e` and the commit of this report, from `main` (`574bb94`). Not merged and not pushed.

[Design](GEO-1-layers-sidebar-design.md) · [Plan](GEO-1-layers-sidebar-plan.md)

## What was built

The viewer covers the whole screen and has a sidebar that can be collapsed.

- **Layers:** images on top of each other on one map. Show, hide, change the order, remove. The right-click menu has "Zoom to layer" and "Properties". "Fit" shows the top layer that is switched on.
- **Images:** all images, with upload, download and delete. A dropped file is uploaded and becomes the top layer.
- **Images without a real place** are on the map as in QGIS, with a badge and a "?".

| Part | Commits | Report |
| --- | --- | --- |
| Place images as QGIS does | `e10f98d`, `9770fa4`, `bf3b5ce` | [Task 1](GEO-11/GEO-11-layers-sidebar-task-1-report.md) |
| Download address, reason of a placed image | `02c3e11` | [Task 2](GEO-1-layers-sidebar-task-2-report.md) |
| Shared list, upload and download | `3f784b9`, `9f32ce1`, `561fb3d` | [Task 3](GEO-13/GEO-13-layers-sidebar-task-3-report.md) |
| Map with several layers | `83090ee` | [Task 4](GEO-12/GEO-12-layers-sidebar-task-4-report.md) |
| Tab Layers | `55671e9`, `3d76c09`, `0e1cf21` | [Task 5](GEO-12/GEO-12-layers-sidebar-task-5-report.md) |
| Tab Images and the sidebar | `48a53f6`, `83236f1` | [Task 6](GEO-13/GEO-13-layers-sidebar-task-6-report.md) |
| The whole viewer | `a204399`, `6dc3d4b` | [Task 7](GEO-1-layers-sidebar-task-7-report.md) |
| Documents | `1cc9e64` | [Task 8](GEO-1-layers-sidebar-task-8-report.md) |
| Fixes after the last review | `19b7f98`, `952520e` | [Final fixes](GEO-1-layers-sidebar-final-fixes-report.md) |

## Checks

On `952520e`: all Go tests, `go vet`, `gofmt`, 363 web tests, lint and the build pass. After that, only documents changed.

Every task had an independent review, and the whole branch had one more: ready to merge, with six small findings. They are fixed, and the fixes were checked.

**In a real browser** (the one built into the Claude app, port 8099, temporary data, the six files of `testdata`):

| Checked | Result |
| --- | --- |
| Order of the layers, with mouse and keyboard | The map follows. No tile is loaded again |
| Hide a layer, "Fit", "Zoom to layer" for a hidden layer | Right |
| Menu at the bottom edge, "Properties" | Inside the window |
| Escape in the menu, in "Properties" and during a keyboard drag | Closes only that. The viewer stays open |
| Image without a CRS | On the map at 0,0, with badge and "?" |
| Drop on the map, the header and the upload button; two files; text | Right. The page is never left |
| Close the viewer during an upload | The image comes into the list |
| Failed position, then a second click on the image | Asks again and zooms |
| Whole screen, scroll position and focus after closing | Right |
| `/images/{id}`, collapsed sidebar, no layers, 375 pixels width | Right |
| Console | No messages |

The drops were made by a script with real files, not from the desktop. The download was tested with a stand-in for the "Save as" window: the file has the same SHA-256 as the original, and cancelling shows no message.

**Old data:** a folder of `main` was used with this version, with nine kinds of file. Old answers for images without a real place are made again. The positions are the numbers that QGIS gave for the plan.

**Not checked:**

- The real "Save as" window of Chrome and Edge.
- A file dragged from the desktop, the menu key and Shift+F10, and touch.
- The larger files of section 9 of the requirements, such as Sentinel-2. Their results are from earlier work.
- A download of several GB.
- The images in `data/`, which belong to the owner.

## Decisions made during the work

| Decision | Why | Cost if wrong |
| --- | --- | --- |
| **By the owner, 29 December:** check that the file is available, then open "Save as" | The browser empties a replaced file at once | - |
| That check waits 4 seconds at most | The browser opens the window only for some seconds after a click | A slow server gives an error message, and the user tries again |
| The server writes the CRS of control points into the VRT itself | GDAL has no option for it | One small function |
| An image without a real place that is completely east or west of the world is not drawn | It would have no width | It shows the plain picture |
| A dropped file opens the tab Images, also when the sidebar is collapsed. An open menu or "Properties" closes | The user sees the progress. A hidden window would block the page | Small |
| Delete stays possible while an image is being saved | Delete keeps the file, so a running download goes on | Disable one button |
| Own texts for screen readers during a drag, with the file name | The standard texts read the internal id | Four sentences |
| When the clicked image is removed and added again, the map stays while it loads | It keeps the view of the user | One condition |

## Open points

- **Replacing a file with "Save as":** if the download fails after the window, the old file is lost. A new name has no such risk.
- **Going back to an older version:** first delete the folders `map` in `data/images/*/`. Otherwise it shows images that have no real place without a badge.
- **Privacy:** images without a CRS now load the basemap too.
- "Save as" is only in Chrome and Edge, on `localhost` or over HTTPS. Other computers get a normal download.
- The list behind the viewer can move a little during the short fade-in, because its scroll bar goes away.
- One test for the zoom after a failed position is weaker than it could be. The behaviour was checked in the browser.
- On Windows, a test of `internal/raster` can fail now and then with "Access is denied". This is known from before.

## Changes asked for by the owner after the first report

29 December 2026, made directly on the branch.

- The tabs have no borders. The chosen tab and its panel are one surface, with a blue line on top.
- Buttons are icons of `lucide-react`, with a tooltip for the mouse and the keyboard (`web/src/shared/IconButton.tsx`). "Fit" and "Upload a GeoTIFF" stay as text.
- The new button "Add to the layers" replaces the click on a row in the tab Images.
- A double-click on a layer zooms to it, as "Zoom to layer" does. It also works for a hidden layer, and not on the checkbox or the buttons of the row.
- The sidebar slides in 0.25 seconds. The map now draws at once when its size changes, so that no empty strip shows during the slide.

Checks: 373 web tests, lint and the build pass. No Go file changed. In the browser: the double-click, the tooltips, the new button, a click on a name (does nothing), the order with the keyboard, 375 pixels width, and the slide at five fixed moments in both directions. **Not checked:** how smooth the slide looks at full speed, because the browser of the test often drew only one frame per second. These changes had no separate review.
