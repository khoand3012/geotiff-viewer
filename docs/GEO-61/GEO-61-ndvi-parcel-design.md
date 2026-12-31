# NDVI of a parcel: design

Date: 30 December 2026. Status: **approved by the owner**. Epic GEO-61. The work is in [the plan](GEO-61-ndvi-parcel-plan.md).

## Context

The viewer shows images but measures nothing. The owner wants a new tab where the user draws a parcel on an image and gets its NDVI (greenness) score with an analysis, and real 4-band Sentinel-2 images to use it on. The purpose is to answer "how green is this parcel, and how did it change?" in the app, without QGIS.

`REQUIREMENTS.md` section 3 lists "analysis, such as NDVI" as not included. This design changes that.

**Decisions of the owner (30 December 2026)**

| Topic | Decision |
| --- | --- |
| Analysis | Numbers and classes. The parcel is not coloured (replaced on 31 December 2026: [it is coloured](../GEO-69/GEO-69-parcel-colours-design.md)) |
| Parcels | Several, kept until the viewer closes. Nothing is saved |
| Two dates | A parcel keeps one result for each image that was measured |
| Unmarked bands | 3 and 4 are filled in, and the user confirms before anything is calculated |
| Large parcels | Refused, with the limit for that image |
| Calculation | On the server, with GDAL |
| Images | Three areas of 20 x 20 km |
| Branch | A new one from `main`. GEO-56 (`postgresql`) continues later |

## What the user sees

A third tab, "NDVI", in the sidebar:

```
Image   [ S2B_51PTS_20241127… v ]
Red [3 red v]   Near infrared [4 nir v]
[ Draw a parcel ]
----------------------------------------
Parcel 1              12.4 ha  [zoom][x]
 v S2B_…20241127   0.56   Dense plants
     Low 0.12  High 0.88  SD 0.14
     Pixels with data: 100%
     Water 0% | Bare 4% | Thin 28% | Dense 68%
 > S2A_…20240416   0.31   Thin plants
```

**Image and parcels**

- The list has the layers of the map, also hidden ones. A layer that cannot be measured is greyed out, with its reason. The start is the top layer that can be measured. The choice stays when layers are added or moved. If its layer is removed, the next one is chosen.
- A new parcel, or another image, calculates what is missing for the chosen image. The other results stay. New bands replace only the results of that image. Bands are remembered for each image.
- A parcel that does not touch the chosen image shows `Outside this image` and is not sent.
- Results of a removed layer stay. "x" removes the parcel with all its results.

**Drawing**

- Click the corners. A double-click, or a click on the first corner, finishes.
- Escape, another tab, a dropped file, collapsing the sidebar or removing the chosen layer cancels the drawing only. The viewer stays open.
- In a narrow window the sidebar covers the map. It collapses when drawing starts, and opens again at the end. This collapse does not cancel.
- "Draw a parcel" is disabled, with a reason, without a ready map or without usable bands.
- Outlines and numbers stay above all layers on the map.

**Bands**

| Image | What the tab does |
| --- | --- |
| Any number of bands, with the names `red` and `nir` | Uses them at once |
| 1 band | Not available: `NDVI needs a red and a near infrared band. This image has 1 band.` |
| 3 bands marked red, green, blue, also with an alpha band | Not available: `This image has no near infrared band.` |
| 2 or 3 bands, not marked | Both fields are empty. The user chooses, then clicks "Use these bands" |
| 4 bands or more, not marked | 3 and 4 are filled in. Nothing is calculated before "Use these bands" |
| 4 bands or more, marked, without `nir` | Red is filled in if it is marked. The user chooses the rest and clicks "Use these bands" |

Alpha bands and bands with a colour table are not in the lists. With a click needed, the note is `Check that these are the red and near infrared bands.`

**Rules**

| Class | NDVI |
| --- | --- |
| Water | below 0 |
| Bare soil, buildings or cloud | 0 to below 0.2 |
| Thin or stressed plants | 0.2 to below 0.5 |
| Dense plants | 0.5 and above |

- NDVI = (NIR − Red) / (NIR + Red) for each pixel, in decimals, then the average. A pixel counts when its centre is inside the parcel. The edges of a parcel are straight on the map (EPSG:3857), not in the CRS of the image.
- No data: masked or NoData in either band, NaN or infinite, a negative value, or a sum of 0. A part outside the image also counts as no data. Below 80% with data, there is a warning.
- No pixel centre inside: `This parcel is smaller than one pixel.` No valid pixel: `This parcel has no data in this image.`
- Hectares come from `getArea` of OpenLayers, not from Web Mercator (about 7.6% too large near Manila).
- At most 1,000 corners, and 4,000,000 pixels in the box around the parcel (400 km² at 10 m).

## API

