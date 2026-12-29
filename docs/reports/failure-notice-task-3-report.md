# Failure notice, task 3: the notice in the viewer

## Steps 1 to 3: hold the collapsed sidebar in the viewer

- `ImageView` holds `collapsed` next to `tab`. A dropped file calls `setCollapsed(false)`. `Sidebar` takes `collapsed` and `onCollapsed`; `reveal` is gone.
- `Sidebar.test.tsx`: the test components hold `collapsed`. `opens again when the viewer asks to see it` is replaced with `is open or closed as the viewer says`, as the brief says.
- The new test failed first, before the code: `expected last "vi.fn()" call to have been called with [ true ]`, `Tests 1 failed | 12 passed (13)`.
- After the code: `npm test` `Test Files 19 passed (19)`, `Tests 407 passed (407)`. `npm run lint`: exit 0, no findings. `npm run build`: exit 0.

## Steps 4 and 5: the failing tests

Five tests in `ImageView.test.tsx`, as the brief names them. `shows a failure with a collapsed sidebar` runs for both tabs, so there are six cases. The notice is found by its text, because the tab Images has other alerts.

Before the code: `Tests 6 failed | 51 passed (57)`. All six failed because there was no notice and `dismissFailures` was not called.

## Steps 6 and 7: the notice

- The tab Images is visible when `tab === 'images' && !collapsed`. Then an effect calls `dismissFailures()` if there are failures. Otherwise `FailureNotice` is shown inside the element that takes the dropped files.
- Choice: the effect has no dependency list. The functions of `Images` are new in each render, and a failure can arrive at any time. It cannot repeat for ever: it changes state only when it removes a failure.
- `npm test`: `Test Files 19 passed (19)`, `Tests 413 passed (413)`. `npm run lint`: exit 0, no findings. `npm run build`: exit 0.

## Not checked

- The browser: the place of the notice over the map and inside the open dialog (task 5).
- The Go checks: nothing outside `web/` changed, apart from documents.
