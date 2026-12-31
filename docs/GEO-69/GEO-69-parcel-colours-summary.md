# Colour the land classes of a parcel: summary

Branch `parcel-colours`, 31 December 2026. [Design](GEO-69-parcel-colours-design.md), [plan](GEO-69-parcel-colours-plan.md).

## What was built

- The NDVI tab colours the four classes of each parcel on the map, for the image chosen in the "Image" list. One switch and one opacity slider (0 to 100%) are for all parcels. The class list has a square with the colour of each class.
- The answer of `POST /api/images/{id}/ndvi` has a new field `picture`: a PNG, its place on the map and the colours. It comes from the same calculation as the numbers. Nothing is saved.
- No new package, and no change of the database.

## Checks

| Check | Result |
| --- | --- |
| Go tests, `go vet`, format check, in Docker | All pass |
| Web tests, lint, build | 857 tests pass, no message, builds |
| Numbers, Luzon, against the [GEO-61 summary](../GEO-61/GEO-61-ndvi-parcel-summary.md) | The same. April: 106,204 pixels, 0.4499015881. November: 0.4950282607 |
| Browser, on a test server | The slider at 0, 30, 70 and 100%, also with the keyboard; the switch; no request from either; sharp pixels on the right lake and fields when zoomed in; another image; the empty part of Italy; raster and vector map; a layer with changed brightness and saturation; hidden layers; two parcels that overlap, then one removed; another tab; a window of 480 pixels |
| Largest parcel (4,000,000 pixels) | 1.2 to 1.6 s (before: 1.1 to 1.3 s), up to 336 MB of memory (before: 320 MB), 0.4 to 1.5 MB more in the answer |
| Reviews | Each task and the whole branch: no critical or important finding is open |

The checks and reviews found these faults, which are fixed:

- GDAL's own choice of the pixel grid failed for a parcel of one pixel and lost pixels. The app now calculates the grid ([report](GEO-70/GEO-70-parcel-colours-task-1-report.md)). The owner approved this change.
- The slider did not draw the map again. Only the browser check found it, because the test forced a drawing ([report](GEO-71/GEO-71-parcel-colours-task-2-report.md)).
- A large parcel far north lost about 3 of 10 columns.

**Not checked:**

- The note `This parcel cannot be coloured.` in the browser. Tests cover it.
- A picture with pixels that are not square (far north) in the browser.
- Time and memory of a full picture of 4096 x 4096 pixels. The largest that was measured has 2000 x 4096.
- A real touch screen, Firefox and Safari.
- The slider fix (`de3efe8`) and the limit for each side (`5a0de17`) had no review of their own. The review of the whole branch covered them. The corrections after that review are only comments and documents, and no agent reviewed them.

## Decisions

| Decision | Cost if wrong |
| --- | --- |
| Each side of the picture has its own limit of 4096 | Picture pixels that are not square, and a larger answer: 1.45 MB in place of 1.03 MB for the parcel at 70N |
| The colour squares stay when the switch is off | A key without colours on the map |
| Near the 180 degree line: numbers and a note, no colours (the owner decided) | Such parcels need a shift in the code |

## Open points

- **The owner decides:** water and dense plants are almost equally bright (0.153 and 0.159 on a scale from 0 to 1). In a grey print, or for the rare blue-yellow colour blindness, they look almost the same. A lighter blue would solve it.
- **The owner decides:** an outline over the whole world fails with "the outline crosses itself" on a Mercator image centred on 180 degrees. This was so before this work. Low priority.
