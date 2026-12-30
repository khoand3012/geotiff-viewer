# Apply button and layer rendering: summary

Branch `layer-rendering`, 30 December 2026. [Design](GEO-44-layer-rendering-design.md), [plan](GEO-44-layer-rendering-plan.md).

## What was built

- The display panel changes the map only with "Apply" and "Reset". "Reset" is below "Apply" and works at once.
- The panel has the sections "Band rendering", with the settings that were there, and "Layer rendering", with sliders for opacity, brightness, contrast, gamma and saturation.
- "Reset" asks first if the image is changed. "←" and Escape ask first if there is a change that is not applied. Both questions are in a window in the style of the viewer.
- Opacity is the opacity of OpenLayers. The other four sliders are a filter of the browser for each layer. They send no request and load no tile. The legend has the filter, without the opacity.
- Only the web part changed. No new package.

## Checks

| Check | Result |
| --- | --- |
| Web tests, lint, type check and build | 701 tests pass, no findings |
| Colours on the screen against the formula, in Edge, for a colour image and a colour ramp | At most 1 of 255 away for each slider alone, at most 2.5 for all five together |
| Start values | The same pixels as before |
| NoData hole and basemap | Not changed by the sliders |
| Speed with three layers over the vector basemap | 16.7 ms between two frames, with and without filters |
| Browser pane | One click on "Apply" with a number still in its field, both questions, Escape many times, two layers with equal values, keyboard, 375 pixels wide |
| Reviews | Each task, the whole branch, and the fixes: no critical or important finding is open |

The browser check found one important fault, which is fixed: pressing Escape several times closed the whole viewer.

**Not checked:**

- Firefox and Safari. The README names both as supported.
- A real screen reader and a touch screen.
- A short screen with several messages above the buttons at once: they could cover a control that has the focus.
- The Go checks were not run, because no Go file changed.

## Decisions

| Decision | Cost if wrong |
| --- | --- |
| Changed code colours and light that the shown type hides count as "not applied" | One question too many |
| A text that is no number goes back when its field is left, so a click on "←" may then not ask | A wrong text is lost |
| While a change is loading, "Apply" replaces it and sends a request, also for a slider only | One more request |
| A band or range that was just chosen stays when the type changes between Grey and Colour ramp | Small |
| "Apply" for the sliders only keeps the settings of the map, so a hidden "Method" or "Middle" goes back | A hidden choice is lost |
| When an answer arrives, one frame without the filter is possible in theory. None was seen in the browser pane, in 250 frames with 22 changes | One wrong frame |

## Open points

- Proposed ticket: check the layer rendering in Firefox and Safari.
- After a failure, a panel that is closed and opened again shows the map, and not the failed choices (chosen code colours and light are kept). The owner decides if they should be kept.
- Ramp choices that are not applied are lost when the type changes and changes back. The owner decides if they should be kept.
- "Delete" still uses the question window of the browser. It could use the new one.
- The other limits are in the [design](GEO-44-layer-rendering-design.md#known-limits).
