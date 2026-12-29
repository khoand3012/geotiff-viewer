# Failure notice: summary

Branch `failure-notice`, 29 December 2026. [Design](../superpowers/specs/2026-12-29-failure-notice-design.md), [plan](../superpowers/plans/2026-12-29-failure-notice.md).

## What was built

- Every failed upload and "Save as" download shows a toast at the bottom right, on the list page and in the viewer. It stays until the user closes it, starts that download again or any new upload, or deletes the image.
- A running download still says "Saving…" after the viewer is closed and opened again, and cannot be started twice.
- No new package, no state library and no change to the server.

## Checks

| Check | Result |
| --- | --- |
| Web tests, lint, type check and build | 423 tests pass, no findings |
| `go vet` | Passes. The Go tests were not run, because no Go file changed |
| Browser | See the [report of task 5](failure-notice-task-5-report.md) |
| Reviews | Each task, and the whole branch at the end: no critical or important finding is open |

**Not checked:** the real "Save as" window (replaced by a fake), a real screen reader, a touch screen, and a real tile server.

## Decisions

| Decision | Cost if wrong |
| --- | --- |
| A toast for every failed upload and download, also when the message is on the page (owner) | The user can see the same failure twice |
| The toast has no time limit | The user must close it |
| The test for a viewer that cannot be shown uses a stand-in viewer, because without the viewer's code no download can start | One test |
| The last three findings, about sentences in documents, were corrected directly, without another review | A wrong sentence |

## Open point

A failed delete has no toast. Its message is at the top of the list page, or in the tab Images, and can be out of view on the list page.
