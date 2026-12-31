# Display settings of a layer: design

Status: **Built**, 29 December 2026. Approved by the owner on the same day, with an icon for the button "Display". Epic: GEO-32. Based on [the research](../GEO-1/GEO-31/GEO-31-raster-display-types-research.md).

## Intent

The app chooses how an image looks: its bands, a 2–98% range and the colour table of the file. This is wrong for some data. An elevation file is only grey, and land cover without a colour table looks almost black. The user must be able to choose how the values become colours.

**It has failed if** the same value has two colours on one map, the legend does not agree with the map, or a transparent area gets a colour.

## Decisions

Decided by the owner on 29 December 2026:

| Topic | Decision |
| --- | --- |
| Method | The server makes the tiles with GDAL. The settings are in the tile address. A change shows after the control is released. No WebGL |
| Saving | Only for the open layer. Lost when the viewer closes. The thumbnail and other users see no change |
| Scope | Bands and range, colour ramp and classes, colours for codes, hillshade |

Changed on 30 December 2026 by [GEO-44](../GEO-44/GEO-44-layer-rendering-design.md): of "Method", a change now shows after "Apply", not after the control is released. The server and the tiles are as before.

Proposed in this design, and approved with it:

| Topic | Proposal | Reason | Cost if wrong |
| --- | --- | --- | --- |
| Colours for one band | A lookup table (LUT) in the VRT that the app makes now, **not** `gdaldem color-relief` as the research says | `color-relief` ignores masks that are not NoData: masked areas got colours. The LUT keeps the mask, and the colours were equal in all 987,136 pixels of the test | We change one element of the VRT with our own code, as we do for `SourceFilename` now |
| Hillshade | Made for each tile, with a margin of 1 pixel. No saved file | See the measurements below | Three commands for each tile |
| Images that are not on the map | No settings. They look as now | They have no tiles. Almost all images are on the map | A second way to draw would be needed later |
| Old files | At most 10 displays for each image. The one that was used longest ago is deleted | Everything can be made again from the address | A display that comes back takes about 1 s |
| Hillshade below colours | Not included | It needs transparent layers, and "Opacity" is not in the scope | Users can ask for it: it is common in GIS |

### Hillshade: measured

One band of 10,980 × 10,980 pixels, no overviews, on this computer:

| | For each tile (chosen) | One saved file |
| --- | --- | --- |
| First view | 0.4 s for each tile | 5 s, then normal tiles |
| Disk space | None, only the small file that every display has | 106 MB for each light direction |
| New light direction | New tiles | 5 s and 106 MB again |

## What the user sees

A layer row gets an icon button with a palette (`Palette` of `lucide-react`) and the tooltip "Display". It is an `IconButton`, as the other buttons of the row, so the tooltip also appears with the keyboard. For screen readers it is "Display of {name}". It is disabled for a layer that is not on the map. The menu of the row has the entry "Display" too. Both open a panel in place of the list of layers, so that the map stays visible:

```
┌───────────────────┐
│ [Layers] [Images] «│
│ ← dem.tif          │
│ Type  [Colour ramp▾]│
│ Band  [1        ▾] │
│ Range [2–98%    ▾] │
│ Min [80 ] Max [716]│
│ Ramp  [▓▒░ viridis▾]│
│ ☐ Reverse          │
│ Steps [Smooth   ▾] │
│ [Reset]            │
└───────────────────┘
```

"←" goes back to the list. Escape does the same, and does not close the viewer. **Changed** by [GEO-44](../GEO-44/GEO-44-layer-rendering-design.md): both ask first if there is a change that is not applied.

| Type | Settings |
| --- | --- |
| **Automatic** (start) | None. The image looks exactly as now |
| **Colour, 3 bands** | A band for red, green and blue. Range. Only for images with 2 bands or more |
| **Grey** | Band. Range |
| **Colour ramp** | Band. Range. Ramp, reverse. Smooth, or 3 to 9 classes with equal intervals or quantiles. For a diverging ramp: the middle value, 0 at the start |
| **Codes** | Band. One colour for each code. Only for whole numbers with at most 256 different values |
| **Hillshade** | Band. Direction of the light (0–360, start 315), height of the light (0–90, start 45), exaggeration (0.1–100, start 1) |

