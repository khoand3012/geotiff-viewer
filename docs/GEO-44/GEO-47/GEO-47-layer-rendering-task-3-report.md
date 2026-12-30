# GEO-47: report of task 3 (opacity and colours of a layer)

Branch `layer-rendering`, BASE `5ee62bf`.

## Step 1, 3, 5, 7: failing tests

All new tests were written first, in `layers.test.tsx`, `DisplayPanel.test.tsx`, `Legend.test.tsx`, `ImageView.test.tsx` and `display.test.ts`.

```
npx vitest run   Test Files 5 failed | 20 passed (25), Tests 25 failed | 675 passed (700), exit 1
```

The failures: no sliders, no `rendering` in a layer and in `sameChange`, no filter in the legend, a lost band between grey and ramp. The `ImageView` tests failed because there was no slider.

Some new tests passed already, because nothing could change the rendering before. They only guard: old rendering kept after a failure, the start values after "Reset" and after adding again, the replaced request with the draft of the loading change, no filter and no opacity in the legend for an opacity, and "no band chosen gives the band of the map".

After this run, the "no request" tests got an `await act`, because a request starts one tick later.

## Step 2: layers

- `Change` has `rendering`. `sameChange` also uses `sameRendering`.
- `applyDisplay`: while nothing is loading and the draft is that of the map (`sameDraft`), the change is stored at once, without a request (decision 1). While a change is loading, the new one replaces it and sends a request (decision 2).
- The "display" action carries the rendering, so both change in one update. The "pending" action does not touch it.
- "Reset" and a new layer give `firstRendering`.

## Step 4: panel

- New `RenderingControls.tsx`; section "Layer rendering" below "Band rendering".
- A slider does not use `choose()`: that would drop a wrong typed number and its message.
- "Reset" also asks for a rendering on the map that is not `firstRendering`.
- Decision 3, `chooseType`: the draft of the map is not restored when both the shown type and the type of the map are Grey or Colour ramp, and band or range differ. The chosen band and range are then carried. A ramp of the map keeps its colours in this case.

## Step 6: legend

The swatches and the strip have the `filter` of `filterStyle`, not the text and not the opacity. A swatch has a border, so the filter changes the border too.

## Step 8: the rest

- `ImageView.tsx` needed no change: task 1 wired it.
- Decision 4: corrected the comment at `postrender` in `map/mapSetup.ts`, and the same reason in the design and the plan. Checked in `ol` 10.11.0: with the vector basemap, `renderDeferred` in `renderer/canvas/Layer.js` sends `prerender` and `postrender` with the real canvas. `postrender` is kept.

```
npx vitest run   Test Files 25 passed (25), Tests 700 passed (700), exit 0
npm run lint     oxlint, no warning, exit 0
npm run build    built, exit 0
```

(The first lint and build run found an unused import in a new test. It is removed.)

## Changed tests

| Test | Change | Reason |
| --- | --- | --- |
| "asks before "←" drops a code colour, and Apply saves it" | No answer to a request after "Apply"; checks that none is sent and "Apply" is unusable | Decision 1 |
| "keeps a light that was chosen and then hidden, once it is applied" | The same | Decision 1 |
| Fixtures in `display.test.ts` and `layers.test.tsx` | Have `rendering` | New field of `Change` |

No assertion was removed or made weaker.

## Not checked

- No browser: the look of the section, the sliders by keyboard and touch, the filter on the map and the legend. `jsdom` has no layout and draws nothing. This is for task 4.
- The Go checks: no Go file changed.
- A band that was looked at only under "Codes" or "Hillshade" is still replaced by the band of the map on the way back to Grey or Colour ramp. This is as before; decision 3 is about Grey and Colour ramp.
