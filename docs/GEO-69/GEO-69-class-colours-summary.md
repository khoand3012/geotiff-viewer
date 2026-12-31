# Choose the colours of the land classes: summary

Branch `class-colours`, from `parcel-colours`, 31 December 2026. Ticket GEO-73. [Design](GEO-69-class-colours-design.md), [report](GEO-73/GEO-73-class-colours-task-1-report.md).

## What was built

- A click on a class in the NDVI tab opens a popup with a colour wheel, a slider for the brightness and a field for the code. The class gets this colour in the list and on the map, in all parcels and images.
- "Reset colours" brings back the four standard colours. The browser keeps the chosen ones.
- The server did not change. The browser replaces the colour table of the picture, so nothing is calculated again and no request is sent.
- One new library, `@uiw/react-color-wheel` 2.10.9, with its two helper packages of the same version and `@babel/runtime`, all with fixed versions.

## Checks

| Check | Result |
| --- | --- |
| Web tests, lint, build | 917 tests pass, no message, builds |
| Go tests | Not run again: no file of the server changed |
| Browser, on a test server | The wheel and the code change the square and the map, without a request; a drag of 125 steps without an empty frame, the longest frame 66 ms; another image, where the old picture goes away while the new one loads; the colours are stored after a reload; Escape (also after a click on the wheel) and a second click close only the popup; "Reset colours"; a window of 480 pixels |
| Browser, after the fixes | A low window, two parcels and a scrolled list: the popup stays open and nothing moves; "Reset colours" with the focus on the switch |
| Reviews | The build and the fixes: no critical or important finding is open |

The review found one serious fault, which is fixed: with a scrolled list, the first change closed the popup, because "Reset colours" appeared above the list and moved it.

**Not checked:** a real touch screen, a screen reader, Firefox and Safari; a drag with many large parcels; the brightness slider in the browser (tests cover it).

## Decisions

| Decision | Cost if wrong |
| --- | --- |
| "Reset colours" is in the row of the switch, not below the opacity slider as first approved | Only the place of a button |
| The colours are stored 300 ms after the last change, and at once when the viewer closes or the page is left | After a crash of the browser, the last change can be lost |
| During a drawing, the first Escape closes the popup, and the second ends the drawing | One more key press |

## Open points

- The wheel itself does not work with the keyboard. The slider and the code do.
- The library has new releases almost every day. Its version changes only when we change it, so somebody must look at it from time to time.
