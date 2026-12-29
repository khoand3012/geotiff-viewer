# GEO-39, task 7: report on the documents

Ticket: **GEO-39**, "Check the display settings and update the documents". Base: `6b5b275`. This report covers steps 1 and 2 only.

## Step 1: documents

Checked against the code, not only the design.

- `REQUIREMENTS.md`: decisions of 29 December with known limits, scope, story 9, the display rules in section 5, `gdaldem` and the GDAL commands, the API with its errors, and one paragraph in section 9. "Choose which bands to show" is out of phase 2.
- `README.md`: five GDAL tools, "Display" in the features and the layers, a new section "Colours" with the sources, and three lines of "Known limits".
- Research GEO-31, section 4: `color-relief` is no longer recommended.
- Design: status "Built", the differences of the task, how the band numbers are read, known limits. `-et 0` was already in the first hillshade command.

Choices:

- The criteria of story 9 are not ticked. They wait for the browser check (step 3). Section 10 still says that all criteria of section 4 pass.
- Section 9 has no expected result for the test files with a display type: no test proves one. It names only what the tests with small files show.
- The design also had `statistics in Info` and `writeVRTs`. The code has `gdal.Statistics` and `writeLevels`.
- `/display` does not answer 422. Only `/bands/{band}` does.

## Step 2: commit

Only documents changed, so no tests were run. I read the diff and checked that the relative links and their anchors exist.

Not checked: the pages of the licences and sources online, and anything in a browser or with a server.

## Fixes after the last review

Ticket: **GEO-39**. Base: `88dc263`. One round.

### Code

1. **Page scrollbar with many codes:** `relative` on the list of codes, on the list of codes in the legend and on the legend's wrapper. The scrolling tab panel did not get it: the only absolute texts in it (`sr-only`) are inside these three elements. jsdom has no layout, so the tests check only the classes. **Not checked in a browser.**
2. **One lock for each band** (`bands/{id}/{band}`). Temporary names do not clash: `band-*`, `stats-*` and `new-*` are made with `os.MkdirTemp` or `os.CreateTemp`. The old service tests now name the new lock.
3. **Saved numbers wait for nothing:** new `SavedBandNumbers(dir, band)` on the renderer, a small addition to the service's `Renderer` interface. The service reads it before the lock, and again after the lock, so that a waiting request takes no place.
4. **Light after a failure:** only the typed exaggeration stays over the light of the map. When the map shows no hillshade, there is no light of the map, and the controls stay as before.
5. **Number of a slider:** a new `value` also ends the move.
6. **Orientation of `picture.tif`:** new test, top 100 and bottom 900. The code was already right. With the two values swapped on purpose, the test failed: `row 100 of picture.tif = 900, want 100`.
7. `PrepareDisplay` has no `domain.Placement` parameter any more. The comment of `Ranges` also names hillshade.

Each new test of points 1 to 5 failed before its fix: 4 web tests, and the service tests of two bands, of saved numbers and of the new lock name.

### Documents

- GDAL 3.11 or newer in README.md and REQUIREMENTS.md (8). The version limit was not tested: only 3.13.4.
- Three known limits in the design and REQUIREMENTS.md (9). They come from the review: I did not reproduce them.
- The measured times in the design (10). They come from the review: I did not measure them.
- Plan, task 4, step 9 ticked (12).
- **Not done: the line in `.claude/skills/build-plan/SKILL.md` (11).** It changes the instructions of the agents, which an agent does not do on the request of another agent. The line is in the message to the leading session.

### Checks, on the files of the two commits

- `go test ./...`: exit 0. `go vet ./...`: exit 0. `gofmt -l cmd internal`: empty. All with `CGO_ENABLED=0`.
- `npm test`: exit 0, 22 files, 569 tests passed. `npm run lint`: exit 0. `npm run build`: exit 0.
- `commands.golden` did not change.
- Not checked: anything in a browser or with a running server.
