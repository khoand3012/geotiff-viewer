# Apply button and layer rendering: design

Status: **Built**, 30 December 2026. Approved by the owner on the same day, with changes to "Reset" and to going back. Epic: GEO-44. It changes [the display settings of GEO-32](../GEO-32/GEO-32-display-settings-design.md).

## Intent

Now each change in the display panel goes to the map at once. A user who changes three settings waits three times and sees two pictures that nobody wants. The user must be able to prepare all settings, and then apply them together. The user must also be able to adjust how a finished layer looks: its opacity, brightness, contrast, gamma and saturation.

**It has failed if** the map changes without a click on "Apply" or "Reset", a layer with the start values looks different from today, or a transparent area gets a colour.

## Decisions

Decided by the owner on 30 December 2026:

| Topic | Decision |
| --- | --- |
| Apply | A button "Apply" above "Reset". The image does not change until it is clicked. This replaces "a change shows after the control is released" of GEO-32 |
| Sections | The five new sliders are in "Layer rendering". The existing settings are in "Band rendering" |
| Reset | Works at once, without "Apply". It asks first if the image is changed |
| "←" and Escape | Ask first if there is a change that is not applied |
| The questions | A question window of our own, in the style of the viewer. Not the window of the browser |
| Method of the sliders | A filter of the browser for each layer. No WebGL, no new tiles |

Proposed in this design, and approved with it:

| Topic | Proposal | Reason | Cost if wrong |
| --- | --- | --- | --- |
| Enter in a number field | Takes the number, but does not apply | The same rule for all controls | One more click |
| A failure | The whole old display stays, also the old sliders | The user applied both sections as one | A good slider value waits for the next try |
| Legend | Gets the same filter, but not the opacity | Else its colours do not agree with the map | A little more code |
| Buttons | "Apply" and "Reset" stay visible at the bottom of the panel while its settings scroll | The panel is now longer than many screens | A little less space for the settings |

### Approaches for the sliders

| | Browser filter (chosen) | WebGL layer | Server tiles |
| --- | --- | --- | --- |
| How | The browser changes the colours of the finished tiles | OpenLayers has these settings built in | GDAL makes new tiles |
| Good | Keeps the map layer. The legend can use the same filter | Least own code | All colours come from one place |
| Bad | We write the filter | Needs WebGL, which the owner decided against | New tiles for each change, more files, most work |

## What the user sees

```
┌─────────────────────┐
│ [Layers] [Images]  « │
│ ← dem.tif            │
│ Band rendering       │
│   Type  [Colour ramp▾]│
│   Band  [1         ▾]│
│   Range [2–98%     ▾]│
│   …                  │
│ Layer rendering      │
│   Opacity       100% │
│   ───────────────●   │
│   Brightness       0 │
│   ───────●────────   │
│   Contrast         0 │
│   ───────●────────   │
│   Gamma          1.0 │
│   ─────●──────────   │
│   Saturation       0 │
│   ───────●────────   │
├─────────────────────┤
│ [Apply]              │
│ [Reset]              │
└─────────────────────┘
```

Both sections are always open and have a heading. "Layer rendering" works with every type, also Automatic.

| Slider | From | To | Start | Step | Effect |
| --- | --- | --- | --- | --- | --- |
| Opacity | 0% | 100% | 100% | 1 | 0% is invisible. Lower layers and the basemap show through |
| Brightness | −100 | 100 | 0 | 1 | Adds the same amount to all colours |
| Contrast | −100 | 100 | 0 | 1 | Moves the colours away from middle grey, or to it. −100 is only grey |
| Gamma | 0.1 | 3.0 | 1.0 | 0.1 | Above 1, the dark parts become lighter. Black and white stay |
| Saturation | −100 | 100 | 0 | 1 | −100 has no colour, 100 has double |

### Apply

- The controls change only the panel. "Apply" sends both sections together.
- "Apply" can be used when the panel differs from the map, or from the change that is loading, and no number is wrong. A number that is still being typed counts: one click on "Apply" is enough.
- When it cannot be used, it keeps the keyboard focus (`aria-disabled`, not `disabled`).
- **Only "Layer rendering" changed:** the map changes at once. No request is sent. The same holds when only hidden code colours or a hidden light changed. Both hold only while nothing is loading.
- **Chosen code colours and light that the shown type hides** count as not applied.
- **"Band rendering" changed:** the panel shows `Loading…`, and the map keeps the whole old display until the answer. Then both sections change.
- A new "Apply" replaces the change that is loading. It sends the full change and its request, also when only "Layer rendering" is another one.
- **After a failure**, the controls keep the choices, and "Apply" tries again. A panel that is closed and opened again shows the map, not the failed choices, so they must be made again. Chosen code colours and light are kept, and come back when their type is chosen again.

