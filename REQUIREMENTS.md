# GeoTIFF Viewer: requirements

Status: **draft**, 25 December 2026

## 1. The task

A web application where a user can:

1. Upload GeoTIFF images.
2. See a list of the uploaded images, each with a thumbnail.
3. Click a thumbnail to see the whole image. (The original task asked for a **new tab**. The project owner changed this to a modal on 25 December 2026, see section 2.)

Everything else in this document is a proposal that supports these three points.

**The main technical problem:** most browsers cannot display a GeoTIFF. It may also have more than 3 bands, 16-bit values, or be too large to download. So the server must create normal web pictures (WebP) from it. The original file never changes.

## 2. Decisions and assumptions

The project owner makes the decisions. The tech lead grades the finished work.

If sources disagree, the code wins, then this document, then the research report and notes.

**Decided on 25 December 2026:**

| Topic | Decision | Reason |
| --- | --- | --- |
| Whole image | One picture that fits the page, with zoom and pan to full detail. An image with a position is shown on a map instead, see 28 December below | Chosen by the project owner after phase 1 worked |
| Where the whole image opens | In a modal over the list, not in a new tab. The modal covers the whole screen, see the layers table below. The image's own address (`/images/{id}`) still works | Chosen by the project owner. This differs from the original task |
| Zoom method | For an image that is not on the map: the page zooms the large picture. When it stops moving, the server cuts the visible area from the original file. An image on the map uses tiles, see 28 December below | One GDAL command took 0.6 seconds or less on the 10,980-pixel images. These images need no tiles and no map library |
| Picture format | WebP for both pictures | Small files, with transparency. One format is simpler to create and test |
| Thumbnail | 256 pixels, made from the large picture with average resampling | Avoids reading the GeoTIFF twice. Averaging prevents a grainy thumbnail |
| Resampling of the large picture | GDAL's default (nearest pixel) | Does not slow down the first read of a large file |
| Backend | Go, which runs the GDAL command-line tools to read GeoTIFFs and create pictures | Chosen by the project owner. Go has no equivalent of rasterio, and the GDAL tools need no C compiler |
| Image processing | GDAL commands run as separate programs, with a time limit | A slow command can be stopped, and a GDAL crash does not stop the server |
| Complex-number data | Reject with a clear message | Needs special handling that is not in the task |
| Colour table | Show the file's own colours, in the thumbnail, the large picture and zoom | Chosen by the project owner. The values are class numbers, not brightness: shown as grey, the classes 1 and 2 look black |
| 8-bit brightness | Show the values as they are | Simple. Known limit: a low-contrast 8-bit image stays low-contrast |
| Largest file | 5000 MB (5,000,000,000 bytes). This is the default of the setting `MAX_FILE_MB` | Chosen by the project owner. It was 500 MB before |
| Pixel limit | None. The file size limit and the time limit for each GDAL command still apply | Chosen by the project owner. Known risk: a small harmful file can use a lot of time or memory |
| Damaged pixel data | Reject with status 422 and a clear message | The user learns that the file is the problem |
| Transparency | Use the file's mask: declared NoData, alpha band or internal mask | GDAL gives this mask directly |
| Delete button | It only hides the image. The files and the record stay on the server. No restore function in phase 1 | Chosen by the project owner. Nothing is lost by a wrong click. Known limit: disk space is not freed |
| Cancel during the last step | Accepted as a known limit. If an upload is cancelled in the few milliseconds while the record is saved, a list entry without files can remain | Very rare. The user can remove the entry with the delete button |
| Files left after a sudden stop | No clean-up at start-up. If the server stops during an upload, the unfinished folder stays in `data/images` | Chosen by the project owner. The server never deletes finished images. Known limit: the folder must be removed by hand. In Docker, `data/images` is `/data/images` in the volume, see 30 December below |
| Network access | With `.env.example`, only this computer can open the app (`ADDR=127.0.0.1:8080`). Set `ADDR=0.0.0.0:8080` in `.env` to open the app to the office network. The owner's own `.env` does this | This is a demo, and the tech lead can open it from another computer. Known risk: there is no login, so anyone on the network can see, upload and remove images |
| Uploads sent by other websites | Not blocked | This is a demo. Known risk: a web page open in the user's browser could add files. Add a check before any production use |
| Undeclared NaN and infinite values | Leave them out when calculating the brightness | Chosen by the project owner. Before this, many such values made the upload fail. Known limit: undeclared NaN ("not a number") appears black, not transparent |
| Research report | Of its nine suggested changes, only three are added, one of them in part: transparency from the mask, 422 for damaged pixel data, and average resampling for the thumbnail only. See [the research report](docs/GEO-1/GEO-1-displaying-geotiff-on-the-web-research.md) | Reviewed by the project owner |
| Neighbouring files | Set `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` on every command that opens the upload | GDAL then reads only the uploaded file |

**Decided on 28 December 2026** (images on a world map). The full rules are in [the map tiles design](docs/GEO-1/GEO-11/GEO-11-map-tiles-design.md) (part 1) and [the image on the map design](docs/GEO-1/GEO-11/GEO-11-image-on-map-design.md) (part 2). Both parts are built.

| Topic | Decision | Reason |
| --- | --- | --- |
| Images on a map | The server makes 512-pixel tiles in Web Mercator (EPSG:3857) on request. It makes no tiles at upload and keeps no tile files. The browser can keep them | Stretching the picture between its four corners was up to 484 m wrong. All tiles at upload would be 3,073 files for one Sentinel-2 image |
| Who reprojects | The server, from the CRS of the file | Exact position, down to single pixels |
| Basemap | OpenStreetMap, online. Its address and credit are server settings (`BASEMAP_URL`, `BASEMAP_ATTRIBUTION`). The provider learns which place is viewed, and the network address. The image is not sent. For a sensitive location, set `BASEMAP_URL=` in `.env` (no basemap) | Chosen by the project owner |
| Vector basemap | OpenFreeMap, style Liberty, online, with no key. A button to the right of "Fit" changes between raster and vector. The first map is raster, then the browser remembers the choice. Each provider is asked only when its map is shown. `BASEMAP_VECTOR_URL=` removes the button, and `BASEMAP_URL=` turns off both. Labels use a font of the computer, so that no font server is asked. Known limit: OpenFreeMap gives no guarantee | Chosen by the project owner on 29 December 2026 |
| Where the map is shown | The map replaces the plain picture, in the modal and on the page `/images/{id}`. This replaces the earlier assumption "no basemap" | The user knows at once where the image was taken |
| Map library | OpenLayers (`ol` 10.11). Its code loads only when an image is on the map | Proposed, and accepted with the design. It needs no WebGL and is smaller than MapLibre |
| Images that cannot be placed | No companion files (`.tfw`, `.aux.xml`), no RPC data. An image without a CRS or a position is placed as QGIS places it, see the layers table below. An image with a position that the map cannot draw has a badge with the reason. Alone, it is shown as the plain picture, with no map | The owner chose the QGIS behaviour on 28 December 2026. Known limit: the place of such an image is not real, and a badge says why |

**Decided on 28 December 2026** (layers). The full rules are in [the layers and sidebar design](docs/GEO-1/GEO-1-layers-sidebar-design.md). The download was decided on 29 December 2026.

