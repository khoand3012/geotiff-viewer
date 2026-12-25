# Task 7 report: the image page

## Step 1: Write the failing tests

What I did:
- Wrote `web/src/ImagePage.test.tsx` and `web/src/App.test.tsx`, in the style of `ListPage.test.tsx` (a fake `fetch`).
- They cover every case in the brief.

Command and output: the tests are run in Step 2.

Inconsistencies or choices:
- Extra cases from the task message: "Loading…", the load error (not 404), "unnamed" for an empty band name, "1 band", a name with markup.
- Extra `App` cases: `/images`, `/images/` and `/images/abc/more` show "Page not found".
- The `App` tests check the page by its text and its request. They do not replace `ImagePage` with a fake.

## Step 2: Run the tests and see them fail

Command: `npm test` in `web/`.

```
FAIL  src/ImagePage.test.tsx
Error: Failed to resolve import "./ImagePage.tsx" from "src/ImagePage.test.tsx". Does the file exist?

FAIL  src/App.test.tsx > App > shows the image page at /images/{id}
TestingLibraryElementError: Unable to find an element with the text: Loading….
FAIL  src/App.test.tsx > App > says "Page not found" at /other   (also /images, /images/, /images/abc/more)
TestingLibraryElementError: Unable to find an element with the text: Page not found.

Test Files  2 failed | 1 passed (3)
     Tests  5 failed | 27 passed (32)
```

This failure is expected: `ImagePage` does not exist, and `App` shows nothing for any address except `/`. The `App` test for `/` passes already.

Inconsistencies or choices: None.

## Step 3: Implement the page

What I did:
- `web/src/ImagePage.tsx` (new): loads the record; shows loading, "Image not found", the load error, or the file name, the details (a `dl` list), the band note and the preview. Sets the tab title to the file name.
- `web/src/App.tsx`: reads `window.location.pathname` for `/`, `/images/{id}` and "Page not found".
- `web/src/styles.css`: the page is `100dvh` high (`100vh` for old browsers) in a flex column. The picture area has `flex: 1` and `min-height: 0`, and a `#e5e5e5` background. The picture has `max-width: 100%`, `max-height: 100%` and `object-fit: contain`, so a small picture is not enlarged.
- `web/src/bandCount.ts` (new) and `web/src/ListPage.tsx`: the "1 band" / "N bands" wording is now in one place.

Command and output: the tests are run in Step 4.

Inconsistencies or choices:
- `bandCount.ts` and the change to `ListPage.tsx` are not in the brief's file list. The task message asks for shared wording.
- The image page uses the full window width (the list page stays at 75rem).
- "Image not found" and "Page not found" are `h1` headings.
- The pixel size numbers are shown as the server sends them, without rounding.
- No package was installed. All addresses are relative.

## Step 4: Run the tests and the build

Commands: `npm test`, `npm run build` and `npm run lint` in `web/`.

```
npm test       -> Test Files  3 passed (3)
                  Tests  45 passed (45)
npm run build  -> 21 modules transformed
                  dist/index.html 0.39 kB, index-B-s0DdZw.css 1.66 kB, index-C0qKyn_f.js 222.89 kB
                  built in 134ms
npm run lint   -> oxlint, no findings
```

Inconsistencies or choices: The build replaced the files in `web/dist`. A server that serves this folder now shows the new pages.

## Step 5: Commit

What I did: committed the files of this task and this report, with the message `feat: add whole-image page`.

Command: `git add web docs/reports/task-7-report.md`, then `git commit`.

Inconsistencies or choices: The report is added to the commit too, as the implementer rules ask. The plan checkboxes are not changed.

## Self-review

- Every case of the brief has a test, and the extra cases of the task message too.
- The name is shown as plain text (React escapes it). Long names and CRS texts wrap.
- The picture area can shrink (`min-height: 0`), and the picture is positioned inside it, so it cannot make the page higher.
- Only relative addresses are used. No browser function that needs HTTPS is used.
- jsdom does not do layout, so no test checks the CSS.

## Open points

- The layout was not checked in a browser. Please check 1280x900 and 375x812, a transparent picture, a small picture and a very long file name.
- A file with no CRS but with a geotransform shows "No CRS" and a pixel size "(CRS units)". The code follows the brief.
- A file with very many named bands makes a long "Bands" text. The picture then gets little or no space. The brief gives no rule for this.
