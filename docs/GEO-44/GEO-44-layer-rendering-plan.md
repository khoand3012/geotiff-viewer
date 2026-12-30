# Layer Rendering Implementation Plan

> **For agentic workers:** built with the project skill [build-plan](../../.claude/skills/build-plan/SKILL.md), task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** the display panel changes the map only with "Apply", and has sliders for the opacity, brightness, contrast, gamma and saturation of a layer.

**Architecture:** the panel keeps its choices in its own state and gives them to the layer as one `Change`. A layer has a `Rendering` next to its `Settings`. OpenLayers draws the opacity, and an SVG filter of the browser draws the other four on the element of the layer.

**Tech Stack:** React 19, OpenLayers 10.11, Tailwind, Vitest. No new package. No change in Go.

**Spec:** [Apply button and layer rendering](GEO-44-layer-rendering-design.md)

Date: 30 December 2026. Status: **approved by the owner**, with a question window of our own.

## Tickets

All are under the epic GEO-44.

| Task | Ticket | Type | Title | Depends on |
| --- | --- | --- | --- | --- |
| 1 | GEO-45 | Task | Give each layer its own opacity and colour filter | – |
| 2 | GEO-46 | Story | Apply the display settings with one button | – |
| 3 | GEO-47 | Story | Adjust the opacity and the colours of a layer | 1, 2 |
| 4 | GEO-48 | Task | Check the layer rendering and update the documents | 1–3 |

The description and the acceptance criteria of each ticket are at the start of its task. The tasks are built in this order, because tasks 1 to 3 change some of the same files.

## Global Constraints

- Work on the branch `layer-rendering`, made from `main`. Its first commit has the design and this plan.
- Only `web/` and documents change. No Go file, no API, no new npm package. No WebGL.
- **With the start values, a layer has no filter and opacity 1,** so its pixels are those of today.
- Only `mapSetup.ts` and `MapView.tsx` import OpenLayers.
- Texts are exactly those of the design: `Reset the display of this layer?`, `Discard the changes that are not applied?`, `Band rendering`, `Layer rendering`, `Apply`, `Reset`, and all messages of GEO-32.
- Both questions use the new `ConfirmDialog`, never `window.confirm`. "Delete" in `useImages.ts` does not change.
- Task 2 changes the rule "a change shows after the control is released". Tests of that old rule are changed to the new rule. All other tests keep their assertions. The report lists each changed test with its reason.
- Checks: web tests, lint and build. Look at the exit codes, not only at the number of passed tests.

## Review Focus

1. The vector basemap is shown: the filter must reach the image layer and not the basemap (task 1).
2. A number is typed and "Apply" is clicked at once, without leaving the field first: one click applies it (task 2).
3. The user changes a control while a change is loading, and then that change arrives or fails: the new choice stays in the panel (task 2).
4. Escape in a number field with a typed number: the question appears, and "Cancel" keeps the typed text (task 2).
5. Two layers with the same slider values, and one of them is removed: the other keeps its filter (task 3).

## File Structure

| Path | Change |
| --- | --- |
| `web/src/image/sidebar/rendering.ts` (new) | The five values, their limits, and the numbers of the filter. No React |
| `web/src/image/sidebar/RenderingFilters.tsx` (new) | The hidden SVG with one filter for each group of values |
| `web/src/image/sidebar/Slider.tsx` (new) | The slider of `DisplayPanel.tsx`, moved and made simpler |
| `web/src/image/sidebar/RenderingControls.tsx` (new) | The five sliders |
| `web/src/shared/ConfirmDialog.tsx` (new) | The question window, in the style of `PropertiesDialog.tsx` |
| `web/src/image/sidebar/display.ts` | `Change`, and the comparison of two drafts |
| `web/src/image/sidebar/layers.ts` | The rendering of each layer, `applyDisplay`, `resetDisplay` |
| `web/src/image/sidebar/DisplayPanel.tsx`, `LayersTab.tsx` | The draft, both sections, the buttons, the questions |
| `web/src/image/sidebar/Legend.tsx` | The filter on the colours |
| `web/src/image/map/mapSetup.ts`, `web/src/image/ImageView.tsx` | Opacity and filter of each layer |

