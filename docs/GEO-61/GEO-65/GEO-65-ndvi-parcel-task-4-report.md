# GEO-65: Score the NDVI of a parcel in a new tab (task 4)

Ticket: GEO-65. Branch `ndvi-parcel`, base 6d5673c. Only `web/` and documents changed. No new package.

The findings of the review of GEO-64 were fixed first, in commit cf19e83. They are in the task 3 report.

## Steps 1 and 2: `parcels.ts`

`getNdviBands` and `getNdvi` are in `shared/api.ts`. `parcels.test.ts` has a fake server.

- Red: the import of `./parcels.ts` failed, so no test ran.
- After the code: `1 failed | 24 passed (25)`. A real fault: a new result closed the others by copying all of them, also pending ones. A pending object is the key of its request, so that request started again. Only open results get a new object now.
- `npx vitest run parcels`: `25 passed (25)`.

How it works: a pure function adds what is missing to the state during the render (bands to get, the chosen image, `loading` or `outside` results). One effect starts a request for each pending object and aborts the requests whose object is gone. An answer replaces only its own object, so an old one cannot replace a newer one.

## Steps 3 and 4: `NdviTab.tsx`

- Red: the import of `./NdviTab.tsx` failed, so no test ran.
- After the code: `30 passed (30)` at once.

## Steps 5 and 6: tests of `Sidebar` and `ImageView`

`npx vitest run Sidebar ImageView` before the code: `18 failed | 480 passed (498)`. There was no third tab.

Existing tests that changed, only for "two tabs" and the new prop:

- `Sidebar.test.tsx`, "changes with the arrow keys, and the focus follows": the steps go around three tabs.
- `Sidebar.test.tsx`: the helper `tab` also takes `'NDVI'`, and both test renders pass the new required prop `ndvi`.

No other existing assertion changed.

## Step 7: code and checks

`Sidebar.tsx` has the third tab. `ImageView.tsx` holds the parcels and the drawing and connects them to the map. `npx vitest run Sidebar ImageView`: `498 passed (498)`.

**Width of the tabs.** jsdom has no layout, so I measured the tab bar with the built CSS in headless Edge (static copy of the markup, not the app). With `px-5`, the three tabs needed 264 px of 260 px with coarse pointer sizes. With `px-4`, they fit with both sizes. I changed the padding of the tabs.

Last run in `web/`:

- `npm test`: `Test Files 27 passed (27)`, `Tests 801 passed (801)`.
- `npm run lint`: no message.
- `npm run build`: `built`, no error.

## Choices for gaps of the design

- While a layer can still be measured (position or bands are loading), "Draw a parcel" says `Loading…`. The start image waits for the layers above it.
- Order of the reasons for "Draw a parcel": no image, map not ready, bands not chosen.
- "The next one is chosen" after a removal: the next layer from the old place that can be measured, else one from the top.
- "Use these bands" shows whenever the fields differ from the bands in use. So a change of named bands also needs the click. The old results stay until then.
- The same band as red and near infrared can be chosen. The server answers `This band cannot be used for NDVI.`
- A new result with numbers opens and closes all others. A closed one shows its name, average and class. The warning below 80% also shows on a closed one.
- A status below 500 with a text of the server shows that text without "Try again" (also 404). All other failures have "Try again".
- A removed layer loses its unfinished results. A failed result stays, without "Try again". Remembered bands stay.
- Labels and tooltips: `Image`, `Red`, `Near infrared`, `Zoom to the parcel`, `Remove the parcel`. Bands are written as `3 (red)`, as in the panel "Display". The class shares are a list of texts, without a bar.
- If the image in the list is changed during a drawing to one without bands in use, the new parcel has no result until "Use these bands".

## Not checked

- The app in a real browser and on a touch screen: the look of the tab, drawing, Escape with a real `<dialog>`, the narrow window, and real answers of the server. This is task 5 (GEO-66).
- The Go code: not changed by this task.

## Fixes after review

1. **Old bands.** While the fields differ from the bands in use, "Draw a parcel" says `Choose the bands first.` During a drawing, Image, Red, Near infrared and "Use these bands" cannot be changed. The second case was real too: after a change of the fields, another image and back, a parcel without a result there was calculated with the old bands. It now waits for "Use these bands". For the same reason, "Try again" is hidden while the fields of that image differ.
2. The image list has an empty hidden option, so no layer is shown as chosen while none is.
3. "Draw a parcel" shows the reason of the chosen layer when it cannot be measured now (added again, position loading or failed).
4. `parcelZoom` is cleared when the map goes. A press on "Zoom to parcel" without a map is not kept either.
5. Tests:
   - "keeps the list when a select changes without a parcel" is replaced by the test for finding 1.
   - "asks once in StrictMode" stays. It cannot fail without `requests.clear()`: StrictMode ends the effects only at the start, when nothing runs yet. A new test hides and shows the hook with `Activity`. With the line removed it failed: `expected [...] to have a length of 2 but got 1`.
   - `ImageView.test.tsx` checks the sidebar in a narrow window after another tab, a dropped file, a lost map and a removed layer. No code change was needed for these.
6. **A choice to add:** `The NDVI could not be calculated. Please try again.` is used for every 500, also one with its own text, and for a network error. "Newest is open" follows the order of the answers.

`Sidebar.test.tsx` got one line in its test data (`bandsOf`), no new or changed assertion.

Red run: `9 failed | 136 passed (145)`. One of the nine was a fault of my test (no role and name for a button in the collapsed sidebar), now found by its label.

Last run in `web/`: `npm test` `813 passed (813)`, `npm run lint` no message, `npm run build` `built`.

Not checked: a real browser. Docker was not used.
