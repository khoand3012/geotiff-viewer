# GEO-48: report of task 4 (check and documents), steps 1 and 2

Branch `layer-rendering`, BASE `4a32832`. Steps 3 and 4 (browser check, last review) belong to the session that leads the work, and are not in this report.

## Small fixes before the documents (commit `62d92f5`)

From the review and the browser check of the leading session.

- `Legend.tsx`: the border of a swatch is on the outer element, the colour and the filter on an inner one. The size is the same.
- `Slider.tsx`: the focus frame is inside the input (`-outline-offset-2`), so it does not cover the label. This also changes the two sliders of the hillshade light.
- `layers.test.tsx`: the two tests of "no request" now use a grey display on the map.

Red run with the new tests, before the fixes: `Tests 5 failed | 695 passed (700)`. Four were the border and the focus frame. The fifth was the new message test, which was wrong: the request starts one tick after `applyDisplay`, so `fail()` hit an old request. Both new tests now wait for it.

Each of the two tests with its code removed for a moment (`npx vitest run layers.test`), then restored:

```
real code                         Tests 37 passed (37)
without "!layer.pending &&"       × replaces the loading change with the draft of the map, with a request
without the "no request" branch   × removes the message of a failure with a change that needs no request
                                  (and two other "no request" tests)
```

Web checks:

```
npx vitest run   Test Files 25 passed (25), Tests 700 passed (700)
npm run lint     exit 0
npm run build    exit 0; the CSS has both new classes
```

Changed test: "replaces the loading change with the draft of the map" used Automatic and passed also without its code. It is replaced by "... with a request". Its other case is now the test "... with the draft of the loading change", with the same assertions.

## Step 1: documents

- `REQUIREMENTS.md`: decisions of 30 December, a note at "Method" of 29 December, the scope, story 9, the sliders in section 5, one row in section 6, the known limits.
- `README.md`: the list at the top, the text about "Display", the known limits.
- Design of GEO-32: notes at "Method", "When it is applied", "Reset" and "Not included".
- Design of GEO-44: status "Built", the behaviour that was added while building (as the leading session listed it), the measured speed in place of "Not tested yet", 10 of 11 criteria ticked.

Ticked from the tests, the browser check of the leading session (as it reported it) and the speed and pixel check in the plan. I did not check the browser myself.

Open: "Transparent parts stay transparent". The tests draw nothing. Only the small test page of the design showed it, not the built app.

## Step 2

Commit `docs: describe the layer rendering`. No tests: only documents.

## Not checked

- No browser: the look of the swatch and of the focus frame.
- The Go checks: no Go file changed.
