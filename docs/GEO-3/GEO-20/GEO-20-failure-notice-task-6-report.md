# Failure notice, task 6: a toast for every failure

Status: **done**.

This report was written after the last check, not one section after each step.

## Step 1 and 2: tests first

Replaced or removed, because they state the old rule:

| Old test | Now | Reason |
| --- | --- | --- |
| `ImageView`: `shows a failure over the tab Layers` | `shows a failure over the tab %s` (Layers, Images) | The toast is shown with the tab Images too |
| `ImageView`: `shows a failure with a collapsed sidebar, on the tab %s` | Same name, without the two lines about `dismissFailures` | Nothing counts as seen any more |
| `ImageView`: `shows no notice while the tab Images is visible, and counts it as seen` | Removed; `shows a failure over the tab Images` has the new rule | Old rule |
| `ImageView`: `counts it as seen when the user opens the tab Images` | `keeps the failure when the user changes the tab` | Old rule |
| `ImageView`: `counts a failure as seen that arrives on the tab Images`, and `shows a failure that arrives on the tab Layers, and changes nothing else` | `shows a failure that arrives on the tab %s, and changes nothing else`, now also with the `zoom` object | Old rule |
| `ListPage`: `shows an upload that failed after the viewer is closed only in the form` | `shows an upload that failed after the viewer is closed` | Form and toast |
| `ListPage`: `does not repeat a failed upload of the form in the viewer` | `shows a failed upload of the form as a toast`, `keeps the toast when the viewer opens and closes` | The toast is now in the viewer too |
| `ListPage`: `still shows a failed download when the viewer cannot be shown` | `still shows the toasts when the viewer cannot be shown`: the old assertions, and then a failed upload | The fallback shows every failure |
| `FailureNotice`: `shows each failure as an alert, in the given order` | `shows each failure as an alert, the newest first` | The stack is reversed |
| `useImages`: `dismisses one, one kind, or all` | `dismisses one` | `dismissFailures` is gone from `Images` |

New: `shows the toast while the viewer is loading` (the delayed module is local to the test).

Setup only: `dismissFailures` is removed from the fake `Images` of `ImageView`, `ImagesTab` and `Sidebar` tests.

`npm test` before the code:

```
Test Files  3 failed | 16 passed (19)
     Tests  10 failed | 413 passed (423)
```

The failures: no toast on the list page or with the tab Images, and the old order in `FailureNotice`.

## Step 3: the code

- `FailureNotice`: at the bottom right, `flex-col-reverse`, the newest first in the document. The distance to the bottom is as before (`bottom-12`).
- `ImageView`: always shows it. The effect and `imagesVisible` are gone.
- `ListPage`: all failures while no viewer is open, as the fallback of `Suspense` and in the fallback of `LoadBoundary`. The effect is gone.
- `useImages`: `dismissFailures` is gone; `startUpload` uses `removeFailures`. `removeFailures` no longer keeps the same list when nothing is removed: that was only for the effects.

After the code, six present tests of the upload form failed with `Found multiple elements with the role "alert"`: the form message and the toast are both alerts. They do not state the old rule. Their query is now limited to the form (`formAlert()`); the assertions are the same.

## Step 4: checks

```
npm test        Test Files  19 passed (19), Tests  423 passed (423)
npm run lint    no findings
npm run build   built
```

Short breakages, each restored after its run (`ListPage` and `ImageView` tests, 122):

| Breakage | Result |
| --- | --- |
| No toast in the `Suspense` fallback | 1 failed: `shows the toast while the viewer is loading` |
| `ListPage` shows only downloads | 5 failed, among them the fallback and `keeps the toast ...` |
| `ImageView` hides the toast with the tab Images | 3 failed, all on the tab Images |
| An arriving failure changes the `zoom` object | 2 failed: `shows a failure that arrives on the tab %s ...` |

## Also

The sentence about the draft in the temporary folder is removed from the report of task 4.

`CLAUDE.md` was changed by someone else during this task (a section "Task board"). It is not in the commit.

Not checked: the Go part (not changed), and the browser (task 5): the place of the toast, the credit of the basemap, scrolling a high stack, and a narrow window.
