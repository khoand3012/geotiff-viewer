# Raster display types and settings, and how to build them on the web

Date: 29 December 2026. Ticket: GEO-31. Starting point: [GIS lesson 3](https://lesson.win.datsudo.com/lesson-03-raster-display/).

This is research, not a decision. Building any of it needs its own epic, design and plan.

**How to read the evidence**

| Label | Meaning |
| --- | --- |
| **[V]** | Checked by three separate reviewers against the primary source |
| **[S]** | Read in the primary source (code or documentation), without the second check |
| **[T]** | Tested on this computer on 29 December 2026 with GDAL 3.13.4. Most tests used one synthetic elevation raster of 1024 × 1024 pixels |
| **[I]** | Our conclusion. No source says it directly |

Versions: GDAL 3.13.4, QGIS 3.44 (source branch `release-3_44`), OpenLayers 10.11.0, TiTiler `main` branch. No browser code was run.

## 1. Summary

1. A display type says how band values become a colour. A setting says which values get which colour. Neither changes the stored data.
2. Our app already has multiband colour, grey and colour tables. It has no choice for the user, no pseudocolour, no classes and no hillshade.
3. **Recommendation: build new display types on the server, with the method that the app has now** (one VRT for the settings, then one `gdalwarp` for each tile). Pseudocolour and classes fit this method without a new tool.
4. Hillshade does not fit it directly, because GDAL cannot write a hillshade as a VRT. Build it last.
5. Use the browser (WebGL) only if the user must see changes live, for example while moving a slider.
6. The settings must be part of the tile address. Browsers keep our tiles for one year.

## 2. How the display types work

| Type | Input | Calculation | Use it for |
| --- | --- | --- | --- |
| Multiband colour | 3 bands | Each band is rescaled to 0–255 and becomes red, green or blue | Satellite images |
| Singleband grey | 1 band | One rescaled value is used for red, green and blue | Radar, one band |
| Singleband pseudocolour | 1 band | The value is looked up in a colour ramp | Elevation, NDVI, change |
| Paletted (unique values) | 1 band of codes | Each code has its own colour. No rescale | Land cover |
| Hillshade | 1 elevation band | Brightness from slope, direction of the slope and position of the light | Shape of the land |

### Hillshade in detail

For each pixel, look at the 3 × 3 pixels around it (`a b c / d e f / g h i`). The Horn method, the default of GDAL, is:

```
dz/dx = ((c + 2f + i) − (a + 2d + g)) / (8 × pixel size)
dz/dy = ((g + 2h + i) − (a + 2b + c)) / (8 × pixel size)

shade = sin(altitude) × cos(slope) + cos(altitude) × sin(slope) × cos(azimuth − aspect)
GDAL output = 1 + 254 × max(0, shade)        0 is NoData
```

- **Azimuth** is the direction of the light: 0 is north, 90 is east. The default is 315 (north-west) in GDAL and QGIS. **Altitude** is the height of the light: the default is 45 in both. [S: [gdaldem](https://gdal.org/en/stable/programs/gdaldem.html), [gdaldem_lib.cpp](https://github.com/OSGeo/gdal/blob/v3.13.4/apps/gdaldem_lib.cpp), [QGIS](https://docs.qgis.org/3.44/en/docs/user_manual/working_with_raster/raster_properties.html)]
- **Z factor** multiplies the elevation, so that flat land shows more shape.
- **Units:** from GDAL 3.11, `gdaldem` takes the ratio of vertical to horizontal units from the CRS, if no scale is given. This is not a correction for Web Mercator. [V: [gdaldem](https://gdal.org/en/stable/programs/gdaldem.html)] In our test, the default was the same as `-s 1` in EPSG:3857. [T]
- **Web Mercator** makes distances 1/cos(latitude) too long, so slopes look too flat: 1.04 times at 15°, 1.41 at 45°, 2 at 60°. The correction is `-s` with the value cos(latitude). [I] At 15° north it changed the result by at most 4 of 255. [T]
- **Tile edges:** the calculation needs the neighbours of each pixel. See section 4.

## 3. How the settings work

### Rescale (contrast stretch)

```
screen value = (value − min) / (max − min) × 255        then cut to 0–255
```

| Method | Min and max | Good | Bad |
| --- | --- | --- | --- |
| Min–max | Lowest and highest value | Nothing is cut | A few extreme pixels make the rest dark |
| 2–98% | Value below which 2% and 98% of the pixels are | Ignores extremes | Cuts 4% of the pixels |
| Mean ± 2 SD | mean − 2 × SD, mean + 2 × SD | Simple | Can be outside the real values when the data is not evenly spread [I] |
| Fixed range | Chosen by a person | Images can be compared | Needs knowledge of the data |

- QGIS uses 2%, 98% and 2 SD as defaults. It uses 2–98% for images with several bands of more than 8 bits, and min–max for one band. It does not stretch multiband 8-bit images. [S: [qgsrasterminmaxorigin.h](https://github.com/qgis/QGIS/blob/release-3_44/src/core/raster/qgsrasterminmaxorigin.h), [qgsrasterlayer.cpp](https://github.com/qgis/QGIS/blob/release-3_44/src/core/raster/qgsrasterlayer.cpp)]
- QGIS finds the percentiles from a histogram, so they are rounded to the width of one histogram bar. [S: [qgsrasterinterface.cpp](https://github.com/qgis/QGIS/blob/release-3_44/src/core/raster/qgsrasterinterface.cpp)]
- If max equals min, the formula divides by zero. A band with one value needs its own rule. [I]
- **Estimated or exact:** estimates read the small copies in the file (overviews). On the Sentinel-2 test image, the red band gave: [T]

  | | Time | Mean | SD | Minimum |
  | --- | --- | --- | --- | --- |
  | `gdalinfo -approx_stats` | 0.3 s | 84.2 | **50.4** | 3 |
  | `gdalinfo -stats` | 2.7 s | 84.0 | **61.0** | 1 |

  The mean is good, but the SD is 17% too low. Averaged small copies hide extremes. [I] So use exact values for mean ± 2 SD.

**Web maps need one range for all tiles.** If each tile calculates its own range, the same value has a different colour in the next tile and the tile borders become visible. GDAL can also calculate a range itself when none is given, so always pass min and max. [V: [VRT](https://gdal.org/drivers/raster/vrt.html)]

### Colour ramps

| Ramp | Use | Rule |
| --- | --- | --- |
| Sequential | Low to high | Lightness goes in one direction |
| Diverging | Two sides of a middle value, for example change | The lightest colour is at a value with a meaning, such as 0 |
| Qualitative | Codes with no order | Different hues, similar lightness |
| Rainbow | Avoid | Lightness goes up and down |

- Definitions and the rule for the middle value: [ColorBrewer](https://colorbrewer2.org/learnmore/schemes_full.html). [S]
- Diverging range: `m = max(|low − centre|, |high − centre|)`, then use `centre − m` to `centre + m`. Example: −40 to +90 becomes −90 to +90. [I, same as the lesson]
- Rainbow ramps such as "jet" can show errors of more than 7% of the range of the data. About 8% of men and 0.5% of women have a colour-vision deficiency. [S: [Crameri and others, 2020](https://pmc.ncbi.nlm.nih.gov/articles/PMC7595127/)]
- Good sequential choices: viridis, plasma, inferno, magma, cividis. Good diverging choices: BrBG and RdBu. "Jet" cannot be read in a grey print. [S: [Matplotlib](https://matplotlib.org/stable/users/explain/colors/colormaps.html)]

### Colour steps

Two separate choices: how a colour is found, and where the limits are.

| How a colour is found (QGIS) | Rule |
| --- | --- |
| Linear | Mix the colours of the entries below and above |
| Discrete | Colour of the first entry that is equal or higher. So an entry is the upper limit of its class |
| Exact | Only values that are equal to an entry. Others are transparent |

| Where the limits are | Limits for *n* discrete classes |
| --- | --- |
| Equal interval | `min + i × (max − min) / n`, for i = 1 to n − 1 |
| Quantile | The value at the fraction `i / n` of the sorted pixels. Each class has about the same number of pixels |

In both, the last class has no upper limit. For linear colours, QGIS divides by `n − 1` instead, so that min and max are entries. It calculates quantiles from a sample of 2,500,000 pixels. [S: [qgscolorrampshader.cpp](https://github.com/qgis/QGIS/blob/release-3_44/src/core/raster/qgscolorrampshader.cpp), [QGIS manual](https://docs.qgis.org/3.44/en/docs/user_manual/working_with_raster/raster_properties.html)]

Equal intervals are easy to read, but most pixels can be in one class. Quantiles show differences everywhere, but two close values can look very different. [I]

### NoData and resampling

- NoData is transparent, and is left out of all statistics.
- Codes: use `near` (or `mode`). An average of code 1 and code 3 is code 2, which is another class.
- Measured values: `bilinear` or `average` is allowed. Resample **before** the colours are applied. [I]
- `gdalwarp -r average` leaves out NoData, and `-dstalpha` makes it transparent. Both need a declared NoData value. [V: [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html)]

## 4. Build it on the server (GDAL)

| Type or setting | Command | Limits |
| --- | --- | --- |
| Multiband, grey | `gdal_translate -b … -scale_1 MIN MAX 0 255 -ot Byte` | The app does this now |
| Rescale | The same `-scale` | It does not cut the values itself: `Byte` output does. For another output range, add `-exponent 1` [V: [gdal_translate](https://gdal.org/programs/gdal_translate.html)] |
| Percentiles, quantiles | Our Go code, `domain.Percentiles` | `gdalinfo -stats` gives min, max, mean and SD, but no percentiles |
| Pseudocolour | A lookup table (`<LUT>`) in the VRT. **Not** `gdaldem color-relief`, see below | Mixes the colours linearly |
| Classes | The same, with each limit written twice (below) | |
| Unique values, table in the file | `gdal_translate -expand rgb` | The app does this now |
| Unique values, our own colours | A lookup table in the VRT, as above | `gdaldem color-relief -exact_color_entry` loses masks too |
| Hillshade | `gdaldem hillshade -az 315 -alt 45 -z 1` | No VRT output. Needs neighbours |

**Correction, 29 December 2026: `gdaldem color-relief` is not our method.** It loses masks that are not NoData: masked areas got colours. The app uses a lookup table in the VRT, which keeps the mask. See [the display settings design](../../GEO-32/GEO-32-display-settings-design.md#lookup-tables). [T]

A `color-relief` VRT was fast: made once in 0.2 s, then one `gdalwarp` made a 512-pixel WebP tile in 0.3 s. NoData was transparent with the line `nv 0 0 0 0`. This test had no other kind of mask. [T]

**Do not use `-nearest_color_entry` for classes.** It takes the closest entry, so the limits are halfway between the entries. [V] Write each limit twice instead. This gave exactly the expected number of pixels in each class: [T]

```
nv         0   0   0   0
80        10  10  10
300       10  10  10
300.00001 100 100 100
500       100 100 100
500.00001 200 200 200
9000      200 200 200
```

A lookup table takes the same pairs of entries. This follows the QGIS rule: the value 300 belongs to the lower class. The small step must be larger than the precision of the data type. [I]

**Use lossless WebP for classes and codes.** With quality 80, a tile with 3 class colours had 80 different values in its red band. With `-co LOSSLESS=YES` it had 3, in a file of only 1 KB. [T] Our palette images use quality 80 now, so their colours are probably also not exact. [I]

**Hillshade and tile edges** (one tile of 512 × 512 pixels, compared with a tile made with a margin of 1 pixel): [T]

| Method | Different pixels | Largest difference |
| --- | --- | --- |
| No option | 2,124. The border is empty | 245 of 255 |
| `-compute_edges` | 856 | 12 of 255 |
| Margin of 1 pixel, cut off afterwards | Reference | |

There are two ways to do it: [I]

1. **For each tile:** warp the elevation to 514 × 514 pixels, calculate the hillshade, cut to 512 × 512. This is three commands for each tile.
2. **Once for each image:** calculate the hillshade of the whole file in its own CRS, save it, and make tiles from it as now. This has no tile edges and no Web Mercator error, but it uses disk space, and each new light direction needs a new file. It was not timed on a large file.

The new command `gdal raster pipeline` can warp and colour, or warp and shade, in one command (0.3 to 0.35 s). [T] GDAL says that this interface can still change, so we should not depend on it yet.

### How TiTiler designs its addresses

TiTiler is a common open-source tile server. Its settings are query parameters: [S: [rendering](https://developmentseed.org/titiler/user_guide/rendering/), [endpoints](https://developmentseed.org/titiler/endpoints/cog), [algorithms](https://developmentseed.org/titiler/user_guide/algorithms/)]

| Parameter | Example | Meaning |
| --- | --- | --- |
| `bidx` | `bidx=3&bidx=2&bidx=1` | Bands |
| `rescale` | `rescale=0,3000` | Range, once or once for each band |
| `colormap_name` | `colormap_name=viridis`, `viridis_r` | Named ramp, `_r` reverses it |
| `colormap` | JSON | Own colours |
| `algorithm`, `algorithm_params` | `algorithm=hillshade` | Hillshade and others |
| `buffer` | `buffer=3` | Margin around the tile, needed for hillshade |

Without `rescale`, it uses the full range of the data type, so 16-bit images can look dark. Two details of its hillshade differ from GDAL: the default azimuth is 45, and the code does not divide by the pixel size. [S: [dem.py](https://github.com/developmentseed/titiler/blob/main/src/titiler/core/titiler/core/algorithm/dem.py)] So copy the address design, not the hillshade.

## 5. Build it in the browser (OpenLayers 10.11)

The layer `WebGLTile` gets raw values and calculates the colour on the graphics card, from a style:

| Type or setting | Style expression |
| --- | --- |
| Rescale | `['/', ['-', ['band', 1], ['var', 'min']], ['-', ['var', 'max'], ['var', 'min']]]` |
| Pseudocolour | `['interpolate', ['linear'], value, stop, colour, …]` |
| Classes | `['case', ['<=', value, 300], colour, …, colour]` |
| Unique values | `['match', …]` or `['palette', index, colours]` |
| Hillshade | `['band', 1, xOffset, yOffset]` reads the neighbours |

- Numbers can be style variables. `updateStyleVariables` changes them at once, without new tiles. This is the main advantage. [V: [WebGLTile](https://openlayers.org/en/latest/apidoc/module-ol_layer_WebGLTile.html)]
- A whole ramp cannot be a variable. Use `setStyle` for that. [V]
- The official hillshade example uses 4 neighbours, not the Horn method, so it does not look exactly like GDAL. It has no Web Mercator correction. [V: [example](https://openlayers.org/en/latest/examples/webgl-shaded-relief.html)]
- Hillshade can show tile edges, unless the tiles have extra pixels around them. `DataTile` has the option `gutter` for this. [S: installed `ol/source/DataTile.js`] Not tested.

**Two ways to get the raw values:**

1. **`ol/source/GeoTIFF` reads the file directly.** Our address `/api/images/{id}/file` already answers range requests. But:
   - The default makes the values 8-bit. Set `normalize: false` to get the real values as Float32. [V: [GeoTIFF source](https://openlayers.org/en/latest/apidoc/module-ol_source_GeoTIFF-GeoTIFFSource.html)]
   - It smooths values by default. Set `interpolate: false` for codes. [V]
   - A file without tiles and overviews is slow, because the browser must read much more of it. Users upload any GeoTIFF, so we would have to convert files. See [the browser research](../GEO-1-browser-side-display-research.md).
   - We found no code for ground control points in this source, so Sentinel-1 files probably cannot be placed. [I]
2. **The server sends raw tiles** (`ol/source/DataTile`). GDAL still does the position, so all our placing rules stay. Size of one 512 × 512 tile of the test raster: [T]

   | Content | Size |
   | --- | --- |
   | Float32, not compressed | 1,049 KB |
   | Float32, gzip | 901 KB |
   | Int16 (whole metres), gzip | 80 KB |
   | Coloured WebP, quality 80 | 6 KB |

   The raster is smooth and synthetic. Real data will give other sizes.

It needs WebGL. Smooth float values also need a WebGL extension that some devices do not have; then the nearest pixel is used. [V] We chose OpenLayers partly because it "needs no WebGL" ([REQUIREMENTS.md](../../../REQUIREMENTS.md), section 2), so this would change a decision.

`ol/source/Raster` can also change pixels, without WebGL. It works on the 8-bit pixels of finished pictures, so the original values are lost. We did not study it further.

## 6. What our app does now

Checked in the code on 29 December 2026.

| Topic | Now | Missing |
| --- | --- | --- |
| Multiband colour | Yes. Bands by name, then colour tag, then 1, 2, 3 ([bands.go](../../../internal/domain/bands.go)) | The user cannot choose bands |
| Grey | Yes, for 1 or 2 bands | |
| Colour table in the file | Yes, with `-expand rgb` ([render.go](../../../internal/raster/render.go)) | Own colours for codes without a table |
| Pseudocolour, classes, hillshade | No | All |
| Rescale | 2–98% for each band, not for 8-bit ([stretch.go](../../../internal/domain/stretch.go)) | Min–max, mean ± 2 SD, fixed range |
| One range for all tiles | Yes. It is saved in `display.json` and written into the level VRTs ([place.go](../../../internal/raster/place.go)) | |
| Statistics | From a small version of at most 2048 pixels, so they are estimates for large images | Exact values |
| Resampling | Nearest for level tiles, average for zoomed-out tiles ([tile.go](../../../internal/raster/tile.go)) | A choice by type of data |
| Legend | No | Needed for pseudocolour and classes |

Three points to know before building:

- **One set of settings for each image.** `display.json` and the folder `map/` hold one display. Several displays need one set of VRTs for each group of settings.
- **Zoomed-out tiles use the finished picture** (`preview.webp`), which already has its colours. A new display type needs its own small version. It must be made from values, not from this picture.
- **Tiles are kept for one year** (`immutable`, `?v=1` in [tiles.go](../../../internal/api/tiles.go)). If the settings are not in the address, the user sees old tiles.

## 7. Comparison for our app

| | Server (GDAL) | Browser, raw tiles | Browser, GeoTIFF directly |
| --- | --- | --- | --- |
| Fits the present code | Yes | Partly: new tile format and WebGL layer | No: files must be converted |
| Change of a setting | New tiles, about 0.3 s for each | At once | At once |
| Data for each tile | Small | Large | Large |
| Needs WebGL | No | Yes | Yes |
| Position rules (control points, no CRS) | Stay as they are | Stay as they are | Must be built again |
| Thumbnail and picture look the same as the map | Yes, one method | No, two methods | No, two methods |
| Read a value under the mouse | Needs a new address | Possible | Possible |

**Recommendation: the server.** It uses tools and rules that the app already has, it works without WebGL, and all pictures of an image come from one method. The price is that a change is not live: apply it when the user releases the control, not while it moves.

**This would change if** live sliders or values under the mouse become a requirement. Then use raw tiles from the server (the second column), not the GeoTIFF source.

Proposed order, each step useful alone:

| Step | Content | Why here |
| --- | --- | --- |
| 1 | Choose bands and the range (2–98%, min–max, mean ± 2 SD, fixed) | Only new values for commands that exist. "Choose which bands to show" is already in phase 2 of the scope |
| 2 | Pseudocolour and classes for one band, with a legend | One new command, same tile method |
| 3 | Own colours for codes | Small, after step 2 |
| 4 | Hillshade | Needs a new method for tiles or a saved file |

Questions for the project owner before a design:

1. Are changes after releasing the control good enough, or must they be live?
2. Is a display setting saved with the image for everyone, or only for the open layer?
3. Which steps are wanted? "Editing or analysis" is not in the scope now, and hillshade is close to it.

## 8. Not confirmed

- No OpenLayers style was run. The expressions in section 5 come from the documentation and need a test.
- Speed was measured on one small raster, one tile at a time. Not measured: many tiles at once, large files, and files without overviews.
- The hillshade of a whole large file was not timed.
- The Web Mercator correction is our own calculation. We found no GDAL text about it.
- nature.com did not answer. The facts from Crameri and others come from the copy at PubMed Central, read once.
- One claim was rejected in the review: that `gdalwarp` uses "nearest" by default for all formats except COG. Always write `-r`.
- TiTiler was read on its `main` branch, which can differ from the released version.