- **Range:** 2–98% (start), min–max, mean ± 2 SD, or fixed. The two fields always show the numbers. If the user changes one, the range becomes "Fixed".
- **Rounding:** automatic ranges are rounded in the page (`rangeOf`), to a step of 10^(floor(log10(span)) − 3) and never more coarsely than whole numbers. So the field, the address and the legend have the same number. The legend rounds class limits **down**, with the same step: the value above a label must be in the next class. Typed numbers are not rounded.
- **Ramps:** grey, viridis, magma and cividis (sequential), RdBu and BrBG (diverging). No rainbow ramp, because it shows borders that are not in the data.
- **Legend:** below the row in the list, for grey, ramp, classes and codes. The legend of a ramp has its lowest and highest value, and classes have their limits. If the name of the band is known, it is shown. The app does not know the unit, so it shows none.
- **When it is applied:** when a list changes, a slider is released, or a field is left or Enter is pressed. Not while the slider moves. **Replaced** by [GEO-44](../GEO-44/GEO-44-layer-rendering-design.md): only "Apply" puts a change on the map.
- **Reset** goes back to Automatic. **Replaced** by [GEO-44](../GEO-44/GEO-44-layer-rendering-design.md): it also gives the sliders their start values, and asks first if the image is changed.
- **Changed code colours and the light** stay with the layer until "Reset", also after another type, "Automatic" included.
- **Start colours of codes:** the 8 colours of ColorBrewer "Dark2", then lighter steps of them. 256 codes have 256 different colours.
- **The request belongs to the layer**, not to the panel. Closing the panel does not end it. It ends for a newer change, "Reset", the removal of the layer or the closing of the viewer.
- A layer that is removed and added again starts with Automatic.

### Messages

| Case | Text |
| --- | --- |
| The settings are being prepared | `Loading…` in the panel. The map keeps the old display |
| It fails | `This display could not be made. Please try again.` The map keeps the old display. While the panel is closed, the message is in the row of the layer |
| The exaggeration is not from 0.1 to 100 | `The exaggeration must be from 0.1 to 100.` Nothing is sent |
| Min is not lower than max | `The minimum must be lower than the maximum.` Nothing is sent |
| Too many values for codes | The type is disabled, with `More than 256 different values` |
| All pixels have the same value | `This band has only one value.` Grey and a colour ramp draw it in the middle colour |

## How it works on the server

### Range and classes

| Setting | Calculation | Source of the values |
| --- | --- | --- |
| Min–max, mean ± 2 SD | `gdalinfo -stats` | All pixels. 1.8 s for the large test file. An estimate made the SD 17% too low |
| 2–98% | `domain.Percentiles`, as now | The small version, at most 2048 pixels |
| Quantiles | `domain.QuantileLimits` | The values of the small version that are in the range |
| Equal intervals | `min + i × (max − min) / n` | The range |
| Diverging | `m` is the larger distance from the middle value to min and to max. The range is middle − m to middle + m | The range |
| Codes | The different values | The small version. A rare code can be missed: it is grey, and the legend has the line "Other" |

- A limit belongs to the lower class, as in QGIS. The highest class has no upper limit.
- Equal quantiles are joined, and a limit with no value above it is left out. A band that is mostly its highest value keeps one limit: the largest value below the highest. With fewer than 2 classes there are no limits, the range becomes one value and the band has the middle colour.
- The page calculates the ranges, also the diverging one. The server calculates the class limits.
- The numbers of a band are calculated once and kept in `bands/{n}.json`. The values for quantiles are not saved.
- NoData, masked pixels, NaN and infinite values are left out. Undeclared NaN gets the lowest colour, which is the known limit of today.

### How the numbers of a band are read