**`GET /api/images/{id}/ndvi`** (new after the review: today the page cannot know colour tags, alpha, colour tables or rotation). It reads the file, so it also works for old uploads.

`{"available": true, "reason": null, "bands": [1,2,3,4], "red": 3, "nir": 4, "confirm": false}`

Reasons: `one_band`, `no_nir`, `no_position` (no real position, control points, a rotated image, an image that GDAL cannot convert to the map, or one in degrees that reaches past -180 or 180).

**`POST /api/images/{id}/ndvi`** with `{"red":3,"nir":4,"outline":[[x,y],…]}` in EPSG:3857 metres. Saves nothing. Answer: `mean`, `min`, `max`, `stddev` (null without valid pixels), `pixels`, `valid`, `classes` (4 counts). Since GEO-69 also `picture`, see [its design](../GEO-69/GEO-69-parcel-colours-design.md#api).

| Status | Message |
| --- | --- |
| 400 | `This parcel is not valid.` / `The outline crosses itself. Draw it again.` / `This parcel is too large. The limit for this image is about N hectares.` / `This parcel is outside the image.` / `This band cannot be used for NDVI.` |
| 404 | `Image not found.`, or `Not found.` for an unknown band |
| 422 | `NDVI is not available for this image.` |

- A failure shows the text of the server. "Try again" appears only after a status of 500 or higher, or a network error. The other failures would fail again.
- The page asks for one result at a time, because the server calculates one at a time.
- Points that GDAL cannot convert (`ErrNotConverted`) mean "outside the image", not a 500.
- The body has a size limit and is read to its end before the calculation. Otherwise Go does not notice when the browser cancels.

## GDAL steps, in a temporary folder

1. `gdaltransform -i -t_srs EPSG:3857`: the corners become pixels, which gives the window.
2. `gdal_translate -ot Float64 -b RED -b NIR -b mask,RED -b mask,NIR -srcwin … -a_nodata none -colorinterp gray,gray,gray,gray`. Without the last option, GDAL reads a mask band as transparency. When the image has an alpha band, that band is used in place of `mask,N`.
3. `gdalwarp -cutline outline.geojson -te … -ts … -dstalpha -r near`: same grid; the alpha band says what is inside.
4. Raw values to Go, which calculates the numbers.

**Already tested** in the app's GDAL image on `multispectral_4band.tif`, against a separate calculation without GDAL's cutline. Both gave the same pixels and mean:

| Case | Inside | With data | Mean |
| --- | --- | --- | --- |
| Inside the image | 17,980 | 17,711 | 0.5116765629 |
| Past the west edge | 28,424 | 23,976 | 0.5160823771 |
| Image in degrees, pixels not square | 18,352 | 15,491 | 0.5159682707 |

**Rejected:** `gdal raster zonal-stats` (GDAL calls this interface provisional, and it gives no class counts); reading files in the browser (a new package and a second way to read files).

## Sentinel-2 images

From the public archive of the true-colour files of the large-file test (`sentinel-cogs`, Earth Search `sentinel-2-l2a`), read with GDAL. 10 m, uint16, NoData 0, bands named blue, green, red, nir. 18 to 31 MB each. Saved in `E:\gis-onboard\reference\sentinel-2`, with new rows in its `README.md`. Not in Git here.

| Scene | Upper left corner (UTM) | Cloud in the area | Use |
| --- | --- | --- | --- |
| `S2A_51PTS_20240416_0_L2A` | 250000, 1670000 (51N) | 0.00% | Luzon, dry season |
| `S2B_51PTS_20241127_0_L2A` | 250000, 1670000 (51N) | 0.39% | The same place, November |
| `S2B_32TNR_20241228_0_L2A` | 550000, 5030000 (32N) | 0.02% | Italy, 38% empty: tests "Pixels with data" |

The November image is from the 27th. The scene of 22 November has 3% cloud and 22% shadow in this area. The archive has already removed the −1000 offset, so the values are used as they are.

## Known limits

- Four bands cannot show what is cloud. Cloud counts as bare soil and lowers the score. The tab says this. The prepared images are not masked, because they have 0.39% cloud or less.
- The app cannot know what an unmarked band holds. A wrong choice gives a believable but wrong score.
- NoData 0 also removes real pixels with the value 0. In the Luzon areas this is 4 pixels of 4,000,000 in April and none in November. In the synthetic `multispectral_4band.tif`, about 1,000 water pixels are lost.
- A file from another source that still has the Sentinel-2 offset gives a wrong NDVI.
- The class uses the exact average, and the page shows 2 decimals. So 0.495 shows as 0.50 with "Thin or stressed plants".
- Hectares use a sphere, so they can be about 0.6% wrong.
- Drawing needs a mouse or a finger. No editing of corners, no import or export of parcels.