---

### Task 1 (GEO-45): Give each layer its own opacity and colour filter

> **Ticket (Task).** The map can draw one layer with an opacity and with changed colours, without new tiles. Nothing is visible for the user yet.
> **Acceptance criteria**
> - A layer of the map can get an opacity and a filter. Other layers and the basemap do not change, also with the vector basemap and after a new order.
> - A new opacity or filter loads no tile again.
> - With the start values, a layer has no filter and opacity 1.
> - The filter has the numbers of the design for brightness, contrast, gamma and saturation.
> - The speed was measured while the map moves, with three layers with a filter, and is in the ticket. If the map is clearly slower, the owner decides before the next task.

**Files:** create `rendering.ts`, `rendering.test.ts`, `RenderingFilters.tsx`, `RenderingFilters.test.tsx` in `web/src/image/sidebar/`. Modify `web/src/image/map/mapSetup.ts`, `mapSetup.test.ts`, `web/src/image/sidebar/layers.ts`, `web/src/image/ImageView.tsx`, and the tests that make a `MapLayer` or a `Layer`.

**Interfaces, produces:**

```ts
// sidebar/rendering.ts
export interface Rendering {
  opacity: number // 0 to 100
  brightness: number // -100 to 100
  contrast: number // -100 to 100
  gamma: number // 0.1 to 3
  saturation: number // -100 to 100
}
export const firstRendering: Rendering // 100, 0, 0, 1, 0
export const LIMITS: Record<keyof Rendering, { min: number; max: number; step: number }>
export interface Filter {
  id: string // from the four values, for example "rendering-b10-c20-g1.5-s50"
  slope: number
  intercept: number
  exponent: number
  matrix: number[] // 20 numbers, for feColorMatrix
}
export function filterOf(rendering: Rendering): Filter | null // null: the four values are at their start
export function filterStyle(rendering: Rendering): string | undefined // 'url("#rendering-…")'
export function sameRendering(a: Rendering, b: Rendering): boolean

// sidebar/RenderingFilters.tsx
export default function RenderingFilters(props: { renderings: Rendering[] }): ReactNode

// map/mapSetup.ts: new in MapLayer
opacity: number // 0 to 1
filter?: string // the CSS value

// sidebar/layers.ts: new in Layer; always firstRendering until task 3
rendering: Rendering
```

- [x] **Step 1: Failing tests of `rendering.ts`:**
  - `filterOf(firstRendering)` is null, also with another opacity.
  - Contrast 20, brightness 10, gamma 1.5, saturation 50 give slope 1.44, intercept −0.12, exponent 0.6667, and the first row of the matrix 1.3937, −0.3576, −0.0361, 0, 0 (`toBeCloseTo`, 4 digits). The last row is 0, 0, 0, 1, 0.
  - Contrast −100 gives slope 0 and intercept 0.5. Saturation −100 gives three equal rows 0.2126, 0.7152, 0.0722.
  - Equal values give the same id, and each other value another id. The opacity is not in the id.
- [x] **Step 2: Run** `npm test -- rendering` in `web/`. Expected: FAIL, no such file. **Implement with the formulas of the design, run again:** PASS.
- [x] **Step 3: Failing test of `RenderingFilters`:** three renderings, two of them equal and one at the start, give one `<filter>` with `color-interpolation-filters="sRGB"`, and in this order `feComponentTransfer` (linear), `feComponentTransfer` (gamma), `feColorMatrix`. The SVG has `aria-hidden` and no size, but not `display: none`, because some browsers then ignore the filter.
- [x] **Step 4: Implement, run:** PASS.
- [x] **Step 5: Failing tests of `mapSetup.ts`:**
  - Two image layers and the basemap have three different class names. Each still contains `ol-layer`.
  - `setLayers` with opacity 0.4 for one layer sets only that layer. The source is the same object, and `setUrl` is not called.
  - After a `postrender` event with `{ context: { canvas } }`, the parent of the canvas has the `style.filter` of its layer. Without a filter it is empty again.
  - A new filter asks the layer to draw again. The same filter does not.
