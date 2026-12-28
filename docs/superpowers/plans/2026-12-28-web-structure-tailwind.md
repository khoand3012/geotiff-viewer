# Web Folder Structure and Tailwind Implementation Plan

Status: **Part 1 approved by the owner**, 28 December 2026. **Part 2 (Tailwind) approved by the owner**, 28 December 2026, all components.

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Each part of the web app has its own folder with clear dependencies. After that, Tailwind CSS replaces most of `styles.css`, and the app looks the same.

**Architecture:** Part 1 (Tasks 1 and 2) only moves files and adds a lint rule for the dependencies. Part 2 (Tasks 3 to 5) adds Tailwind next to the present styles, then converts one folder at a time. The app works after every task.

**Tech Stack:** React 19, Vite 8, TypeScript 7, oxlint. New in Part 2: `tailwindcss` and `@tailwindcss/vite`, version 4.3.5 or later 4.x.

**Spec:** There is no separate design. This plan follows the review of 28 December 2026. [REQUIREMENTS.md](../../../REQUIREMENTS.md) section 4 stays valid.

## New structure

```
web/src/
  main.tsx              starts React
  App.tsx               chooses the page
  App.test.tsx
  styles.css            theme and global styles
  shared/               used by every part, knows none of them
    api.ts              requests, answers and their types
    bandCount.ts
    LoadBoundary.tsx
  list/                 the start page
    ListPage.tsx
    ListPage.test.tsx
    UploadForm.tsx
  image/                one whole image: details, dialog, page
    ImageView.tsx       chooses the map or the plain picture
    ImageView.test.tsx
    ImageDialog.tsx
    ImagePage.tsx
    ImagePage.test.tsx
    picture/            the plain picture with zoom and pan
      PictureViewer.tsx
      PictureViewer.test.tsx
      view.ts
      view.test.ts
    map/                the world map, the only part with OpenLayers
      MapView.tsx
      MapView.test.tsx
      mapSetup.ts
      mapSetup.test.ts
```

```
App ──> list ──> image ──> image/picture ──> shared
 │                ^ └────> image/map ──────> shared
 └────────────────┘
```

`App` also loads `image/ImagePage`. `list` uses `image` in one place only: the lazy import of `ImageDialog`. Every folder may use `shared`.

**What gets better:** before Part 1, all 23 files of `src` were in one folder, and `api.ts` imported a type from `view.ts`, so the API code depended on the zoom code.

## Decisions for the owner

| Decision | Proposal | Other choice |
| --- | --- | --- |
| How to group the files | By what the user sees: `list`, `image`, `shared` | By kind: `components`, `hooks`, `utils`. Files that change together are then far apart |
| Size of `api.ts` | Keep one file. It has 131 lines | One file for each topic. More files, little gain now |
| Dependency rule | `oxlint` checks it | Only write it in this document. Nothing then stops a wrong import |
| How far to go with Tailwind | Convert all components. CSS stays only for the cases in Task 3 and Task 5 | Stop after Task 3: Tailwind is ready for new code, and the old classes stay. Less change, but two ways to write styles |
| Oldest browsers | Tailwind 4 needs Chrome 111, Safari 16.4 or Firefox 128 | Tailwind 3 supports older browsers, but is the older version |
| The bugs of the review | Done before Part 1, in their own commit | |

## Global Constraints

- No visible change: every text, address, colour, size and keyboard action stays the same. Two small exceptions, both from Tailwind: hover styles apply only on devices that can hover, and the narrow layout starts below 640 pixels, not at 640 pixels.
- OpenLayers loads only when an image is placed. `ol` must not be in the first file of the page.
- The app must work over plain HTTP from another computer. Fonts, scripts and styles come only from our server.
- Existing test assertions are not weakened or deleted. A moved test changes only its import paths.
- These class names stay on their elements, because tests read them: `note`, `sharp`, `loaded`, `pixelated`, `movable`.
- Move files with `git mv`, so that Git keeps their history.
- Imports keep the `.ts` and `.tsx` endings.

## Review Focus

1. **The dialog after Tailwind's reset:** the reset sets `margin: 0` on every element, which moves the dialog to the top left corner. It must stay in the middle. (Task 3)
2. **A map after Tailwind is added:** `ol.css` is not in a CSS layer, so it wins over every layer. The credit must stay readable on its dark panel. (Task 3)
3. **An image without a CRS:** the browser still loads no map code after the move. (Task 1)
4. **A sharp picture with transparent corners:** no blurry edge shows through. (Task 5)
5. **Reduced motion and touch screens:** animations stop, and buttons are at least 44 pixels high. (Tasks 4 and 5)

jsdom does not calculate layout or load the style sheet, so items 1, 2, 4 and 5 are checks in a real browser, not automated tests. Item 3 has a test already: `asks for no map code and no settings for an image without a CRS`.

## Checks used in every task

Run in the project folder. The first three do not depend on each other, so run them at the same time.