| Topic | Decision | Reason |
| --- | --- | --- |
| The viewer | Covers the whole screen, with a sidebar on the left that can be collapsed. It closes with "Close" or Escape, not with a click at its edge | The user works with an image as in a small QGIS |
| Layers | The tab Layers stacks images on one map: show, hide, order, remove, zoom to a layer and see its properties. Layers are not remembered | As above |
| Images in the viewer | The tab Images uploads, downloads and deletes. A dropped file is uploaded at once. One upload at a time, and closing the viewer does not stop it | The user does not have to leave the viewer |
| Images without a map position | As in QGIS 3.44, with the file's numbers as metres on the map, or as coordinates of its CRS. Exception: a CRS in degrees without a position is never drawn | Chosen by the project owner. A CRS in degrees gives a shape without meaning |
| Download | The page checks that the file is available (a `HEAD` request, 4 seconds at most), then the browser's "Save as" window asks for the place. Where the window is missing, it is a normal download | Chosen by the project owner. Without the check, any failure loses a file that the user replaces. Known limit: a download that fails after the window still loses it |
| Dragging the layers | `@dnd-kit/core` and `@dnd-kit/sortable` | Mouse, touch and keyboard work. Known risk: the last release is from December 2024 |

**Decided on 28 December 2026** (settings). The full rules are in [the settings plan](docs/GEO-2/GEO-14/GEO-14-env-settings-plan.md).

| Topic | Decision | Reason |
| --- | --- | --- |
| Settings | All settings of the app are in the file `.env` in the project folder: `ADDR`, `BASEMAP_URL`, `BASEMAP_ATTRIBUTION`, `BASEMAP_VECTOR_URL`, `MAX_FILE_MB`, `GDAL_TIMEOUT`. The server program has no command-line options. Only `.env` sets them: a variable of the computer does not reach the container. `ADDR` is the exception: Docker takes it from the shell first. `ADDR` must be in the file, as an IP address and a port. It is the address on the computer. The other settings have a default. A wrong value or an unknown name in `.env` stops the start. `DATA_DIR` and `WEB_DIR` are fixed in the Docker image (changed on 30 December 2026). Git keeps `.env.example`, not `.env` | Chosen by the project owner |
| The link of the basemap credit | Opens in a new tab, so that the image stays open | Chosen by the project owner |

**Decided on 29 December 2026** (display settings of a layer). The full rules are in [the display settings design](docs/GEO-32/GEO-32-display-settings-design.md). It is built.

| Topic | Decision | Reason |
| --- | --- | --- |
| Method | The server makes the tiles with GDAL. The settings are in the tile address. A change shows after "Apply", see 30 December below. No WebGL | Chosen by the project owner |
| Saving | Only for the open layer. Lost when the viewer closes. The thumbnail, the plain picture and other users see no change | Chosen by the project owner |
| Scope | Bands and range, colour ramp and classes, colours for codes, hillshade | Chosen by the project owner |
| Colours for one band | A lookup table in the VRT, not `gdaldem color-relief` | `color-relief` loses masks that are not NoData. The lookup table keeps the mask |
| Hillshade | Made for each tile, with a margin of 1 pixel. No saved file | A saved file needs disk space for each light direction |
| Images that are not on the map | No settings | They have no tiles |
| Old displays | At most 10 for each image. The one that was used longest ago is deleted | Everything can be made again from the address |

Known limits of the display settings (more in [the design](docs/GEO-32/GEO-32-display-settings-design.md)):

- A Float64 value very near a class limit can be in the next class. Codes above about 8 million can get a wrong colour.
- A diverging ramp with quantiles has its neutral colour at the middle class, not at the middle value.
- A band with only a few fractional values also says `More than 256 different values`.
- "Colour" starts with bands 1, 2, 3 when only colour tags name the colours.
- A scale or offset of the band is not used.
- NaN or infinite elevation that is not declared as NoData leaves transparent spots. A real elevation of −99999 counts as no data.
- In a file with an internal mask and an alpha band, pixels that only the alpha hides count in the numbers of a band.
- Hillshade of an image with many control points is slow.
- With an internal mask and NoData, or an alpha band and NoData, a display shows the same pixels as Automatic, also those that only the second mask hides.
- "Colour" takes the mask of its first band only.
- A band with more than 98% of one value has one flat colour with 2–98%, in Grey and in a colour ramp. Min–max shows its other values.

**Decided on 30 December 2026** ("Apply" and the layer rendering). The full rules are in [the layer rendering design](docs/GEO-44/GEO-44-layer-rendering-design.md). It is built.

| Topic | Decision | Reason |
| --- | --- | --- |
| Apply | The display panel changes the map only with "Apply" and "Reset". This replaces "after the control is released" of 29 December | A user who changes several settings waits once, and sees no picture in between |
| Layer rendering | Each layer has sliders for opacity, brightness, contrast, gamma and saturation | The user adjusts how a finished layer looks |
| Method of the sliders | A filter of the browser for each layer, and the opacity of OpenLayers. No WebGL, no new tiles | Chosen by the project owner |
| Reset and going back | "Reset" asks first if the image is changed. "←" and Escape ask first if there is a change that is not applied | Chosen by the project owner |
| The questions | A question window of our own, not the window of the browser | Chosen by the project owner |