- **Mask:** the alpha band when the file has one, the asked band is another and its mask is not one for the whole file (`PER_DATASET`, for example an internal mask). Else the mask of the band. Only an alpha above 0 counts.
- **Small version:** `gdal_translate` to Float64, without overviews (for every type, because averages are values that are in no pixel). Go leaves out the declared NoData value, NaN and infinite values: GDAL's mask does not always have the NoData.
- **All pixels:** `gdalinfo -json -stats` on a VRT of the one band. Saved statistics of the file are removed from the VRT first, and the unrounded `STATISTICS_*` metadata is read. GDAL does not leave out infinite values, and for most types it uses only one of the mask and NoData. So for a declared NoData value or an alpha mask, the VRT turns NoData and infinite values into NaN with the pixel function `reclassify`. Other bands get this, and a second run, only when a number is not finite or no value is found.

### Files

Each display has a folder `data/images/{id}/displays/{key}/`. The key is a hash of the settings. For hillshade it uses only the type and the band: the files do not depend on the light.

| File | Content |
| --- | --- |
| `level-K.vrt` | As in `map/`, with the bands and range of the display and the mask of its first band (of the automatic picture, when that is the alpha band). For ramp and codes, bands 1 to 3 are the same source band, each with a `<LUT>` |
| `picture.tif` | The display with at most 2048 pixels on its longest side, for zoomed-out tiles. Not `preview.webp`: that has the automatic colours |
| `base.vrt` | `picture.tif` with the position of the image |

For hillshade, the level files hold the elevation as Float32, with NoData −99999 in masked places, and `picture.tif` holds elevation too.

- The folder is made under a temporary name and then renamed. The displays of an image have their own lock, not the lock of the image, so that the map does not wait.
- When an eleventh display is made, the oldest is deleted. It is renamed first. If that fails because a tile is being read, it stays until the next time. A tile whose folder is gone makes it again.
- "Automatic" uses the present files and commands. They do not change.

### Lookup tables

GDAL mixes linearly between the entries of a LUT and keeps the end colours outside it. So one element covers all cases:

| | Entries |
| --- | --- |
| Smooth | One for each stop of the ramp. Viridis, magma and cividis have 17 stops: at most 11 of 255 away from the original colours |
| Classes | Two for each limit: the limit itself with the lower colour, and the next possible number with the higher colour |
| Codes | `code − 0.49` and `code + 0.49` with the colour, and "Other" at ± 0.5 |

All three were tested with GDAL 3.13.4 on small files, and each pixel had the expected colour.

**A trap:** GDAL leaves the scale out of the VRT when the range is the same before and after (0–255 to 0–255). Then there is nothing to replace. So the VRT of a display is always made with the range 0–1 for each picture band, and the new function `gdal.SetVRTLookup` returns an error if it does not find the element in each band. It also removes the colour table of the file from these bands.

**Codes and overviews:** the small copies in a file can be averages. Then GDAL reads codes that do not exist: a test file with only 1 and 9 gave 4, 5 and 6. So everything that is read for codes, also the list of the codes, uses `-oo OVERVIEW_LEVEL=NONE`, which GDAL keeps in the VRT. The same test then gave 1 and 9. This reads more of a large file.

### Tiles

| Display | Command for one tile | Resampling | WebP |
| --- | --- | --- | --- |
| Colour, grey, smooth ramp | `gdalwarp`, as now | As now: `near`, and `average` from `base.vrt` | Quality 80 |
| Classes, codes | `gdalwarp`, as now | Always `near`, also for `picture.tif` | Lossless: quality 80 made 80 values out of 3 |
| Hillshade | Three commands, below | `bilinear`, and `average` from `base.vrt` | Quality 80 |

Hillshade:

1. `gdalwarp -ot Float32 -dstnodata -99999 -et 0 -te … -ts 514 514 -r bilinear level-K.vrt dem.tif`: the tile and 1 pixel around it.
2. `gdaldem hillshade -compute_edges -az … -alt … -z … -s FACTOR dem.tif shade.tif`
3. `gdal_translate -srcwin 1 1 512 512 -b 1 -b 1 -b 1 -b mask,1 … shade.tif tile.webp`