| Name | Command | Passes when |
| --- | --- | --- |
| Tests | `npm --prefix web test` | 169 tests pass |
| Lint | `npm --prefix web run lint` | No error and no warning |
| Build | `npm --prefix web run build` | It ends without an error, and `MapView-*.js` is a separate file |

**Browser check** (Tasks 3 to 5): start the app with `make`, and compare with the screenshots of Task 3, step 1.

---

# Part 1: folders

### Task 1: Move the files

**Files:**
- Move: every file in `web/src` except `main.tsx`, `App.tsx`, `App.test.tsx` and `styles.css`, as in "New structure"
- Modify: the imports in the moved files, `App.tsx` and `App.test.tsx`

**Interfaces:**
- Produces: `shared/api.ts` exports `Area` (`{ x: number; y: number; width: number; height: number }`) in addition to its present exports. All other names and signatures stay the same.

- [x] **Step 1: Turn the dependency around.** Move the interface `Area` from `view.ts` to `api.ts`. `view.ts` and `PictureViewer.tsx` import the type from `api.ts`. `api.ts` then imports nothing from the project.
- [x] **Step 2: Run the tests.** Expected: all pass.
- [x] **Step 3: Move the files** with `git mv`, and correct all relative paths. Four kinds are easy to miss: `lazy(() => import(...))`, the plain `import(...)` calls in `ListPage.tsx` and `ImageView.test.tsx`, the paths in `vi.mock` and `vi.doMock`, and `typeof import(...)`. A wrong path in `vi.mock` gives no error: the real module is then used.
- [x] **Step 4: Run tests, lint and build.** Expected: all pass, with the same number of tests as before.
- [x] **Step 5: Check the start file.** Run `grep -l "ol-viewport" web/dist/assets/*.js` in Git Bash. Expected: only `MapView-*.js`.
- [x] **Step 6: Commit:** `refactor: group the web files by part`

### Task 2: Let lint check the dependencies

**Files:**
- Modify: `web/.oxlintrc.json`, `README.md`, `docs/superpowers/plans/2026-12-25-geotiff-viewer.md` (the four rows of its file table that name `web/src`)

- [x] **Step 1: Add the rule** `no-restricted-imports` in `overrides`, as errors, with `patterns`. Files named `*.test.ts` and `*.test.tsx` are not checked, because `ImageView.test.tsx` opens the list.

| Files | May not import |
| --- | --- |
| `src/shared/**` | `list`, `image`, `ol` |
| `src/image/**` | `list` |
| `src/image/picture/**` | `list`, `image/map`, `ol` |
| `src/image/map/**` | `list`, `image/picture` |
| `src/list/**` | `image/picture`, `image/map`, `ol` |
| Files directly in `src` | `ol` |
| Files directly in `src/image` | `ol` |
| `src/image/picture/**`, `src/image/map/**` | the files directly in `src/image`, matched by name: `Image*` |
| `src/shared/**`, `src/list/**`, `src/image/**` | `App.tsx`, `main.tsx` |

- [x] **Step 2: Prove that it works.** For each row, add one forbidden import for a moment and run lint. Expected: an error each time. Remove the import. If a later override replaces an earlier one for the same file, repeat the needed patterns in the later one.
- [x] **Step 3: Describe the folders.** Add the folder tree (folders only, one line each) and the dependency rule to `README.md`. Correct the paths in the file table of the first plan.
- [x] **Step 4: Run tests, lint and build.** Expected: all pass.
- [x] **Step 5: Commit:** `chore: check the dependencies between the web folders`

---

# Part 2: Tailwind

### Task 3: Add Tailwind without a visible change

**Files:**
- Modify: `web/package.json`, `web/package-lock.json`, `web/vite.config.ts`, `web/src/styles.css`, `REQUIREMENTS.md` (one row in the first table of section 6)

**Interfaces:**
- Produces: these theme colours, used as `bg-surface`, `text-muted`, `border-line` and so on in Tasks 4 and 5.

| Theme name | Present name | Value |
| --- | --- | --- |
| `--color-background` | `--background` | `#111318` |
| `--color-surface` | `--surface` | `#1a1d24` |
| `--color-raised` | `--raised` | `#262a33` |
| `--color-line` | `--border` | `#2e333d` |
| `--color-line-strong` | `--border-strong` | `#6b7280` |
| `--color-ink` | `--text` | `#e5e7eb` |
| `--color-muted` | `--text-muted` | `#a1a1aa` |
| `--color-disabled` | (in `button:disabled`) | `#8b8f99` |
| `--color-accent` | `--accent` | `#38bdf8` |
| `--color-accent-hover` | `--accent-hover` | `#7dd3fc` |
| `--color-on-accent` | `--on-accent` | `#0f172a` |
| `--color-warning` | `--warning` | `#fbbf24` |
| `--color-danger` | `--danger` | `#f87171` |
| `--color-canvas` | `--canvas` | `#54565c` |

`--radius` (12px) is Tailwind's `rounded-xl`, and `--radius-small` (8px) is `rounded-lg`. The font goes into `--font-sans`.