- [x] **Step 6: Implement.** Use `className: \`ol-layer image-layer-${n}\`` with a counter of the map. Set the filter in a `postrender` listener of each `TileLayer`, on `event.context.canvas.parentElement`. (`prerender` would do too: in OpenLayers 10.11, both events give the real canvas, also with the vector basemap.) Call `changed()` only when the filter is new.
- [x] **Step 7: Failing test of `ImageView`:** the map gets `opacity: 1` and no filter for a new layer.
- [x] **Step 8: Implement.** `ImageView` gives `opacity: rendering.opacity / 100` and `filterStyle(rendering)` to the map, and draws `RenderingFilters` with the renderings of all layers.
- [x] **Step 9: Run all web checks. Commit:** `feat: give each layer its own opacity and filter`
- [x] **Step 10: Speed and browser check,** by the session that leads the work, on port 8099 with a temporary `DATA_DIR`: three layers over the vector basemap. Set a filter on the elements of the layers from the browser tools, and measure the time between frames while the map moves, with and without filters. "Clearly slower" is a median above 33 ms with filters and below it without. Then stop and ask the owner. Also compare a screenshot of a layer at the start values with one of `main`: no pixel is different. **Result, 30 December 2026:** three layers over the vector basemap, 1600 × 1015 pixels, 238 drawn frames: median 16.7 ms and 95% below 17.8 ms, with and without filters. A colour image and an elevation image had the same pixels as on `main`.

### Task 2 (GEO-46): Apply the display settings with one button

> **Ticket (Story).** As a user, I want to prepare several display settings and apply them together, so that the map changes only when I am ready.
> **Acceptance criteria**
> - The existing settings are in the section "Band rendering". "Apply" is above "Reset", and both stay visible while the settings scroll.
> - Except "Reset", no control changes the map. One click on "Apply" sends all changes as one request, also with a number that was just typed.
> - "Apply" cannot be used without a change or with a wrong number, and keeps the keyboard focus.
> - "Reset" works at once. If the image is changed or a change is loading, it asks first: `Reset the display of this layer?`
> - "←" and Escape ask first if there is a change that is not applied: `Discard the changes that are not applied?` "Cancel" keeps the panel and all choices.
> - Both questions are in a window in the style of the viewer. The focus starts on "Cancel", and Escape is "Cancel" and closes only this window.
> - After a failure, the map keeps the old display, the controls keep the choices, and "Apply" tries again.
> - After a new band or range, the fields show its numbers before "Apply".

**Files:** create `web/src/image/sidebar/Slider.tsx`, `web/src/shared/ConfirmDialog.tsx` and `ConfirmDialog.test.tsx`. Modify `display.ts`, `layers.ts`, `DisplayPanel.tsx`, `LayersTab.tsx` in the same folder, and their tests, and `Sidebar.test.tsx`.

**Interfaces, produces:**

```ts
// sidebar/display.ts. Draft loses `reset`.
export interface Change {
  draft: Draft
  codeColours?: Record<number, CodeColours> // chosen colours, for each band
  light?: Light // chosen light
}
// The same display? Calculated ranges do not count: only the way they are
// calculated, and the numbers of a fixed range.
export function sameDraft(a: Draft, b: Draft): boolean

// sidebar/layers.ts
// in Layer: `pending: Change | null` in place of `Draft | null`
// in Layers, in place of requestDisplay:
applyDisplay(id: string, change: Change): void // replaces the change that is loading
resetDisplay(id: string): void

// shared/ConfirmDialog.tsx: open as long as it is in the page
interface ConfirmProps {
  question: string
  action: string // the text of the button: "Reset" or "Discard"
  onConfirm(): void
  onCancel(): void // also for Escape
}

// sidebar/Slider.tsx: a controlled input; onValue comes with each move
interface SliderProps {
  label: string; value: number; min: number; max: number; step: number
  text?: string // shown in place of the value, for example "100%"
  onValue(value: number): void
}

// sidebar/DisplayPanel.tsx
onApply(change: Change): void // in place of onChange
onReset(): void
```

**What the panel shows,** the first that exists: the choices since the last "Apply"; the change that is loading; after a failure, the change that failed; the display on the map. "Not applied" means: this differs from the change that is loading, or else from the display on the map, or a text is typed that is not the number of its field. After "Apply" and after "Reset", the choices and the typed texts are empty.

