# Layers and images sidebar: design

Status: **approved by the owner**, 28 December 2026. **Built.** The plan is [Layers and images sidebar](GEO-1-layers-sidebar-plan.md).

## Intent

The user opens an image and works with it as in a small QGIS: put other images on top, switch them on and off, and change their order. Uploading, downloading and deleting are possible without leaving the viewer.

**It has failed if** the order on the map differs from the order in the list, a layer without a CRS is at another place than in QGIS, or closing the viewer stops an upload.

## What the user sees

```
┌───────────────────────────────────────────────────────────┐
│ river.tif   Size  Bands  Data type  CRS  Pixel size   [X] │
├───────────────────┬───────────────────────────────────────┤
│ [Layers] [Images] «│                       [+] [−] [Fit]  │
│ ⠿ ☑ scene_c.tif  ×│                                       │
│ ⠿ ☑ river.tif    ×│              world map                │
│ ⠿ ☐ scan.tif  ?  ×│                                       │
└───────────────────┴───────────────────────────────────────┘
```

### The viewer

- The list page with its cards stays. A click on a card opens the modal, which now covers the whole screen. It closes with "Close" or Escape. "Click next to it" no longer exists.
- The header does not change. It always shows the image that was clicked, also when other layers are added.
- The page `/images/{id}` shares this view, so it gets the sidebar too.
- The sidebar is on the left. It opens on the tab Layers and can be collapsed, with a smooth slide.
- The tabs have no borders: the chosen tab and its panel are one surface. Buttons are icons of `lucide-react` with a tooltip (both asked for by the owner on 29 December).

### Tab Layers

- It starts with one layer: the image that was clicked. The top row is the top layer.
- Each row has a drag handle, a checkbox (show or hide), the name and "×". "×" removes the layer and keeps the image.
- Rows are dragged with the mouse or a finger, or moved with the keyboard.
- A right-click on a row opens our own menu, in place of the browser's. The menu key and Shift+F10 open it too:
  - **Zoom to layer:** shows the whole layer, with the same space around it as "Fit". It also works for a hidden layer. A double-click on the row does the same (asked for by the owner on 29 December).
  - **Properties:** opens a small window with the data of that layer: name, upload time, file size, size in pixels, bands, data type, NoData, CRS, pixel size and the notes about its position. Escape closes only this window.
- "Fit" shows the whole top layer that is switched on. With no such layer, it is disabled.

### Tab Images

- The upload button is at the top. Below it is one row for each uploaded image, newest first, with a thumbnail, the name, and the icon buttons "Add to the layers", "Download" and "Delete".
- "Add to the layers" adds the image as the top layer and zooms to it. A click on the rest of the row does nothing (changed by the owner on 29 December). If it is already a layer, it keeps its place and the map only zooms to it. A layer whose position could not be loaded also asks for it again.
- **Upload:** choosing a file, or dropping it on the button or anywhere on the viewer, starts the upload at once. The checks, messages and progress are those of the present form. The new image becomes the top layer, and the map zooms to it.
- One file at a time, as now. Several dropped files, or a file dropped during an upload, are refused with a message.
- Closing the viewer does not stop an upload. The image then appears only in the list.
- **Download:** saves the original file, unchanged, with its original name.
- **Delete:** the present question and behaviour. The layer of that image is removed too. If it is the image of the header, the viewer stays open.

## Images without a map position

These rules mirror QGIS 3.44. They were checked with the QGIS on the owner's computer, in a project in EPSG:3857, on copies of our test files.

| File | QGIS, and now our map | Badge |
| --- | --- | --- |
| No CRS, no position | One pixel is one metre. The top left corner is at 0,0, and the image goes east and south | No CRS detected |
| No CRS, but with a position | The numbers of the file are used as metres on the map, without a conversion | No CRS detected |
| Local coordinate system | The same: the numbers are used as metres | Local coordinate system |
| A CRS, but no position | Pixel numbers are used as coordinates of that CRS, from 0,0, and then converted | No position in the file |

- So `scene_a_no_crs.tif` is in the sea near Africa, 400 metres wide. `scene_c_utm.tif` without its CRS would be at 290110, 1634900: also a wrong place, exactly as in QGIS.
- The layer has a "?" in its row, as in QGIS. The badge in the header stays, so the user knows that the place is not real.
- **Added while planning:** a file with a CRS in degrees but no position (400 pixels would be 400 degrees) has a stretched shape without meaning in QGIS. Our map does not draw it. It is treated like the files under "Not covered", with the badge "No position in the file".
- **One difference:** QGIS takes the CRS of the project from the first layer. Our map is always EPSG:3857.
- **Not covered by this rule:** `not_convertible`, `outside_map` and `crosses_180`. These files have a position that our map cannot draw. They become a row that cannot be switched on, with the reason. If such an image is the one that was clicked and nothing else is on the map, the plain picture is shown, as now. The same picture is used when the map code or the map answer cannot be loaded.

