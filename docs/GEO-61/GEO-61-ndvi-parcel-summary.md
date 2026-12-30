# NDVI of a parcel: summary

Branch `ndvi-parcel`, 30 December 2026. [Design](GEO-61-ndvi-parcel-design.md), [plan](GEO-61-ndvi-parcel-plan.md).

## What was built

- A third tab, "NDVI", in the sidebar. The user chooses an image and its red and near infrared bands, draws parcels on the map, and gets numbers and classes for each parcel. A parcel keeps one result for each measured image. Nothing is saved.
- Two addresses, `GET` and `POST /api/images/{id}/ndvi`. GDAL cuts the pixels, Go calculates. One calculation runs at a time.
- Outlines and drawing on the map, with OpenLayers. No new package, and no change of the database.
- Three Sentinel-2 images with 4 bands, in `E:\gis-onboard\reference\sentinel-2` ([report](GEO-62/GEO-62-ndvi-parcel-task-1-report.md)). They are not in Git.

## Checks

| Check | Result |
| --- | --- |
| Go tests, `go vet`, format check, in Docker | All pass |
| Web tests, lint, build | 822 tests pass, no message, builds |
| Numbers, Luzon, against a separate calculation with numpy | The same pixels, average, lowest, highest, spread and classes. April: 106,204 pixels, 0.4499015881. November: 106,204 pixels, 0.4950282607 |
| Browser, on a test server | Both dates in one parcel; Italy across the empty part (48% with data, and the warning); outside the image; no data; unmarked bands; an image without near infrared; a crossing outline; Escape, also with the panel "Display" open; a hidden layer; changed colours; raster and vector map; a window of 480 pixels |
| Browser, after the last fixes | Changed bands block "Draw a parcel" until "Use these bands"; the fields are locked during a drawing; one request at a time |
| Largest parcel (4,000,000 pixels) | 0.9 s, 323 MB of memory, 427 MB of temporary files |
| Reviews | Each task, the whole branch and the fixes: no critical or important finding is open |

The edges of a parcel are straight on the map (EPSG:3857). With edges that are straight in the UTM grid of the image, the same parcel has 106,206 pixels, 2 more. The app uses what the user sees.

The parcel of the check, in EPSG:3857: 13435754.773708086, 1698693.2189580968; 13440467.48952449, 1698019.7350173753; 13439794.24440786, 1695325.7992544894; 13436091.3962664, 1695999.2831952109.

The reviews found one important fault, which is fixed: after a change of the bands without "Use these bands", a new parcel was scored with the old bands.

**Not checked:**

- A real touch screen. The tests use touch events, and the narrow window was used with a mouse.
- Firefox and Safari.

## Decisions

| Decision | Cost if wrong |
| --- | --- |
| An image in degrees that reaches past 180° cannot be measured, also a world grid that is half a pixel too wide | Such images need a shift in the code |
| The page asks for one result at a time | With many parcels, a new image waits for the earlier results |
| The image and band fields are locked during a drawing | The user must cancel the drawing to change them |
| "The newest is open" follows the order of the answers | Only which result is open |
| The class uses the exact average, and the page shows 2 decimals | 0.495 shows as 0.50 with "Thin or stressed plants" |

## Open points

- **The owner decides:** a box that is very long and thin (1 x 1,900,000 pixels) runs until the limit of 60 seconds, and other NDVI requests wait. A limit for each side of the box would prevent it.
- **The owner decides:** the message `This parcel is too large. The limit for this image is about N hectares.` means the box around the parcel. A long diagonal parcel can be refused although its own area is below N.
- An answer below 500 without a text, for example from a proxy, says "Please try again" but has no button.
- `postgresql` (GEO-56) also changes `README.md` and `internal/api/api_test.go`. Expect small conflicts there.
