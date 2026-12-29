# Task 6 report: the list page with upload and delete

## Step 1: Create the project

What I did:
- Ran `npm create vite@latest web --yes -- --template react-ts --no-interactive` (create-vite 9.4.2), then `npm install` in `web/`.
- Ran `npm install -D vitest jsdom @testing-library/react @testing-library/user-event @testing-library/jest-dom`.
- Removed the demo content: `src/App.css`, `src/index.css`, `src/assets/`, `public/` (the Vite icons) and the template `README.md`.
- Changed `vite.config.ts` (proxy `/api` to `http://127.0.0.1:8080`, test environment `jsdom`), `package.json` (script `"test": "vitest run"`), `index.html` (title "GeoTIFF Viewer", no icon link) and `src/main.tsx`. Added an empty `src/App.tsx` and `src/styles.css`.

Command and output:

```
npm install              -> added 29 packages, 0 vulnerabilities
npm install -D ...       -> added 73 packages, 0 vulnerabilities
npm ls --depth=0         -> react 19.3.1, vite 8.4.6, typescript 7.1.2, vitest 5.1.2, jsdom 31.3.0,
                            @testing-library/react 16.3.3, user-event 14.6.15, jest-dom 8.0.0, oxlint 1.99.0
npm run build            -> dist/index.html 0.32 kB, built in 114ms
```

Inconsistencies or choices:
- The `--yes` and `--no-interactive` options are added so that the command does not ask questions.
- `@testing-library/dom` 10.4.2 is installed by npm because it is a required peer of the testing packages. It is not listed in `package.json`.
- The template now uses `oxlint` for lint. I kept it.

## Step 2: Write the failing tests

What I did: wrote `web/src/ListPage.test.tsx`. Each test replaces `fetch` (and `confirm` for delete) with a fake. It covers every case in the brief.

Command and output: the tests are run in Step 3.

Choices:
- `userEvent.setup({ applyAccept: false })`, so that a test can choose `photo.png`.
- Extra cases: "1 band", server order, a file of exactly the limit, an upload that finishes before the list arrives, an error answer without a message, and two tests for `getImage` (new code that Task 7 uses).

## Step 3: Run the tests and see them fail

Command: `npm test` in `web/`.

```
FAIL  src/ListPage.test.tsx
Error: Failed to resolve import "./api.ts" from "src/ListPage.test.tsx". Does the file exist?
Test Files  1 failed (1)
     Tests  no tests
```

This failure is expected: the page and the API module do not exist yet.

Inconsistencies or choices: the brief expects "`ListPage` cannot be found". The run names `./api.ts` first, because the test imports it first (for `MAX_FILE_BYTES` and `getImage`) and it does not exist either. Vite stops at the first missing file. I did not change anything to force the other message.

## Step 4: Implement the page

What I did:
- `web/src/api.ts`: `ImageRecord`, `MAX_FILE_BYTES`, `ApiError`, `listImages`, `getImage`, `uploadImage`, `deleteImage`. All addresses are relative.
- `web/src/UploadForm.tsx`: the form and the checks before sending.
- `web/src/ListPage.tsx`: the list, the cards and Delete.
- `web/src/App.tsx`: shows `ListPage` for `/`.
- `web/src/styles.css`: plain CSS, light grey `#e5e5e5` behind thumbnails, `object-fit: contain`, visible focus outline.

Command and output (`npm test`):

```
first run:   1 failed | 25 passed (26)
             "waits, sends once, and puts the new image first":
             expected FileList { length: 1 } to have a length of +0
second run:  26 passed (26)
```

The one failure: I first emptied the file input with `form.reset()`. The test tool (`user-event`) puts its own `files` list on the input, and `form.reset()` does not clear that list. Setting `input.value = ''` clears it, and does the same in a browser. I changed the code, not the test.

Choices:
- The file checks run when the user clicks Upload. Choosing another file removes the message.
- The file input is disabled during an upload, so a new choice cannot be lost when the input is emptied.
- An error answer without a message (for example from a proxy) shows the "did not finish" text.
- If an upload finishes before the list arrives, the new image stays first.
- `role="alert"` is on the error messages. The empty-list text is normal page text.
- `App` shows nothing for other addresses. Task 7 adds the image page.
- Width and height are shown without a thousands separator.

## Step 5: Run the tests and the build

Commands in `web/`:

```
npm test        -> Test Files 1 passed (1), Tests 26 passed (26)
npm run build   -> dist/index.html 0.39 kB, assets/index-DCLQEL25.css 1.12 kB,
                   assets/index-BxgIeOKB.js 221.31 kB, built in 86ms
npm run lint    -> exit code 0, no messages
```

`web/dist/index.html` exists. The check with the real server is below.

Inconsistencies or choices: None.

### Check with the real server

Started `go run ./cmd/server -addr 127.0.0.1:8097 -data <temporary folder outside the repository>`, then used `curl`.

```
server output    -> GeoTIFF viewer: http://127.0.0.1:8097
POST /api/images (testdata/scene_c_utm.tif) -> 201, width 400, height 400, band_count 3
GET /            -> 200, the built index.html with the title "GeoTIFF Viewer"
/assets/index-BxgIeOKB.js   -> 200 text/javascript; charset=utf-8, 221311 bytes
/assets/index-DCLQEL25.css  -> 200 text/css; charset=utf-8, 1121 bytes
GET /api/images  -> the uploaded image
```

In the real output, Git Bash rewrote the start of each asset line in the `curl -w` text to `C:/Program Files/Git/assets/...`. The requested addresses and the status codes were correct.

I stopped the server that I started, by process id (27468, `server.exe`). After that, nothing listened on port 8097.

Choice: port 8097 instead of the default 8080, so that the check cannot meet another server.

## Step 6: Commit

Commit message `feat: add list page with upload`, with the co-author line. Files: `web/` (without `node_modules` and `dist`, which Git ignores) and this report.

Inconsistencies or choices: None.

## Self-review

- Every case in Step 2 of the brief has a test, and all pass.
- The interface in `api.ts` matches the brief.
- Only the named npm packages were added to the template.
- All addresses are relative. No browser function that needs HTTPS or localhost is used.
- The file name is shown as text by React, not as HTML.
- No Go files changed.

## Open points

1. The look was not checked in a browser, at 375 px or at 1280 px. The reviewer does this.
2. Every card has a button named "Delete". A screen reader user must read the card to know which image it belongs to.

