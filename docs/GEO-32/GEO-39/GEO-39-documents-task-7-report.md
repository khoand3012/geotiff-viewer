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
