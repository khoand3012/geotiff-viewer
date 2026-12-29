# Layers sidebar: fixes after the last review of the branch

Branch `layers-sidebar`, from 6dc3d4b.

## Code

1. A `failed` layer asks for its position again when the image is clicked in the tab Images. It stays at its place. `not found` stays. The map zooms to it when the answer comes.
2. `positionNotes` in `shared/imageText.ts` is now the one place for the badge and notes. The header and "Properties" use it. The two note constants are gone.
3. New case: the clicked image removed and added in one act while its request runs.
4. Comment of `sendImageFile` corrected.
5. `TestDownload` has the case "file gone": 500, no `Content-Disposition`.

Tests first: 4 new web tests failed (the retry). Items 2, 3 and 5 test behaviour that already worked, so their tests passed at once. The Go case was checked to fail when the headers are set before the file is opened.

## Documents

Items 6 to 12 of the review. Also:

- README: the paragraph "The basemap needs an internet connection" moved with the privacy warning.
- Plan, Task 5: the line on a second `add` now names the `failed` layer.
- REQUIREMENTS, section 10: "The tech lead has seen a demo" stays open. Neither the browser check nor the server review can show it.
- The other boxes are ticked on the word of the coordinator (browser) and the last reviewer (server). I did not check them.

## Checks

- `npm test`: `Test Files 16 passed (16)`, `Tests 363 passed (363)`
- `npm run lint`: no findings. `npm run build`: built.
- `go test ./internal/api`: ok. `go vet ./...`: ok. `gofmt -l cmd internal`: nothing.

Not checked: the other Go packages (no change there), the browser.