### Reset

- "Reset" gives the layer the start values of both sections at once: Automatic, and no change of the sliders. It also forgets the chosen code colours and the light, and stops a change that is loading.
- If the layer on the map does not have the start values, or a change is loading, it asks first: `Reset the display of this layer?` The button is "Reset". "Cancel" changes nothing.
- If only the controls were changed and nothing was applied, it does not ask, and the controls go back to the start values.

### Going back

- "←" and Escape close the panel at once when the panel has no change that is not applied. A change that is loading is applied already.
- Else they ask first: `Discard the changes that are not applied?` "Discard" closes the panel and drops them. "Cancel" keeps the panel and all choices.
- A number that is still being typed counts as a change, also a wrong one.
- A text that is no number goes back when its field is left, as in GEO-32. A click on "←" leaves the field first, so it may then not ask.
- The question is only for "←" and Escape. Closing the viewer or removing the layer drops everything without a question, as now.

### The question window

```
┌──────────────────────────────┐
│ Reset the display of this    │
│ layer?                       │
│              [Cancel] [Reset]│
└──────────────────────────────┘
```

It is a `<dialog>` of the page, as the window "Properties": the same background, border, round corners and dark area behind it. The focus starts on "Cancel", so that Enter drops nothing by mistake. Escape is the same as "Cancel", and closes only this window. The window takes the key itself, because Chromium closes a group of windows with one Escape. After "Cancel", the focus goes back to where it was. "Delete" keeps the question of the browser: it is not part of this work.

### Before Apply

- After a change of the band or the range, the Min and Max fields show the new numbers, as now. The panel asks the server for the numbers of the band. This does not change the image. Until they arrive, the fields are empty. "Apply" can already be used: it waits for them.
- Another type keeps the changed code colours and the light while the panel is open. "Apply" saves them with the layer. "Reset" forgets them.
- Choosing the type of the map again, or of the change that is loading, gives its band and range again. Except between Grey and Colour ramp, when the user just chose another band or range there: that choice stays.
- A closed panel does not stop a change that is loading. Opened again, it shows the change that is loading, else what is on the map.
- The tab "Images" hides the panel and drops nothing.

Settings are kept only for the open layer, as in GEO-32. A layer that is removed and added again starts with the start values. The thumbnail, the plain picture, the download and other users do not change.

### Messages

All messages of GEO-32 stay. The two about wrong numbers appear when the field is left, and "Apply" cannot be used until the number is right. The only new texts are the two questions above.

## How it works

Only the web part changes. The server, the API and the tile addresses stay the same.

### The filter

Opacity is `setOpacity` of the OpenLayers layer. The other four are one SVG filter, in this order. `v` is a colour from 0 to 1, and each result is limited to 0–1.

| Step | Calculation | SVG |
| --- | --- | --- |
| Contrast and brightness | `(v − 0.5) × (1 + contrast/100)² + 0.5 + brightness/100` | `feComponentTransfer`, `linear` |
| Gamma | `v ^ (1/gamma)` | `feComponentTransfer`, `gamma` |
| Saturation | `grey + (v − grey) × (1 + saturation/100)`, with grey = 0.2126 R + 0.7152 G + 0.0722 B | `feColorMatrix`, `matrix` |

- `color-interpolation-filters="sRGB"` is needed. Without it, the browser calculates with other values.
- **With the start values there is no filter at all**, so the layer has exactly the pixels of today.
- The name of a filter contains its values. Two layers with the same values use the same filter, and a new value is a new filter that the browser must draw.

**Tested** on 30 December 2026 on a small page in Microsoft Edge, with contrast 20, brightness 10, gamma 1.5 and saturation 50: three colours, also at half opacity, were at most 2 of 255 away from the calculation. The transparent parts stayed transparent.