## Decisions that this replaces

In the earlier rules:

- "No guess of a CRS … A wrong place is worse than no place", and the rule that no map loads without a CRS. The owner chose the QGIS behaviour on 28 December 2026.
- "A list or map of all images" moves out of "Not included" in part: images can be combined on one map.
- The modal closes with a click next to it (story 3), and stories 5 and 6 for images without a CRS.

## Approaches

**Placing images without a position**

| Approach | For and against |
| --- | --- |
| **The server makes tiles, with the file's numbers read as EPSG:3857 (proposed)** | One kind of layer, sharp down to single pixels. Tested on `scene_a_no_crs.tif`: correct place and size |
| The browser puts the 2048-pixel picture on the map | Little server work, but large images stay blurry |
| A second map without a projection | Images without a CRS could not be combined with the others |

**Dragging the rows**

| Approach | For and against |
| --- | --- |
| **The library `@dnd-kit/sortable` with `@dnd-kit/core` (proposed)** | Mouse, touch and keyboard work. Its React requirement allows our version 19. Known risk: its last release is from December 2024. The successor `@dnd-kit/react` is not at version 1.0 yet |
| Drag and drop of the browser | No new package, but no keyboard, weak touch support, and our own code to maintain |

**Saving a download**

| Approach | For and against |
| --- | --- |
| **Check that the file is available, then the browser's "Save as" window. A normal download where the window is missing (chosen by the owner on 29 December 2026)** | Always asks in Chrome and Edge on this computer. Each download makes one more small request. See the limits below |
| The "Save as" window without the check | Any failure, such as a stopped server, loses a file that the user replaces |
| Only a normal download | Simple, but the browser's settings decide if it asks |

## For the builder

**Server**

- New address: `GET /api/images/{id}/file`. It sends the original with `Content-Disposition: attachment` and the original name, safely encoded. It must support ranges and not read the file into memory. 404 for an unknown or hidden image.
- `/map` for the four cases above answers `placed: true`, with `reason` set to `no_crs`, `local_crs` or `no_position`. `crs` can then be null. For a normal image, `reason` is missing.
- `map.json` keeps old answers. It needs a version, so that images already uploaded with one of these three reasons are prepared again. Other answers stay valid.
- All levels and `base.vrt` must have the same position. All GDAL commands stay in `internal/gdal`.
- Coordinates in degrees without a CRS give an image of less than one metre, and zooms near 32. Test this.

**Web page**

- The map now holds many image layers. Its closest zoom is the largest `max_zoom` of its layers.
- Order, visibility and removal change the present layers. They must not load tiles again.
- The upload belongs to the page, not to the modal.
- Before "Save as", the page sends a `HEAD` request to the download address. If it fails, or has no answer after 4 seconds, no window opens and the download has failed. The browser opens the window only for some seconds after a click.
- A failed or cancelled "Save as" leaves no partial file. Cancelling shows no message.
- `ol` still loads only with the viewer.

## Known limits

- **"Save as":** a page can only force the question in Chrome and Edge, on this computer or over HTTPS. In Firefox and Safari, and for office computers that use plain HTTP, the browser's own setting decides.
- **Replacing a file with "Save as":** the browser empties the old file when the user confirms, before the download starts. If the download then fails, at its start or partway, the old file is lost. A new name has no such risk.
- Layers are not remembered after the viewer closes or the page reloads.
- Many visible layers load more slowly: the server makes at most 8 tiles at a time.
- On an iPhone or iPad, a long press may not open the menu.

**Not included:** opacity (added later, see [Layer rendering](../GEO-44/GEO-44-layer-rendering-design.md)), renaming, groups, choosing a CRS, saved projects, several uploads at once.

## Finished when

- The layers on the map follow the order and the checkboxes of the list.
- The four kinds of image in the table have the same extent as in QGIS. An image without a CRS that was uploaded before this change is on the map too.
- A file dropped on the button or the map is uploaded and becomes the top layer. An upload continues after the viewer closes.
- "Zoom to layer", "Properties" and "Fit" follow the rules above.
- A downloaded file is byte for byte the uploaded file.
- `REQUIREMENTS.md` and `README.md` describe the new behaviour.
