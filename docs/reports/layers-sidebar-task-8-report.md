# Layers and sidebar, Task 8: documents (Steps 1 and 2)

## Step 1: `REQUIREMENTS.md`

- Section 2: new table for the layers. Two older decisions corrected.
- Section 3: layers, upload, download and delete in the viewer are in the scope.
- Section 4: stories 3, 5 and 6 corrected. New stories 7 and 8.
- Section 6: `@dnd-kit`, the GDAL commands for images without a real place, `map.json` version 2, `/file` and `/map`.
- Section 9: new places of the two files without a CRS.

Checked against the code (`place.go`, `info.go`, `api.go`, `tiles.go`, the web sidebar and `saveImage.ts`) and `gdalinfo` on the two files. No difference from the design that needs a change of the approach.

Choices, for the lead:

- New and changed boxes are unticked. This includes changed boxes that were ticked before (story 3: close, no CRS; story 6: the two files without a CRS).
- Two boxes of section 10 are unticked too ("All acceptance criteria", "Every file in section 9"): they are not true until the browser check. Tick them after it.
- "The other images" badges in story 6 are now two groups.

## Step 2: `README.md`

Features, the rule for images without a CRS, "Layers and sidebar", known limits, "Not included" and the folder `image/sidebar` in "Web folders".

## Not checked

No tests, lint or build: only documents changed. No server started, nothing checked in a browser (Steps 3 and 4 are the lead's).