- [x] **Step 1: Failing tests of `sameDraft`:** 2–98% with and without known numbers is the same; a fixed range with another number is not; Automatic is the same as itself; another band, ramp, class count, code colour or light is not; `changed` undefined and `{}` are the same.
- [x] **Step 2: Run** `npm test -- display.test`. Expected: FAIL. **Implement, run again:** PASS.
- [x] **Step 3: Failing tests of `layers.ts`:** change the present ones to `applyDisplay`. New: `applyDisplay` keeps the code colours and the light of the change, also when its type is grey; `resetDisplay` during a request aborts it, gives Automatic, and forgets both.
- [x] **Step 4: Implement, run:** PASS.
- [x] **Step 5: Failing tests of the panel, Apply:**
  - Type, range, band and a typed number are changed: no request for `/display`, and `onApply` is not called. One click on `Apply` gives one request with all of them.
  - A number is typed, and `Apply` is clicked with `userEvent` without leaving the field: one request with this number.
  - `Apply` has `aria-disabled="true"` at the start, after "Apply" until the next change, with min ≥ max, and with an exaggeration of 0.09. A click then sends nothing. It is never `disabled`, and it keeps the focus after a click.
  - A control that is set back to the value of the map makes `Apply` unusable again.
  - Another band shows `GET …/bands/2` and then its numbers in the fields, without a request for `/display`. With a fixed range, the fields keep their numbers.
  - `Apply` before the numbers arrive: `Loading…`, and the request follows after them. If they cannot be loaded, the fields stay empty without a message, and `Apply` then shows the message of a failure.
  - Enter in a number field takes the number and sends nothing.
  - A colour of a code and a slider of the light that change, then type Grey and back: they are still there, and nothing was sent.
- [x] **Step 6: Failing tests of the panel, loading and failure:**
  - A failure keeps all choices in the controls and shows the message. `Apply` can be used and sends the same again.
  - A control that is changed while a change is loading keeps its value when the change arrives, and when it fails.
  - Closed while loading and opened again: the panel shows the change that is loading, and "←" does not ask.
- [x] **Step 7: Failing tests of `ConfirmDialog`:** it is a modal `<dialog>` with the question as its name; the focus is on "Cancel"; each button calls only its own function, once; the `cancel` event of Escape calls `onCancel`, and neither `cancel` nor `close` reaches a parent (as in `PropertiesDialog.tsx`). **Implement** with the classes of `PropertiesDialog.tsx`. After "Cancel", the browser gives the focus back.
- [x] **Step 8: Failing tests of the panel, questions:**
  - "Reset" on a layer at the start values: no question. With a display on the map, or while loading: the question of the design. "Cancel": nothing changes. "Reset": Automatic, without a click on "Apply".
  - "Reset" after choices that were never applied: no question, and the controls go back.
  - "←" and Escape without a change: no question. With a change, and with only a typed text, also a wrong one: the question. "Cancel": the panel, the choices and the typed text stay. "Discard": `onClose`, and nothing is sent.
  - The `keydown` event of Escape that opens the question has `defaultPrevented`, so that the viewer stays open. While the question is open, the panel does not listen for Escape: the window takes it, and no second question comes. A hidden panel does not ask.
- [x] **Step 9: Implement.** Remove the code for the old rule: `kept`, the merge of the light after a failure, "Enter sends again", and the listeners for the `change` event of the browser in `Slider` and `ColourInput`, which become controlled inputs. "Band rendering" is a `section` with a heading. The two buttons are in a block with `sticky bottom-0` and the background of the sidebar. "Apply" has the look of the upload button in `UploadForm.tsx` (`bg-accent`, `text-on-accent`) while it can be used.
- [x] **Step 10: Run all web checks. Commit:** `feat: apply the display settings with one button`

### Task 3 (GEO-47): Adjust the opacity and the colours of a layer

