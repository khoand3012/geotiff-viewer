# GEO-35, task 3: report

Ticket: **GEO-35**, "Choose the bands and the range of a layer". Base: `6023156`.

This report was written at the end of the task, not after each step. The numbers below are from the real runs.

## Steps 1 and 2: `display.ts`

- Tests first against a stub: `Tests 12 failed (12)`, all on wrong values. Then the code: `Tests 12 passed (12)`.
- `rangeOf`, `queryOf`, and a third function `startBands`.
- `startBands`: the page does not get the bands of the automatic picture. It follows the first rule of the server: band names red, green and blue (3 bands or more). Else 1, 2, 3, or 1, 2, 2. **A file that names its colours only with colour tags starts with 1, 2, 3 here, also when its automatic picture uses another order.**
- `queryOf` uses `URLSearchParams`, so the `+` of `1e+21` is not read as a space.

## Steps 3 and 4: layers, map, `api.ts`, `ImageView`

- Red: `Tests 3 failed | 61 passed (64)`. Then green.
- One existing assertion in `layers.test.tsx` compares a whole layer. It got the two new fields. The test helpers of `LayersTab.test.tsx` and `Sidebar.test.tsx` got them too.
- `mapSetup.ts` compares `source.getUrls()[0]` with the address, and calls `setUrl` only when it differs.
- The test that `ImageView` gives the map the display's address was added after the code. Without `display?.tiles` it fails (`1 failed | 59 passed`).

## Steps 5 to 8: row, menu, panel

- Red, with a panel that shows nothing: `Tests 35 failed | 44 passed (79)`.
- The menu has a third entry, between "Zoom to layer" and "Properties". Two existing tests list the entries and walk them with the arrows. They got the new entry; no check was removed.
- `LayerMenu`: the prop `canZoom` is now `onMap`, because it is for both entries.
- The list is hidden, not removed, while the panel is open, so the focus can go back to the same button or row.

Behaviour that the brief left open:

| Case | Behaviour |
| --- | --- |
| Close the panel, remove the layer or close the viewer during a request | The panel cancels the request when it goes away. A late answer changes nothing. The map keeps the old display |
| So: a number is typed and "←" is pressed at once | The field is left, the request starts and is cancelled. The change is lost. To keep it, the request would have to live outside the panel |
| Another tab, or a hidden sidebar | The panel stays and its request goes on. Escape is not taken there |
| Escape while the panel is shown | It goes back from everywhere in the viewer, also from the map |
| Change the type | Starts again: the start bands and 2–98% |
| Change a band when the range is "Fixed" | The numbers of that colour stay |
| Minimum not lower than maximum | The typed texts stay, so that the other number can be changed too. Nothing is sent |
| A field without a number yet | It is read-only until the numbers are there |
| Panel opened for a display that is on the map | It asks for the numbers only for the message about one value. A failure there says nothing |
| Numbers | Shown as they are, not rounded. A long number can be cut off in its field |

## Step 9: checks

Run in `web/` at the end:

- `npm test`: `Test Files 21 passed (21)`, `Tests 475 passed (475)`.
- `npm run lint`: exit 0, no warnings. An earlier run had two `react(refs)` warnings; a `Choice` component solved them.
- `npm run build`: exit 0.

Not checked: the page in a browser (layout in the sidebar and at 375 pixels, native select and Escape, old tiles staying until the new ones arrive), and a real server. Go checks: no Go file changed.

## Fixes after review

The review tried the panel in the browser with a real server. Its findings, fixed test first.

Red run of the new tests that could run against the old code (I1 with Escape, M3, M4, M5): `Tests 10 failed | 39 passed (49)`. The other new tests need the new harness. For M2 and for the cancel on removal I took the code out: without `flushSync` `4 failed`, without the cancel `6 failed`. Then I put it back.

| Finding | Change |
| --- | --- |
| I1: a change was lost when the panel closed | The request of each layer is now in `layers.ts`. It ends only for a newer change, Reset, the removal of the layer or the end of the viewer. A reopened panel shows the running settings and `Loading…`. Escape in a field applies the number. A failure is kept with the layer and shown below the name in the list, and in the panel |
| M1: old answer for the numbers | New test |
| M2: focus | New test: the list is not hidden when the button gets the focus |
| M3: try again | Enter in a number field sends again after a failure. A failed change of type, band or range puts the controls back to the display of the map |
| M4: long numbers | `rangeOf` rounds to a step of 10^(floor(log10(span)) - 3) |
| M5: screen readers | One status element that stays in the page |

This replaces the rows of the table above about closing the panel and about numbers.

- **Interface change:** `Layers.setDisplay(id, settings, display)` of the plan is now `requestDisplay(id, draft)`. A layer also has `numbers`, `pending` and `failure`. `Draft` is in `display.ts`.
- M4: for a span of 10,000 or more the step is 10 or more, so whole numbers change too: 65535 is shown as 65540.
- After a failed typed number, the field keeps it while the panel stays open. After reopening, it shows the display of the map.
- Tests of this task that I changed: the abort at closing is now the abort when the viewer closes; the panel's tests use the real layers; the test of a reopened panel now makes its display first and asks for no numbers again.

Checks in `web/` at the end: `npm test` `Test Files 21 passed (21)`, `Tests 497 passed (497)`; `npm run lint` exit 0; `npm run build` exit 0. Not checked: the browser.
