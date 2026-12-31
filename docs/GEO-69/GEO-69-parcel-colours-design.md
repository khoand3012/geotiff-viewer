# Colour the land classes of a parcel: design

Date: 31 December 2026. Status: **approved by the owner**. Epic GEO-69. The work is in [the plan](GEO-69-parcel-colours-plan.md). It builds on [NDVI of a parcel](../GEO-61/GEO-61-ndvi-parcel-design.md).

## Context

The NDVI tab sorts every pixel of a parcel into four classes, but shows only the percentages. The user cannot see **where** the water, bare soil or plants are. This work colours those pixels on the map, with an opacity slider so that the image below stays visible.

This replaces one decision of the GEO-61 design: "Numbers and classes. The parcel is not coloured".

**Decisions of the owner**

| Topic | Decision |
| --- | --- |
| How the pixels reach the map | A picture in the NDVI answer. One calculation, nothing saved |
| Which date | The image chosen in the "Image" list, for all parcels |
| Opacity | One switch and one slider for all parcels |
| Pixel grid of the picture (after the review of GEO-70) | We calculate it, GDAL moves the pixels. Near the 180° line: numbers and a note, no colours |

**Rejected:** a separate picture request (calculates twice); tiles of the whole image (files on disk, and edges that differ from the counts); the grid that GDAL suggests (it can have 0 pixels on one side for a thin parcel, it leaves out pixels that are not square on the map, and it covers the whole world at the 180° line).

## What the user sees

Below "Draw a parcel", once there is a parcel:

```
[x] Colour the parcels
Opacity                    70%
------o--------
Parcel 1                12.4 ha
 v S2B_...20241127   0.56  Dense plants
     [blue]  Water 0%
     [tan]   Bare soil, buildings or cloud 4%
     [lime]  Thin or stressed plants 28%
     [green] Dense plants 68%
```

Rules:

- The switch starts **on**, and the opacity at **70%** (0 to 100). Both last until the viewer closes, as the parcels do. With the switch off, the slider is hidden, and the class list keeps its colour squares.
- Colours: water `#2563eb`, bare `#d6a15c`, thin `#c7e34b`, dense `#15803d`. Bare, thin and the two dark ones (water, dense) also differ in brightness. Water and dense plants differ only in hue: they look almost the same in a grey print. The class names stay next to the colours.
- Pixels without data stay transparent.
- The colours are above all image layers and below the outlines and numbers. The brightness, filter and opacity of an image layer do not change them.
- Another chosen image changes the colours at once if its result is there. While it loads, or when it is outside, failed or empty, the parcel has only its outline.
- A result with numbers but without a picture has the note `This parcel cannot be coloured.` while the switch is on.
- The colours stay when another tab is open or the image layer is hidden, as the outlines do.

## API

`POST /api/images/{id}/ndvi` gets one new field. The others do not change.

```json
"picture": {
  "png": "<base64>",
  "extent": [west, south, east, north],
  "colors": ["#2563eb", "#d6a15c", "#c7e34b", "#15803d"]
}
```

- `extent` is in EPSG:3857. `colors` has the order of `classes`. The server owns the colours, so map and key cannot differ. These are the standard colours: the user can choose others in the browser, see [the design](GEO-69-class-colours-design.md).
- `picture` is `null` when no pixel has data, and when the window of the parcel cannot be placed in one piece on the map (it crosses the 180° line, or GDAL cannot convert its edge). The numbers are there then.

## Server steps, after the calculation that exists

1. The loop in `domain.NDVI` that counts the classes also writes one byte for each pixel: 0 = nothing, 1 to 4 = class. So picture and percentages come from the same pixels.
2. Write these bytes as an ENVI file. `gdal_translate` gives it the CRS and corners of the window.
3. Our own grid. `gdaltransform` converts points along the edges of the window to EPSG:3857, and the pixel beside each point.
   - The extent is the box around these points, cut at the edge of the world.
   - The side of a picture pixel is the shortest side of an image pixel on the map. So a pixel that is not square there loses nothing. Each side has at least 1 pixel. A side above 4096 becomes 4096, each side by itself: a large parcel far north keeps its columns.
   - Two neighbouring points that are more than half the world apart mean that the window crosses the 180° line: no picture.
4. `gdalwarp -r near` writes the bytes in this grid. Never average: a mix of two classes is not a class.
5. Go's own `image/png` writes a picture with a palette. No new package.

## Known limits

- The map is EPSG:3857, so pixels of a UTM image are moved to the nearest map pixel. The percentages are exact; a count of the coloured pixels on the screen can differ a little. In an image that is strongly turned on the map (near a pole, for example), some pixels are left out and a neighbour's colour is there: 58 of 600 in one test at 45 degrees.
- Where two parcels overlap, the colours lie on top of each other and look stronger.
- A side of the picture has at most 4096 pixels. A parcel that needs more, such as a very long and thin one, loses detail in that direction.
- Each answer is larger, also with the switch off. Measured for the largest parcel: 0.4 to 1.5 MB.
- The browser keeps each picture in memory, 4 bytes for each pixel: about 16 MB for 2000 x 2000 pixels, and 64 MB for the largest picture (4096 x 4096). Many large parcels can make the page slow, mainly on a phone.
- A parcel whose window reaches the 180° line in an image that crosses it has no colours. The window can reach further than the parcel: it was seen for a parcel of 3 km that ends 30 m before the line.
- Cloud still has the colour of bare soil.
