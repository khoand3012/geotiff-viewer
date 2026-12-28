# Map tiles: final review of part 1

Done by the main session on 28 December 2026, after the reviews of the five tasks. I read all the new code, and I ran my own tests in a separate copy of the branch.

**Result:** part 1 does what [the design](../superpowers/specs/2026-12-28-map-tiles-design.md) says. No critical or important problem is open.

## What I checked myself

A 6000 x 6000 pixel image with a green block, at every zoom from the farthest one to the original level (`level-0.vrt`):

| Image | Largest error of the block's position |
| --- | --- |
| UTM zone 33N | 0.08 tile pixels |
| Rotated by 30 degrees, in colour | 0.08 tile pixels |
| Placed by four control points | 0.08 tile pixels |

These tests used `base.vrt`, `level-1.vrt` and `level-0.vrt`. The closest zooms are checked by the tests of task 3.

- A running tile command that is cancelled stops about 5 ms later.
- `go test ./...`, `go vet ./...` and `gofmt` are clean on the last code commit, 4fcf997.

## Problems found and fixed during the work

| Task | Problem | Fix |
| --- | --- | --- |
| 1 | Images with very large pixels got a negative zoom. The rule in the plan was wrong | The zoom is at least 0 |
| 1 | The answer named the wrong CRS when control points place the image | It names the CRS of the control points |
| 2 | An image with its centre exactly on the 180° line was not found. The rule in the plan was wrong | The distance is measured the short way around the world |
| 2 | World images with longitudes from 0° to 360° that reach the poles were placed wrongly. The rule in the plan was wrong | New limits, chosen from measurements of 19 images. These images are now refused, with a reason |

After my review, the task 3 implementer added a test that draws a tile from a middle level (commit 4fcf997). I corrected five small sentences in the documents.

## Small points that stay open

- The first preparation of an image does not count in the limit of 8 commands. The design says this. It took 0.78 seconds for the 334 MB image, and it happens once for each image.
- Fixed after this review: a full disk is no longer saved as the answer `not_convertible`. An image that got this answer by mistake before the fix keeps it. To try again, remove the `map` folder of the image.
- On Linux, only the user of the server can read the `map` folders. This does not matter on Windows.
- Not tested automatically: a time limit during the preparation, a cancelled tile command, and tiles exactly at the edges of the image through the web address. I checked the cancelled command by hand. The edge rule has its own test.

## Not checked

- The tiles on a real map in a browser. That comes with part 2.
- The images in the real `data` folder. The first map request writes a `map` folder there.
