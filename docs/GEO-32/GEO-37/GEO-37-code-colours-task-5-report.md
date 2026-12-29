# GEO-37: Give each code its own colour (task 5)

The sections below were written together after the work, not one after each step.

## Steps 1 and 2: domain

- Red: `codes_test.go` did not compile (`undefined: domain.CodeColor`, `domain.DisplayCodes`).
- Green: `ok geotiff-viewer/internal/domain`.
- New: `DisplayCodes`, `CodeColor`, `Display.Colors`, `codesLookup`, legend kind `codes`, `MostCodes` (moved from `raster`).
- "Other" is `#cccccc`. No start colour of the page is equal to it.
- `Check` needs rising codes. The API sorts them first, so the order in a request does not matter.
- Leftovers of task 4: `TestRampStops` compares all stops of the six ramps. `QuantileLimits` gives the largest value below the highest when no limit is left (two new cases).

## Steps 3 and 4: GDAL

- Red: a code tile had colours of no code (`[203 101 0]`, `[204 204 204]`), and lossy WebP changed `[27 158 119]` to `[26 158 118]`.
- Green: `NoOverviews` for codes, and lossless `near` tiles.
- Checked that the test needs `NoOverviews`: without it, `level-1.vrt` and `base.vrt` failed again.
- Also tested: negative codes, a code not in the list, NoData, internal mask, alpha band.
- `commands.golden`: 97 lines added, none removed or changed.

## Address (API)

- Red: `/display` and tiles with `color` answered 400.
- Green: `color=code:rrggbb`, wrong values answer 400.
- 256 codes of 7 digits each, through `httptest.NewServer`: `/display` and a tile answer 200. The key of the folder is a hash, so the length does not matter there.

## Steps 5 and 6: page

- Red: 16 failed tests, and `display.test.ts` did not load.
- Start colours: Dark2, then the same 8 colours 1/2, 1/4, 3/4, 1/8 ... of the way to 80% white. A test checks 256 different colours.
- The reason is in the option itself, `Codes (More than 256 different values)`, so that no control moves when the numbers arrive.
- The numbers have their own request and signal. A new display does not cancel them.
- The colour input is not controlled and uses the native `change` event.
- "Reset" clears the chosen colours. The choice "Automatic" of the type keeps them.
- The page does not know which band is an alpha band. From Automatic or Colour, Codes uses band 1.
- Leftovers of task 4: class limits are rounded down in the legend. The disabled middle field of a fixed range shows the middle of min and max.

### Changed present tests

The brief says that the panel asks for the numbers when it opens. Two assertions of `DisplayPanel.test.tsx` count all requests, so their expected lists changed:

- "starts with automatic, without a request" expected `[]`, now exactly `['/api/images/abc/bands/1']`. Its name is now "... without a request for a display".
- "shows the numbers of the band, and then the display on the map" expected `['.../bands/3']`, now `['.../bands/1', '.../bands/3']`.

Also: the test wrapper passes `onNumbers`, and the two fake `Layers` in `LayersTab.test.tsx` and `Sidebar.test.tsx` have `requestNumbers`.

## Checks

Run once at the end, both parts at the same time.

```
CGO_ENABLED=0 go test ./...   all packages ok (raster 117.7s, api 36.6s), test exit 0
go vet ./...                  vet exit 0
gofmt -l cmd internal         nothing
npm test                      Test Files 1 failed | 22 passed (23), Tests 546 passed (546), exit 1
npm run lint                  exit 0
npm run build                 built, exit 0
```

**Open:** the suite `ramps.test.ts` does not load: `Error: Denied ID E:/geotiff-viewer/internal/domain/ramps.go?raw`. It runs no test here.

- It imports a file outside `web/`, and Vite's allow list is only `E:/geotiff-viewer/web` (printed with `resolveConfig`).
- This task changes neither the test nor `vite.config.ts`. I did not run it at the base commit. The report of task 4 has 23 passed files, and I do not know why it passed then.
- Its comparison, run by hand with `node` and the same pattern: 6 ramps in `ramps.go`, 6 in `ramps.ts`, equal.

## Known limits

- Codes above about 8 million can get the wrong colour (named in the brief, not tested here).
- A file whose first band is alpha: from Automatic, Codes offers that band.
- After a failed change of a colour, the panel shows the colour of the map. A later change of type sends the failed colour again.
- A failed request for the numbers is asked again only when the panel opens again or the band changes.

## Not checked

- No browser check: no server was started. The native colour picker was only tested with the events in jsdom.
- A real `http.Server` of `cmd/server` with the long address (the test uses `httptest`; both have the default header limit).
