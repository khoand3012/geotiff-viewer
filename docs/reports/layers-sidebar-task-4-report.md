# Layers sidebar, task 4: a map with many layers

## Steps 1 and 2: failing tests

Changed `mapSetup.test.ts`, `MapView.test.tsx` and `ImageView.test.tsx`.

`npx vitest run src/image` in `web/`, before the code:

```
TypeError: createLayerMap is not a function
Test Files  3 failed | 3 passed (6)
     Tests  63 failed | 76 passed (139)
```

The other failures were in `MapView` and `ImageView`, which still used `placement`.

Changed assertions, all because of the new interface or the brief:

- `createImageMap`, `fit()` and `imageSource` are now `createLayerMap` with one layer, `fitTop()` and `sourceOf('abc')`.
- The map gets `layers` and `zoom` in place of `placement`. The test for "the same placement again" now checks the same layers, request and placement.
- "asks for no map code and no settings" used an image without a CRS, which now has a map. It now uses `no_position` (not placed), with the same assertions.

## Step 3: code

- `mapSetup.ts`: `createLayerMap`. OpenLayers layers are kept by id, ordered with `setZIndex` and hidden with `setVisible`. A new largest `max_zoom` gives a new view with the old centre and resolution.
- `MapView.tsx`: props `layers` and `zoom`. A requested zoom waits until the frame has a size; only the latest one counts. The failed tiles are kept per layer.
- `ImageView.tsx`: one layer and one request. The badge shows for every answer with a `reason`.
- `web/src/shared` and `web/src/list` are not changed.

Choices:

- A hidden layer that had a failed tile shows the message again when it is switched on. OpenLayers does not load that tile again by itself.
- With `zoom` null the map never zooms by itself. A map that was never fitted stays empty until "Fit" or a request. `ImageView` always gives a request.
- A layer is known by its id only. A new placement for the same id does not change its tiles.

## Step 4: all checks

`npm test`, `npm run lint`, `npm run build` in `web/`:

```
Test Files  10 passed (10)
     Tests  211 passed (211)
> oxlint            (no findings)
✓ built in 140ms
```

## Not checked

- No check in a real browser: jsdom draws nothing. Drawing and panning at zoom 32 is only tested as numbers (view, fit, tile address).
- No Go tests: nothing outside `web/` changed, apart from this report and the plan.
- If the view is replaced during a drag, OpenLayers ends that drag on the new view. From reading its code, this has no visible effect. Not tested.
