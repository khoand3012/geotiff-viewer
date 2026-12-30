# GEO-45: opacity and colour filter for each layer (task 1 report)

Ticket: **GEO-45**. Branch: `layer-rendering`. The sections were written together after step 9, not one after each step.

## Steps 1 and 2: the values and the numbers of the filter

- Wrote `sidebar/rendering.test.ts`. `npm test -- rendering` failed: `rendering.ts` did not exist (`Test Files 1 failed, no tests`).
- Wrote `sidebar/rendering.ts` with the formulas of the design. Run again: `Tests 10 passed (10)`.

## Steps 3 and 4: the SVG filters

- Wrote `sidebar/RenderingFilters.test.tsx`. It failed: `Failed to resolve import "./RenderingFilters.tsx"`.
- Wrote `sidebar/RenderingFilters.tsx`. Run: `Tests 2 passed (2)`.
- Choice: the SVG is always drawn, also without any filter. It has the class `absolute`, so that it takes no room.

## Steps 5 and 6: the map

- Added 5 tests to `map/mapSetup.test.ts`. All 5 failed for the expected reason (`5 failed | 41 passed`): one shared class name, opacity 1 instead of 0.4, no filter on the element, `changed` not called.
- Changed `map/mapSetup.ts`: a class name for each image layer from a counter, `setOpacity`, the filter in a `postrender` listener, `changed()` only for a new filter. Run: `Tests 46 passed (46)`.
- Choice: the listener reads the filter from the current list of layers, so nothing more is kept for each layer.

## Steps 7 and 8: ImageView

- The test "gives the map one visible layer..." now expects `opacity: 1` and no filter. It failed (`1 failed | 59 passed`). This is the only changed assertion: the map layer has a new field.
- `ImageView.tsx` gives `opacity` and `filter` to the map and draws `RenderingFilters`. `layers.ts`: `Layer.rendering`, `firstRendering` for a new layer.
- "Reset" in `layers.ts` does not set `rendering` yet. Nothing can change it before task 3 (GEO-47).
- Tests that make a `Layer` or `MapLayer` got the new field: `layers.test.tsx`, `LayersTab.test.tsx`, `Sidebar.test.tsx`, `Legend.test.tsx`, `MapView.test.tsx`.

## Step 9: all web checks

- First run: `npm test` 586 passed, lint exit 0, **build exit 2**: a type error in my new test helper (`mapSetup.test.ts`, event type). Fixed with OpenLayers' `RenderEvent`.
- Second run: `npm test` exit 0 (`Test Files 24 passed (24)`, `Tests 586 passed (586)`), `npm run lint` exit 0, `npm run build` exit 0.
- Go checks not run: no Go file changed.

## Not checked

- No browser. jsdom draws nothing, so the tests fire `postrender` themselves. That the filter shows on the real element, also with the vector basemap (declutter), is for step 10.
- The vector basemap is not part of the new map tests. They use two image layers and the raster basemap.
- No test sees that `ImageView` draws `RenderingFilters`: before task 3 no layer can have a filter.
- Step 10 (speed and pixels) is left for the leading session.
