# Browser-side approaches to displaying GeoTIFF images (state at 25 December 2026)

Method note: versions and dates were read from the npm registry and GitHub API on 2026-12-25. "Code reading" marks a finding taken from library source, not from documentation. Nothing was installed or benchmarked. All items under "Inferences" are the researcher's own reasoning.

## 1. Which browsers can natively display TIFF/GeoTIFF in an img element?

### Takeaway
Only Safari. A React app cannot point `<img>` at a GeoTIFF and expect it to work in Chrome, Edge or Firefox; something must convert or decode the file.

### Cited Findings
- MDN lists Safari as the only browser with native TIFF support; other browsers need libraries or add-ons — [MDN image types guide](https://developer.mozilla.org/en-US/docs/Web/Media/Guides/Formats/Image_types)
- MDN advises against TIFF for web content and recommends WebP, AVIF, JPEG or PNG for display. It suggests TIFF only as a download format — [MDN](https://developer.mozilla.org/en-US/docs/Web/Media/Guides/Formats/Image_types)
- MDN's TIFF table lists only 1-, 4- and 8-bit components, and says TIFF readers need only support the first image in a file — [MDN](https://developer.mozilla.org/en-US/docs/Web/Media/Guides/Formats/Image_types)

### Inferences
- Even in Safari, native display would not provide a controlled 16-bit stretch, band selection or NoData transparency. It is not a usable product path.

### Gaps
- No authoritative statement was found on Safari's limits for 16-bit, float, more than 4 bands, or very large TIFFs.
- No dedicated caniuse table for TIFF could be retrieved. The browser-support claim rests on MDN.

## 2. How do the browser libraries work, and are they maintained?

### Takeaway
geotiff.js and OpenLayers are active and are the strongest general choices. OpenLayers has explicit source-code handling for a GeoTIFF with no georeferencing (this was not checked for georaster-layer-for-leaflet). deck.gl-raster is developing fast but expects a tiled file with a CRS. The Leaflet GeoTIFF layer is slow-moving.

### Cited Findings

| Library | Latest stable (date) | Status and key constraint |
|---|---|---|
| geotiff.js (`geotiff`) | 3.0.5 (2026-03-11); 3.1.0-beta.0 (2026-03-30) | Repo active Dec 2026. MIT. [npm](https://www.npmjs.com/package/geotiff), [releases](https://github.com/geotiffjs/geotiff.js/releases) |
| OpenLayers (`ol`) | 10.11.0 (2026-10-04) | Very active. BSD-2. Its GeoTIFF source depends on `geotiff ^3.1.0-beta.0`, a beta range. [npm](https://www.npmjs.com/package/ol) |
| georaster-layer-for-leaflet | 4.1.2 (2025-08-30) | Last push Sept 2025. Declares peer `leaflet ^1.7.1`. [npm](https://www.npmjs.com/package/georaster-layer-for-leaflet) |
| georaster (its parser) | 1.6.0 (2023-08-01) | Last push Aug 2023. Depends on old `geotiff 1.0.0-beta.13`. [npm](https://www.npmjs.com/package/georaster) |
| @developmentseed/deck.gl-geotiff and deck.gl-raster | 0.10.0 (2026-11-09) | Active, pre-1.0. MIT. Needs deck.gl ^9.4. [npm](https://www.npmjs.com/package/@developmentseed/deck.gl-geotiff) |
| @geomatico/maplibre-cog-protocol | 0.10.0 (2026-09-18) | Active, pre-1.0. MIT. EPSG:3857 COGs only. [npm](https://www.npmjs.com/package/@geomatico/maplibre-cog-protocol) |
| gdal3.js (WASM GDAL) | 2.8.1 (2024-02-22); 3.0.0-beta.4 (2026-05-04) | Stable release nearly 3 years old; v3 in beta. LGPL-2.1-or-later. [npm](https://www.npmjs.com/package/gdal3.js) |
| OpenSeadragon | 6.1.1 (2026-09-09) | Active. BSD-3. [releases](https://github.com/openseadragon/openseadragon/releases) |
| geotiff-tilesource (OpenSeadragon plugin) | 2.3.2 (2026-04-28) | Small project (46 GitHub stars). Uses `geotiff ^2.1.2`, not v3. [npm](https://www.npmjs.com/package/geotiff-tilesource), [repo](https://github.com/pearcetm/GeoTIFFTileSource) |
| Leaflet | 1.9.4 (2023-05-18); 2.0.0-beta.6 (2026-12-03) | v2 still in beta. [npm](https://www.npmjs.com/package/leaflet) |
| UTIF.js (`utif`) | 3.1.0 (2019-06-18) | npm package is old. [npm](https://www.npmjs.com/package/utif) |

**geotiff.js**
- Opens a URL, an ArrayBuffer, or a Blob/File. Supports stripped and tiled layouts, integer and float types, and optional Web Worker decoding. `readRGB` converts greyscale, palette, CMYK, YCbCr and CIELab to RGB — [README](https://github.com/geotiffjs/geotiff.js/blob/master/README.md)
- With a File/Blob it reads only the requested byte slices, using `file.slice()` (code reading) — [filereader.js](https://github.com/geotiffjs/geotiff.js/blob/master/src/source/filereader.js)
- The file-level `readRasters` picks the best overview for a requested width/height; the README calls this experimental — [README](https://github.com/geotiffjs/geotiff.js/blob/master/README.md)

**OpenLayers GeoTIFF source with WebGL tile layer**
- Accepts `url` or `blob`, and optional external `overviews`, `bands`, `min`, `max` and `nodata` — [GeoTIFF.js source, v10.11.0](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/GeoTIFF.js)
- An official example renders a COG from a Blob in a WebGL tile layer — [example](https://openlayers.org/en/latest/examples/cog-blob.html)

**georaster-layer-for-leaflet**
- Extends Leaflet's GridLayer, does not need WebGL, and uses proj4 for "nearly all projections". Default `resolution` is 32 samples per tile side; 256 is optimal for a 256 px tile — [README](https://github.com/GeoTIFF/georaster-layer-for-leaflet)
- By default georaster reads and parses a File or ArrayBuffer completely at full resolution. `readOnDemand: true` defers this — [georaster README](https://github.com/GeoTIFF/georaster)

**deck.gl-raster (Development Seed)**
- Fully client-side COG and Zarr display. The GPU does colour conversion, NoData filtering, palettes and reprojection. Polar projections are untested — [docs intro](https://developmentseed.org/deck.gl-raster/docs/intro/)
- Uses its own reader, `@developmentseed/geotiff`, built on `@cogeotiff/core` rather than geotiff.js — [package README](https://github.com/developmentseed/deck.gl-raster/blob/main/packages/geotiff/README.md)
- Code reading: it throws "GeoTIFF must be tiled to generate a TMS" for untiled files — [tile-matrix-set.ts](https://github.com/developmentseed/deck.gl-raster/blob/main/packages/geotiff/src/tile-matrix-set.ts). The CRS parser throws when the CRS model type is not recognised — [crs.ts](https://github.com/developmentseed/deck.gl-raster/blob/main/packages/geotiff/src/crs.ts)
- The blog announces six numbered releases from v0.3 to v0.10 between March and November 2026 — [release blog](https://developmentseed.org/deck.gl-raster/blog/)

**MapLibre COG protocol**
- COGs must be EPSG:3857; any other projection throws an error. It uses geotiff.js — [README](https://github.com/geomatico/maplibre-cog-protocol)
- Its authors describe "no reprojections, no resamplings", only the GoogleMapsCompatible tile scheme, and CPU (not GPU) symbolisation (undated article about 2024 work) — [Geomatico article](https://geomatico.es/en/serverless-rasters-in-maplibre-the-cog-protocol-extension/)

**gdal3.js**
- Ports GDAL tools including gdal_translate and gdalwarp to WebAssembly. It lists COG as a write-only format, so it can create one. Its own README says a native GDAL binding will be faster where native code is available — [README](https://github.com/bugra9/gdal3.js)

### Inferences
- MapLibre COG protocol and deck.gl-raster should be ruled out as the only viewer, because some files have no CRS.
- WASM GDAL is a converter, not a viewer. Where a local backend already exists, native GDAL there is simpler and faster.
- georaster-layer-for-leaflet carries maintenance risk: an old parser, an old geotiff.js beta, and no declared Leaflet 2 support.

### Gaps
- No independent benchmark comparing these libraries on the same file was found.

## 3. What does reading a COG need, and what happens with a normal GeoTIFF?

### Takeaway
A COG needs internal tiles, overviews, and byte-range access; CORS applies only across origins. A normal striped file without overviews can be opened, but showing the whole image means reading and decoding all of it.

### Cited Findings
- A COG relies on internal tiling, overviews and HTTP range requests. Without that organisation, clients "may download the whole file or large portions of it when only a very small part of the data is actually needed" — [cogeo.org](https://cogeo.org/in-depth.html)
- geotiff.js throws "Server responded with full file" if the server ignores the Range header, unless `allowFullFile` is set (code reading) — [remote.js](https://github.com/geotiffjs/geotiff.js/blob/master/src/source/remote.js). OpenLayers says to use that option only for images small enough to fit in memory — [GeoTIFF.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/GeoTIFF.js)
- Some development servers do not support range requests; `python3 -m http.server` and PHP's built-in server are named — [GeoTIFFTileSource README](https://github.com/pearcetm/GeoTIFFTileSource)
- `Range` is on the CORS safelist (with value restrictions), so a simple range request need not trigger a preflight — [MDN](https://developer.mozilla.org/en-US/docs/Glossary/CORS-safelisted_request_header)
- Real non-COG failure: in OpenLayers a file stored as 1300x1 pixel rows caused thousands of requests and showed almost nothing. A maintainer explained that the tile grid follows the file's block structure — [OpenLayers #16961](https://github.com/openlayers/openlayers/issues/16961) (July 2025, now closed)
- OpenLayers 10.11 code now requests 256x256 blocks for untiled layouts (code reading) — [GeoTIFF.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/GeoTIFF.js)
- Calling geotiff.js `image.readRasters({width: 40, height: 40})` on a large image failed with "Array buffer allocation failed". The maintainer said this is intended: without a window it reads full resolution. File-level `tiff.readRasters()` uses overviews if they exist — [geotiff.js #95](https://github.com/geotiffjs/geotiff.js/issues/95) (2019; check against v3)
- For a 500 MB COG, the georaster-layer maintainer said it should work "as long as the COG has a low-res overviews". He warned that float data can cause memory and array-length problems — [issue #117](https://github.com/GeoTIFF/georaster-layer-for-leaflet/issues/117) (2023)
- Being a COG does not guarantee a fast start: one user reported OpenLayers loading 7.6 MB of headers before first display — [OpenLayers #16274](https://github.com/openlayers/openlayers/issues/16274) (Oct 2024, open; reported before geotiff.js v3)
- geotiff.js v3 loads tags on demand to reduce this cost — [README](https://github.com/geotiffjs/geotiff.js/blob/master/README.md)

### Inferences
- The number that matters is decoded size, not file size. A 500 MB uncompressed 8-bit RGB file is about 167 million pixels (about 12,900 x 12,900). As RGBA for a canvas that is about 667 MB. A compressed 500 MB file decodes to more.
- Uploaded files cannot be assumed to be COGs. Any browser-side path for deep zoom therefore needs either a server conversion step or acceptance of slow, unreliable cases.
- Client-only thumbnails are costly for files without overviews: each thumbnail needs a full decode. In a list of images this repeats per file.
- If the frontend and API share an origin (or use a dev proxy), CORS is not an issue. Range support on the file endpoint still is.

### Gaps
- No published timing or memory figures were found for a several-hundred-MB non-COG file in a current browser.

## 4. What are the limits?

### Takeaway
The hard limits are full-image memory, and canvas and texture dimensions. Codec, 16-bit and NoData support is reasonable, but an automatic good-looking stretch must be built or computed elsewhere.

### Cited Findings

**Memory**
- geotiff.js maintainer: "There will always be images too large to fit in memory"; reading a window is advised instead of the full image. The same thread reports an LZW file reaching about 2.6 GB before failing — [geotiff.js #203](https://github.com/geotiffjs/geotiff.js/issues/203) (2021, still open)

**Compression**
- geotiff.js supports none, PackBits, LZW, Deflate, JPEG, LERC, Zstandard and WebP — [README](https://github.com/geotiffjs/geotiff.js/blob/master/README.md)
- Old-style JPEG (code 6) is rejected, and any unregistered codec throws "Unknown compression method identifier". The default list has no JPEG 2000, JPEG XL, LZMA or CCITT entry; custom decoders can be added (code reading) — [compression/index.js](https://github.com/geotiffjs/geotiff.js/blob/master/src/compression/index.js)
- `@developmentseed/geotiff` supports Deflate, LERC variants, LZW, JPEG, WebP and ZSTD — [README](https://github.com/developmentseed/deck.gl-raster/blob/main/packages/geotiff/README.md)

**16-bit stretch**
- OpenLayers scales values to 0–1 using your `min`/`max`, else statistics stored in the file, else the data type's full range — [GeoTIFF.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/GeoTIFF.js)
- deck.gl-raster's texture code accepts only 8, 16 or 32 bits and 1–4 samples per pixel (code reading) — [texture.ts](https://github.com/developmentseed/deck.gl-raster/blob/main/packages/deck.gl-geotiff/src/geotiff/texture.ts)

**NoData**
- OpenLayers reads NoData from metadata or an override and adds an alpha band — [GeoTIFF.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/GeoTIFF.js)

**Colour**
- OpenLayers' `convertToRGB` defaults to `false`; it must be set to convert YCbCr or CMYK files — [API docs](https://openlayers.org/en/latest/apidoc/module-ol_source_GeoTIFF-GeoTIFFSource.html)

**Canvas and WebGL**
- MDN: most browsers exceed 10,000 x 10,000 px canvases, but iOS is limited to 4,096 x 4,096. Beyond the maximum size or area the canvas is unusable — [MDN canvas](https://developer.mozilla.org/en-US/docs/Web/HTML/Reference/Elements/canvas)
- MDN gives 4096 as the texture size that effectively all systems support, and warns that a 16k desktop limit is not universal. WebGL cannot report available video memory — [MDN WebGL best practices](https://developer.mozilla.org/en-US/docs/Web/API/WebGL_API/WebGL_best_practices)
- Survey data suggests about 83% of WebGL2 devices report 16,384 or more, and about 16% only 4,096–16,382 (derived from cumulative figures; page is undated) — [Web3D Survey](https://web3dsurvey.com/webgl2/parameters/MAX_TEXTURE_SIZE)

### Inferences
- 11-bit or 12-bit satellite data stored as 16-bit, with no statistics in the file, will look almost black in OpenLayers with default settings. A percentile stretch needs pixel statistics from the server or from an overview read.
- A full image cannot safely be one canvas or one texture. Tiling is required for full detail; a downsized picture (for example, longest side 4096 px or less) avoids the limit.

### Gaps
- Current per-browser canvas maximums could not be retrieved.

## 5. Which viewers work for deep zoom with no CRS?

### Takeaway
OpenSeadragon is the simplest fit for pure image zoom. OpenLayers is best if georeferenced files may later go on a map. Leaflet with a simple CRS also works. All three work best with server-made tiles.

### Cited Findings

| Viewer | How it handles no CRS | Input |
|---|---|---|
| OpenSeadragon 6.1.1 | Image viewer, no CRS concept | DZI, IIIF, IIP, Zoomify, TMS, Iris, or a simple image — [class list](https://openseadragon.github.io/docs/OpenSeadragon.TileSource.html) |
| OpenLayers 10.11 | Custom projection with `units: 'pixels'` | One static image — [example](https://openlayers.org/en/latest/examples/static-image.html); Zoomify tiles — [example](https://openlayers.org/en/latest/examples/zoomify.html); GeoTIFF source |
| Leaflet | `CRS.Simple` (named `SimpleCRS` in v2) | One image overlay with bounds — [tutorial](https://leafletjs.com/examples/crs-simple/); tile layers |

- OpenSeadragon says a large image must first be converted to a zooming format. It lists VIPS (`dzsave`, called "fast, robust"), deepzoom.py and GDAL2tiles among the tools — [Creating Zooming Images](https://openseadragon.github.io/examples/creating-zooming-images/)
- OpenSeadragon can also open a single ordinary image with `{type: 'image', url}`, and builds a pyramid in the browser by default — [imagetilesource.js](https://github.com/openseadragon/openseadragon/blob/v6.1.1/src/imagetilesource.js)
- The geotiff-tilesource plugin lets OpenSeadragon read local or remote TIFFs directly. Its README recommends generating tiled, pyramidal TIFFs — [repo](https://github.com/pearcetm/GeoTIFFTileSource)
- OpenLayers' GeoTIFF source falls back to pixel bounds, a top-left origin and relative resolutions when the file has no affine transform (code reading of explicit, commented fallbacks) — [GeoTIFF.js](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/GeoTIFF.js)
- Leaflet gotchas: coordinates are [y, x], and `minZoom` often needs to be negative to fit the image — [tutorial](https://leafletjs.com/examples/crs-simple/)

### Inferences
- A low-cost phasing path: phase 1 shows a server-made JPEG/PNG/WebP in a plain `<img>`; a later phase gives the same server a tile output (DZI or similar) and adds OpenSeadragon. OpenSeadragon's simple-image mode can add pan and zoom to the phase 1 picture with no tiles.
- A plain `<img>` needs no viewer library for phase 1.

### Gaps
- OpenLayers' no-CRS GeoTIFF path was confirmed in source, not by running it. Files with a transform but no CRS, or with ground control points only, need a hands-on test.

## 6. When do practitioners recommend browser decoding, and when server rendering?

### Takeaway
Browser decoding is favoured when files are already COGs on static storage and users change styling interactively. Server rendering is favoured for mixed input, reprojection, and simple clients. This app matches the second case.

### Cited Findings

**For browser decoding**
- No server to run; numeric values are available for colour mapping and analysis. The cost is pre-processing such as pyramid generation (2023, about Zarr rather than GeoTIFF) — [NASA visualization report](https://team-odsi.github.io/zarr-visualization-report/approaches/tradeoffs.html)
- MapLibre COG protocol authors: publish from plain object storage, cut infrastructure, and change palettes or band maths without a round trip (project's own claims) — [README](https://github.com/geomatico/maplibre-cog-protocol)

**For server rendering**
- Tile servers offer standard APIs that work with many clients and accept more input formats. The cost is running the server, and the client receives images rather than data — [NASA report](https://team-odsi.github.io/zarr-visualization-report/approaches/tradeoffs.html)
- TiTiler docs: raster tiles are dense, and map libraries mostly accept only 8-bit PNG, JPEG or WebP, so rescaling is often needed first — [TiTiler, dynamic tiling](https://developmentseed.org/titiler/user_guide/dynamic_tiling/)
- Static tiles are fast and simple to create, but fix the projection and stretch and produce many small files. Dynamic tiling allows user-defined stretch, bands and projection, at the cost of latency and complexity — [TiTiler](https://developmentseed.org/titiler/user_guide/dynamic_tiling/)

### Inferences

| Condition | Points to |
|---|---|
| Uploaded files of unknown layout | Server |
| Thumbnails in a list | Server |
| Some files with no CRS | Server pictures, or a pixel-space viewer |
| Local, single-user app with an existing backend | Server: the "no server to run" benefit does not apply |
| Interactive stretch, band maths or pixel values | Browser decoding, or a dynamic tile server |
| Large public archive already stored as COGs | Browser decoding |

- For the described app, server-made thumbnails and one downsized full-image picture are the lower-risk choice. Browser decoding becomes worth revisiting if users need interactive stretch or band changes. Even then, the server should first convert uploads to COG.

### Gaps
- No primary source was found that directly compares both approaches for small, local, single-user apps. The conclusion is reasoned from the constraints above.
- Several sources favouring one approach are written by the makers of the related tool.