**Tested in the built app** on the same day, in Edge, with six colours of a colour image and of a colour ramp with 5 classes: at most 1 of 255 away for each slider alone, and at most 2.5 for all five together. With the start values again, the pixels were the same as before. The NoData hole of an elevation file and the basemap did not change. Checked in the browser pane: two layers with equal values, a width of 375 pixels, the sliders with the keyboard, the legend and both questions.

**Speed**, measured on 30 December 2026 with three layers over the vector basemap, 1600 × 1015 pixels: a median of 16.7 ms between two frames, with and without filters.

**Browsers:** the filter was tested in Chromium only (Edge and the browser pane). Firefox and Safari were not tested.

### The map

OpenLayers draws neighbouring layers with the same class name into one canvas. A filter would then change all of them. So each image layer gets its own class name, and with it its own element, and the filter is set on this element. This is done in the `postrender` event of the layer: it gives the real canvas, also when the vector basemap is shown, and it comes before the browser paints. `prerender` would do too in OpenLayers 10.11. The price is one canvas for each layer.

### Parts of the code

| Part | Change |
| --- | --- |
| `web/src/image/sidebar/rendering.ts` | New: the five values, their start values and limits, and the numbers of the filter. No React |
| `web/src/image/sidebar/DisplayPanel.tsx` | Holds the draft of both sections until "Apply". Sections and buttons. The new sliders are in their own file |
| `web/src/shared/ConfirmDialog.tsx` | New: the question window |
| `web/src/image/sidebar/layers.ts` | Each layer has its rendering. A change has both sections and is put on the map as one |
| `web/src/image/map/mapSetup.ts` | A class name for each layer, opacity and filter |
| `web/src/image/sidebar/Legend.tsx` | The filter on the colours, not on the text or the border of a swatch |
| `web/src/image/ImageView.tsx` | Gives the rendering to the map, and holds the SVG filters for map and legend |

## Order of the work

1. Opacity and the filter for a layer of the map, with the measurement of the speed.
2. "Apply" and the section "Band rendering".
3. The section "Layer rendering" and the legend.
4. Documents, a check in the browser and the last review.

## Tests

- **Filter:** the numbers for each slider at its start, its limits and between. No filter for the start values.
- **Map:** opacity and filter reach only their own layer, also after the order changes. A change of the sliders loads no tile again.
- **Panel:** no control changes the map before "Apply". One request for several changes. One click on "Apply" after typing. Wrong numbers, failure and second try, closing while loading. Reset, "←" and Escape, each with and without a question, and with both answers.
- **Legend:** the same filter as the map, no opacity.
- The Go tests do not change.
- **In the browser:** each slider with a colour image and a ramp, two layers, NoData, 375 px, keyboard, and an old display that looks as before.

## Acceptance criteria of the epic

- [x] The panel has the sections "Band rendering", with the existing settings, and "Layer rendering", with sliders for opacity, brightness, contrast, gamma and saturation.
- [x] "Apply" is above "Reset". Except "Reset", no control changes the map before "Apply" is clicked.
- [x] One click on "Apply" puts all changes of both sections on the map together.
- [x] A change of only "Layer rendering" sends no request and loads no tile.
- [x] Each slider changes only its own layer, with every type.
- [x] With the start values, a layer has the same pixels as before.
- [x] Transparent parts stay transparent.
- [x] The colours of the legend agree with the map, apart from the opacity.
- [x] "Reset" works at once. It asks first if the image is changed.
- [x] "←" and Escape ask first if there is a change that is not applied.
- [x] After a failure, the map keeps the whole old display, the controls keep the choices, and "Apply" tries again.

## Known limits

- The sliders work on the finished 8-bit colours. They cannot bring back detail that the range cut off. For that, change the range.
- With strong contrast or gamma, steps between colours can become visible.
- Strong values can make two colours of classes or codes look the same.
- Saturation changes nothing in a grey picture.
- After "Apply" of both sections, the new filter and opacity can show for a moment on the old tiles, until the new ones are here.
- Tested in Chromium only.
- The ramp and the code colours in the panel are shown without the filter.
- The sliders are not live while they move.

## Documents to correct

- `REQUIREMENTS.md`: the decision about the moment of a change, story 9, the scope (opacity and gamma are now included), and the known limits.
- `README.md`: the text about "Display".
- The design of GEO-32: a note at the decisions that GEO-44 replaces.

## Not included

A live preview, saved or shared settings, blend modes, exposure and sharpness, sliders for the plain picture or the basemap, number fields for the sliders, and settings for several layers at once.
