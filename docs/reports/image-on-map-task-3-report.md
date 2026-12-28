# Task 3 report: Map or plain picture

## Step 0: Let a phone zoom out to the whole world

Extra fix, asked for in the task text. Files: `web/src/mapSetup.ts`, `web/src/mapSetup.test.ts`.

The limit `maxResolution: resolutions[0]` showed the world as 512 pixels. It is now `2 * resolutions[0]`. `showFullExtent` stops the zoom at the world.

New test `can show the whole world on a phone` (map of 375 x 600), run before the fix with `npx vitest run src/mapSetup.test.ts`:

```
× can show the whole world on a phone
AssertionError: expected 78271.51696402048 to be close to 106866.71116154264
Tests  1 failed | 10 passed (11)
```

Expected: the zoom stopped at the 512-pixel world, not at the 375-pixel world.

After the fix, one existing value failed, because it depended on the old limit:

```
zooms by steps, between the whole world and max_zoom
AssertionError: expected 80150.03337115697 to be close to 78271.51696402048
```

The map in that test is 1000 x 500. Now the user can zoom out until the world fits the height of 500 pixels (before: 512 pixels, a little too large for the frame). I changed only this value to `(2 * 20037508.342789244) / 500`. Then all tests passed.

Inconsistencies or choices: None.

Note: the first full run had one uncaught error from `MapView.test.tsx` (`TypeError: Cannot read properties of null (reading 'canvas')`), with all tests passed. It is not caused by this change: with the old `mapSetup.ts` it happened in 3 of 15 runs of that file.
