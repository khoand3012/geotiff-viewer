# Failure notice, task 3: the notice in the viewer

## Steps 1 to 3: hold the collapsed sidebar in the viewer

- `ImageView` holds `collapsed` next to `tab`. A dropped file calls `setCollapsed(false)`. `Sidebar` takes `collapsed` and `onCollapsed`; `reveal` is gone.
- `Sidebar.test.tsx`: the test components hold `collapsed`. `opens again when the viewer asks to see it` is replaced with `is open or closed as the viewer says`, as the brief says.
- The new test failed first, before the code: `expected last "vi.fn()" call to have been called with [ true ]`, `Tests 1 failed | 12 passed (13)`.
- After the code: `npm test` `Test Files 19 passed (19)`, `Tests 407 passed (407)`. `npm run lint`: exit 0, no findings. `npm run build`: exit 0.
