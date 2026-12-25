# Server-side approaches to displaying GeoTIFF images on the web

Research date: 2026-12-25. Items marked "(source code)" were read directly from the project's repository on that date. Items under "Inferences" are reasoning, not sourced facts, and nothing here was tested by running it.

**Versions seen (PyPI, 2026-12-25):** titiler.core 2.5.0 on PyPI ([PyPI](https://pypi.org/project/titiler.core/)), with 2.5.1 dated 2026-12-04 in the [changelog](https://raw.githubusercontent.com/developmentseed/titiler/main/CHANGES.md); [rio-tiler 9.6.1](https://pypi.org/project/rio-tiler/) (2026-12-09; 10.0.0 is in beta, [10.0.0b6, 2026-12-17](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/CHANGES.md)); [rio-cogeo 7.0.4](https://pypi.org/project/rio-cogeo/) (2026-10-09); [rasterio 1.5.2](https://pypi.org/project/rasterio/) (2026-09-30, needs Python >= 3.12); [GDAL 3.13.4](https://pypi.org/project/gdal/) (2026-12-11).

## 1. What are the common server-side patterns and their trade-offs?

### Takeaway
There are four patterns: static previews, pre-generated tiles, dynamic tiles, and OGC map servers. For a local single-user app, static previews are the least work and the fastest to load, but cannot show full detail; dynamic tiling is the natural second step because it reuses FastAPI and rasterio.

### Comparison (synthesis; sources are in the findings below)

| Pattern | How it works | Set-up | Extra storage | Latency | Detail | Files with no CRS |
|---|---|---|---|---|---|---|
| Static previews (PNG/JPEG/WebP) | One reduced read at upload, saved as a normal image | Lowest | Very small | Lowest when viewing; cost paid once at upload | Limited to preview size | Works: pixels only |
| Pre-generated tiles (XYZ folder, DZI, MBTiles, PMTiles) | Whole pyramid cut at upload | Medium: job + tile viewer | High: many files, or one archive | Low when viewing; longest upload step | Full | Works with `raster` profile or DZI; not with Web Mercator |
| Dynamic tiles (rio-tiler, TiTiler) | Each tile read and encoded on request | Medium: tile endpoint + tile viewer; needs overviews to be fast | Overviews or a COG copy | Higher per tile; can be cached | Full, and stretch/bands can change | rio-tiler `ImageReader` works; TiTiler default does not fit |
| OGC services (GeoServer, MapServer, QGIS Server) | Separate map server renders WMS/WMTS | Highest: another service to run | Overviews recommended | Render per request | Full | Poor fit: requests are CRS-based |

### Cited Findings

**Static previews**
- STAC best practices recommend generating a thumbnail if none exists, "which can be done quite easily with GDAL or Rasterio" — [STAC best practices](https://github.com/radiantearth/stac-spec/blob/master/best-practices.md)
- rasterio supports reading straight into a smaller array with `out_shape`. The default `nearest` may not suit continuous data; `bilinear`, `cubic` or `average` are the alternatives — [rasterio resampling docs](https://rasterio.readthedocs.io/en/stable/topics/resampling.html)

**Pre-generated tiles**
- Static tiling means: rescale to 8-bit, reproject, cut into 256 or 512 px tiles for each zoom level. Pros: fast, simple to create. Cons: many tiny files, choices fixed in advance, some tiles never viewed — [TiTiler dynamic tiling guide](https://github.com/developmentseed/titiler/blob/main/docs/src/user_guide/dynamic_tiling.md)
- **gdal2tiles is deprecated from GDAL 3.13.** It now calls `gdal raster tile` by default; the legacy mode is planned for removal in GDAL 3.15 — [gdal2tiles docs](https://gdal.org/en/stable/programs/gdal2tiles.html)
- `gdal raster tile` was added in GDAL 3.11. It uses all CPUs by default, supports `--resume`, writes PNG by default (also JPEG, WEBP, GTiff), and has a `raster` scheme that keeps the input's own grid — [gdal raster tile docs](https://gdal.org/en/stable/programs/gdal_raster_tile.html)
- gdal2tiles expects 8-bit input. Other types are clamped and give wrong results, so rescale first — [gdal2tiles docs](https://gdal.org/en/stable/programs/gdal2tiles.html)
- For a file with no georeference, gdal2tiles' own error message says "You can generate only 'raster' profile tiles" (source code) — [gdal2tiles.py](https://raw.githubusercontent.com/OSGeo/gdal/master/swig/python/gdal-utils/osgeo_utils/gdal2tiles.py)
- DZI: libvips `dzsave` writes pyramids for DeepZoom, Zoomify and Google Maps viewers, and is described as fast with a small amount of memory — [libvips docs 8.18](https://www.libvips.org/API/8.18/making-image-pyramids.html)
- PMTiles is a single-file archive for tiled data and supports PNG, JPEG, WebP and AVIF tiles; its bounds and centre are stored as longitude/latitude — [PMTiles v3 spec](https://raw.githubusercontent.com/protomaps/PMTiles/main/spec/v3/spec.md)

**Dynamic tiles**
- Steps per request: open the file, read the needed internal parts, rescale, apply colormap, encode to JPEG/PNG/WebP. Pros: raw data access, user-chosen stretch, bands and colormap. Cons: latency and more complexity than serving files. "Static tiling will always be faster to load than dynamic tiling", but a cache can be placed in front — [TiTiler dynamic tiling guide](https://github.com/developmentseed/titiler/blob/main/docs/src/user_guide/dynamic_tiling.md) (written by the dynamic tiler's authors)
- Alternatives to TiTiler:
  - localtileserver 1.0.0 (2026-04): built on rio-tiler and FastAPI, aimed at viewing large local rasters in Jupyter — [localtileserver](https://github.com/banesullivan/localtileserver)
  - large_image: serves tiles from both geospatial and medical images, and can convert to tiled COGs — [large_image](https://github.com/girder/large_image)
  - Terracotta: last pushed 2026-01-14, so less active than TiTiler — [GitHub](https://github.com/DHI/terracotta)

**OGC services**
- GeoServer advises inner tiling once GeoTIFFs reach some tens of megabytes, plus overviews, and an ImagePyramid only for datasets of several gigabytes — [GeoServer data considerations](https://docs.geoserver.org/main/en/user/production/data/)
- QGIS Server GetMap needs WIDTH, HEIGHT and a CRS, and outputs JPEG, PNG or WebP — [QGIS Server 3.44 WMS docs](https://docs.qgis.org/latest/en/docs/server_manual/services/wms.html)
- TiTiler's docs describe GeoServer as "hard to set up" — [TiTiler getting started](https://github.com/developmentseed/titiler/blob/main/docs/src/user_guide/getting_started.md) (a competing project's opinion)

### Inferences
- Scale check for a 500 MB uncompressed 8-bit RGB file: about 167 million pixels, or roughly 12,900 x 12,900.
  - A 2048 px preview shows about 1/6 of the linear detail (about 2.5% of the pixels).
  - A full 256 px tile pyramid is about 3,400 files. This is manageable, not extreme.
  - A compressed 500 MB file can hold many times more pixels, so limits should consider pixel count as well as file size.
- OGC servers solve interoperability with GIS clients. A single-user viewer does not have that need.
- PMTiles and MBTiles mainly help with hosting and distribution. They add little on a local disk with a running FastAPI server.

### Gaps
- No independent, recent benchmark was found comparing these patterns on the same GeoTIFF. Speed ratings above are qualitative.
- The `gdal raster tile` docs do not say how it treats a raster with no CRS. Test before relying on it.
- MapServer and OGC API Tiles were not researched in depth.

## 2. What role do COGs and overviews play, and is converting uploads normal?

### Takeaway
Overviews are what make reduced reads and tiles fast; the COG layout itself mainly helps remote (HTTP) reading. Converting uploads to COG is an established practice in platforms that serve tiles, but it is not needed for static previews on a local disk.

### Cited Findings
- Overviews are downsampled copies; the server starts from the most suitable one, so it reads and converts less data — [GeoServer data considerations](https://docs.geoserver.org/main/en/user/production/data/)
- rio-tiler warns that performance "might be impacted" when an image larger than 512 px has no overviews (source code) — [rio-tiler rasterio.py](https://github.com/cogeotiff/rio-tiler/blob/main/rio_tiler/io/rasterio.py)
- `gdaladdo` picks levels automatically. Overviews go inside a writable GeoTIFF, or in an external `.ovr` file with `-ro`, which leaves the original unchanged — [gdaladdo docs](https://gdal.org/en/stable/programs/gdaladdo.html)
- GDAL COG driver defaults: LZW compression (since 3.4), 512 px blocks, automatic overviews, CUBIC resampling (NEAREST for paletted), single thread unless `NUM_THREADS` is set — [GDAL COG driver](https://gdal.org/en/stable/drivers/raster/cog.html)
- Cost: building overviews needs a temporary file of about one third of the final file size — [GDAL COG driver](https://gdal.org/en/stable/drivers/raster/cog.html)
- rio-cogeo offers a Python function, `cog_translate`, with an `in_memory` option and progress output — [rio-cogeo API](https://github.com/cogeotiff/rio-cogeo/blob/main/docs/docs/API.md). It can also use GDAL's COG driver through `--use-cog-driver` — [rio-cogeo](https://cogeotiff.github.io/rio-cogeo/)
- rio-cogeo's `--web-optimized` option aligns to the Web Mercator grid and makes a larger file — [rio-cogeo advanced](https://github.com/cogeotiff/rio-cogeo/blob/main/docs/docs/Advanced.md)
- Evidence that conversion on upload is real practice:
  - OpenAerialMap: validate, convert to COG, extract metadata, register — [OAM uploader README](https://github.com/hotosm/openaerialmap/blob/main/backend/uploader-api/README.md)
  - AWS publishes a pattern that converts uploaded imagery to COG automatically — [AWS Storage Blog](https://aws.amazon.com/blogs/storage/automatically-convert-satellite-imagery-to-cloud-optimized-geotiffs-for-hosting-in-amazon-s3) (seen as a search result only, page not read)
- OpenAerialMap's settings are a useful reference: JPEG quality 90 for visual RGB(A), lossless ZSTD level 12 for everything else, 512 px blocks, `average` overviews, all CPUs. Its comments say higher ZSTD levels were "very slow for marginal compression gains" (source code) — [OAM convert.py](https://github.com/hotosm/openaerialmap/blob/main/backend/uploader-api/pipeline/convert/convert.py)
- COG is an official OGC standard — [OGC 21-026](https://docs.ogc.org/is/21-026/21-026.html)

### Inferences
- On a local disk, a normal tiled GeoTIFF with overviews should perform about the same as a COG, because no HTTP range requests are involved.
- If zoom is added later, the cheapest preparation is an external `.ovr` file. It keeps the original intact and avoids storing a second full copy. A COG copy is worth more if files may later move to cloud storage, or if uploads are often striped rather than tiled.
- Overviews add about one third to the pixel count (1/4 + 1/16 + ...).

### Gaps
- No reliable published timing was found for converting a 500 MB file. It depends on compression, CPU and disk, so measure locally.

## 3. Can TiTiler or rio-tiler be mounted in an existing FastAPI app, and what about images with no CRS?

### Takeaway
Yes, TiTiler mounts with one `include_router` call. For files with no CRS, rio-tiler's `ImageReader` handles pixel-coordinate tiles, but TiTiler's standard tile route is built around map grids, so a small custom FastAPI endpoint using `ImageReader` is the better fit.

### Cited Findings
- Mounting: `cog = TilerFactory()` then `app.include_router(cog.router)`. Install `titiler.core`; the old `titiler` metapackage was dropped in late 2025 — [TiTiler getting started](https://github.com/developmentseed/titiler/blob/main/docs/src/user_guide/getting_started.md)
- By default the endpoints take the file location from a `?url=` parameter, including `file:///` paths — [TiTiler getting started](https://github.com/developmentseed/titiler/blob/main/docs/src/user_guide/getting_started.md)
- TiTiler 2.x needs Python 3.11+ ([PyPI](https://pypi.org/project/titiler.core/)) and rio-tiler >= 9.0, < 10 — [TiTiler changelog](https://raw.githubusercontent.com/developmentseed/titiler/main/CHANGES.md)
- `ImageReader` was added in rio-tiler 4.0.0a0 (2022-10-20) "to work either with Non-geo or Geo images in a Non-geo manner", using pixel coordinates — [rio-tiler changelog](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/CHANGES.md)
- It builds a `LocalTileMatrixSet` from the image width and height, 256 px tiles, origin at the top left, zoom 0 up to a computed maximum. It provides `read`, `preview`, `tile`, `part` and `point` — [rio-tiler readers docs](https://github.com/cogeotiff/rio-tiler/blob/main/docs/src/readers.md)
- `preview()` defaults to a longest side of 1024 px (source code) — [rio-tiler rasterio.py](https://github.com/cogeotiff/rio-tiler/blob/main/rio_tiler/io/rasterio.py)
- TiTiler's tile route takes a named tile matrix set and calls `reader(src_path, tms=tms, ...)`, while `ImageReader.tms` is declared `init=False` (source code) — [TiTiler factory.py](https://github.com/developmentseed/titiler/blob/main/src/titiler/core/titiler/core/factory.py), [rio-tiler 9.6.1 rasterio.py](https://github.com/cogeotiff/rio-tiler/blob/9.6.1/rio_tiler/io/rasterio.py)
- When geographic bounds cannot be worked out, rio-tiler warns and falls back to the whole world (-180, -90, 180, 90) (source code) — [rio-tiler base.py](https://github.com/cogeotiff/rio-tiler/blob/main/rio_tiler/io/base.py)
- The current changelog reading found no TiTiler entry for non-geographic images or `ImageReader` — [TiTiler changelog](https://raw.githubusercontent.com/developmentseed/titiler/main/CHANGES.md)
- rio-tiler has a memory limit, `RIO_TILER_MAX_ARRAY_SIZE`, default 1 GB per array, which protects against large reads of files without overviews — [TiTiler performance tuning](https://github.com/developmentseed/titiler/blob/main/docs/src/advanced/performance_tuning.md)

### Inferences
- Passing `ImageReader` to `TilerFactory` should fail on the tile route, because the reader does not accept `tms`. This comes from reading the code and was not run.
- With the default `Reader`, a file with no CRS would be placed wrongly or fail on tile requests. The silent world-bounds fallback is a trap: check `src.crs is None` in the app.
- Suggested shape for a later zoom phase: one endpoint such as `/images/{id}/tiles/{z}/{x}/{y}` that looks up the file by ID and calls `ImageReader.tile()`. This works the same for files with and without a CRS and does not expose a `?url=` parameter that can read any path.
- The viewer must use a plain pixel coordinate system, not a Web Mercator map.

### Gaps
- No official TiTiler example for non-geographic images was found.
- Compatibility of TiTiler with rio-tiler 10 is not yet stated; pin versions.

## 4. How do well-known products handle upload-to-display, and which sizes and formats do they use?

### Takeaway
Products commonly pair a small static thumbnail with tiles for detail. Thumbnail sizes range from under 600 px (STAC advice) to 1000 px (OpenAerialMap), and PNG is common; there is no single standard size.

### Cited Findings

| Product | Upload-to-display | Thumbnail / preview | Notes |
|---|---|---|---|
| OpenAerialMap | COG on upload, STAC item, TiTiler for tiles | PNG, longest side up to 1000 px | Rejects files with no CRS |
| STAC convention | Assets with roles | `thumbnail` < 600x600; `overview` medium size, full extent | PNG, JPEG, WebP for both; GIF for thumbnail, COG for overview |
| Google Earth Engine | Rendered on request | 512 px longest side by default; PNG default, JPG optional | Limit 100,000,000 pixels |
| Mapbox | Upload becomes a hosted tileset | Not documented in pages read | 8-bit, georeferenced only; 300 MB in Console |
| QGIS Server | Rendered on request (WMS) | Size set by the client | JPEG, PNG, WebP |

- **OpenAerialMap** (source code):
  - Thumbnail is written as an 8-bit PNG with alpha for masked pixels, scaled so the longest side is at most 1000 px. uint8 RGB is kept unchanged; other data gets a 2nd to 98th percentile stretch, and the same ranges are sent to TiTiler so the thumbnail and tiles match — [metadata.py](https://github.com/hotosm/openaerialmap/blob/main/backend/uploader-api/pipeline/metadata/metadata.py)
  - Files with no CRS are rejected: "Not georeferenced: the GeoTIFF declares no CRS" — [validate.py](https://github.com/hotosm/openaerialmap/blob/main/backend/uploader-api/pipeline/validate/validate.py)
  - From zoom 14 its tile service redirects to a TiTiler mosaic for real imagery — [global-tms README](https://github.com/hotosm/openaerialmap/blob/main/backend/global-tms/README.md)
- **STAC**: `thumbnail` < 600x600 px for lists; `overview` for showing a single item, full extent; `visual` at native resolution, ideally COG. The page gives the overview limit as "< 5000x500 px", which looks like a typing error for 5000x5000 — [STAC best practices](https://github.com/radiantearth/stac-spec/blob/master/best-practices.md)
- **Earth Engine**: thumbnail "Defaults to 512 pixels for the larger image aspect dimension"; PNG has transparency for masked pixels, JPEG fills them with zeros — [Earth Engine image visualization](https://developers.google.com/earth-engine/guides/image_visualization)
- **Mapbox**: "Only 8-bit GeoTIFFs are supported", georeferencing is required, 300 MB limit in the Console; larger files go through Mapbox Tiling Service — [Mapbox uploads](https://docs.mapbox.com/help/troubleshooting/uploads.md). MTS allows up to 20 GB per source file — [Mapbox supported formats](https://docs.mapbox.com/mapbox-tiling-service/raster/supported-file-formats/) (seen in search results only)

### Inferences
- The proposal (256 px thumbnail for the list, 2048 px preview for the page) matches the STAC split between `thumbnail` and `overview`. 256 px is within the advice but small for high-density screens; 512 px matches the Earth Engine default.
- PNG is safe for transparency and exact colours. For a 2048 px photo-like preview, WebP or JPEG would normally be much smaller; on a local app the saving matters little.
- Two OpenAerialMap ideas are worth copying: the percentile stretch for non-8-bit data, and alpha for nodata pixels.
- Products that reject files with no CRS do so because they place images on a map. A viewer that shows images in pixel space does not need this limit.

### Gaps
- Mapbox output tile format was not confirmed.
- STAC Browser's own display behaviour was not checked, only the asset conventions.

## 5. Which pattern is most often used, and is there real evidence?

### Takeaway
**Popularity evidence is weak.** No survey or usage study was found that ranks these patterns. The available signals show that COG plus dynamic tiling is well supported and active, not that it is the most used.

### Cited Findings
- A targeted search for adoption surveys returned no quantitative data on how GeoTIFFs are displayed on the web.
- PyPI downloads, last month (pypistats, 2026-12-25): [rasterio](https://pypistats.org/packages/rasterio) 8,187,896; [rio-tiler](https://pypistats.org/packages/rio-tiler) 476,753; [rio-cogeo](https://pypistats.org/packages/rio-cogeo) 430,881; [titiler-core](https://pypistats.org/packages/titiler-core) 212,611; [large-image](https://pypistats.org/packages/large-image) 42,514; [localtileserver](https://pypistats.org/packages/localtileserver) 24,852
- GitHub stars (2026-12-25): [GeoServer](https://github.com/geoserver/geoserver) 4,519; [PMTiles](https://github.com/protomaps/PMTiles) 3,337; [MapServer](https://github.com/MapServer/MapServer) 1,237; [TiTiler](https://github.com/developmentseed/titiler) 1,221; [Terracotta](https://github.com/DHI/terracotta) 760; [rio-tiler](https://github.com/cogeotiff/rio-tiler) 597

### Inferences
- These numbers are not comparable across patterns. Downloads include automated builds; GeoServer and GDAL are mostly installed outside PyPI; PMTiles is widely used for vector data; and static previews need only rasterio or GDAL, so they leave no trace of their own.
- Safe wording for the docs: "Static thumbnails combined with tiles for detail is a common design in the products we reviewed." Avoid "the most popular method".

### Recommendation for the stated app (inference)
1. Keep the current proposal for phase 1: static thumbnail and 2048 px preview made at upload. It is simple, works with no CRS, and matches the STAC roles.
2. Consider: a percentile stretch for non-8-bit data, transparency for nodata, a 512 px thumbnail, `average` or `bilinear` resampling, and a pixel-count limit as well as the 500 MB limit.
3. Keep the original file unchanged, so any later pattern stays possible.
4. For phase 2 (zoom), prefer overviews plus a small `ImageReader` tile endpoint in the existing FastAPI app. Use pre-generated DZI or raster-profile tiles if a fully static result is preferred.
5. Do not use GeoServer, MapServer or QGIS Server unless other GIS clients must connect.
6. Do not write new documentation around `gdal2tiles`; refer to `gdal raster tile`.

### Gaps
- No usage data exists in the sources found for static previews or DZI with GeoTIFFs.