- `FACTOR` is the cosine of the latitude of the image centre. It corrects the too long distances of Web Mercator. It is one number for the whole image, so that tiles have no visible borders. For an image without a real place, it is 1.
- `-et 0` places each pixel exactly. GDAL's default may miss by 0.125 pixel, differently in each tile: tile borders then differed by up to 151 of 255 at the edge of the data. For an image with 210 control points it costs about 1.2 s more for each tile.
- `-compute_edges` is only for the edges of the data. The margin removes the edges of the tiles.
- The elevation is taken as metres. For feet, the user sets the exaggeration to 0.3.
- The three commands use one of the 8 places for tile commands.

`gdaldem` is a new tool for the server. It is part of the GDAL installation. The check at the start and the README get it.

## API

### `GET /api/images/{id}/bands/{band}`

The numbers for the panel. The first call can take some seconds for a large file.

```json
{
  "min": 80.02, "max": 716.21, "mean": 395.67, "stddev": 146.7,
  "low": 95.1, "high": 690.4,
  "codes": null
}
```

`low` and `high` are the 2nd and 98th percentile (the lowest and highest value when the small version misses every value). `codes` is a list of whole numbers, or null when the band has other values or more than 256. 404 for an unknown image or band. 422 `This band has no values.` when every pixel is NoData. The panel shows the same text.

### `GET /api/images/{id}/display?…`

Checks the settings, makes the files and answers with what to draw:

```json
{
  "tiles": "/api/images/{id}/tiles/{z}/{x}/{y}?v=1&type=ramp&band=1&min=80&max=716&ramp=viridis",
  "legend": {"kind": "ramp", "entries": [{"value": 80, "color": "#440154"}, {"value": 716, "color": "#fde725"}]}
}
```

The example is shortened: a smooth ramp has one entry for each colour of the ramp. The `kind` is `ramp` (also for grey), `classes` or `codes`. The value of the highest class and of "Other" is null. `rgb` and `hillshade` have `"legend": null`.

The page asks for this first, and changes the map only after the answer. So a wrong setting gives one message, not many failed tiles.

| Parameter | Used by | Values |
| --- | --- | --- |
| `type` | All | `rgb`, `grey`, `ramp`, `codes`, `hillshade` |
| `band` | All, three times for `rgb` | From 1 |
| `min`, `max` | `rgb` (three times), `grey`, `ramp` | Numbers |
| `ramp`, `reverse` | `ramp` | A name, `1` |
| `limits` | `ramp` with classes | `100,300,500`: the limits themselves |
| `color` | `codes`, once for each code | `1:440154` |
| `azimuth`, `altitude`, `z` | `hillshade` | Numbers |

The request may have `classes=5&mode=quantile` in place of `limits`. The answer always has the real limits in the tile address. So an address gives the same picture for ever, and the browser can keep it for one year as now.

**Errors:** 400 `These display settings are not valid.` for an unknown name, a missing or wrong value or a band that does not exist. 404 for an unknown image, or one that is not on the map (for a tile: `This map tile does not exist.`). Tiles with settings have the same checks. Tiles without settings do not change.

**Safety:** all values are parsed as numbers or found in a fixed list. No text from the address goes into a command, a file name or a VRT.

## Parts of the code

| Part | Change |
| --- | --- |
| `internal/domain` | New: the settings and their checks, ramps, class limits, legend, LUT entries. No GDAL, so easy to test |
| `internal/gdal` | `Hillshade`, `SetVRTLookup`, `Statistics`, lossless WebP |
| `internal/raster` | The files of a display, and its tiles. `writeLevels` is used for both |
| `internal/service` | Band numbers, display, tiles with settings, the limit of 10 |
| `internal/api` | Two new addresses, and settings for tiles |
| `web/src/image/sidebar` | The panel, the legend, and the display of each layer in `layers.ts` |
| `web/src/image/map` | A new tile address for a layer, without a new layer |

