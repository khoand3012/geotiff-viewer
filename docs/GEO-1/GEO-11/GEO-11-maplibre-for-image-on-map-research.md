# MapLibre GL JS for one georeferenced image on a world map (state at 28 December 2026)

**How to read the labels**
- **[doc]** = stated in official documentation, a changelog, a registry or an issue.
- **[code]** = read by the researcher in the source of the release tag `v6.23.1`, or of the named package.
- **[local test]** = run by the researcher on 28 December 2026 in a temporary folder on a Windows PC. It is not a published source.
- Everything under "Inferences" is the researcher's own reasoning.

Nothing was drawn on a real GPU, on a virtual machine or over remote desktop for this note. "Longitude/latitude" order is used for all coordinates.

**Short answer**
- MapLibre can place our image exactly, but only if the server first warps the picture or the tiles to Web Mercator (EPSG:3857).
- Giving MapLibre the four corners of an unwarped UTM picture is wrong by hundreds of metres for a Sentinel-2 tile.
- Since version 6.15.0 (18 October 2026) MapLibre can show a map in another flat CRS. This does not help here, because the basemap must then also be cut in that CRS.

## 1. What are the current version, licence, release rhythm, governance, types and size?

### Takeaway
MapLibre GL JS 6.23.1 is current, free (BSD-3-Clause), released almost weekly, and has built-in TypeScript types. It costs about 261 kB gzip of main script plus about 143 kB gzip of worker script, and tree shaking removes very little.

### Cited Findings

