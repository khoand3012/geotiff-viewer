# Failure notice, task 4: the notice on the list page

Status: **done**. The open point below was decided, see the last section.

This report was written after the last step, not one section after each step.

## Open: the sixth test cannot be written as the brief says

The plan says: `still shows a failed download when the code of the dialog cannot be loaded`, with "the setup of the present test for that case".

In that setup, the code of the dialog never loads. Only the viewer has a "Download" button, so no download can start, and none can fail. The setup is `vi.doMock('../image/ImageDialog.tsx')` that throws at import.

The same is true in the app: `lazy` keeps the first result. So a page whose dialog code failed to load never had a viewer. The fallback can have a failed download only when the dialog loaded and later crashed (`LoadBoundary` catches every error), for example on a second image while the download of the first one runs.

Options:

1. **Suggested:** a stand-in dialog that starts a download for one image and throws for the other. It reaches the fallback with the real `useImages`. It needs its own test file, or `vi.doMock` with `vi.resetModules`, in `ListPage.test.tsx`.
2. No test, and keep the notice in the fallback.
3. Remove the notice from the fallback, and Review Focus 4. This changes the plan.

I tried option 1 in a temporary test file, which I removed again:

```
with the code of this commit:            Tests  1 passed (1)
without {notice} in the fallback:        Tests  1 failed (1)
  Unable to find an element with the text: river.tif could not be downloaded. Please try again.
```

The draft is in the temporary folder (`task-4/fallback-test.tsx`). Its core:

```tsx
vi.mock('../image/ImageDialog.tsx', () => ({
  default: ({ image, images }: { image: ImageRecord; images: Images }) => {
    if (image.original_name === 'city.tif') throw new Error('broken')
    return <button onClick={() => images.download(image)}>stand-in download</button>
  },
}))
// open river.tif, press "stand-in download", open city.tif, end the save with 'failed'
expect(screen.getByText('river.tif could not be downloaded. Please try again.')).toHaveRole('alert')
```

So the notice in the fallback is in the code, but **no test in the repository checks it**.

## Step 1 and 2: tests first

Five tests in `web/src/list/ListPage.test.tsx`. As decided for this task:

- `says it only once while the viewer is open` counts the alerts that a screen reader can reach.
- `shows an upload that failed after the viewer is closed only in the form` lets the upload fail after the close, then opens another image and expects no alert there.

`npm --prefix web test -- src/list/ListPage.test.tsx` before the code:

```
× says that a download failed after the viewer is closed      (no element with the role "alert")
× shows an upload that failed after the viewer is closed only in the form   (alert in the viewer)
× does not repeat a failed upload of the form in the viewer                  (alert in the viewer)
Tests  3 failed | 57 passed (60)
```

The two tests with the tab Layers passed already, as the brief expects.

## Step 3: the code

`web/src/list/ListPage.tsx`, as the brief says: the notice with the failed downloads while no viewer is open and in the fallback of the `LoadBoundary`, and an effect that removes failed uploads while no viewer is open. `ImageView`, `Sidebar` and `ImagesTab` are not changed: the tests showed no defect there.

## Step 4: checks

```
npm test        Test Files  19 passed (19), Tests  420 passed (420)
npm run lint    no findings
npm run build   built
```

Not checked: the Go part (not changed), and the browser (task 5).

## The sixth test, and one change of the effect

Decided by the coordinator: option 1. The setup in the plan was wrong. Review Focus 4 keeps its intent: a failed download is shown when the viewer itself cannot be shown.

- `still shows a failed download when the viewer cannot be shown` in `ListPage.test.tsx`. The stand-in dialog is local to the test (`vi.doMock`, fresh `ListPage`, cleaned up in `finally`). It uses the `saveImage` mock of the fresh page. It also checks the message "The image could not be opened."
- The plan: the line of this test, Review Focus 4 and the tick of step 1.
- `ListPage.tsx`: the effect calls `dismissFailures('upload')` only when there is a failed upload, so it does not ask for a state change after every render. No new test: what the user sees is the same.

Proof that the test checks the notice, with `{notice}` removed from the fallback and then restored:

```
× still shows a failed download when the viewer cannot be shown
  Unable to find an element with the text: river.tif could not be downloaded. Please try again.
Tests  1 failed | 60 passed (61)
```

Checks with the final code:

```
npm test        Test Files  19 passed (19), Tests  421 passed (421)
npm run lint    no findings
npm run build   built
```