The [README](../../README.md#colours) names the sources of the colours.

## Order of the work

Each step can be used alone. The plan makes tickets from them.

1. Files, tiles and addresses for a display, with grey and colour. The panel with bands and range.
2. Ramp and classes, with the legend.
3. Codes.
4. Hillshade.
5. Documents, a check in the browser and the last review.

## Tests

- **Automatic does not change:** `commands.golden` stays the same.
- **Domain:** limits, quantiles, diverging range, LUT entries, one-value bands, each wrong setting.
- **With GDAL, on small files:** the colour of known values for each type; a file with NoData, with an internal mask and with an alpha band stays transparent; classes and codes have exactly their own colours in the WebP; a hillshade tile differs from one large hillshade by at most 1 of 255 (measured).
- **Service:** the eleventh display, a deleted folder, two requests at the same time.
- **Web:** panel, messages, legend, and the old map until the answer comes.
- **In the browser:** the [test files](../GEO-1/GEO-1-geotiff-viewer-design.md#test-files), and one elevation file.

## Acceptance criteria of the epic

- [x] A layer starts with Automatic and looks exactly as before.
- [x] I can choose the type, bands and range of a layer, and the map shows them after I release the control.
- [x] I can show one band with a ramp, smooth or in classes, and the legend agrees with the map.
- [x] I can give each code its own colour, and no other colours appear on the map.
- [x] I can show elevation as hillshade, with no visible tile borders.
- [x] Transparent parts stay transparent in every type.
- [x] One setting has the same colours in all tiles and at all zooms.
- [x] The thumbnail, other users and the plain picture do not change.
- [x] A wrong setting or a failure gives one clear message, and the map keeps the old display.

## Known limits

- A change is not live. Measured on the 334 MB image (10,980 × 10,980 pixels), with 12 tiles at once: Colour, Grey, ramp and classes 0.4–0.7 s, codes 0.4–1.1 s, hillshade about 1–1.2 s. Before that, a new display takes 1.3–3.4 s to prepare, and the numbers of a band take 5.3 s the first time.
- After "Apply", the old display stays until the new tiles of the view are loaded. After that, it is not shown again: a place that is not loaded yet shows new tiles of another zoom, or what is below the layer. If the map moves before the view is loaded, the old colours can still show (GEO-68).
- 2–98%, quantiles and codes come from the small version, so they are estimates for large images.
- Zoomed-out smooth tiles average colours, not values. The difference is small, but the legend is exact only at closer zooms.
- Settings cannot be saved or shared.
- No value under the mouse.
- For Float64 data with a very narrow range (for example 1000.000001 to 1000.000003), GDAL calculates the lookup table with less precision.
- A Float64 value very near a class limit can be in the next class.
- A diverging ramp with quantiles has its neutral colour at the middle class, not at the middle value.
- Codes above about 8 million can get a wrong colour.
- A band with only a few fractional values also says `More than 256 different values`.
- "Colour" starts with bands 1, 2, 3 when only colour tags name the colours.
- A scale or offset of the band is not used.
- NaN or infinite elevation that is not declared as NoData leaves transparent spots. A real elevation of −99999 counts as no data.
- In a file with an internal mask and an alpha band, pixels that only the alpha hides count in the numbers of a band.
- Hillshade of an image with many control points is slow.
- With an internal mask and NoData, or an alpha band and NoData, a display shows the same pixels as Automatic, also those that only the second mask hides.
- "Colour" takes the mask of its first band only.
- A band with more than 98% of one value has one flat colour with 2–98%, in Grey and in a colour ramp. Min–max shows its other values.

## Documents to correct

- `REQUIREMENTS.md`: a new story, the API, the GDAL commands, and `gdaldem` as a needed tool. "Choose which bands to show" moves from phase 2 to the built part.
- The research (GEO-31), section 4: `color-relief` loses masks, so it is not our method.

## Not included

Settings for images that are not on the map, live changes, saved or shared settings, own ramps, gamma, opacity, hillshade below colours, slope or other analysis, and calculations between bands such as NDVI.

Since 30 December 2026, gamma and opacity are included, see [GEO-44](../GEO-44/GEO-44-layer-rendering-design.md).
