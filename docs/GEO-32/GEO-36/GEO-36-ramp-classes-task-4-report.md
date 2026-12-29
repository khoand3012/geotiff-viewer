# GEO-36, task 4: report

Ticket: **GEO-36**, "Show one band with a colour ramp or classes". Base: `cfd0d6d`.

## Steps 1 and 2: `domain`

- Red: `go test ./internal/domain` did not build (`undefined: domain.DisplayRamp`, `EqualLimits`, `QuantileLimits`). Then: `ok geotiff-viewer/internal/domain`.
- New `ramps.go`: the six ramps, `EqualLimits`, `QuantileLimits`, `ClassRequest` (3 to 9, `equal` or `quantile`), and `Display.InClasses`, which gives a display its limits. So `service` only reads the values.
- `Display` got `Ramp`, `Reverse` and `Limits`. The text form is `type, band, min, max, ramp, reverse=1, limits=a,b,c`. Grey and colour refuse the three new settings.
- `LegendEntry` got `Highest`. The API writes `value: null` for it.
- A quantile limit with no value above it is left out, so that there is no empty highest class. With fewer than 2 classes, `min` and `max` of the address become the one value (the largest value in the range), so the band has the middle colour. For a range without any value it is `min`.

## Steps 3 and 4: GDAL

- Red: `testRenderer.BandValues undefined`. Then: `go test ./internal/raster -run 'Display|BandValues'` `ok 19.4s`.
- The class limits are exact in lossless WebP, from `level-0.vrt` and from `base.vrt`, also for the limit 0 (the next number is the smallest that there is). All opaque pixels of those tiles have only class colours.
- `BandValues` reads the small version with `smallBand`, as the band numbers do.
- `Lossless` is only in `WarpOptions`. The brief also names `translate.go`, but no command of this task needs it there.
- `commands.golden`: 95 lines added, 0 removed or changed (a display of classes).
- Leftover: new test `TestDisplayTransparentLevel` (5000 pixels wide, `level-1.vrt`: internal mask, alpha band, NoData). It passed from the start: it only adds coverage.

## Steps 5 and 6: service and API

- Red: `s.Classes undefined`, and the API test did not build (`Value float64` cannot be null). Then: `ok` for `service` and `api`.
- `Service.Classes` calculates the limits before `Display`. Quantiles use one of the 8 places; equal intervals read nothing. `Display` keeps its form, so no existing test changed.
- `takeClasses` takes `classes` and `mode` out of the query of `/display`. A tile with them gives 400, as an unknown parameter.
- The values for quantiles are not saved: each request with `mode=quantile` reads the small version again.

## Steps 7 and 8: web

- Red: `Test Files 5 failed | 4 passed (9)`, `Tests 19 failed | 174 passed (193)`. Then: `Tests 200 passed (200)` in `src/image/sidebar`.
- New `ramps.ts` (a copy of the colours, compared with `ramps.go` by `ramps.test.ts`) and `Legend.tsx`.
- Controls: "Steps" (Smooth, 3 to 9 classes), "Method" (only with classes), "Middle" (only for RdBu and BrBG), "Reverse", and a strip below the list of ramps.
- The middle field is disabled with the range "Fixed", because the typed numbers are used as they are.
- A band with one value is not made symmetric around the middle value, so it keeps the middle colour.
- The legend rounds each class limit, from quantiles and from equal intervals: the page cannot tell them apart. The address is not changed.
- **One existing assertion changed**, because the leftover asks for the other behaviour: `rangeOf` of 3.2 to 65535 expected `[0, 65540]`, and now expects `[3, 65535]`.
- Leftover: new test in `layers.test.tsx` for two layers with running requests. It passed from the start.

## All checks

Go and web ran at the same time, once, with `CGO_ENABLED=0` for Go.

```
go test ./...   ok: api 36.1s, config, domain, gdal 22.1s, gdaltest, raster 114.6s, service, store; exit 0
go vet ./...    exit 0
gofmt -l        (nothing)
npm test        Test Files 23 passed (23), Tests 523 passed (523)
npm run lint    exit 0
npm run build   exit 0
```

The known rename failure of `PrepareMap` did not happen.

## Not checked

- Nothing in a browser: the look of the controls, the strip and the legend, and the map itself. The build wrote the new pages to `web/dist`.
- No large file for the time of a quantile request.

## Known limits

- Quantiles on a band where almost all values are the largest one (for example a 0/1 mask with 90% ones) give one class. The whole band then has the middle colour, and the legend shows the largest value only. This is what the rule for fewer than 2 classes gives.
- Two class limits closer than a thousandth of the range can look equal in the legend (steps of whole numbers or smaller).
