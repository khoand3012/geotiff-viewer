# OpenLayers for showing one georeferenced image on a world map (state at 28 December 2026)

How to read the evidence labels:
- **[Sourced]** = stated in documentation, a registry, release notes or a GitHub issue.
- **[Code]** = read by the researcher in the OpenLayers v10.11.0 source code. It is not always documented, so it can change.
- **[Local test]** = run by the researcher on 28 Dec 2026. It is not a published source.
- Items under "Inferences" are the researcher's own reasoning.

OpenLayers was not installed and no map was rendered. Nothing here is a visual or speed test.

## Summary: ways to put the image on the map with OpenLayers

### Takeaway
OpenLayers can place an image that is in almost any CRS, and it can also show the whole map in the image's CRS. Four designs fit this project. Designs 1, 2 and 3 use only Canvas 2D. Design 4 also stays on Canvas 2D, but only with the older `XYZ`/`TileImage` source classes.

### Cited Findings

| Design | Who warps the pixels | Full detail? | Server work | Main limits |
|---|---|---|---|---|
| 1. `ImageStatic` with the 2048 px preview and `projection` = image CRS | Browser | No, 2048 px only | None for north-up files | North-up only; needs proj4js — [ImageStatic code](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/ImageStatic.js) |
| 2. `ol/source/Image` with a custom `loader` that calls a "bbox + size in EPSG:3857" endpoint | Server | Yes | New warp endpoint | One request for each view; no refresh during pan or zoom — [Image source code](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/Image.js) |
| 3. `XYZ` source with server tiles already in EPSG:3857 | Server | Yes | New warp tile endpoint | None special to OpenLayers — [XYZ code](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/XYZ.js) |
| 4. `XYZ` source with a custom `tileGrid` in the image CRS; each tile is an unwarped pixel window | Browser | Yes | Small: map z/x/y to the window that the server can already cut | Square pixels and north-up only, unless a custom projection is used — [TileImage code](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/TileImage.js), [non-square pixel comment](https://github.com/openlayers/openlayers/issues/12768) |

### Inferences
- Design 3 is the least risky. GDAL does the CRS work (all CRS, datum grids, rotation), the browser only draws normal tiles, and the same tiles would work in other map libraries.
- Design 4 is the special strength of OpenLayers: full detail without a server warp.
- With designs 2 and 3 and an EPSG:3857 view, proj4js is not needed in the browser. The server can send the bounds in EPSG:3857.

### Gaps
- No design was built or timed.

## 1. Version, licence, maintenance, types and size

### Takeaway
The current version is `ol` 10.11.0 (4 October 2026), BSD-2-Clause, very active, with bundled TypeScript types. A minimal image-on-basemap bundle is about 72 kB gzip, or about 127 kB with proj4js.

### Cited Findings
- [Sourced] Latest version 10.11.0, published 2026-10-04. Licence BSD-2-Clause — [npm registry](https://registry.npmjs.org/ol)
- [Sourced] Recent minor releases: 10.7.0 (2025-11-04), 10.8.0 (2026-02-11), 10.9.0 (2026-04-15), 10.10.0 (2026-07-27), 10.11.0 (2026-10-04). Version 10.0.0 was published on 2024-07-27 — [npm registry](https://registry.npmjs.org/ol)
- [Sourced] The repository is not archived. Last push 2026-12-27; 12,715 stars; 905 open issues (GitHub counts pull requests in this number) — [GitHub API](https://api.github.com/repos/openlayers/openlayers)
- [Sourced] 5,093,323 npm downloads from 27 Nov to 26 Dec 2026 — [npm downloads API](https://api.npmjs.org/downloads/point/last-month/ol)
- [Sourced] The package includes auto-generated `.d.ts` files — [README](https://github.com/openlayers/openlayers/blob/v10.11.0/README.md)
- [Sourced] The package is an ES module and marks only `proj.js` and `ol.css` as having side effects, so bundlers can remove unused modules. Dependencies: `pbf`, `rbush`, `earcut`, `geotiff ^3.1.0-beta.0`, `zarrita`, `@types/rbush` — [npm registry](https://registry.npmjs.org/ol/latest)
- [Sourced] An official Vite starter exists — [ol-vite](https://github.com/openlayers/ol-vite)

Bundle sizes, measured with the bundlejs.com service (esbuild, minified + gzip) on 28 Dec 2026:

| Content | Minified | Gzip |
|---|---|---|
| Map, View, Tile layer, Image layer, OSM, ImageStatic | 243 kB | **71.8 kB** — [bundlejs](https://deno.bundlejs.com/?q=ol@10.11.0/Map.js,ol@10.11.0/View.js,ol@10.11.0/layer/Tile.js,ol@10.11.0/layer/Image.js,ol@10.11.0/source/OSM.js,ol@10.11.0/source/ImageStatic.js) |
| The same + ImageTile source + `ol/proj/proj4` + proj4 2.23.1 | 407 kB | **127 kB** — [bundlejs](https://deno.bundlejs.com/?q=ol@10.11.0/Map.js,ol@10.11.0/View.js,ol@10.11.0/layer/Tile.js,ol@10.11.0/layer/Image.js,ol@10.11.0/source/OSM.js,ol@10.11.0/source/ImageStatic.js,ol@10.11.0/source/ImageTile.js,ol@10.11.0/proj/proj4.js,proj4@2.23.1) |
| proj4 2.23.1 alone | 139 kB | 48.1 kB — [bundlejs](https://deno.bundlejs.com/?q=proj4@2.23.1) |
| ol-mapbox-style 13.12.0 (needed only for vector basemap styles) | 590 kB | 171 kB — [bundlejs](https://deno.bundlejs.com/?q=ol-mapbox-style@13.12.0) |
| maplibre-gl, latest, same tool, for comparison | 1.04 MB | 276 kB — [bundlejs](https://deno.bundlejs.com/?q=maplibre-gl) |

### Inferences
- The release rhythm is about one minor version every 2 to 4 months.
- `geotiff` and `zarrita` are installed with `ol`, but they enter the bundle only if the GeoTIFF or GeoZarr source is imported. The 72 kB result supports this.
- The ol-mapbox-style number probably includes the parts of `ol` that it imports. Do not simply add it to the 72 kB.

### Gaps
- The real Vite bundle size in this project was not measured. The small CSS file `ol.css` is not included.

## 2. View projection: can the map be in the image's CRS?

### Takeaway
Yes. This is a core feature. The view can use UTM, a national grid or a polar CRS, and a normal EPSG:3857 basemap is warped into it in the browser. The projection definitions can come from our own server, so no outside lookup service is needed.

### Cited Findings
- [Sourced] The official example shows OSM (EPSG:3857) in views such as EPSG:27700 (British grid), EPSG:23032 (UTM 32N), EPSG:3413 (Arctic polar) and Mollweide — [Raster Reprojection example](https://openlayers.org/en/latest/examples/reprojection.html)
- [Code] Built in without proj4js: EPSG:3857, EPSG:4326 and the UTM zones. The UTM file says the functions are "approximate" and not for use far outside a zone — [utm.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/proj/utm.js)
- [Local test] The built-in UTM code was compared with GDAL 3.13.4 for zone 32N at latitude 50. The difference was under 1 mm inside the zone and 1 degree outside it, 2 mm at 3 degrees outside, 0.27 m at 9 degrees outside, and 35 m at 21 degrees outside. proj4js 2.23.1 matched GDAL to the millimetre at all points tested. So the built-in UTM code is good enough for normal UTM images.
- [Code] Any other CRS needs proj4js: call `proj4.defs(code, definition)` and then `register(proj4)` — [proj4.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/proj/proj4.js)
- [Sourced] proj4js accepts proj strings, WKT strings and PROJJSON objects — [proj4js README](https://github.com/proj4js/proj4js/blob/master/README.md)
- [Code] **The default network lookup has changed.** `fromProjectionCode('EPSG:xxxx')` now downloads WKT from `spatialreference.org`, not from epsg.io or MapTiler. `fromEPSGCode`, `setEPSGLookup` and `epsgLookupMapTiler` are deprecated — [proj4.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/proj/proj4.js). The change came in 10.8.0 — [release notes](https://github.com/openlayers/openlayers/releases/tag/v10.8.0)
- [Code] The lookup can be replaced with our own function: `setProjectionCodeLookup(async code => definition)` — [proj4.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/proj/proj4.js)
- [Code] `fromProjectionDefinition(def)` accepts a definition with no code. It is exported but not marked as public API — [proj4.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/proj/proj4.js)
- [Code] `register()` does not set the projection's `extent`. OpenLayers then guesses a very large extent (half the world's width in every direction) — [tilegrid.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/tilegrid.js)
- [Sourced] A user reported that OSM warped into Robinson, with no extent set, used much CPU and ran out of memory. Setting the extent fixed it. A maintainer wrote that "setting the projection's extent is always a good idea" — [issue 17307](https://github.com/openlayers/openlayers/issues/17307)
- [Sourced] The official "reprojection by code" example computes the extent from the CRS's area of use and handles areas that cross the date line — [example code](https://github.com/openlayers/openlayers/blob/v10.11.0/examples/reprojection-by-code.js)
- [Sourced] proj4js has built-in 7-parameter (Helmert) shifts for many datums. Exact grid shifts need a `.gsb` or `.tif` grid file that the application loads itself — [proj4js README](https://github.com/proj4js/proj4js/blob/master/README.md)

### Inferences
- The server already runs GDAL. It can return the CRS as WKT, PROJJSON or a proj string together with the area of use. Then the app makes no CRS call to a third party. This is better for privacy and for offline use.
- For datums that need a grid file, a browser warp can be some metres different from GDAL. The size depends on the datum. If "exact position" is a hard requirement, let GDAL do the transform.
- proj4js has a fixed list of projection methods ([projs.js](https://github.com/proj4js/proj4js/blob/master/projs.js)). "ANY CRS" cannot be promised with a browser-only design. A server warp covers more.
- A basemap warped into UTM has slightly soft or tilted labels, because the labels are part of the raster picture.

### Gaps
- No published list of EPSG codes that proj4js fails on was found.
- Not tested: whether every WKT that GDAL writes can be read by proj4js.

## 3. Client-side raster reprojection: method, accuracy, limits

### Takeaway
OpenLayers covers the target area with triangles and draws each one with a linear approximation. The error limit is 0.5 pixel by default. That is good for display. There is no published accuracy study, and past versions had visible bugs in this area.

### Cited Findings
- [Sourced] The target raster is divided into triangles, and pixels in a triangle are mapped with an affine transform. The process measures the error and divides again until the threshold is met. Default threshold: 0.5 pixel — [Raster reprojection tutorial](https://openlayers.org/doc/tutorials/raster-reprojection.html)
- [Sourced] The source resolution is chosen to give a pixel mapping close to 1:1 — [tutorial](https://openlayers.org/doc/tutorials/raster-reprojection.html)
- [Code] Subdivision has a safety limit (`MAX_SUBDIVISION = 10` for each 256 x 256 area). In extreme cases the 0.5 pixel goal may not be met — [Triangulation.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/Triangulation.js)
- [Code] Tile sources of the `TileImage`/`XYZ` family have the option `reprojectionErrorThreshold` — [TileImage.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/TileImage.js). Single-image sources always use 0.5 — [reproj/Image.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/Image.js)
- [Code] For single images, every new view extent or zoom makes a new warped canvas of the size of the visible part. The image itself is loaded only once — [source/Image.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/Image.js)
- [Sourced] Data can appear in a second, wrong place because some inverse transforms also return values outside the valid area. The recommended fix is to set an `extent` on the layer — [tutorial](https://openlayers.org/doc/tutorials/raster-reprojection.html)
- [Sourced] Non-square pixels: a maintainer says a tile grid cannot have different x and y resolutions; this needs a projection transform — [issue 12768](https://github.com/openlayers/openlayers/issues/12768). A GeoTIFF with non-square pixels and few pixels gave uneven column widths — [issue 15579](https://github.com/openlayers/openlayers/issues/15579)
- [Code] `ImageStatic` does support different x and y resolutions — [static.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/static.js)

Which sources can be warped in the browser:

| Source | Warp method | Needs WebGL for the warp? |
|---|---|---|
| `ImageStatic`, `ImageWMS`, `ol/source/Image` with a loader | Canvas 2D — [reproj/Image.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/Image.js) | No |
| `XYZ`, `OSM`, `TileWMS`, other `TileImage` children | Canvas 2D — [reproj/Tile.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/Tile.js) | No |
| `ImageTile` (the newer class), `DataTile`, `GeoTIFF` | WebGL — [reproj/DataTile.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/DataTile.js) | **Yes** |

### Inferences
- The 0.5 pixel limit applies to screen pixels at the current zoom, because the source resolution is matched to the screen. The error in metres gets smaller as the user zooms in.
- This limit covers only the triangle approximation. Errors from the CRS definition or datum shift are separate and can be larger.
- A 2048 px picture shown very small can look rough, because the browser uses simple smoothing and there are no smaller versions of the picture.

### Gaps
- No official accuracy or speed benchmark was found.

## 4. Custom loader: can our own "bbox + size" endpoint be used?

### Takeaway
Yes. `ol/source/Image` accepts a public `loader` function that gets the extent, resolution and pixel ratio, and returns an image. This fits a server warp endpoint well.

### Cited Findings
- [Code] Signature: `loader(extent, resolution, pixelRatio)`. It returns an image, or an object `{image, extent, resolution, pixelRatio}`, or a promise. If the returned picture does not match the request, the loader must return the real values — [Image.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/Image.js)
- [Code] **Trap:** a loader with zero declared parameters is treated as a static image and is never called again — [source/Image.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/Image.js)
- [Code] The built-in WMS loader is a good model. It asks for an area 1.5 times the view (`ratio`), so small pans need no new request — [wms.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/wms.js)
- [Code] The image layer does not ask for a new image while the user is panning or zooming, or during animation. The old picture is moved and scaled until the movement ends — [canvas/ImageLayer.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/renderer/canvas/ImageLayer.js)
- [Code] Events `imageloadstart`, `imageloadend` and `imageloaderror` can drive a loading message — [source/Image.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/Image.js)
- [Code] For tiles, `ol/source/ImageTile` accepts a `url` template, a `url` function or a `loader(z, x, y, options)` with an abort signal — [ImageTile.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/ImageTile.js), [DataTile.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/DataTile.js)

A minimal loader (sketch, not run):

```ts
new ImageSource({
  projection: 'EPSG:3857',
  loader: async (extent, resolution, pixelRatio) => {
    const width = Math.round(((extent[2] - extent[0]) / resolution) * pixelRatio);
    const height = Math.round(((extent[3] - extent[1]) / resolution) * pixelRatio);
    const image = new Image();
    image.src = `/api/images/ID/warp?bbox=${extent.join(',')}&width=${width}&height=${height}`;
    await image.decode();
    return {image, extent, pixelRatio};
  },
});
```

### Inferences
- Size limit: a large or high-density screen needs more than 2048 px on one side, and a ratio of 1.5 makes it larger. The loader must reduce the size and return the real `resolution`, or the server limit must be higher.
- Tiles are safer than one picture for each view: they can be cached, they fill in step by step, and each request is small.
- The single-image loader gets no abort signal. Old requests continue on the server unless the application cancels them itself.

### Gaps
- None important.

## 5. Rotated or sheared geotransforms

### Takeaway
`ImageStatic` supports only a north-up rectangle. Rotated files need a server warp (simplest), or a custom projection in the browser. Only the GeoTIFF source handles a rotated file by itself.

### Cited Findings
- [Code] `ImageStatic` takes only `imageExtent` = [left, bottom, right, top] — [ImageStatic.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/ImageStatic.js)
- [Sourced] A maintainer confirmed that rotation "is not directly supported". Workarounds in the thread: draw the rotated picture on a canvas first, or define a custom projection that includes the rotation — [issue 4949](https://github.com/openlayers/openlayers/issues/4949). A later request about rotation is still open — [issue 12977](https://github.com/openlayers/openlayers/issues/12977)
- [Code] The `GeoTIFF` source reads the `ModelTransformation` tag and builds a transform matrix, so rotated GeoTIFFs are handled there — [GeoTIFF.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/GeoTIFF.js)
- [Code] `transformMatrix` is a property of the parent class `DataTile`. It is not a constructor option and not marked as public API — [DataTile.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/DataTile.js)
- [Sourced] Custom transform functions can be added with `addCoordinateTransforms()` — [Custom Tiled WMS example](https://openlayers.org/en/latest/examples/wms-custom-proj.html)

### Inferences
- One custom "pixel projection" could solve rotation, shear, non-square pixels and any CRS together: image coordinates = pixels, transform = geotransform + CRS to EPSG:3857. This uses public API, but it needs careful tests.
- `gdalwarp` on the server handles all these cases without special browser code.

### Gaps
- The custom projection idea was not tested.

## 6. Transparency, opacity, sharp pixels and maximum zoom

### Takeaway
All four are supported with simple options.

### Cited Findings
- [Code] Opacity is a layer property and is drawn with the canvas `globalAlpha`. Transparent pixels in the picture stay transparent, because the picture is drawn with `drawImage` — [canvas/ImageLayer.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/renderer/canvas/ImageLayer.js)
- [Code] `interpolate: false` on the source gives nearest-neighbour drawing (sharp pixels). The default is smooth — [ImageStatic.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/ImageStatic.js)
- [Sourced] Firefox still smooths when it makes a picture smaller, even with smoothing off. This changes pixel values in warped images. A pull request with a workaround is still open — [pull request 14099](https://github.com/openlayers/openlayers/pull/14099)
- [Code] The view's default maximum zoom is 28. `maxZoom` or `minResolution` can change it — [View.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/View.js)
- [Code] The OSM source has tiles up to zoom 19 by default — [OSM.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/OSM.js)

### Inferences
- Zoom 28 is about 0.6 mm per pixel at the equator, so zoom is not a limit for real images. After zoom 19 the basemap is only enlarged and looks soft. The image stays sharp.
- `interpolate` is set when the source is created. To switch it, make a new source, as the official [image reprojection example](https://github.com/openlayers/openlayers/blob/v10.11.0/examples/reprojection-image.js) does.

### Gaps
- Not tested: thin light or dark lines at the edges of warped transparent tiles.

## 7. Is WebGL (a GPU) needed?

### Takeaway
No, not for a normal raster map. The standard tile and image layers draw with Canvas 2D. But the newer `ImageTile` source and the `GeoTIFF` source need WebGL when they are reprojected.

### Cited Findings
- [Code] `ol/layer/Tile` and `ol/layer/Image` use the canvas renderers — [canvas/TileLayer.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/renderer/canvas/TileLayer.js), [canvas/ImageLayer.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/renderer/canvas/ImageLayer.js)
- [Code] The warp for `DataTile` children gets a `webgl` context and uses it with no check for a missing context — [reproj/DataTile.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/DataTile.js), [glreproj.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/glreproj.js)
- [Sourced] Errors from the GeoTIFF/WebGL path are reported as hard to catch (open since 2023) — [issue 14926](https://github.com/openlayers/openlayers/issues/14926)

### Inferences
- On a machine without WebGL (some virtual desktops, remote sessions or locked-down browsers), `XYZ` + `ImageStatic` should still work, but a reprojected `ImageTile` would fail. If the browser must warp tiles, use `XYZ`, not `ImageTile`.
- If the tiles already match the view projection, `ImageTile` needs no warp and no WebGL.

### Gaps
- Not tested on a machine without a GPU.

## 8. React and automated tests

### Takeaway
There is no wrapper in the official documentation that was checked. A small `useEffect` component is enough. In jsdom, a real map cannot be drawn; mock `ol` in unit tests and use a real browser for map tests.

### Cited Findings
- [Code] `new Map({target})` connects to an element, `setTarget()` changes it, and disposing the map calls `setTarget(null)` — [Map.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/Map.js)
- [Code] The Map constructor creates a `ResizeObserver` — [Map.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/Map.js)
- [Sourced] `rlayers` 3.10.0 (2026-11-02, ISC) is a third-party React wrapper. It needs React 18 or later and exactly `ol` 10.11.0 — [npm registry](https://registry.npmjs.org/rlayers/latest)
- [Sourced] OpenLayers tests itself with Vitest, plus Playwright and Puppeteer as development tools; it has separate "browser", "node" and "rendering" test sets — [package.json](https://github.com/openlayers/openlayers/blob/v10.11.0/package.json)
- [Sourced] Since 10.3, importing from `ol/layer` (the file that exports all layers) failed in tests with "Worker is not defined". The advice is to import single files such as `ol/layer/Tile` — [issue 16436](https://github.com/openlayers/openlayers/issues/16436). In 10.11 one WebGL worker is loaded only when needed — [release notes](https://github.com/openlayers/openlayers/releases/tag/v10.11.0)
- [Sourced] Jest users often have problems because `ol` contains only ES modules. Maintainers plan no change — [issue 14285](https://github.com/openlayers/openlayers/issues/14285)

### Inferences
- Vitest reads ES modules directly, so the Jest problem should not occur in this Vite project.
- jsdom has no `ResizeObserver` and no real canvas. A unit test that creates a real `Map` needs a stub. It is cleaner to put the map in one component and mock that component.
- Pure functions (projection registration, extent and tile grid calculation) need no DOM and are easy to test. Compare the results with GDAL.
- React 19 StrictMode runs effects twice in development. The cleanup function must call `map.setTarget(undefined)` or `map.dispose()`, or two maps appear.

### Gaps
- No official guide for jsdom or React was found. The jsdom behaviour above was not run.

## 9. Basemap types

### Takeaway
Raster tiles are the natural choice in OpenLayers. Vector tiles and PMTiles work with extra packages, but the result is less exact than in MapLibre.

### Cited Findings
- [Code] Raster XYZ and OSM sources are built in — [XYZ.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/XYZ.js), [OSM.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/OSM.js)
- [Sourced] OpenStreetMap's tile servers now require a Referer header, so OpenLayers 10.8 added a `referrerPolicy` option — [10.8.0 release notes](https://github.com/openlayers/openlayers/releases/tag/v10.8.0)
- [Sourced] `ol-mapbox-style` 13.12.0 (2026-12-24, BSD-2-Clause) loads Mapbox and MapLibre styles — [npm registry](https://registry.npmjs.org/ol-mapbox-style/latest), [README](https://github.com/openlayers/ol-mapbox-style)
- [Sourced] It cannot use the style's own glyph fonts (PBF/SDF). It uses web fonts, and by default gets them from Fontsource — [README](https://github.com/openlayers/ol-mapbox-style). Users complained about these third-party requests — [issue 1030](https://github.com/openlayers/ol-mapbox-style/issues/1030)
- [Sourced] `ol-pmtiles` 2.0.2 (2025-02-21, BSD-3-Clause) reads raster and vector PMTiles — [npm registry](https://registry.npmjs.org/ol-pmtiles/latest), [README](https://github.com/protomaps/PMTiles/tree/main/openlayers)
- [Sourced] Vector tile layers can be reprojected since 10.7 — [10.7.0 release notes](https://github.com/openlayers/openlayers/releases/tag/v10.7.0). An open bug shows broken drawing near the antipodes — [issue 17502](https://github.com/openlayers/openlayers/issues/17502)

### Inferences
- If the basemap must work offline or without third-party calls, a self-hosted raster XYZ set or a raster PMTiles file is the simplest with OpenLayers.

### Gaps
- Basemap providers, their prices and their terms were not in scope.

## 10. Antimeridian and polar areas

### Takeaway
Web Mercator cannot show the poles: it ends at about 85.0511 degrees (not 85.06). OpenLayers can avoid this with a polar view. Images that cross the 180 degree line need special care.

### Cited Findings
- [Code] EPSG:3857 is a square with half-width pi x 6378137 m — [epsg3857.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/proj/epsg3857.js). [Local test] This gives a latitude limit of 85.0511 degrees.
- [Sourced] The official example has an Arctic view (EPSG:3413) with a NASA polar layer — [Raster Reprojection example](https://openlayers.org/en/latest/examples/reprojection.html)
- [Code] When the target projection can wrap in x (such as EPSG:3857), the warp allows x values outside the world extent. The triangle code also looks for source areas that cross the world edge — [reproj/Image.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/Image.js), [Triangulation.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/reproj/Triangulation.js)
- [Code] The image layer renderer has no code to repeat an image in neighbouring world copies. Tile sources have a `wrapX` option — [canvas/ImageLayer.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/renderer/canvas/ImageLayer.js), [ImageTile.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/ImageTile.js)
- [Sourced] `wrapX` for GeoTIFF does not work in an EPSG:4326 view (open) — [issue 15719](https://github.com/openlayers/openlayers/issues/15719)

### Inferences
- An EPSG:3857 basemap has no data past 85.0511 degrees. In a polar view it leaves a hole around the pole, unless a polar basemap is used.
- For an image that crosses 180 degrees: give the server warp or the extent continuous x values (for example 170 to 190 degrees), and test it. A bounding box from -180 to 180 would zoom out to the whole world.

### Gaps
- Drawing of an image that crosses the antimeridian was not tested, and no clear official text was found.

## 11. Known problems and user complaints

### Takeaway
The main complaints are the learning curve, soft vector basemaps, and repeated bugs in raster reprojection. Maintainers answer and usually fix the reprojection bugs fast.

### Cited Findings
- [Sourced] Reprojection regressions: tiles broken in 10.2.0 ([issue 16218](https://github.com/openlayers/openlayers/issues/16218), closed in 2 days); GeoTIFF warp wrong after 10.2 ([issue 17055](https://github.com/openlayers/openlayers/issues/17055), closed); white tiles after fast zooming ([issue 17219](https://github.com/openlayers/openlayers/issues/17219), closed in 5 days)
- [Sourced] Still open: high-density tiles warp incorrectly when the source has no tile pixel ratio ([issue 16278](https://github.com/openlayers/openlayers/issues/16278)); a reprojected XYZ source does not refresh ([issue 11326](https://github.com/openlayers/openlayers/issues/11326))
- [Sourced] Vector basemaps: lines are blurry between zoom levels in the default `hybrid` mode. The `vector` mode is sharp, but the user found it "visibly slower" — [issue 13710](https://github.com/openlayers/openlayers/issues/13710). A user who compared it with MapLibre reported the same loss of quality; part of the cause was a missing `maxZoom` setting — [issue 15060](https://github.com/openlayers/openlayers/issues/15060)
- [Sourced] A tile provider says that its styles look somewhat different in OpenLayers than in MapLibre GL — [Stadia Maps docs](https://docs.stadiamaps.com/vector)
- [Sourced] ol-mapbox-style does not support all style properties. Users ask for a list of what is missing — [issue 339](https://github.com/openlayers/ol-mapbox-style/issues/339)
- [Sourced, weak: blog] A comparison article calls the learning curve steep and recommends OpenLayers when non-standard projections are needed — [sumguy.com](https://sumguy.com/leaflet-vs-maplibre-vs-openlayers/). This was read as a search summary only.

### Inferences
- Lock the exact `ol` version, and add a browser test that checks the image position before each upgrade. Minor versions have changed the warp code.
- With server-warped EPSG:3857 tiles and an EPSG:3857 view, the browser does no warp, so this whole group of bugs is avoided.
- The vector quality complaints do not matter if the basemap is raster.

### Gaps
- No reliable 2026 survey of developer opinion was found.