| Fact | Value | Source |
|---|---|---|
| Latest version | 6.23.1, published 2026-12-21 | [doc] [npm registry](https://registry.npmjs.org/maplibre-gl) |
| Previous major line | 5.24.2, published 2026-12-14 (tag `latest-5`), so version 5 still gets fixes | [doc] [npm registry](https://registry.npmjs.org/maplibre-gl) |
| Major versions | 3.0.0 on 2023-05-23, 4.0.0 on 2024-02-01, 5.0.0 on 2024-12-31, 6.0.0 on 2026-07-22 | [doc] [npm registry](https://registry.npmjs.org/maplibre-gl) |
| Release rhythm | 43 stable releases in 2026 (versions 5 and 6 together) | Counted from the [npm registry](https://registry.npmjs.org/maplibre-gl) |
| Licence | BSD-3-Clause | [doc] [LICENSE.txt](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/LICENSE.txt) |
| TypeScript types | Included: `dist/maplibre-gl.d.ts` | [doc] [npm registry](https://registry.npmjs.org/maplibre-gl) |
| Module format | ES modules only since 6.0.0. No UMD and no CommonJS | [doc] [v5 to v6 guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/v5-to-v6-migration-guide.md) |
| GitHub activity | About 12,400 stars, 322 open issues and pull requests, last push 2026-12-27 | [doc] [GitHub API](https://api.github.com/repos/maplibre/maplibre-gl-js) |

**Size** [local test], a minimal Vite 8 production build that imports only `Map` and `setWorkerUrl`:

| File | Minified | gzip | Brotli |
|---|---|---|---|
| Main script | 984 kB | 261 kB | 213 kB |
| Worker script (separate file) | 506 kB | 143 kB | 119 kB |
| CSS | 71 kB | 10 kB | not measured |

- The published main file is 1,041 kB minified and 270 kB gzip. The build above is only about 5% smaller, so tree shaking has little effect — [local test] on the [6.23.1 package](https://registry.npmjs.org/maplibre-gl/-/maplibre-gl-6.23.1.tgz)
- Version 6.0.0 marked the package `sideEffects` as CSS-only, which "may improve tree-shaking" — [doc] [changelog](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md)

**Governance**
- The MapLibre Organization has a Technical Steering Committee (open to everyone, monthly), an elected Governing Board of 5 people, and Voting Members. No company may have more than one person on the board — [doc] [MapLibre Charter](https://github.com/maplibre/maplibre/blob/main/CHARTER.md)
- The finances and accounting are public — [doc] [maplibre.org/about](https://maplibre.org/about/)

### Inferences
- The size is large next to a small React app. Load the map with a dynamic `import()`, so files with no CRS never download it.
- About one release per week means frequent updates. Pin the exact version.

### Gaps
- No official bundle size statement was found. The numbers above are the researcher's own.

## 2. Is it still Web Mercator and globe only? What about other CRSs?

### Takeaway
No longer. Version 6.15.0 added experimental support for any flat CRS. But MapLibre never reprojects tiles, and one map has exactly one CRS. An image in UTM over a Web Mercator basemap is therefore still not possible without warping.

### Cited Findings
- `addProjection`, `removeProjection`, a built-in `identity` projection and a `{bbox}` URL token were added in 6.15.0 (2026-10-18), marked experimental — [doc] [changelog](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md)
- This closed the main request, open since June 2021 — [doc] [issue #168](https://github.com/maplibre/maplibre-gl-js/issues/168)
- "The map does not reproject tile content." The CRS functions "can still change in a minor release" — [doc] [custom CRS guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/custom-crs.md)
- The guide lists what does not work. All of these matter for us — [doc] [custom CRS guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/custom-crs.md):
  - Mixing CRSs. A projected raster layer over Mercator base tiles "renders in the wrong place".
  - Tile grids whose levels are not powers of two or whose tiles are not square.
  - Globe view and repeated world copies.
  - Changing the CRS after the sources have loaded.
- The map needs a converter object such as proj4js for the CRS — [doc] [custom CRS guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/custom-crs.md)
- Official examples exist for UTM zone 32N and for polar stereographic. Both use tiles that a map agency already publishes in that CRS — [code] [UTM example](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/test/examples/display-a-map-in-utm-zone-32n.html), [custom CRS guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/custom-crs.md)
- Reprojecting in the browser is a proposal, opened in March 2026 and still open. The first targets are Equal Earth and Plate Carrée — [doc] [maplibre discussion #491](https://github.com/maplibre/maplibre/issues/491)
- The older bounty issue for custom CRSs was closed as a duplicate — [doc] [maplibre #272](https://github.com/maplibre/maplibre/issues/272)

### Inferences
- Many web pages and AI answers still say "MapLibre is Web Mercator only". That was correct until October 2026.
- For "any CRS" uploads, a CRS map would need a world basemap in every possible CRS. None exists, so Web Mercator is the only practical choice.
- The `identity` projection could show a file with no CRS on a plain plane. The requirement is to load no map for such files, so this is not needed.

### Gaps
- No date or commitment was found for raster reprojection inside MapLibre.

## 3. Image source: how are the four corners used, and how large is the error?

### Takeaway
MapLibre stretches the picture between four corners. Only the corners are exact. For a 110 km Sentinel-2 tile at 45°N the middle of the picture is about 480 m (48 pixels) wrong. If the server warps the picture to EPSG:3857 first, the stretch is exact except for a small rounding error.

### Cited Findings

**How the picture is placed**
- The four corners go from longitude/latitude to Web Mercator, then to the units of one tile, and are **rounded to whole units** (1/8192 of a tile) — [code] [image_source.ts, `setCoordinates`](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts)
- That tile is the smallest one with a side at least as long as the image, so one unit is between 1/8192 and 2/8192 of the longer image side — [code] [image_source.ts, `getCoordinatesCenterTileID`](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts)
- The graphics shader then fills the inside — [code] [raster.vertex.glsl](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/shaders/glsl/raster.vertex.glsl):
  - Rectangle or parallelogram in Web Mercator: plain linear stretch.
  - Other shapes: a **perspective** stretch, as if the picture were a photo of a flat surface seen at an angle.
- The perspective stretch is the default (`auto`). `setWarp('flat')` selects a bilinear stretch. It is experimental, added in 6.5.0 — [doc] [changelog](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md)
- No option takes more than four control points — [code] [image_source.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts)

**Size of the error** [local test]. The researcher copied the formulas from the two source files above into a script, and compared 81 × 81 points per image with exact positions from GDAL/PROJ. The values are ground metres.

| Image, not warped, placed by exact corners | Largest error, default | Largest error, `flat` |
|---|---|---|
| Sentinel-2 tile (109.8 km, 10 m pixels), UTM, about 1°N | 21 m (2 px) | 12 m |
| Same, about 21°N | 186 m (19 px) | 95 m |
| Same, about 45°N | 484 m (48 px) | 245 m |
| Same, about 60°N | 816 m (82 px) | 415 m |
| Same, about 78°N | 2,369 m (237 px) | 1,239 m |
| Landsat scene (185 km, 30 m pixels), UTM, 45°N | 1,357 m (45 px) | 696 m |
| British National Grid, 100 km | 522 m | 264 m |
| EPSG:4326 image, 1° × 1°, 45°N | 247 m | 247 m |
| EPSG:4326 image, 10° × 10°, 40–50°N | 24 km | 24 km |
| Polar stereographic (EPSG:3413), 500 km, about 75°N | 36 km | 21 km |
| UTM, 10 km, 45°N | 4 m | 2 m |
| UTM, 1 km, 45°N | 0.04 m | 0.02 m |
| UTM drone image, 500 m, 21°N | less than 0.01 m | less than 0.01 m |
| **EPSG:3857 image (already warped), 100 km** | **0 m** | **0 m** |

- The position inside the UTM zone makes almost no difference (zone edge 483 m, zone centre 484 m at 45°N) — [local test]

**Extra error from rounding the corners** [local test]
- EPSG:3857 image of 100 km: up to 4.7 m, about half a 10 m pixel.
- UTM drone image of 500 m with 3 cm pixels: up to 4 cm, about 1.4 pixels.

**What users report**
- [Issue #6289](https://github.com/maplibre/maplibre-gl-js/issues/6289) (August 2025): image overlays are slightly offset. The reporter blamed the mix of coordinate systems and wrote a reprojection plugin. It was closed without a linked fix — [doc]
- The stretch itself was changed in 6.3.0 ("Fix projective rendering for non-parallelogram image source quads") and in 6.5.0 (globe view), so older versions can look different — [doc] [changelog](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md)

### Inferences
- **Do not place an unwarped picture by its corners.** It fails the "exact coordinate" requirement for satellite scenes, and it fails badly for EPSG:4326 files that cover a large area. EPSG:4326 is a common case.
- It looks correct for small drone images. A test with only a small image would hide the bug.
- The rounding error is at most about 0.71 units, or 0.02% of the longer image side. For a 2048 px picture this is about 0.35 picture pixels. It is not visible at the picture's own scale, but it is visible if the user zooms far past the picture's resolution.
- With one warped picture for the current view only, the rounding shrinks with the view and stays below about one screen pixel.

### Gaps
- No official statement of the image source's accuracy was found.

## 4. Image source: size limits, and a new picture for the current view

### Takeaway
A new picture for each view is supported: `updateImage({url, coordinates})` changes the picture and the corners together. MapLibre does not check the picture against the GPU's largest texture size, so keep pictures at 2048 or 4096 pixels.

### Cited Findings
- `updateImage` takes a `url` or an already decoded `image`, plus optional `coordinates`. A new call cancels the running request — [code] [image_source.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts)
- With a URL, the new corners are used only after the new picture has arrived, so the old picture does not jump — [code] [image_source.ts, `load`](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts)
- Set `raster-fade-duration` to 0 to stop a flash when the picture changes — [code comment] [image_source.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts)
- An image source can be created without a URL and filled later, since 6.7.0. A GPU memory leak on every image update was fixed in 6.3.0 — [doc] [changelog](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md)
- The image source uploads the picture without mipmaps (smaller copies for smooth zooming out). Raster tiles do use mipmaps — [code] [image_source.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts), [raster_tile_source.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/raster_tile_source.ts)
- MapLibre reads the GPU limit `MAX_TEXTURE_SIZE`, but only the line and colour-relief drawing use it. The image source never checks it — [code] [context.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/webgl/context.ts), [texture.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/webgl/texture.ts)
- A code comment says `MAX_TEXTURE_SIZE` "is usually at least 4096px" — [code] [map.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/ui/map.ts)
- A JPG image source showed on desktop but not on an Android phone — [doc] [issue #2098](https://github.com/maplibre/maplibre-gl-js/issues/2098)

### Inferences
- The existing 2048 px side limit is safe on any device with WebGL2.
- "One picture per view" needs only one new server function: warp a window to EPSG:3857 at a given size. The cost is a new GDAL run after each pan or zoom, and empty edges while the user is panning.
- A shrunken 2048 px picture without mipmaps can shimmer or look rough when zoomed out. Tiles avoid this.

### Gaps
- The style specification gives no size limit for image sources.
- The cause of #2098 was not confirmed as the texture limit.

## 5. Raster source with our own XYZ tiles

### Takeaway
This is the normal and best supported way. All needed controls exist. Send HTTP 204 for tiles outside the image and set `bounds`. Do not send 404 for them.

### Cited Findings

| Option | Behaviour | Source |
|---|---|---|
| `bounds` | No tiles outside the box are requested | [doc] [style spec, raster source](https://maplibre.org/maplibre-style-spec/sources/#raster) |
| `minzoom`, `maxzoom` | Default 0 and 22. Above `maxzoom`, the `maxzoom` tiles are enlarged | [doc] [style spec](https://maplibre.org/maplibre-style-spec/sources/#raster) |
| `tileSize` | Default **512**. For 256 px tiles set 256, or they look blurry | [code comment] [raster_tile_source.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/raster_tile_source.ts) |
| `volatile` | Not supported in the JS library ("wontfix"). Use HTTP cache headers | [doc] [style spec](https://maplibre.org/maplibre-style-spec/sources/#raster) |
| HTTP 204 or empty body | Tile counts as loaded and is fully transparent | [code] [raster_tile_source.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/raster_tile_source.ts) |
| HTTP 404 | Tile counts as missing. A lower-zoom tile shows through instead. No `error` event | [code] [tile_manager.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/tile/tile_manager.ts) |
| Other errors | An `error` event fires | [code] [tile_manager.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/tile/tile_manager.ts) |
| `raster-resampling` or the newer `resampling` | `linear` (default) or `nearest` (sharp pixels when enlarged) | [doc] [style spec, raster layer](https://maplibre.org/maplibre-style-spec/layers/#raster) |
| `raster-opacity` | 0 to 1, default 1, can change with zoom | [doc] [style spec](https://maplibre.org/maplibre-style-spec/layers/#raster) |
| `raster-fade-duration` | Default 300 ms | [doc] [style spec](https://maplibre.org/maplibre-style-spec/layers/#raster) |
| `addProtocol` | A custom function supplies the tile. It may return an `ImageBitmap` directly | [doc] [changelog, 6.11.0](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md) |
| Parallel requests | 16 images at once, 8 per frame while the map is moving | [code] [config.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/util/config.ts) |

- `raster-resampling: nearest` was broken and was fixed in 5.20.1 — [doc] [changelog](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md)
- Raster tiles are kept sharp at fractional screen scaling (for example 125% in Windows) since 6.11.2 — [doc] [changelog](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md), [issue #1590](https://github.com/maplibre/maplibre-gl-js/issues/1590)

### Inferences
- Tiles do not have the corner rounding error of the image source, because each tile's corners are exactly on the grid.
- Position accuracy then depends only on the server's warp. `gdalwarp` uses an approximation with a default tolerance of 0.125 pixels. This should be confirmed in the GDAL notes.
- The server can cut tiles on request: warp the tile's EPSG:3857 box from the original. Without overviews (smaller copies inside the file), low-zoom tiles of a 5 GB file would be slow.
- Suggested settings: 512 px tiles with `tileSize: 512` (a quarter of the requests of 256 px tiles), `maxzoom` set to the first zoom at least as fine as the image, and `nearest` only above that zoom.

### Gaps
- No speed test was done for many tile requests against one GDAL process per tile.

## 6. Can the browser read the GeoTIFF directly (COG)?

### Takeaway
Not for "any CRS" with the MapLibre plugin: it accepts EPSG:3857 files only. deck.gl-raster does reproject in the browser and draws over MapLibre, but it is before version 1.0, needs tiled files, is not tested on polar projections, and adds a second large library.

### Cited Findings

**@geomatico/maplibre-cog-protocol 0.10.0** (2026-09-18, MIT)
- "COGs must be in EPSG:3857 (Web Mercator). This library does not reproject; reading a COG in any other projection throws an error." It supports MapLibre 4, 5 and 6 — [doc] [README](https://www.npmjs.com/package/@geomatico/maplibre-cog-protocol)

**@developmentseed/deck.gl-geotiff and deck.gl-raster 0.10.0** (2026-11-09, MIT)
- Reprojects on the GPU "from most projections". "The raster reprojection has not been tested on polar projections." — [doc] [introduction](https://github.com/developmentseed/deck.gl-raster/blob/main/docs/guides/intro.md)
- It bends the picture over a mesh of triangles until the error is below 0.125 pixels (default) — [code] [raster-layer.ts](https://github.com/developmentseed/deck.gl-raster/blob/main/packages/deck.gl-raster/src/raster-layer.ts)
- A file that is not tiled inside gives an error: "GeoTIFF must be tiled to generate a TMS." — [code] [tile-matrix-set.ts](https://github.com/developmentseed/deck.gl-raster/blob/main/packages/geotiff/src/tile-matrix-set.ts)
- EPSG codes it does not already know are requested from the public site epsg.io — [code] [registry.ts](https://github.com/developmentseed/deck.gl-raster/blob/main/packages/proj/src/registry.ts)
- It needs deck.gl `^9.4.0` — [doc] [npm registry](https://registry.npmjs.org/@developmentseed/deck.gl-geotiff). The current deck.gl is 10.0.0, released 2026-12-25 — [doc] [npm registry](https://registry.npmjs.org/deck.gl)

**Smaller plugins**
- `maplibre-gl-raster-reprojection` 1.0.4 calls itself a "stopgap solution". Its examples cover EPSG:4326 to EPSG:3857 — [doc] [README](https://cdn.jsdelivr.net/npm/maplibre-gl-raster-reprojection@1.0.4/README.md)

### Inferences
- The server already has GDAL, which handles every CRS that PROJ knows. Warping on the server is simpler and safer than any browser option here.
- Asking epsg.io from the browser could be a privacy or offline problem.

### Gaps
- deck.gl-raster was not run. Its extra bundle size was not measured.

## 7. WebGL2: what happens without a GPU, on a virtual machine or over remote desktop?

### Takeaway
MapLibre 6 needs WebGL2 and has no other drawing mode. Without it, `new Map()` throws an error that the app must catch. Chrome on Windows can still draw in software. Chrome on Linux without a GPU cannot, by default.

### Cited Findings
- WebGL1 support was removed in 6.0.0. The `Map` constructor throws `GPUInitializationError` when WebGL2 is missing — [doc] [v5 to v6 guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/v5-to-v6-migration-guide.md)
- The option `failIfMajorPerformanceCaveat` is `false` by default, so slow software drawing is accepted if the browser offers it — [code] [map.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/ui/map.ts)
- Chrome stopped its automatic software fallback (SwiftShader) for all users of version 141 and later around 19 November 2025 — [doc] [Chromium engineer, January 2026](https://www.mail-archive.com/blink-dev@chromium.org/msg15540.html)
- On Windows it is replaced by another software renderer, WARP. The same engineer wrote that there are no plans to remove it — [doc] [January 2026 message](https://www.mail-archive.com/blink-dev@chromium.org/msg15540.html), [September 2025 message](https://www.mail-archive.com/blink-dev@chromium.org/msg14549.html)
- For Linux, the engineer wrote in January 2026 that another renderer (llvmpipe) was still untested — [doc] [same message](https://www.mail-archive.com/blink-dev@chromium.org/msg15540.html)
- Chromium's documentation tells developers to handle WebGL creation failure and show another view or a message — [doc] [swiftshader.md](https://chromium.googlesource.com/chromium/src/+/refs/heads/main/docs/gpu/swiftshader.md)
- The WebGL context can also be lost while the page is open. Many fixes for this were released in 2026 (6.0.0, 6.12.0, 6.14.0, 6.16.0, 6.21.0) — [doc] [changelog](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/CHANGELOG.md)

### Inferences
- Keep the existing flat picture view and show it when `GPUInitializationError` is thrown. Then no user is left with an empty page.
- Remote desktop to a Windows computer will probably work with software drawing, but slowly. Test it on the real target computers.

### Gaps
- No newer source than January 2026 was found for Linux. The state in current Chrome is not confirmed.
- Firefox, Safari and Edge behaviour without a GPU was not researched.

## 8. React 19, Vite and tests

### Takeaway
It works with React 19 and Vite, either directly or through `@vis.gl/react-maplibre`. Vite needs one extra worker line. In jsdom the package imports, but a map cannot be created, so unit tests need a mock.

### Cited Findings
- `@vis.gl/react-maplibre` 8.2.0 (2026-12-24, MIT) accepts `react >=16.3.0` and `maplibre-gl >=4.0.0`, and is developed against `maplibre-gl ^6.0.0` — [doc] [npm registry](https://registry.npmjs.org/@vis.gl/react-maplibre)
- It depends on `@vis.gl/react-fiber` 1.0.0-alpha.3, an alpha version — [doc] [npm registry](https://registry.npmjs.org/@vis.gl/react-maplibre)
- With Vite, each app must set the worker address once — [doc] [installation guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/index.md):

```ts
import {Map, setWorkerUrl} from 'maplibre-gl';
import 'maplibre-gl/dist/maplibre-gl.css';
import workerUrl from 'maplibre-gl/dist/maplibre-gl-worker.mjs?worker&url';
setWorkerUrl(workerUrl);
```

- This code built without errors with Vite 8 — [local test]
- In Vitest 5 with jsdom 31, `import('maplibre-gl')` works. `new Map()` throws `GPUInitializationError`, because jsdom has no WebGL2 — [local test]
- MapLibre's own unit tests use Vitest with jsdom and the package `vitest-webgl-canvas-mock` — [code] [vitest.config.unit.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/vitest.config.unit.ts)

### Inferences
- For one map with one image, a small React component with `useEffect` and `map.remove()` is enough. It avoids the wrapper and its alpha dependency.
- Test the logic (which URL, which bounds, "No CRS detected") in jsdom with a mocked `maplibre-gl`. Test the real position in a real browser.

### Gaps
- The wrapper's documentation does not mention React 19 or MapLibre 6. Only the version ranges allow them.

## 9. Which basemaps can it use?

### Takeaway
Vector styles are MapLibre's strength: sharp at every zoom, with turning labels. Raster XYZ tiles and PMTiles files also work. The basemap choice is mostly about terms of use and offline use.

### Cited Findings

| Basemap | Facts |
|---|---|
| OpenFreeMap (vector) | No sign-up and no API key — [doc] [openfreemap.org](https://openfreemap.org). Style URL `https://tiles.openfreemap.org/styles/liberty` — [doc] [quick start](https://openfreemap.org/quick_start/). Service is "as-is" without warranty — [doc] [terms](https://openfreemap.org/tos/) |
| Protomaps (PMTiles, vector) | One file for the planet, about 120 GB for zooms 0 to 15. `pmtiles extract --maxzoom` makes a smaller file. OpenStreetMap attribution is required — [doc] [Protomaps downloads](https://docs.protomaps.com/basemaps/downloads) |
| OpenStreetMap standard tiles (raster) | Visible attribution required. No offline use, no bulk download, no service guarantee — [doc] [OSM tile policy](https://operations.osmfoundation.org/policies/tiles/) |
| MapLibre demo tiles | A simple style used in MapLibre's own guides — [doc] [migration guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/openlayers-migration-guide.md) |

- The `pmtiles` package is at version 4.5.0 (2026-08-10, BSD-3-Clause) — [doc] [npm registry](https://registry.npmjs.org/pmtiles)
- Protomaps says each extra zoom level roughly doubles the file size — [doc] [Protomaps downloads](https://docs.protomaps.com/basemaps/downloads)

### Inferences
- A PMTiles extract with only the low zooms, served by our Go server, would give a world map with no internet connection. It also keeps the viewed location private, because an online basemap provider can see which tiles are requested.
- In a vector style, the image layer can be placed below the labels with the second argument of `addLayer`.

### Gaps
- Visual quality was not compared side by side. The exact size of a low-zoom extract was not measured.

## 10. Antimeridian, polar areas and globe

### Takeaway
Two real limits. On a Web Mercator or globe map, nothing can be shown correctly beyond about 85.05° north or south. Images that cross the 180° line need special handling of `bounds`.

### Cited Findings

**Poles**
- The highest valid latitude is 85.051129° — [code] [util.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/util/util.ts)
- Globe view does not solve this. Globe also uses Web Mercator tiles, and the last row of a raster tile "is stretched all the way to the pole". MapLibre calls this the expected result — [doc] [globe developer guide](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/developer-guides/globe.md), [issue #5433](https://github.com/maplibre/maplibre-gl-js/issues/5433)
- The `globe` projection changes to flat Mercator between zoom 11 and 12 — [code] [projection_factory.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/geo/projection/projection_factory.ts)

**180° line (antimeridian)**
- The raster `bounds` are cut to −180…180. The code takes only the smallest and largest x value of the box — [code] [tile_bounds.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/tile/tile_bounds.ts), [mercator_utils.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/geo/projection/mercator_utils.ts)
- An image source is drawn in one tile at the centre of its corners. A tile number outside the world throws "outside of bounds" — [code] [image_source.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts), [tile_id.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/tile/tile_id.ts)
- Image sources were cut at ±180° when 3D terrain was on. Fixed in 5.16.0 — [doc] [issue #4088](https://github.com/maplibre/maplibre-gl-js/issues/4088)

### Inferences
- `bounds` of `[170, -20, 190, -10]` loses the part past 180°. `bounds` of `[170, -20, -170, -10]` selects the wrong side of the world. For such files, leave `bounds` out and let the server answer 204 for empty tiles.
- For an image source, corners such as 170 and 190 work only if the centre longitude is from −180 to below 180. If not, subtract 360 from all four.
- For a file fully beyond 85.05°, the app should say that the world map cannot show it, and keep the flat view. For a file partly beyond, the map shows only the part below 85.05°.

### Gaps
- The antimeridian behaviour was read in the code but not tested in a browser.

## 11. Maximum zoom and precision for images with very small pixels

### Takeaway
The default maximum zoom is 22, which is 1.9 cm per screen pixel at the equator. The documented maximum is 24 (0.5 cm). This is enough for drone images of a few centimetres, if tiles are used.

### Cited Findings
- `maxZoom` is documented as 0–24, default 22 — [code comment] [map.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/ui/map.ts)
- The highest tile zoom is 25 — [code] [util.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/util/util.ts)
- Raster tiles are aligned to whole screen pixels when the map is not moving — [code] [draw_raster.ts](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/webgl/draw/draw_raster.ts)
- Shapes in a custom layer jump at high zoom. The reporter suspected a precision problem. Closed as "not planned" — [doc] [issue #4871](https://github.com/maplibre/maplibre-gl-js/issues/4871)

### Inferences
- The scale is 40,075,017 m ÷ (512 × 2^zoom) at the equator, multiplied by cos(latitude) elsewhere:

| Zoom | Equator | 45° |
|---|---|---|
| 18 | 29.9 cm | 21.1 cm |
| 20 | 7.5 cm | 5.3 cm |
| 22 | 1.9 cm | 1.3 cm |
| 24 | 0.47 cm | 0.33 cm |

- With 256 px tiles, the tile zoom number is one higher than the map zoom. The table is for map zoom.
- Tiles keep good precision, because each tile has its own small coordinate system. An image source keeps one coordinate system for the whole image. If a user zooms from a 100 km image to a few metres, small shaking can be expected, in addition to the rounding error in section 3.

### Gaps
- No test of shaking at zoom 22 to 24 was done, and no issue about raster tiles at these zooms was found.

## 12. Known problems and real user complaints

### Takeaway
Most complaints relevant to us are about missing tiles, `tileSize`, and positions of unwarped pictures. All have a simple way around.

### Cited Findings

| Problem | State | Link |
|---|---|---|
| Image overlay is slightly offset | Closed, no fix linked | [#6289](https://github.com/maplibre/maplibre-gl-js/issues/6289) |
| Raster tiles look blurry when zooming, compared with another library | Closed 2025 | [#5495](https://github.com/maplibre/maplibre-gl-js/issues/5495) |
| Map gets blurry on canvases wider than about 2,200 px. A limit named `maxCanvasSize` (default 4096 × 4096) exists | Closed 2023 | [#3503](https://github.com/maplibre/maplibre-gl-js/issues/3503) |
| Tiles disappear on HTTP 204 instead of showing the lower zoom | Closed, "not planned" | [#3990](https://github.com/maplibre/maplibre-gl-js/issues/3990) |
| Missing tiles at uneven zoom depth are handled in different ways (vector tiles) | Open | [#5692](https://github.com/maplibre/maplibre-gl-js/issues/5692) |
| `load` and `idle` events never come when the last tiles answer 404 | Closed 2026-12-04 | [#8929](https://github.com/maplibre/maplibre-gl-js/issues/8929) |
| Repeated requests for the same tile (vector tiles) | Open | [#4074](https://github.com/maplibre/maplibre-gl-js/issues/4074) |
| Only the tiles at the edge of the view fade in, the others appear suddenly | Open, 2026-12-15 | [#9369](https://github.com/maplibre/maplibre-gl-js/issues/9369) |
| No built-in recolouring of raster images (`raster-color`) | Open since 2024 | [#4479](https://github.com/maplibre/maplibre-gl-js/issues/4479) |

### Inferences
- Issue #8929 is one more reason to answer 204 (not 404) for tiles outside the image. The behaviour in #3990 (204 hides the lower zoom) is what we want there, but the server must not send 204 for a tile inside the image that failed.
- The change from version 5 to 6 (July 2026) removed UMD, WebGL1 and `map.transform`. Many examples and plugins on the web are for version 5 or older.

### Gaps
- The GitHub search was limited by the request rate for users who are not signed in. The searches for raster tile gaps and for `maxzoom` in issue titles did not complete, so this list is not complete.

## 13. Which way fits our app, if MapLibre is chosen?

### Takeaway
Use Web Mercator tiles made by our Go server with GDAL, in a MapLibre `raster` source. A warped picture per view is a simpler first step with the same exact position. Corner placement of the existing preview is not acceptable.

### Cited Findings
- The facts behind this table are in sections 2 to 7, 10 and 11.

### Inferences

| Way | Exact position | Full detail | Server work | Main weakness |
|---|---|---|---|---|
| A. Existing 2048 px preview placed by 4 corners | **No** (up to hundreds of metres or more) | No | None | Fails the requirement |
| B. Preview warped to EPSG:3857, image source | Yes, within about 0.35 preview pixels | No | One warp per file | Blurry when zoomed in |
| C. B, plus a warped picture for the current view through `updateImage` | Yes, within about one screen pixel | Yes | One warp per view change | Empty edges while panning |
| D. XYZ tiles warped to EPSG:3857 | Yes | Yes | One warp per tile, or tiles made at upload | Most server work; low zooms need overviews |
| E. COG in the browser with deck.gl-raster | Yes, by its 0.125 px error limit | Yes | Conversion to COG | Before 1.0, second large library, polar not tested |

- B is a good first step for C or D, because the bounds and the warp are needed in all three.
- Points in favour of MapLibre: beautiful vector basemaps, smooth zoom, globe view, types included, very active project.
- Points against MapLibre for this task: it cannot reproject images, it needs WebGL2, it is large, and the flat view must stay as a fallback.

### Gaps
- The time for one `gdalwarp` window from a 5 GB file was not measured. It decides between C and D.