> **Ticket (Story).** As a user, I want to adjust the opacity, brightness, contrast, gamma and saturation of a layer, so that I can see details and the layers below.
> **Acceptance criteria**
> - The section "Layer rendering" has five sliders with the limits, steps and start values of the design. It works with every type, also Automatic, and with the keyboard.
> - "Apply" puts the changes of both sections on the map together. A change of only this section sends no request.
> - If the display of the bands fails, the old slider values stay on the map too.
> - The colours of the legend have the same filter as the map, and no opacity.
> - "Reset", "←", Escape and "Apply" count these sliders as the other settings.
> - A layer that is removed and added again has the start values.

**Files:** create `web/src/image/sidebar/RenderingControls.tsx`. Modify `display.ts`, `layers.ts`, `DisplayPanel.tsx`, `Legend.tsx`, and their tests, and `ImageView.test.tsx`.

**Interfaces:**
- Consumes: `Rendering`, `firstRendering`, `LIMITS`, `filterStyle`, `sameRendering` (task 1); `Change`, `applyDisplay`, `resetDisplay`, `Slider` (task 2).
- Produces:

```ts
// new in Change
rendering: Rendering

// sidebar/RenderingControls.tsx
interface Props { rendering: Rendering; onRendering(rendering: Rendering): void }
```

- [x] **Step 1: Failing tests of `layers.ts`:**
  - A change with the same draft as the map and another rendering: the layer has it at once, and no request is sent.
  - A change of both: the rendering of the layer stays old until `/display` answers. Then both are new in the same update.
  - A failure: both stay old.
  - A change of only the rendering while bands are loading: the new change has both, and it replaces the request.
  - `resetDisplay` and a layer that is added again give `firstRendering`.
- [x] **Step 2: Implement, run:** PASS. Compare the draft with `sameDraft`, but only when nothing is loading.
- [x] **Step 3: Failing tests of the panel:**
  - The heading "Layer rendering" and the five sliders, with `min`, `max` and `step` of the design. The texts at the start are `100%`, `0`, `0`, `1.0`, `0`.
  - Moving a slider changes its number and not the map. "Apply" gives the change with the five values.
  - The sliders are there with "Automatic".
  - Only a slider was applied: "Reset" asks. Only a slider was moved: "←" asks.
- [x] **Step 4: Implement, run:** PASS.
- [x] **Step 5: Failing tests of the legend:** with contrast 20, the strip, the swatches of classes and codes and the one-value swatch have the `filter` of `filterStyle`. The text has none. With opacity 40 only, nothing has a filter or an opacity.
- [x] **Step 6: Implement, run:** PASS.
- [x] **Step 7: Failing tests of `ImageView`:** after "Apply" with opacity 40 and contrast 20, the map gets `opacity: 0.4` and the filter, and the page has a `<filter>` with this id. Two layers with the same values, one removed: the filter is still there.
- [x] **Step 8: Implement what is missing. Run all web checks. Commit:** `feat: adjust the opacity and the colours of a layer`

### Task 4 (GEO-48): Check the layer rendering and update the documents

> **Ticket (Task).** Look at the finished work in the built app, then describe it.
> **Acceptance criteria**
> - Each slider was checked in the browser with a colour image and with a colour ramp, and with two layers, a NoData file, 375 pixels and the keyboard.
> - `REQUIREMENTS.md`, `README.md` and the design of GEO-32 agree with the new behaviour.
> - The last review has no open Critical or Important finding, or the owner accepted it.

- [ ] **Step 1: Documents.**
  - `REQUIREMENTS.md`: the new decisions with the date; "Method" of 29 December points to them; opacity and gamma move from "Not included" to the built part; story 9 has "Apply", "Reset", the questions and the sliders; the known limits of the design.
  - `README.md`: the text about "Display".
  - The design of GEO-32: a note at the decisions "Method" and "Not included", and at "When it is applied" and "Reset", that GEO-44 replaces them.
  - The design of GEO-44: status "Built", and the ticked criteria.
- [ ] **Step 2: Commit:** `docs: describe the layer rendering`
- [ ] **Step 3: Browser check,** by the session that leads the work: port 8099, a temporary `DATA_DIR`, open or synthetic data. Also: known pixels of the map against the formula, both questions with both buttons, Escape with the question, and the legend next to the map.
- [ ] **Step 4: Last review, fixes and summary,** as in the skill, part 4.
