# GEO-46: apply the display settings with one button (task 2 report)

Ticket: **GEO-46**. Branch: `layer-rendering`. The sections were written together after step 9, not one after each step.

## Steps 1 to 4: `sameDraft` and `layers.ts`

- Added tests to `display.test.ts` (`sameDraft`) and `layers.test.tsx` (`applyDisplay`, `resetDisplay`). Before the code: `Tests 27 failed | 55 passed (82)`, for example `applyDisplay is not a function`.
- `display.ts`: `Change`, `sameDraft`; `Draft` lost `reset`. `layers.ts`: `pending: Change | null`, `applyDisplay`, `resetDisplay`. Run: `Tests 82 passed (82)`.
- One new test ("replaces the change that is loading") was rewritten before the code: its first form would not have shown that the old request is aborted.
- Choice: `sameDraft` also ignores what the map does not use: the method of a smooth ramp, and the middle value of a sequential ramp or a fixed range.

## Steps 5 to 8: failing tests of the panel and the question window

- Added `ConfirmDialog.test.tsx` and changed `DisplayPanel.test.tsx` (see the list below). Before the code, the new and changed tests failed, because there was no "Apply". The output was cut to 30 lines, so not every new test was seen to fail.
- `ConfirmDialog.test.tsx` was run again without the component: `Failed to resolve import "./ConfirmDialog.tsx"`.

## Step 9: the code

- New: `shared/ConfirmDialog.tsx`, `sidebar/Slider.tsx`. Changed: `DisplayPanel.tsx`, `LayersTab.tsx`.
- First run of all tests: `Tests 3 failed | 639 passed (642)`. All three were errors of the tests: "Reset" after a display on the map now asks (2 tests, one of them in `ImageView.test.tsx`), and the `codes()` helper did not clear `onApply`.
- Choices that the brief does not fix:
  - The panel fills the height of the sidebar, and the messages (`Loading…`, one value, failures) are above the buttons, inside the sticky block. So the buttons do not move when a message appears as a number field is left. A moving button would lose the click.
  - The controls have a scroll margin, so that the browser does not scroll a focused one behind the buttons.
  - A code colour that is set to its start colour is removed from the changed colours. So "Apply" is unusable again.
  - A hidden panel closes its question, as `LayersTab.tsx` does with its windows.
  - "Not applied" compares only what the panel shows. A code colour that was changed before going back to another type does not count, so "←" then drops it without a question.
  - `Type` set to another type and back can lose the band or the range of the map (for example grey to colour to grey). "Apply" then stays usable, because the panel differs from the map.
  - A message of a failure stays until the next "Apply" or "Reset", not until the next change.

## Step 10: all web checks

```
npx vitest run   Test Files 25 passed (25), Tests 642 passed (642), exit 0
npm run lint     oxlint, exit 0
npm run build    built, exit 0
```

Not checked:

- The Go checks: no Go file changed.
- No browser. jsdom has no layout and no real `<dialog>`. To check there (task 4): the buttons stay at the bottom while the settings scroll; the focus goes back after "Cancel"; a typed number stays in its field after Escape and "Cancel"; Escape closes only the question, also the second time.

## Changed and removed tests

All follow the new rule: a change shows only after "Apply".

| Test (old name) | Now | Reason |
| --- | --- | --- |
| Many tests of the panel (ranges, rounding, races, messages, ramp, codes, hillshade) | Same checks, with a click on "Apply" before the request | New rule |
| "shows the numbers of the band, and then the display on the map" | "... after Apply" | `Loading…` comes with "Apply" |
| "applies a new band and a new range at once" | "shows the numbers of a new band and range, and applies them" | New rule |
| "sends a number when the field %s..." and "sends the exaggeration when the field %s" | "takes ..." | The field takes the number, "Apply" sends it |
| "sends a number only once, and only when it changed" | "can use Apply only for a number that changed" | New rule |
| "sends a colour when it is chosen, not while the picker moves" | "takes each colour of the picker, and sends the last one with Apply" | The colour input is controlled; a move sends nothing anyway |
| "shows %s while it moves, and sends it when it is released" | "... sends it with Apply" | A release sends nothing |
| "keeps the focus on a slider, so that the next key moves it again" | Same, without requests | Keys send nothing |
| "gives the automatic display at once with %s..." | "gives the automatic display with %s..." | "Reset" asks while loading; "Automatic" needs "Apply" |
| "keeps the display after a failure of the display, until the next change" | "... until the next Apply" | New rule |
| "shows the display of the map again after a failed change of %s" | "keeps the choice of %s after a failed change" | The controls keep the choices |
| "shows the colour of the map again after a failure" | "keeps the chosen colour after a failure..." | The same |
| "keeps the display, and says why, for a band without codes" | Same name; the panel keeps band 2 | The same |
| "sends a number again with Enter after a failure..." | "keeps a typed number after a failure, and Apply sends it again" | "Enter sends again" is removed |
| "shows the light of the map after a failure...", "sends the exaggeration again with Enter after a failure", "keeps only the typed exaggeration over the light of the map after a failure" | One test: "keeps the whole light after a failure, and Apply sends it again" | The whole light stays; no merge |
| "applies a typed number with Escape..." and "puts a typed number on the map after %s" | Removed; "the question of going back" covers these ways | "←" and Escape ask, and apply nothing |
| "drops \"%s\" when it goes back and cannot apply it" | "... with \"Discard\"" | Going back asks first |
| "shows the new value of a slider that moved and was not released" | Removed | There is no release any more |
| "keeps the message of a failure while it was closed" | Also answers the question of "Reset" | The layer has a display |
| `LayersTab.test.tsx` "changes the display of its own layer" | Checks `applyDisplay` and `resetDisplay` | New interface |
| `ImageView.test.tsx` "gives the map the address of a display..." | Clicks "Apply", and answers the question of "Reset" | New rule |
| `layers.test.tsx` | `applyDisplay` in place of `requestDisplay` | New interface |
| `Sidebar.test.tsx` | The fake `Layers` has the two new functions | New interface |
