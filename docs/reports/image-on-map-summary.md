# Image on the world map, and settings in `.env`: summary

28 December 2026. Branch `image-on-map`, commits `2636f69` to `ceff8f7`, after `service-layer` (`74e04db`). Not merged and not pushed.

## What was built

| Part | Commits | Report |
| --- | --- | --- |
| Basemap setting | `a354dff` | [Task 1](image-on-map-task-1-report.md) |
| Map view | `676aa1f`, `a556441` | [Task 2](image-on-map-task-2-report.md) |
| Map or plain picture | `025d2be`, `3919d81` | [Task 3](image-on-map-task-3-report.md) |
| Browser check and documents | `ed203ed`, `ceff8f7` | [Task 4](image-on-map-task-4-report.md) |
| A basemap that does not answer no longer stops the image | `d9e9075`, `98f6c0b` | [Final fixes](image-on-map-final-fixes-report.md) |
| Settings in `.env`, and the credit in a new tab | `7c6b6a6`, `4937e12` | [Settings](env-settings-report.md) |
| Recommended basemap source, own `.env` reader | `071914d`, `3bbb66a` | [Basemap and reader](basemap-loader-report.md) |

## Checks

- On `ceff8f7`: `go vet`, all Go tests, 162 web tests, lint and build pass.
- Every part had an independent review. The reviews found two important problems: the basemap that does not answer, and `godotenv`, which changed values silently. Both are fixed and were reviewed again.
- The Sentinel-1 check with a file of the owner passed.

**Not checked:** zoom with two fingers, tiles from the browser cache after a reload, and the new tab of the OpenStreetMap link (the test browser blocks new tabs; the link has the right attributes).

## Decisions made during the work

| Decision | Why | Cost if wrong |
| --- | --- | --- |
| The branch starts from `service-layer`, without a merge | The merge question was open | None |
| All subagents on Sonnet, also the reviewers | The owner asked for Sonnet | A weaker last review |
| Reports are in `docs/reports/` and in git | Same as before | Files to delete |
| `api.New` gets a small `api.Config` | The basemap is a setting of the page, not a use case | One function |
| The Sentinel-1 check waited for the owner | It writes in `data/` | None |
| `showFullExtent` is on | A wide map must show the whole world | One line |
| After closing an image, tiles that are already loading may finish | No new tile starts | A few requests |
| A phone can also zoom out to the whole world | The design promises it | One line |
| The unstable map test was fixed at once | `npm test` must be reliable | None |
| A basemap tile fails after 10 seconds, and 64 tiles can load at once | A time limit alone still stops the image for 10 seconds | Two numbers |
| The points that the last reviewer did not judge stay as they are | Other checks cover them, or they are listed under "Not checked" | A gap that is visible here |
| The basemap uses `ImageTile` in place of the deprecated option | The owner asked, and OpenLayers recommends it | One function |
| An unknown name in `.env` stops the start | `BASEMAP_ULR=` would send locations to OpenStreetMap without a warning | One check |
| Our own `.env` reader in place of `godotenv` | Values stay exactly as written | About 60 lines to maintain |

## Known small points, not fixed

**Map**
- After "The map could not be loaded.", other images show the same message until the page is reloaded.
- After a change of the window size or a phone rotation, press "Fit" to see the whole image again.
- The map cannot be moved with the keyboard. The buttons work.
- An image tile that failed is tried again only when the image is opened again.
- The 10 seconds of a basemap tile start when the map asks for it. With a very slow server, tiles that still wait can fail.

**Settings**
- A wrong `WEB_DIR` starts the server, but the pages give 404.
- `DATA_DIR="a" # was "b"`: the comment becomes a part of the value, because the line also ends with a quote.
- A file with old Mac line ends (CR only) that starts with a comment counts as empty, so the defaults are used, also the online basemap.
- The message for an unknown name shows this name. In a rare case, it can be a part of a key that continues on a new line.
- `README.md` does not say that ` #` after a value stops the start, and `REQUIREMENTS.md` does not name the rule for unknown names. The messages of the server do.
- The development server (Vite) always uses `127.0.0.1`, also reads `.env.local`, and its port has no test.

**Tests**
- The default answer for `fetch` in two web tests accepts every address. One test has a repeated assertion.
- The web tests do not cover how a real browser decodes a picture, and that the stop signal is removed. The time limit was seen in the browser.