- [x] **Step 1: Take screenshots of the present app,** at 1280 and 375 pixels wide: the empty list, the list with images, a chosen file, a running upload, an upload error, the dialog with a map, the dialog with a plain picture, `/images/{id}`, and "Image not found".
- [x] **Step 2: Install.** Run `npm --prefix web install --save-dev tailwindcss@^4.3.5 @tailwindcss/vite@^4.3.5`, and add `tailwindcss()` from `@tailwindcss/vite` to `plugins` in `vite.config.ts`. Tailwind 4 needs no PostCSS file and no `tailwind.config.js`.
- [x] **Step 3: Change `styles.css`** in this order:
  1. `@import 'tailwindcss';`, then `@theme` with the names above. Replace every use of the old variables.
  2. `@layer base` for the rules on elements: `:root` (only `color-scheme`), `body`, `main`, `h1`, `button`, `:focus-visible`, the `html` rules, and the `button` and `main` rules in the media queries.
  3. `@layer components` for all class rules. Without a layer, they would win over every Tailwind class.
  4. No layer for the three `.map-target .ol-attribution` rules, because `ol.css` has no layer either. Say so in a comment.
- [x] **Step 4: Put back what the reset removes:** `p { margin: 1em 0 }` in the base layer, and `margin: auto` on `.image-dialog`. The present messages and the dialog use these browser defaults.
- [x] **Step 5: Add a row to `REQUIREMENTS.md`,** section 6: `Styles | Tailwind CSS 4 | Chosen by the project owner`.
- [x] **Step 6: Run tests, lint and build,** then the browser check. Expected: no visible difference. Look first at the dialog (in the middle), the space around messages, and the credit on the map.
- [x] **Step 7: Commit:** `feat: add Tailwind with the colours of the app`

### Task 4: Convert the list

**Files:**
- Modify: `web/src/list/ListPage.tsx`, `web/src/list/UploadForm.tsx`, `web/src/styles.css`

**Interfaces:**
- Consumes: the theme colours of Task 3.

- [x] **Step 1: Replace the classes** of the sections "Upload" and "List" with Tailwind classes on the elements, and delete their rules from `styles.css`, also in the media queries. Use `max-sm:` for the narrow layout, `motion-reduce:` for reduced motion, `has-[...]` for the file box, and `animate-spin` for the spinner with its present time (0.8 s, or 3 s with reduced motion).
- [x] **Step 2: Keep `.message` as a component class.** `list`, `image` and `shared` all use it.
- [x] **Step 3: Keep the comment about the invisible file input.** Move it to the element.
- [x] **Step 4: Run tests, lint and build,** then the browser check of the list. Also check: drop a file on the box, move through the page with the Tab key, and turn on reduced motion.
- [x] **Step 5: Commit:** `refactor: style the list with Tailwind`

### Task 5: Convert the whole image

**Files:**
- Modify: `web/src/image/*.tsx`, `web/src/image/picture/PictureViewer.tsx`, `web/src/image/map/MapView.tsx`, `web/src/styles.css`

**Interfaces:**
- Consumes: the theme colours of Task 3.

- [x] **Step 1: Convert** `ImageView`, `ImageDialog` and `ImagePage`. Use `backdrop:` for the background of the dialog, and `h-dvh` without the old `100vh` fallback: every browser that Tailwind 4 supports knows `dvh`.
- [x] **Step 2: Convert** `PictureViewer` and `MapView`. Keep the class names `sharp`, `loaded`, `pixelated` and `movable` next to the Tailwind classes.
- [x] **Step 3: Keep these as component classes,** because both viewers use them: `.picture`, `.zoom` and its buttons, `.picture-message`. Keep the rules for `html:has(...)`, the animation `appear`, and the `.ol-attribution` rules in `styles.css`. If `html:not(:has(.image-page))` stays, `ImagePage` keeps the class `image-page`.
- [x] **Step 4: Delete the rules that nothing uses.** For each class still in `styles.css`, search `web/src` and `ol` for it.
- [x] **Step 5: Run tests, lint and build,** then the browser check of the dialog and the page, with `scene_c_utm.tif` (map), `scene_a_no_crs.tif` (plain picture), and an image over 2048 pixels without a position but with transparent corners (sharp picture). Also check a touch screen size and reduced motion.
- [x] **Step 6: Commit:** `refactor: style the whole image with Tailwind`

## Not changed

- The reports in `docs/reports` and the older plans name the old paths. They describe the past and stay as they are, except the file table in Task 2.
- `geotiff-viewer-map.html` is a generated picture of the old structure. Make it again after Task 2 if it is still needed.
- `vite.config.ts` and `CLAUDE.md` name no moved file.

## Finished when

- `web/src` has only `main.tsx`, `App.tsx`, `App.test.tsx`, `styles.css` and the three folders.
- A forbidden import makes `npm --prefix web run lint` fail.
- All checks pass, and the screenshots of Task 3, step 1, show no difference except the two in "Global Constraints".