Known limits of the layer rendering (more in [the design](docs/GEO-44/GEO-44-layer-rendering-design.md#known-limits)):

- The sliders work on the finished 8-bit colours. They cannot bring back detail that the range cut off.
- The sliders are not live while they move.
- After "Apply" of both sections, the new filter and opacity can show for a moment on the old tiles, until the new ones are here.
- Tested in Chromium only, not in Firefox or Safari.

**Decided on 30 December 2026** (Docker). The full rules are in [the Docker design](docs/GEO-49/GEO-49-docker-image-design.md). It is built.

| Topic | Decision | Reason |
| --- | --- | --- |
| Way to run | Docker only, on Linux, with the GDAL of the image. Running the server on Windows is no longer supported | Chosen by the project owner. Every computer has the same GDAL, and nobody installs Go or GDAL |
| Data | In a Docker volume, on the Linux side. `docker compose down --volumes` deletes it | Chosen by the project owner |
| The old folder `data/` | It is copied into the volume one time only, by hand. The app never looks for it at the start | Chosen by the project owner |
| Start with Docker | No. The app runs only when you start it | Chosen by the project owner |

Known limits of Docker: Docker Desktop must run, and its licence for companies has conditions. The GDAL of the image cannot read a GeoTIFF with JPEG XL compression. The images are not visible as normal files in the Windows Explorer.

**Decided on 30 December 2026** (NDVI of a parcel). The full rules are in [the NDVI design](docs/GEO-61/GEO-61-ndvi-parcel-design.md). It is built.

| Topic | Decision | Reason |
| --- | --- | --- |
| Analysis | The NDVI (greenness) of a drawn parcel, as numbers and classes. The parcel is not coloured. This changes "no analysis" | Chosen by the project owner |
| Parcels | Several, until the viewer closes. Nothing is saved | Chosen by the project owner |
| Two dates | A parcel keeps one result for each image that was measured | The user can compare two dates |
| Unmarked bands | Bands 3 and 4 are filled in, and the user confirms them. Bands named `red` and `nir` are used at once | The app cannot know what an unmarked band holds |
| Large parcels | Refused, with the limit for that image | Chosen by the project owner |
| Calculation | On the server, with GDAL | No new package, and one way to read files |

Known limits of the NDVI (more in [the design](docs/GEO-61/GEO-61-ndvi-parcel-design.md#known-limits)):

- Cloud counts as bare soil and lowers the score. Four bands cannot show what is cloud.
- With a wrong choice of bands, the score is wrong but believable.
- NoData 0 also removes real pixels with the value 0.
- A Sentinel-2 file that still has the −1000 offset gives a wrong NDVI.
- The hectares can be about 0.6% wrong, because they use a sphere.
- The class uses the exact average, and the page shows 2 decimals. So 0.495 shows as 0.50 with "Thin or stressed plants".

**Assumptions, used unless the project owner changes them:**

| Question | Assumption |
| --- | --- |
| Does the grading require the course stack (FastAPI and rasterio)? | No |
| Must uploads still be there after a restart? | Yes |
| Who will use it, and where will it run? | One user on a local machine, and viewers on the office network during the demo. No login |
| When is it due, and how will it be graded? | Not known |

## 3. Scope

| Phase 1: must have | Phase 2: only if agreed | Not included |
| --- | --- | --- |
| Upload, one file at a time | Zoom with two fingers on a touch screen, on the plain picture | Login and permissions |
| List with thumbnails | Several files at once | Editing, and analysis other than the NDVI of a parcel |
| Whole image in a modal | Restore or permanently delete an image | Search and STAC catalogue |
| Clear error messages | | Other formats |
| Delete button that hides an image | | |
| Zoom and pan to full detail | | |
| An image with a position on a world map | | A map of all images at once, choosing a CRS, satellite or offline basemaps |
| Several images as layers on one map | | Renaming, groups, saved projects |
| Upload, download and delete in the viewer | | |
| The user chooses how the values of a layer become colours: bands, range, ramp, classes, codes, hillshade | | Saved or shared display settings, own colour ramps, calculations between bands |
| Each layer has its own opacity, brightness, contrast, gamma and saturation | | A live preview of the sliders, blend modes |
| The NDVI of drawn parcels, for one or more images | | Saved, imported or exported parcels, moving the corners of a parcel, a coloured NDVI map |

## 4. User stories

### Story 1: Upload a GeoTIFF
As a user, I want to upload a GeoTIFF, so that I can view it in my browser.

- [x] I can choose one `.tif` or `.tiff` file from my computer.
- [x] A progress bar at the bottom of the form shows how much of the file is sent. After that, it shows that the server is making the pictures.
- [x] I can see that the upload is in progress, and I cannot send the same form twice by accident.
- [x] When it succeeds, the image appears in the list without a page reload.
- [x] The page checks the file before it sends it: a file is chosen, its name ends in `.tif` or `.tiff`, it is not empty, and it is not over the size limit. The server checks again.
- [x] A file that is not a real GeoTIFF or TIFF is rejected with a clear reason, even if its name ends in `.tif`.
- [x] A file over the size limit is rejected with a message that states the limit.
- [x] After a failed upload, no partial file or list entry remains. (Exception: the server itself stops during the upload.)
- [x] Two files with the same name can both be uploaded. Neither replaces the other.

### Story 2: See the uploaded images
As a user, I want to see a list of my images with thumbnails, so that I can find the one I need.

- [x] Each item shows a thumbnail, file name, upload time, size in pixels and number of bands.
- [x] The newest image is first.
- [x] Thumbnails keep the shape of the image. They are not stretched.
- [x] The list is still there after I reload the page or restart the server.
- [x] When there are no images, a message tells me to upload one.

### Story 3: View the whole image
As a user, I want to click a thumbnail and see the whole image in a modal, so that I can look at it without leaving the list.

- [x] Clicking a thumbnail opens a modal over the list. No new tab opens.
- [x] The modal covers the whole screen. It closes with its "Close" button or the Escape key, and a click at its edge does not close it. The list is then as it was before.
- [x] The whole image is visible and fits the modal, with no part cut off.
- [x] The modal shows the file name, size in pixels, bands, data type, CRS and pixel size.
- [x] If there is no CRS, the modal says "No CRS detected" and shows the image on the map, when the map can draw it. A file with no CRS and no position is at the place of story 6. A file with a position but no CRS is placed by its own numbers.
- [x] The image also has its own address (`/images/{id}`), which shows the same view as a full page and works after a reload. Ctrl+click on a thumbnail opens it in a new tab.
- [x] An unknown address shows "Image not found".
- [x] If someone else has removed the image, the modal shows "Image not found" in the place of the picture.
- [x] If the picture cannot be loaded, a message says so. If the modal cannot be opened, a message says so, and the list and a running upload stay.

### Story 4: Remove an image from the list
As a user, I want to remove an image from the list, so that I see only the images I need.

- [x] Each item in the list has a "Delete" button, with a trash icon and a tooltip.
- [x] Before anything happens, the page asks: "Remove this image from the list? The file stays on the server."
- [x] If I agree, the image disappears from the list without a page reload. If I cancel, nothing changes.
- [x] The image stays hidden after I reload the page or restart the server.
- [x] The address of a removed image shows "Image not found".
- [x] The files and the record stay on the server.

### Story 5: Zoom and pan
As a user, I want to zoom in and move around the image, so that I can see the small details.

These criteria are for the plain picture. It is shown for an image that the map cannot draw, for example with `CRS not supported`, and when the map cannot be loaded. An image without a CRS is on the map. The map has story 6.

- [x] The mouse wheel over the picture zooms in and out. The point under the mouse stays in place, and the page does not scroll.
- [x] Dragging the picture moves it. The picture cannot be lost outside the frame.
- [x] The smallest zoom shows the whole image. The largest zoom shows one image pixel as 8 screen pixels.
- [x] The buttons "+", "−" and "Fit" work with the mouse, the keyboard and touch. "Fit" and a double-click show the whole image again.
- [x] When I stop moving, the visible area becomes sharp, down to single pixels of the original file, with the same colours and brightness.
- [x] While the sharp picture loads, the blurry one stays visible. If it cannot be loaded, a message says so, and zoom and pan still work.

### Story 6: See the image on a world map
As a user, I want to see an image at its true place on a world map, so that I know where it was taken.

- [x] `multispectral_4band.tif`, `scene_b_nodata.tif` and `scene_c_utm.tif` open on the map near 121° east, 14.8° north (Luzon, Philippines).
- [x] `scene_a_no_crs.tif` and `multispectral_bad_no_crs.tif` show "No CRS detected" and open on the map at 0° east, 0° north, in the sea near Africa.
- [x] Images with no CRS and no position, no CRS but a position, a local coordinate system, and a CRS but no position have the same extent as in QGIS.
- [x] An image without a CRS that was uploaded before this rule is on the map too.
- [x] A Sentinel-1 file uploaded before the map was built opens on the map with `Position from control points`.
- [x] `REQUIREMENTS.md` and `README.md` describe the behaviour.
- [x] While the map answer is not here yet, `Loading…` is in the place of the picture. The details are already visible.
- [x] If the map answer cannot be loaded, I see the plain picture and `The map position could not be loaded.`, with no badge.
- [x] If basemap tiles cannot be loaded (no internet, blocked), I see the image at its place on a plain background and `The basemap could not be loaded.`
- [x] The button to the right of "Fit" changes the basemap between raster and vector. The images, their order and the place on the map stay.
- [x] If image tiles cannot be loaded, I see `Some parts of the image could not be loaded.` The map still works.
- [x] If the code of the map cannot be loaded, I see the plain picture and `The map could not be loaded.` The list and the modal keep working.
- [x] A tile message disappears when a later tile of the same layer loads.

On the map:

- The map opens with the whole image visible and some map around it. "Fit" shows the whole top layer that is switched on, and is disabled with no such layer.
- The mouse wheel, dragging, a double-click, two fingers and the buttons "+", "−" and "Fit" move the map. The map cannot be rotated. A double-click zooms in.
- The closest zoom is the largest `max_zoom` of the layers. At the `max_zoom` of a map answer, one image pixel is 4 to 8 screen pixels. The user can zoom out to the whole world.
- Transparent parts of the image show the map below. The credit of the basemap is always visible.
- An image without a real place is on the map with the badge `No CRS detected`, `Local coordinate system` or `No position in the file`.
- An image that the map cannot draw has the badge `CRS not supported`, `Outside the map area` or `Crosses the 180° line`. A CRS in degrees without a position is not drawn either, with `No position in the file`.
- Notes for an image on the map: `Position from control points` and `Approximate position`.

### Story 7: Put images on top of each other
As a user, I want to see several images as layers on one map, so that I can compare them.

- [x] The layers on the map follow the order and the checkboxes of the list.
- [x] "Zoom to layer", "Properties" and "Fit" follow the rules below.

In the tab Layers:

- The viewer starts with one layer, the clicked image. The top row is the top layer. The header always shows the clicked image.
- Each row has a drag handle, a checkbox, the name and "×". "×" removes the layer and keeps the image. Rows are moved with the mouse, a finger or the keyboard.
- A right-click, the menu key or Shift+F10 on a row opens a menu. "Zoom to layer" also works for a hidden layer, and a double-click on the row does the same. "Properties" shows the data of the layer. Escape closes only the menu or the window.
- A layer without a real place has a "?". An image that the map cannot draw is a row that cannot be switched on, with the reason.

### Story 8: Work with the images in the viewer
As a user, I want to upload, download and delete images in the viewer, so that I do not have to leave it.

- [x] A file that is dropped on the upload button or the map is uploaded and becomes the top layer.
- [x] An upload continues after the viewer closes.
- [x] A downloaded file is byte for byte the uploaded file.
- [x] An upload or a "Save as" download that fails shows a message, also when the tab Images is hidden or the viewer is closed.
- [x] A running download still says "Saving…" after the viewer is closed and opened again, and cannot be started twice.
- [x] `REQUIREMENTS.md` and `README.md` describe the layers, the sidebar and the download.

In the tab Images:

- The upload button is at the top, then one row for each image, newest first, with a thumbnail, the name, and the icon buttons "Add to the layers", "Download" and "Delete".
- "Add to the layers" adds the image as the top layer and zooms to it. A click on the rest of the row does nothing. If it is already a layer, it keeps its place and the map only zooms to it. A layer whose position could not be loaded also asks for it again.
- A dropped file opens this tab, also when the sidebar was collapsed. Only one file at a time, and one upload at a time. The checks and messages are those of story 1.
- "Download" saves the original file with its original name, as decided in section 2.
- "Delete" asks the same question as in story 4, and also removes the layer of that image.

A failed upload, download or delete shows a toast at the bottom right of the screen, on the list page and in the viewer. It has the name of the file, and for an upload the reason. It stays until the user closes it, starts that download or delete again or any new upload, or deletes the image. The messages in the tab Images and on the list page stay too. A refused file, such as a wrong file type, has no toast.

### Story 9: Choose how a layer looks
As a user, I want to choose how the values of an image become colours, so that I can see what is in the data.

- [x] A layer starts with "Automatic" and looks as before.
- [x] I can choose the type, bands and range of a layer, and the map shows them after I click "Apply".
- [x] I can show one band with a colour ramp, smooth or in classes, and the legend agrees with the map.
- [x] I can give each code its own colour, and no other colours appear on the map.
- [x] I can show elevation as hillshade, with no visible tile borders.
- [x] Transparent parts stay transparent in every type.
- [x] One setting has the same colours in all tiles and at all zooms. (Zoomed-out tiles of a smooth ramp mix colours.)
- [x] The thumbnail, other users and the plain picture do not change.
- [x] A wrong setting or a failure gives one clear message, and the map keeps the old display.
- [x] I can adjust the opacity, brightness, contrast, gamma and saturation of a layer, with every type. The legend has the same colour changes, without the opacity.
- [x] The map changes only when I click "Apply" or "Reset".
- [x] The page asks before it drops something: "Reset" on a changed image, and "←" or Escape with a change that is not applied.

In the tab Layers:

- Each row has the button "Display", and its menu has the entry "Display". Both are disabled for a layer that is not on the map. They open a panel in place of the list. "←" and Escape go back, and the viewer stays open. With a change that is not applied, they first ask `Discard the changes that are not applied?`
- The panel has the sections "Band rendering", with the type and its settings, and "Layer rendering", with the five sliders. "Apply" and "Reset" stay at its bottom.
- The types are "Automatic", "Colour" (for 2 bands or more), "Grey", "Colour ramp", "Codes" and "Hillshade". "Reset" goes back to "Automatic" and to the start values of the sliders, without "Apply". If the image is changed, or a change is loading, it first asks `Reset the display of this layer?`
- Grey, colour ramp and codes have a legend below the row.
- An applied change goes on the map even when the panel is closed. A failure is then shown in the row of the layer.
- The messages are those of [the design](docs/GEO-32/GEO-32-display-settings-design.md) and the two questions above.

### Story 10: Score the NDVI of a parcel
As a user, I want to draw a parcel and see its NDVI, so that I know how green it is and how it changed.

- [x] I can draw several parcels on the map. They stay until the viewer closes.
- [x] Each parcel shows its hectares, and for each measured image the average with its class, lowest, highest, spread, the share of pixels with data, and the share of each class.
- [x] A parcel keeps its results when I choose another image, so I can compare two dates.
- [x] Without bands named red and nir, nothing is calculated before I click "Use these bands".
- [x] A layer that cannot be measured is greyed out with its reason.
- [x] Escape during a drawing cancels only the drawing.
- [x] A failure shows in its parcel. "Try again" is there only when trying again can help.

In the tab NDVI:

- NDVI = (NIR − Red) / (NIR + Red) for each pixel, then the average. A pixel counts when its centre is inside the parcel. The edges of a parcel are straight on the map (EPSG:3857), not in the CRS of the image.
- The classes are: below 0 "Water"; 0 to below 0.2 "Bare soil, buildings or cloud"; 0.2 to below 0.5 "Thin or stressed plants"; 0.5 and above "Dense plants".
- Below 80% of pixels with data, a warning shows.
- At most 1,000 corners, and 4,000,000 pixels in the box around the parcel (400 km² at 10 m).
- The band table and the messages are those of [the design](docs/GEO-61/GEO-61-ndvi-parcel-design.md).

## 5. How to display the image

These rules apply to both the thumbnail and the large picture. They were tested on the files in section 9.

1. **Choose the bands**, in this order:
   1. Band names, if they include red, green and blue.
   2. Colour tags in the file, if they mark red, green and blue.
   3. Otherwise, the first three bands. Show the note "Band order assumed".
   4. With one or two bands, show the first band. If it has a colour table, use the colours of the table. Otherwise show it in grey.
2. **Set the brightness.** Show `uint8` values as they are. Never stretch a band with a colour table. For other types, stretch each band from its 2nd to its 98th percentile, without NoData, NaN and infinite values. Without this, a 16-bit image looks almost black.
3. **Make missing areas transparent.** Use the file's mask: declared NoData, alpha band or internal mask. If the file does not declare a NoData value, do not guess one.
4. **Reduce the size while reading.** Read the image at the small size directly. Do not load the full image into memory first.
5. **Never enlarge** a small image on the server.

| Picture | Longest side | Format |
| --- | --- | --- |
| Thumbnail | 256 pixels | WebP |
| Large picture | 2048 pixels | WebP |

The Sentinel-2 test image is 10,980 pixels wide, so a 2048-pixel picture shows all of it, but not all its detail. When the user zooms in, the server cuts the visible area from the original file. This cut has at most 2048 pixels on its longest side, and uses the bands and brightness of the large picture.

### Display settings of a layer

The rules above are the type "Automatic". The user can choose another type for a layer on the map:

| Type | The user chooses | How a value becomes a colour |
| --- | --- | --- |
| Colour | A band for red, green and blue. Range | Each band from black to full colour over its range |
| Grey | Band. Range | From black to white over the range |
| Colour ramp | Band. Range. Ramp (`grey`, `viridis`, `magma`, `cividis`, `RdBu`, `BrBG`), reverse. Smooth, or 3 to 9 classes with equal intervals or quantiles. For `RdBu` and `BrBG` a middle value, 0 at the start | Mixed between the colours of the ramp, or one colour for each class |
| Codes | Band. A colour for each code | Each code its own colour. A value that is not in the list is light grey, "Other" |
| Hillshade | Band. Direction of the light (0–360, start 315), height (0–90, start 45), exaggeration (0.1–100, start 1) | Light and shadow from the elevation, taken as metres |

- **Range:** 2–98% (start), min–max, mean ± 2 SD, or fixed. One range is used for all tiles.
- **Automatic numbers are rounded** to about a thousandth of the range, never more coarsely than whole numbers.
- **Classes:** a limit belongs to the lower class. The highest class has no upper limit. Equal quantiles are joined, so there can be fewer classes. With fewer than 2 classes the band has the middle colour.
- **Codes:** only for a band of whole numbers with at most 256 different values.
- **Numbers of a band:** NoData, masked pixels, NaN and infinite values are left out. Min, max, mean and SD are from all pixels. 2–98%, quantiles and the list of codes are from the small version, at most 2048 pixels, so they are estimates for large images.
- **Transparency:** as in rule 3, in every type.

**Layer rendering** changes the finished colours of a layer in the browser, with every type:

| Slider | From, to | Start | Effect |
| --- | --- | --- | --- |
| Opacity | 0% to 100% | 100% | Lower layers and the basemap show through |
| Brightness | −100 to 100 | 0 | Adds the same amount to all colours |
| Contrast | −100 to 100 | 0 | Moves the colours away from middle grey, or to it |
| Gamma | 0.1 to 3.0 | 1.0 | Above 1, the dark parts become lighter |
| Saturation | −100 to 100 | 0 | −100 has no colour, 100 has double |

With the start values, a layer has no filter and opacity 1. The formulas are in [the design](docs/GEO-44/GEO-44-layer-rendering-design.md#the-filter).

## 6. Proposed design

| Part | Choice | Why |
| --- | --- | --- |
| Frontend | React with Vite | Used in the course |
| Styles | Tailwind CSS 4. It needs Chrome 111, Safari 16.4 or Firefox 128, or later | Chosen by the project owner |
| Map in the page | OpenLayers, loaded only when a map is shown | No WebGL needed |
| Vector basemap | `ol-mapbox-style`, loaded only when the vector basemap is shown | The library of the OpenLayers project for such styles |
| Order of the layers | `@dnd-kit/core` and `@dnd-kit/sortable` | Mouse, touch and keyboard |
| Icons | `lucide-react` | Icon buttons have a tooltip, with the mouse and with the keyboard |
| Backend | Go 1.27.5, with the standard `net/http` package | Its router supports methods and `{id}` in paths, so no framework is needed |
| Structure | `domain` (types and calculations), `service` (use cases), `api`, `store`, `raster` (image rules), `gdal` (GDAL commands) | The rules can be tested without HTTP, SQLite or GDAL |
| Read GeoTIFF | `gdalinfo -json` and `gdal_translate` | Read metadata and small versions of large files |
| Brightness | Go calculates the percentiles, and `gdal_translate -scale` applies them | GDAL has no direct option for a 2nd to 98th percentile stretch |
| Create WebP | `gdal_translate`, and `gdalwarp` for map tiles | Go's own packages cannot write WebP |
| Map tiles | `gdalwarp`, and `gdaltransform` to check the position | Reprojects to Web Mercator |
| Colours of a display | A lookup table in a VRT | Keeps the mask of the file |
| Hillshade | `gdaldem hillshade` | GDAL's own method |
| Layer rendering | An SVG filter of the browser, and the opacity of OpenLayers | No WebGL and no new tiles |
| Image details | SQLite, with the `modernc.org/sqlite` driver | No server to set up, and no C compiler needed. Can move to PostgreSQL later |
| Files | A Docker volume, mounted at `/data` in the container | In a folder of Windows, a rename can be refused and SQLite can have problems with locks. Can move to object storage later |
| Run | Docker with Compose. The image has GDAL 3.13.4 (`ghcr.io/osgeo/gdal:ubuntu-small-3.13.4`) | One command, and the same GDAL on every computer |

**Upload steps:** receive in parts → check → read metadata → create the large picture → create the thumbnail from it → save the record last. If any step fails, delete the files. Saving the record last means that the list never shows a broken image.

### GDAL commands

In the program, only the package `internal/gdal` builds GDAL commands and runs them ([design](docs/GEO-2/GEO-16/GEO-16-gdal-package-design.md)). `raster` calls its Go functions and keeps our rules: the bands, the brightness, the zoom levels and the reasons. Tests run GDAL through `internal/gdal/gdaltest`. The test `TestOnlyHere` checks this: no other folder may import `os/exec`, and only test files may import `gdaltest`.

Checked with GDAL 3.13.4 on 25 December 2026. The full chain gave the expected colours on the three `multispectral` files. Both Sentinel-2 pictures took less than 2 seconds. That file has built-in small copies (overviews), so a large file without them will be slower.

1. `gdalinfo -json -if GTiff` reads the size, bands, band names, colour tags, data type, NoData, CRS and pixel size. It fails if the file is not a TIFF.
2. `gdal_translate -if GTiff -ot Float64 -b ... -b mask,N -outsize ...` makes one small temporary GeoTIFF with the chosen bands. The last band is the mask. For a grey picture, repeat the band three times, because WebP needs 3 or 4 bands. Leave out `-outsize` if the image is already small enough. Otherwise give both width and height, at least 1 pixel each.
3. For types other than `uint8`, convert the small file to raw values (`-of ENVI`). Go calculates the percentiles from them, without masked pixels, NaN and infinite values.
4. `gdal_translate -ot Byte -scale_1 ... -a_nodata none -colorinterp red,green,blue,alpha -of WEBP -co QUALITY=80` makes the large picture. For `uint8`, leave out the `-scale` options.
5. `gdal_translate -r average -outsize ... -of WEBP -co QUALITY=80` makes the thumbnail from the large picture.

For zoom, one command cuts an area from the original file:

6. `gdal_translate -if GTiff -ot Byte -b ... -b mask,N -scale_1 ... -srcwin X Y WIDTH HEIGHT -outsize ... -a_nodata none -colorinterp red,green,blue,alpha -of WEBP -co QUALITY=80`. The bands and the `-scale` values are the ones used for the large picture. The upload saves them in `display.json` in the image's folder. For `uint8`, leave out the `-scale` options. Checked on `multispectral_4band.tif`: the result has the same pixels as steps 2 and 4.

For a band with a colour table, steps 2 and 6 first make a temporary GeoTIFF in colour, because `-expand` cannot write the mask as a band:

- `gdal_translate -if GTiff -of GTiff --config GDAL_TIFF_INTERNAL_MASK YES -b N -expand rgb -mask mask,N -a_nodata none`, with the `-outsize` of step 2, or the `-srcwin` and `-outsize` of step 6.
- Leave out step 3. The WebP is then made from the temporary file with `-b 1 -b 2 -b 3 -b mask,1` and no `-scale` options.
- `display.json` has `"palette": true`. An image uploaded before this rule does not have it and stays grey. Upload the file again to see its colours.

Rules for running them:

- Pass arguments as a list, never through a shell. Never put the user's file name in a command.
- Set a time limit for each command. It is the setting `GDAL_TIMEOUT`, 60 seconds by default.
- Use the exit code to decide if a command failed. GDAL printed an error for `multispectral_4band_cog.tif` but still succeeded.
- Of steps 1 to 6, use `EMPTY_DIR` only in 1, 2 and 6. In step 3 it makes GDAL fail without a message. The map commands are below.
- Set `GDAL_PAM_ENABLED=NO`, so that GDAL does not write extra `.aux.xml` files.
- Delete temporary files after success and after failure.

### GDAL commands for the map

Added on 28 December 2026. They use GDAL 3.13.4 and the same rules as above. The server now needs `gdalwarp` and `gdaltransform` too. Every command that opens the upload directly has `-if GTiff`, except `gdaltransform`, which has no such option. A command that reads a VRT does not have it.

The first map or tile request for an image prepares it, also for old uploads. The server writes `/data/images/{id}/map/`:

1. `gdalinfo -json -if GTiff` is the first check: does the image have a CRS that is not local, and a geotransform or control points? Never decide this from the exit code of `gdalwarp`.

   An image that fails this check has no real place (`no_crs`, `local_crs` or `no_position`). It is placed as QGIS places it:
   - With no CRS or a local one, its numbers are metres in EPSG:3857: `-a_srs EPSG:3857`.
   - With no geotransform and no control points, it also gets `-a_ullr 0 0 WIDTH -HEIGHT`: from 0,0 to the east and south, one for each pixel.
   - With a CRS but no position, the pixel numbers are coordinates of that CRS. A CRS in degrees is not placed.
   - `gdal_translate -if GTiff -of VRT` with these options makes `placed.vrt`, which steps 2 to 4 read. `level-K.vrt` and `position.vrt` of steps 5 and 6 get the same options. For control points, the server writes the CRS of the points into these VRT files itself.
2. `gdalwarp -q -if GTiff -of VRT -t_srs EPSG:3857 [-tps] original.tif /vsistdout/`, then `gdalinfo -json grid.vrt`, gives the extent and the pixel width on the map. The server writes `grid.vrt` from the output of `gdalwarp`, so that a full disk is an error and not a reason. `-tps` is used only for control points. If the command fails, the reason is `not_convertible`. If the extent is completely north or south of the map, it is `outside_map`. For an image without a real place, this also applies east and west, and it keeps its first reason when it cannot be placed.
3. Only for an extent at least 25% of the world wide: `gdaltransform -t_srs EPSG:3857 -output_xy [-tps] original.tif` converts the image centre and the point one pixel to its right. This finds images that cross the 180° line (`crosses_180`).
4. The command of step 2 again, with `-to ONLY_BEST=YES -to ALLOW_BALLPARK=NO`. If only this one fails, the position is marked as approximate.
5. `level-0.vrt`, `level-1.vrt`, …: `gdal_translate -of VRT` with the bands, mask and `-scale` values of `display.json`, as in step 6. Level `k` is 2^k times smaller. Level 0 is always made, and more levels while the longest side is over 2048 pixels. For a colour table, an `expanded-K.vrt` in colour comes first.
6. `base.vrt`: `preview.webp` with the position data of the original. Zoomed-out tiles use it, so they do not read the large original.
7. `map.json` keeps the answer. An image that cannot be placed is also remembered there. It has `"version": 2`. An older answer that did not place an image for `no_crs`, `local_crs` or `no_position` is made again.

**VRT rule:** each VRT names its source relative to itself, so that the data folder can be moved. The folder `map/` is written under a temporary name and then renamed.

One tile is one command:

`gdalwarp -q -of WEBP -co QUALITY=80 -t_srs EPSG:3857 -te WEST SOUTH EAST NORTH -ts 512 512 -dstalpha -r near [-tps] level-K.vrt tile.webp`

It uses the largest level whose pixels are not larger than the pixels of the tile. When the map is zoomed in further than the original, it uses level 0. If the level is not made, it uses `base.vrt` with `-r average`. The tile is written to the temporary folder of the system. At most 8 tile commands run at the same time, or the number of processors if that is lower.

`EMPTY_DIR` is on for every command that opens the upload, directly or through a VRT.

### GDAL commands for the display settings

Added on 29 December 2026. The server now needs `gdaldem` too, and does not start without it. It needs GDAL 3.11 or newer, because the numbers of a band use the pixel function `reclassify`. It was tested with 3.13.4 only. Every command that opens the upload, directly or through a VRT, has `EMPTY_DIR`, and one that opens it directly has `-if GTiff`.

**Numbers of a band.** Calculated on the first request, and saved in `/data/images/{id}/bands/{band}.json`.

1. `gdal_translate -ot Float64 -oo OVERVIEW_LEVEL=NONE -b N -b mask,N [-outsize ...]`, then to raw values (`-of ENVI`): the small version. Go calculates 2–98% and the codes from it. The overviews of a file are not used, because averages are values that are in no pixel.
2. `gdal_translate -of VRT -b N -mask mask,N`, then `gdalinfo -json -stats` on that VRT: min, max, mean and SD of all pixels.

The mask in both steps is the alpha band when the file has one, `N` is another band and the mask of `N` is not one for the whole file. For a declared NoData value or an alpha mask, the VRT of step 2 turns NoData and infinite values into NaN with GDAL's pixel function `reclassify`. Other bands get this only when the first run gives no finite numbers. Step 1 leaves out the declared NoData value, NaN and infinite values in Go.

**Files of a display**, in `/data/images/{id}/displays/{key}/`. The key is a hash of the settings.

- `level-K.vrt`: as in `map/`, with the bands of the display and the mask of its first band. Go replaces the scale of bands 1 to 3 with a lookup table (`<LUT>`). Codes use `-oo OVERVIEW_LEVEL=NONE`.
- `picture.tif`: the display with at most 2048 pixels on its longest side. `base.vrt` is this picture with the position of the image.

One tile is the command of the map. Classes and codes use `-co LOSSLESS=YES` in place of the quality, and always `-r near`, so that no new colours appear.

**Hillshade.** The level files and `picture.tif` hold the elevation as Float32, not colours. One tile is three commands:

1. `gdalwarp -ot Float32 -dstnodata -99999 -et 0 ... -ts 514 514` (`bilinear`, or `average` from `base.vrt`): the tile and 1 pixel around it.
2. `gdaldem hillshade -compute_edges -az ... -alt ... -z ... -s FACTOR`. `FACTOR` is the cosine of the latitude of the image centre, or 1 for an image without a real place.
3. `gdal_translate -srcwin 1 1 512 512 -b 1 -b 1 -b 1 -b mask,1` to WebP.

### GDAL commands for the NDVI

Added on 30 December 2026. The files are in the temporary folder of the system, and are deleted after the answer. One calculation runs at a time.

1. `gdaltransform -i -t_srs EPSG:3857 -output_xy`: the corners become pixels, which gives the box around the parcel.
2. `gdal_translate -ot Float64 -b RED -b NIR -b mask,RED -b mask,NIR -srcwin ... -a_nodata none -colorinterp gray,gray,gray,gray`: this box. With an alpha band, that band is used in place of `mask,N`. Without `-colorinterp`, GDAL reads a mask as transparency.
3. `gdalwarp -cutline outline.geojson -te ... -ts ... -dstalpha -r near`: the same pixels, and one more band that says what is inside.
4. `gdal_translate` to raw values. Go calculates the numbers.

### API

| Method and path | Does | Success | Errors |
| --- | --- | --- | --- |
| `POST /api/images` | Upload one file | 201 with the image details | 400 no file sent, 413 too large, 422 not a readable TIFF, damaged pixel data or complex-number data |
| `GET /api/images` | List, newest first | 200 | |
| `GET /api/config` | Settings for the web page: `{"basemap_url": "...", "basemap_attribution": "...", "basemap_vector_url": "...", "max_file_bytes": 5000000000}`. An empty address means no basemap of that kind. `max_file_bytes` is the largest file of an upload | 200 | |
| `GET /api/images/{id}` | Details of one image | 200 | 404 |
| `DELETE /api/images/{id}` | Hide one image. Deletes no files | 204 | 404 |
| `GET /api/images/{id}/thumbnail` | Small WebP | 200 | 404 |
| `GET /api/images/{id}/preview` | Large WebP | 200 | 404 |
| `GET /api/images/{id}/file` | The original file, unchanged, as a download with its original name. Answers ranges and `HEAD` | 200, 206 for a range | 404 |
| `GET /api/images/{id}/region?x=&y=&width=&height=` | WebP of one area, given in pixels of the original image. Longest side 2048 pixels at most, never enlarged | 200 | 400 the area is missing or not inside the image, 404 |
| `GET /api/images/{id}/map` | Says if the image can be placed on the map, and where | 200, also for an image that cannot be placed | 404 `Image not found.` |
| `GET /api/images/{id}/tiles/{z}/{x}/{y}` | One map tile: WebP, 512 × 512 pixels, transparent outside the image. Display settings can follow in the address | 200 | 400 `This map tile does not exist.` or `These display settings are not valid.`, 404 (see below) |
| `GET /api/images/{id}/bands/{band}` | Numbers of one band, from 1: `min`, `max`, `mean`, `stddev`, `low` and `high` (2nd and 98th percentile), `codes` (a list, or null) | 200 | 404 `Image not found.`, or `Not found.` for an unknown band; 422 `This band has no values.` |
| `GET /api/images/{id}/display?...` | Checks the settings, makes the files, and answers with the tile address and the legend | 200 | 400 `These display settings are not valid.`, 404 `Image not found.`, or `Not found.` for an image that is not on the map |
| `GET /api/images/{id}/ndvi` | Says if the NDVI can be calculated, and with which bands | 200, also when it cannot | 404 `Image not found.` |
| `POST /api/images/{id}/ndvi` | The NDVI of the outline in the body. Saves nothing | 200 | 400 and 422 (see below), 404 `Image not found.`, or `Not found.` for an unknown band |

Any request can also return 500, for a GDAL time limit or an unexpected error. Every error has a clear message.

**The two map addresses** ([full rules](docs/GEO-1/GEO-11/GEO-11-map-tiles-design.md)):

- `/map` for a placed image: `placed` (true), `reason` (only for an image without a real place: `no_crs`, `local_crs` or `no_position`), `crs` (then it can be null), `source` (`geotransform` or `control_points`), `approximate`, `extent` (west, south, east, north in EPSG:3857 metres), `min_zoom`, `max_zoom` and `tiles` (the tile address with `{z}`, `{x}`, `{y}` and `?v=1`).
- `/map` for other images: `{"placed": false, "reason": ...}`. The reasons are `not_convertible`, `outside_map` and `crosses_180`. `no_position` is used for a CRS in degrees without a position. `no_crs`, `local_crs` and `no_position` also stay the reason when such an image cannot be converted.
- Tiles use the normal web map numbering (`y` = 0 in the north), with 512-pixel tiles. 400: a value is not a whole number, the zoom is outside `min_zoom` to `max_zoom`, or the number is outside the grid. 404 `This map tile does not exist.`: the tile does not touch the extent, or the image is not placed. 404 `Image not found.`: unknown or hidden image.
- A tile with status 200 has `Cache-Control: private, max-age=31536000, immutable`.

**The display addresses** ([full rules](docs/GEO-32/GEO-32-display-settings-design.md)):

- The settings are query parameters, the same for `/display` and for a tile: `type` (`rgb`, `grey`, `ramp`, `codes`, `hillshade`), `band` (three times for `rgb`), `min` and `max` (`rgb`, `grey`, `ramp`), `ramp`, `reverse=1`, `limits=100,300` (classes), `color=1:440154` (once for each code), `azimuth`, `altitude` and `z` (hillshade).
- `/display` also takes `classes` and `mode` (`equal`, `quantile`) in place of `limits`. The tile address of the answer always has the limits.
- The answer is `{"tiles": "...&type=...", "legend": {"kind": "ramp", "entries": [{"value": 80, "color": "#440154"}, ...]}}`. `kind` is `ramp`, `classes` or `codes`. The value of the highest class and of "Other" is null. `rgb` and `hillshade` have `"legend": null`.
- A tile with settings has the checks of `/display`. A tile without them does not change. A tile address gives the same picture for ever.
- All values are parsed as numbers or found in a fixed list. No text from the address goes into a command, a file name or a VRT.

**The NDVI addresses** ([full rules](docs/GEO-61/GEO-61-ndvi-parcel-design.md#api)):

- `GET` answers `{"available": true, "reason": null, "bands": [1,2,3,4], "red": 3, "nir": 4, "confirm": false}`. `confirm` is true when the user must check the bands. The reasons are `one_band`, `no_nir` and `no_position` (no real position, control points, a rotated image, an image that GDAL cannot convert to the map, or one in degrees that reaches past -180 or 180).
- The body of `POST` is `{"red": 3, "nir": 4, "outline": [[x, y], ...]}`, in EPSG:3857 metres. The answer has `mean`, `min`, `max` and `stddev` (null without valid pixels), `pixels`, `valid` and `classes` (4 counts).
- 400: `This parcel is not valid.`, `The outline crosses itself. Draw it again.`, `This parcel is too large. The limit for this image is about N hectares.`, `This parcel is outside the image.` or `This band cannot be used for NDVI.` 422: `NDVI is not available for this image.`

### Image record

`id` (UUID), `original_name`, `uploaded_at` (UTC), `file_size`, `width`, `height`, `band_count`, `band_names`, `data_type`, `nodata`, `crs` (can be empty; for new uploads, the CRS of the control points when they place the image, or when there is no other), `pixel_size` (can be empty), `bands_assumed` (true or false). The database also keeps `hidden`, which the API does not return.

## 7. Quality and safety

- **Large files:** write the upload to disk in parts. Do not hold the whole file in memory.
- **Speed target (proposal):** after the upload finishes, the thumbnail of the 334 MB test image appears within 10 seconds on a developer laptop. In Docker on 30 December 2026, the upload took 2.07 seconds (2.48 on Windows).
- **File names:** save files under the generated `id`, never under the user's file name. A name such as `../../file.tif` must not be able to leave the data folder.
- **File check:** open the file with `gdalinfo -if GTiff`, which allows only the GeoTIFF driver. Do not trust the file extension. Reject complex-number data with a clear message.
- **Data:** use only synthetic or open data. Do not upload client or operational data.
- **Location privacy:** an image on the map asks the basemap provider for the tiles around it. Set `BASEMAP_URL=` in `.env` for a sensitive location.
- **No login:** use it only on this computer or on the office network, and only for the demo. Never open it to the internet.

## 8. Build order

Each step gives something that you can show.

| Step | Build | Finished when |
| --- | --- | --- |
| 1 | A Go package that runs GDAL: GeoTIFF in, pictures and metadata out | All files in section 9 give the expected result |
| 2 | The API, with storage | You can upload and list with `curl` |
| 3 | The list page with upload | Stories 1 and 2 pass |
| 4 | The whole image in a modal, and the image page | Story 3 passes |
| 5 | Errors, tests and a README | Section 10 is complete |

Start with step 1. It has all the GIS logic, and you can test it without a web page.

## 9. Test files

The first six are in the folder `testdata`. The Sentinel-2 images are in `E:\gis-onboard\reference\sentinel-2`.

| File | Tests | Expected result |
| --- | --- | --- |
| `multispectral_4band.tif` | 4 bands, 16-bit, band names in the order blue, green, red, nir | Uses bands 3, 2, 1. The river is blue. The empty corner is transparent |
| `multispectral_4band_cog.tif` | The same image without band names | Uses bands 1, 2, 3 with the note "Band order assumed". The river is dark red, because the order is wrong |
| `multispectral_bad_no_crs.tif` | No CRS, NoData or band names | Shows "No CRS detected" and the note. The corner is black, not transparent |
| `scene_a_no_crs.tif` | 8-bit, no CRS | Displays normally with "No CRS detected" |
| `scene_b_nodata.tif` | NoData borders | The top and right edges are transparent |
| `scene_c_utm.tif` | A normal 8-bit image | Displays normally |
| `S2A_51PTS_20240416_0_L2A_TCI.tif` | 334 MB, 10,980 × 10,980 pixels | Uploads without high memory use. The whole scene is visible |
| `S2A_51PTS_20240416_0_L2A_4band_20km.tif` | NDVI: Luzon, April. 2000 × 2000 pixels, bands named blue, green, red, nir | The bands are used at once |
| `S2B_51PTS_20241127_0_L2A_4band_20km.tif` | NDVI: the same place, November | A parcel shows the results of both dates |
| `S2B_32TNR_20241228_0_L2A_4band_20km.tif` | NDVI: Italy, 38% of the image is empty | Across the empty part, fewer pixels with data and a warning |

On the map, the first six files give:

| File | On the map |
| --- | --- |
| `multispectral_4band.tif` | Near 121.00° east, 14.80° north. The map shows in the empty corner |
| `multispectral_4band_cog.tif` | The same place, with the note "Band order assumed" |
| `multispectral_bad_no_crs.tif` | At 0,0, 480 metres east and south, with "No CRS detected". The place is not real |
| `scene_a_no_crs.tif` | At 0,0, 400 metres east and south, with "No CRS detected". The place is not real |
| `scene_b_nodata.tif` | Near 120.97° east, 14.83° north. The map shows at the top and right edges |
| `scene_c_utm.tif` | Near 121.06° east, 14.77° north |

The automated tests make small files with a colour table: 8-bit, 16-bit, with NoData, with an internal mask, and wider than 2048 pixels. Expected result: the colours of the table in the thumbnail, the large picture and zoom.

For the display settings, the automated tests make other small files. Expected result: known values have their colours; classes and codes have only their own colours, also with averaged overviews for codes; NoData, an internal mask and an alpha band stay transparent; a hillshade tile differs from one large hillshade by at most 1 of 255.

For the NDVI, a separate calculation without GDAL's cutline gives the same pixels and the same mean:

| Case | Inside | With data | Mean |
| --- | --- | --- | --- |
| `multispectral_4band.tif`, inside the image | 17,980 | 17,711 | 0.5116765629 |
| The same, past the west edge | 28,424 | 23,976 | 0.5160823771 |
| The same image in degrees, pixels not square | 18,352 | 15,491 | 0.5159682707 |
| Luzon in April, outline A | 106,204 | 106,204 | 0.4499015881 |
| Luzon in November, outline A | 106,204 | 106,204 | 0.4950282607 |

The first three are automated tests. Outline A was checked by hand, in EPSG:3857: 13435754.773708086, 1698693.2189580968; 13440467.48952449, 1698019.7350173753; 13439794.24440786, 1695325.7992544894; 13436091.3962664, 1695999.2831952109.

Also test: a text file renamed to `.tif` (rejected), a file over the limit (rejected), the same file uploaded twice (two entries), and an upload cancelled halfway (no entry).

## 10. Definition of done

- [x] All acceptance criteria in section 4 pass.
- [x] Every file in section 9 gives the expected result.
- [x] Automated tests cover band choice, colour tables, brightness, NoData, missing CRS and rejected files.
- [x] The README explains how to install, run and test the app.
- [x] No uploaded data or secrets are in Git.
- [ ] The tech lead has seen a demo.
