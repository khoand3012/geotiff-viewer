# Image on the world map: design

Status: **approved by the owner**, 28 December 2026. **Built.** All checks in "Finished when" have passed; the last one, a Sentinel-1 file of the owner on the map, on 28 December 2026. Part 2 of 2. It needs part 1, [Map tiles on request](GEO-11-map-tiles-design.md).

**Replaced in part:** the rule for images without a CRS or a position (no map for them) is replaced by [Layers and images sidebar](../GEO-1-layers-sidebar-design.md), "Images without a map position".

**Added on 29 December 2026:** the [vector basemap](#vector-basemap).

## Intent

When a user opens an image, they see it on a world map at the exact place that its CRS gives. So they know at once where the image was taken. If the file has no CRS, the page says so and shows the plain picture, with no map.

This replaces the assumption "no basemap" in `REQUIREMENTS.md`, section 2.

## Goals

- The map replaces the plain picture in both places where an image opens: the modal and the page `/images/{id}`.
- The badge "No CRS detected" appears when there is no CRS. Then no map code, no tile and no basemap is loaded.
- Zoom and pan to single image pixels, as now.

**Not included:** choosing a CRS, a list or map of all images together, an opacity slider, a switch between map and plain picture, satellite basemaps, an offline basemap, the globe.

**It has failed if** the map loads for an image without a CRS, or a missing basemap hides the image.

## Decisions

| Topic | Decision | By |
| --- | --- | --- |
| Library | OpenLayers (`ol` 10.11). It needs no WebGL, and is smaller than MapLibre (about 72 kB against about 400 kB, compressed). See [the comparison](GEO-11-images-on-a-world-map-research.md) | Proposed, and accepted with this spec |
| Basemap | OpenStreetMap, online. Its address is a server setting | Owner, 28 December 2026 |
| Image tiles | From our server, already in Web Mercator | Owner, 28 December 2026 |

Other approaches: MapLibre is better for sharp vector basemaps, but needs WebGL2. Letting the browser reproject the image needs less server work, but does not support rotated images or control points.

**Privacy.** Opening an image on the map asks openstreetmap.org for the tiles around it. So the provider can see which place is viewed, and the network address. The image itself is never sent. The owner accepted this for the demo. Do not use it for images whose location is sensitive: set `BASEMAP_URL=` (nothing after the `=`) in `.env` and restart the server.

## What the user sees

**An image with a position:**

```
┌──────────────────────────────────────────────────────────┐
│ river.tif   Size  Bands  Data type  CRS  Pixel size   [X] │
├──────────────────────────────────────────────────────────┤
│   street map                                 [+] [−] [Fit]│
│            ┌──────────────┐                               │
│            │  the image   │                               │
│            └──────────────┘                               │
│                              © OpenStreetMap contributors │
└──────────────────────────────────────────────────────────┘
```

- The map opens with the whole image visible and some map around it. "Fit" returns to this view.
- The mouse wheel, dragging, a double-click, two fingers, and the buttons "+", "−" and "Fit" move the map. The map cannot be rotated.
- A double-click zooms in, as on other web maps. In the plain picture it still shows the whole image.
- The closest zoom is `max_zoom` of the map answer. The user can zoom out to the whole world.
- Transparent parts of the image show the map below.

**An image without a position:** the badge is next to the file name, and the present picture viewer is below it, unchanged.

| `reason` | Badge |
| --- | --- |
| `no_crs` | **No CRS detected** |
| `no_position` | No position in the file |
| `local_crs` | Local coordinate system |
| `not_convertible` | CRS not supported |
| `outside_map` | Outside the map area |
| `crosses_180` | Crosses the 180° line |

Only the first text was given by the owner. The others are proposals: "No CRS detected" would not be true for them.

**Notes for a placed image,** in the same style: `Position from control points` when `source` is `control_points`, and `Approximate position` when `approximate` is true.

**CRS in the details:** the `crs` of the map answer for a placed image, otherwise the CRS of the record or `No CRS`.

## When something fails

| Case | What the user sees |
| --- | --- |
| The map answer is not here yet | `Loading…` in the place of the picture. The details are already visible |
| The image was removed from the list | `Image not found` in the place of the picture |
| The map answer cannot be loaded | The plain picture, and `The map position could not be loaded.` No badge |
| Basemap tiles cannot be loaded (no internet, blocked) | The image at its place on a plain background, and `The basemap could not be loaded.` A basemap tile with no answer after 10 seconds fails too, so that it does not stop the image tiles (image tiles have no time limit) |
| Image tiles cannot be loaded | `Some parts of the image could not be loaded.` The map still works |
| The code of the map cannot be loaded | The plain picture, and `The map could not be loaded.` The list and the modal keep working |

A tile message disappears when a later tile of the same layer loads.

## Settings

Two settings of the server, in the file `.env` (see [the settings plan](../../GEO-2/GEO-14/GEO-14-env-settings-plan.md)):

| Name | Default |
| --- | --- |
| `BASEMAP_URL` | `https://tile.openstreetmap.org/{z}/{x}/{y}.png`. Present but empty means no basemap |
| `BASEMAP_ATTRIBUTION` | `© <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener">OpenStreetMap</a> contributors` |

The link in the credit opens in a new tab, so that the image stays open.

The page gets them from `GET /api/config`: `{"basemap_url": "...", "basemap_attribution": "...", "basemap_vector_url": "...", "max_file_bytes": 5000000000}`. An empty address means no basemap of that kind. The last field is for the upload form. If this request fails, the page shows the basemap message and the image without a basemap. For the map, the page asks for it only when an image is placed. The list page also asks for it when it opens, for the upload form.

The rules of OpenStreetMap: the attribution is always visible, the browser sends its normal `Referer` header, and nothing is downloaded in advance.

## For the builder

- **Load the map code only when an image is placed.** It must not be in the first file of the page.
- **Tile grid:** origin at the top left corner of the world, 512-pixel tiles, limited to `extent` and to `min_zoom` … `max_zoom`. Do not use `createXYZ` with an `extent`: it moves the origin to the image, and every tile address is then wrong. This was tested.
- The basemap has normal 256-pixel tiles, up to zoom 19. OpenLayers enlarges them after that.
- The page must still work over plain HTTP from another computer.
- Both parts of the app keep working: the region address and the present viewer stay for images without a position.

## Known limits

- The basemap can itself be some metres wrong. A correct image can look moved against it.
- On screens with a high pixel density, the image can look slightly soft between zoom levels.
- Each opened image needs the internet for the basemap.

## Finished when

- `multispectral_4band.tif`, `scene_b_nodata.tif` and `scene_c_utm.tif` open on the map near 121° east, 14.8° north (Luzon, Philippines).
- `scene_a_no_crs.tif` and `multispectral_bad_no_crs.tif` show "No CRS detected", and the browser asks for no map code, tile or basemap.
- A Sentinel-1 file uploaded before this change opens on the map with `Position from control points`.
- `REQUIREMENTS.md` and `README.md` describe the new behaviour.

## Vector basemap

Decided by the owner on 29 December 2026. Built.

- OpenFreeMap, style Liberty, online, with no key. Its address is the setting `BASEMAP_VECTOR_URL`. An empty value removes the button, and an empty `BASEMAP_URL` turns off both maps.
- A button to the right of "Fit" changes between raster and vector. The first map is raster, then the browser remembers the choice. Each provider is asked only when its map is shown.
- The library is `ol-mapbox-style`, of the OpenLayers project. It is loaded only when the vector map is shown.
- Labels use a font of the computer, so that no font server is asked.
- Known limit: OpenFreeMap gives no guarantee.
