# GEO-71: show the land classes on the map (task 2)

## Tests first

Added tests to `mapSetup.test.ts`, `MapView.test.tsx`, `ImageView.test.tsx` and `NdviTab.test.tsx`. Tests that make an `Ndvi` got the new field `picture`, and the test object of `Sidebar.test.tsx` got `colours` and `onColours`. No assertion was changed or removed.

`npm test` before the code:

```
Test Files  4 failed | 23 passed (27)
     Tests  64 failed | 790 passed (854)
```

The reasons were the missing feature: no `setPictures`, no switch or slider, no squares, no note. All `MapView` tests failed, because the test spies on `setPictures`. New tests that only say that something is absent passed already.

## Code

- `shared/api.ts`: `Ndvi.picture`.
- `image/map/mapSetup.ts`: `setPictures(pictures, opacity)`. One image layer for each parcel, not smoothed, class `ol-layer parcel-colours`, one below the outlines, added with `setMap`.
- `image/map/MapView.tsx`: the props `pictures` and `pictureOpacity`.
- `image/ImageView.tsx`: holds `{ on, opacity }` and makes the list of pictures. The list does not depend on the opacity.
- `image/sidebar/NdviTab.tsx`: the switch, the slider, the squares and the note. `Swatch` is now in `Swatch.tsx`, used here and in `Legend.tsx`.

Choices:

- With the switch off, the class list keeps its squares: they say which class is which when it is on again.
- A layer is kept when its address **and** its extent are the same. The brief names only the address, but two images can give the same PNG bytes at another place.
- The note is on each result with numbers and no picture, of any image, also when the result is closed (like the warning about data).
- With the switch off, the map gets no pictures. So switching on decodes them again, without a request.

## Checks

In `web/`, after the code:

```
npm test       Test Files 27 passed (27), Tests 854 passed (854)
npm run lint   oxlint, no findings
npm run build  built in 1.81s
```

After this, one line of `NdviTab.tsx` was wrapped. The three commands were run again before the commit.

## Not checked

- Go tests (`make test`): nothing under `internal/` or the format of the API changed.
- No check in a real browser. jsdom draws nothing: the order, the smoothing and the opacity were checked with the real OpenLayers renderer and a fake canvas. The colours on a real map, against the squares, are for GEO-72.
