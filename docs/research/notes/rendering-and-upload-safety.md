# GeoTIFF rendering to 8-bit web pictures, and safe GeoTIFF upload

Checked 25 December 2026. Versions current on that date: rasterio 1.5.2 (30 Sep 2026), FastAPI 0.168.4 (21 Dec 2026), Starlette 1.11.2 (19 Dec 2026), Pillow 13.0.0 (16 Oct 2026), rio-tiler 9.6.1 stable (9 Dec 2026; 10.0.0b6 is a pre-release) — [PyPI rasterio](https://pypi.org/pypi/rasterio/json), [PyPI fastapi](https://pypi.org/pypi/fastapi/json), [PyPI starlette](https://pypi.org/pypi/starlette/json), [PyPI pillow](https://pypi.org/pypi/pillow/json), [PyPI rio-tiler](https://pypi.org/pypi/rio-tiler/json)

How to read the evidence labels:
- **"Local test"** = run by the researcher on 25 Dec 2026 with an already installed GDAL 3.13.4 (Python bindings) on a 20-CPU Windows PC, with synthetic files. It is not a published source. rasterio itself was not installed, so nothing was run through rasterio. rasterio 1.5.2 wheels carry GDAL 3.12.2, so small differences are possible.
- QGIS, GDAL, rio-tiler and Starlette source links point to the main/master branch, which can be slightly ahead of the released version.

## Which rules hold? (verdict per proposed rule)

### Takeaway
The rules are broadly sound. Main corrections: use an 8-bit palette/alpha/mask branch before band choice, stop treating "NoData" as the only transparency source, choose a non-nearest resampling method, reconsider PNG for the 2048 px preview, and add pixel, memory, time and body-size limits. Real gaps are palette files, complex data, NaN, constant bands and libtiff patch level.

### Cited Findings

| Rule | Verdict | Main reason |
|---|---|---|
| 1. Band choice | **Partly supported** | "First three bands" matches the QGIS default. Using band names or colour tags is sensible, but no checked tool does it by default. "One or two bands: grey" is wrong for palette files. |
| 2. uint8 as is, others 2–98% per band | **Supported for multi-band, mixed for single-band** | Same as the QGIS multi-band default. QGIS single-band default is min/max for every type. rio-tiler/TiTiler do not use percentiles by default. |
| 3. Declared NoData transparent, never guess | **Supported but incomplete** | GDAL does the same, but also uses .msk, internal masks and alpha. Undeclared NaN needs separate handling. |
| 4. Decimated reads, no enlarging | **Supported** | Correct for memory. Without overviews it still decodes most or all of the file. Resampling method is missing from the rule. |
| 5. 256 / 2048 px, both PNG | **Sizes: no evidence found. PNG: contradicted on size, supported on fidelity** | Lossy WebP keeps transparency and was about 18 times smaller in a local test. |
| 6. Upload safety | **Supported but incomplete** | Driver restriction, UUID and size limit all match official guidance. Missing: request-level limit, time/memory limits, isolation, dependency patching, thread rules. |

Sources for each row are in the sections below.

### Inferences
- Suggested order of decisions for the app: open safely → check dimensions/bands/type → palette? → colour choice → mask → read at output size → stretch → encode.

### Gaps
- No standard or official document was found that prescribes a full "correct" GeoTIFF-to-8-bit recipe. The rules are conventions, not a specification.

## What are the defaults in QGIS, GDAL and rio-tiler/TiTiler for stretch, band choice and NoData?

### Takeaway
The defaults differ between tools. QGIS is the closest match to the proposed rules (per-band 2–98% for multi-band data that is not 8-bit, bands 1-2-3). rio-tiler/TiTiler and GDAL do not apply a percentile stretch unless asked.

### Cited Findings

**Stretch**
- QGIS multi-band, 1-byte data: no enhancement. Multi-band, larger types: stretch to min/max using the cumulative count cut. Single-band grey (any type, including 8-bit): stretch to actual min/max, not percentiles. Users can change all of these — [QGIS source, qgsrasterlayer.cpp](https://raw.githubusercontent.com/qgis/QGIS/master/src/core/raster/qgsrasterlayer.cpp)
- The QGIS cumulative cut constants are 0.02 and 0.98. The default accuracy is "Estimated" and the default extent is the whole raster — [QGIS source, qgsrasterminmaxorigin.h](https://raw.githubusercontent.com/qgis/QGIS/master/src/core/raster/qgsrasterminmaxorigin.h)
- QGIS uses a sample size of 250,000 pixels in its contrast refresh code, so percentiles from a sample are normal practice — [QGIS source](https://raw.githubusercontent.com/qgis/QGIS/master/src/core/raster/qgsrasterlayer.cpp)
- QGIS docs: 2% to 98% is the standard range; min and max are fetched for each band separately (per band, not shared) — [QGIS raster properties](https://docs.qgis.org/latest/en/docs/user_manual/working_with_raster/raster_properties.html)
- rio-tiler: `render()` does not stretch by percentile. If the output format cannot hold the data type, it warns and rescales using dataset statistics (min/max) if present, otherwise the full range of the data type — [rio-tiler models.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/models.py)
- rio-tiler statistics report the 2nd and 98th percentile by default, but only as numbers — [rio-tiler utils.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/utils.py)
- TiTiler rescales using the min/max of the input data type by default. The user can pass `rescale` once, or once per band — [TiTiler rendering guide](https://raw.githubusercontent.com/developmentseed/titiler/main/docs/src/user_guide/rendering.md)
- `gdal_translate` only scales when `-scale` is given. The source range is then computed from the data (min/max). It can be given once for all bands or per band — [gdal_translate](https://gdal.org/en/stable/programs/gdal_translate.html)

**Band choice**
- QGIS: 3 or more bands use bands 1, 2, 3 (a user setting). No colour interpretation is checked for red/green/blue in this code — [QGIS renderer registry](https://raw.githubusercontent.com/qgis/QGIS/master/src/core/raster/qgsrasterrendererregistry.cpp)
- QGIS with two bands: grey + alpha is shown as grey, palette + alpha as palette. Any other two-band file is treated as multi-band. A single band with a colour table uses the palette. Any band tagged as alpha is used as transparency automatically — [QGIS source](https://raw.githubusercontent.com/qgis/QGIS/master/src/core/raster/qgsrasterlayer.cpp)
- rio-tiler reads all non-alpha bands by default — [rio-tiler reader.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/reader.py)
- GDAL colour interpretation includes Red, Green, Blue, Alpha, Palette and, since GDAL 3.10, NIR, RedEdge, SWIR, Coastal, Pan, SAR bands and more. The default is Undefined — [GDAL raster data model](https://gdal.org/en/stable/user/raster_data_model.html)
- GTiff writes the RGB photometric tag automatically when the input has 3 or 4 Byte bands and no other photometric value is set — [GTiff driver](https://raw.githubusercontent.com/OSGeo/gdal/master/doc/source/drivers/raster/gtiff.rst)

**NoData**
- QGIS shows source NoData as transparent and lets the user add an extra value — [QGIS raster properties](https://docs.qgis.org/latest/en/docs/user_manual/working_with_raster/raster_properties.html)
- rio-tiler masks the dataset NoData value (including NaN) or uses alpha. It does not guess — [rio-tiler reader.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/reader.py)

### Inferences
- Because GTiff may write RGB for any 3 or 4 Byte bands, "red/green/blue" tags are strong hints, not proof of natural colour. The displayed note should state which method was used (names, tags or assumed order).
- With 1-2-3 order, a file stored as blue, green, red (common in band-number order for satellite data) will look wrong. So the note "Band order assumed" is justified, and a manual band picker is worth adding.
- Per-band stretch changes colour balance, because each channel gets its own range. A shared range keeps relative colour but can leave a colour cast. No source checked states that one is "correct". Per band is the QGIS practice.
- For single-band uint8, showing values as they are is a valid choice, but it differs from QGIS. A low-contrast 8-bit file (for example values 0–10) will look black. An optional stretch switch would solve this.

### Gaps
- No tool was found that chooses RGB from band description text by default. This part of rule 1 is a design decision, not established practice.
- Tools such as geotiff.js, GeoServer and ArcGIS were not checked.

## Which special cases do the rules miss?

### Takeaway
Palette images, masks and alpha, undeclared NaN, constant bands and complex data need explicit rules. JPEG YCbCr and 8-bit CMYK are mostly handled by GDAL. BigTIFF and plain TIFF need no special rendering, only correct messages.

### Cited Findings

**Palette (colour table)**
- A pixel value is a direct index into the colour table, and the table may include alpha — [GDAL raster data model](https://gdal.org/en/stable/user/raster_data_model.html)
- rio-tiler reads the internal colour table of band 1 and applies it — [rio-tiler io/rasterio.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/io/rasterio.py)
- With bilinear, cubic, cubic spline or Lanczos on a palette band, GDAL warns and falls back to nearest — [GDAL rasterio.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/gcore/rasterio.cpp)

**Masks and alpha**
- GDAL picks the mask in this order: .msk file, `NODATA_VALUES` metadata, band NoData value, 8-bit alpha band, otherwise all valid — [GDAL gdalrasterband.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/gcore/gdalrasterband.cpp)
- `dataset_mask()` in rasterio gives one mask for the whole file. A .msk file, alpha or internal mask wins first. With only NoData, a pixel is valid if **any** band is valid (binary OR) — [rasterio masks](https://rasterio.readthedocs.io/en/stable/topics/masks.html)
- 8-bit data can contain real pixels equal to the NoData value (often 0), which are then hidden wrongly. rasterio documents this problem — [rasterio masks](https://rasterio.readthedocs.io/en/stable/topics/masks.html)
- For alpha, any value other than 0 should be treated as valid; 1–254 may mean partial transparency — [GDAL RFC 15](https://gdal.org/en/stable/development/rfc/rfc15_nodatabitmask.html)

**NaN**
- GDAL and rio-tiler treat NaN as missing when NaN is the declared NoData value — [GDAL gdalnodatamaskband.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/gcore/gdalnodatamaskband.cpp), [rio-tiler reader.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/reader.py)
- Local test: with NaN pixels and no declared NoData, the GDAL mask was 255 (valid) everywhere, and average resampling spread NaN into neighbouring output pixels. With NaN declared, both were correct.
- Local test: `numpy.percentile` returned NaN when one NaN was present; `numpy.nanpercentile` returned proper values.

**Constant bands**
- Local test: the 2nd and 98th percentiles of a constant band are equal, so a simple `(x - low) / (high - low)` divides by zero.

**Scale and offset**
- Scale/offset are optional metadata that turn stored values into real units — [GDAL raster data model](https://gdal.org/en/stable/user/raster_data_model.html). rio-tiler does not apply them by default (`unscale=False`) — [rio-tiler reader.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/reader.py)

**YCbCr and CMYK**
- JPEG-compressed YCbCr is converted to RGB on reading by default. 8-bit CMYK, CIELAB, LogLuv and non-JPEG YCbCr are read through the libtiff RGBA interface; CMYK is presented as 4 bands. The original colour space is recorded in `SOURCE_COLOR_SPACE` — [GDAL gtiffdataset_read.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/frmts/gtiff/gtiffdataset_read.cpp)
- Local test: a CMYK TIFF opened as Red, Green, Blue, Alpha. A pure cyan pixel read as 0, 255, 255, 255.

**Sidecar files**
- Georeferencing priority is: .aux.xml, internal tags, .tab, world file, then XML. Overviews can be in .ovr and masks in .msk — [GTiff driver](https://gdal.org/en/stable/drivers/raster/gtiff.html)
- Local test: a NoData value stored only in .aux.xml was found with the sidecar present and was missing (None) with `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR`.

**Other**
- Rotated images have non-zero second and fifth geotransform terms (GT(2), GT(4)) — [GDAL raster data model](https://gdal.org/en/stable/user/raster_data_model.html)
- With no geotransform, GCPs or RPCs, rasterio returns the identity matrix and raises `NotGeoreferencedWarning`. It is a warning, not an error — [rasterio _base.pyx](https://raw.githubusercontent.com/rasterio/rasterio/main/rasterio/_base.pyx)
- BigTIFF can hold more than 4 GiB. GDAL reads it with the same GTiff driver — [GTiff driver](https://gdal.org/en/stable/drivers/raster/gtiff.html)
- GDAL has complex data types such as CInt16 and CFloat32 — [GDAL raster data model](https://gdal.org/en/stable/user/raster_data_model.html)

### Inferences
- Add to rule 1: **if band 1 has a colour table, convert index to RGBA through the table. Never stretch it, and use nearest (or mode) resampling.** This is the most visible error the current rules would cause.
- Add to rule 1: exclude alpha-tagged bands before counting bands. A 2-band grey + alpha file is grey with transparency; a 4-band RGB + NIR file is not RGBA.
- Replace "declared NoData" in rule 3 with "the dataset mask (NoData, internal mask or alpha), plus NaN and infinity in float data". NaN cannot be drawn, so hiding it is not a guess.
- The OR logic of `dataset_mask()` is usually right for RGB display: a pixel is hidden only when all bands are NoData. If only some bands are missing, those bands must not be included in the percentile.
- `dataset_mask()` covers all bands in the file, not only the three displayed. If the hidden bands have other extents, combine `read_masks()` of the displayed bands instead.
- Constant band: draw mid-grey (or the clipped value) and do not divide by zero. Also handle "all pixels are NoData" by returning a fully transparent image with a message.
- Scale/offset: a percentile stretch gives the same picture with or without a positive linear scale, so ignoring it is safe for display. It matters if the app shows pixel values or legends.
- Complex data: percentiles and 8-bit conversion do not apply directly. Either show the magnitude `abs(x)` with a note, or reject with a clear message.
- Rotated geotransform: the picture is in pixel space, so it can be shown unrotated. It must not be placed on a map with a simple bounding box.
- Single-file upload loses .aux.xml, .ovr, .msk and .tfw. State this in the docs: NoData, masks, statistics, colour information or location can be missing for this reason.
- A plain TIFF passes the "opens with GTiff" check. Decide whether to accept it with a note ("No location information") or reject it. Accepting is the simpler option for a viewer.

### Gaps
- Conversion of 16-bit CMYK was not tested. The GDAL code path covers 8 bits or fewer only.
- Embedded ICC colour profiles were not researched.

## How do decimated reads behave, what do they cost, and which resampling is best?

### Takeaway
Decimated reads keep memory small but do not avoid decoding a file that has no overviews. For 10,980 x 10,980 x 3 uint16, the cost was about 3 seconds in a local test, against 0.2–0.4 seconds with overviews. Use average (or bilinear/cubic) for continuous data and nearest for palettes, and use nearest for the mask.

### Cited Findings

**Overviews**
- When output is smaller than the source window, GDAL picks a suitable overview if one exists — [GDALRasterBand API](https://gdal.org/en/stable/api/gdalrasterband_cpp.html)
- rasterio documents `out_shape` as the way to do a decimated read that uses overviews — [rasterio overviews](https://raw.githubusercontent.com/rasterio/rasterio/main/docs/topics/overviews.rst)
- Without overviews, non-nearest resampling processes the full-resolution data in chunks of about 1 million source pixels, so memory stays bounded — [GDAL rasterio.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/gcore/rasterio.cpp)
- `NUM_THREADS` / `GDAL_NUM_THREADS` enables multi-threaded decoding when a request covers several tiles or strips (since GDAL 3.6) — [GTiff driver](https://gdal.org/en/stable/drivers/raster/gtiff.html)

**Local test timings** (synthetic 10,980 x 10,980, 3 bands, uint16; one run each, files probably already in the operating system cache, so a slow disk will be slower)

| File | Method | 2048 px | 256 px |
|---|---|---|---|
| Tiled 512, DEFLATE, 480 MiB, no overviews | nearest | 2.8 s | 2.7 s |
| | average | 3.0 s | 2.9 s |
| | cubic | 3.4 s | 3.2 s |
| Striped, DEFLATE, 482 MiB, no overviews | nearest | 0.6 s | 0.07 s |
| | average | 3.2 s | 3.1 s |
| Tiled, after building overviews | average | 0.26 s | 0.01 s |

- Local test: with the GDAL cache limited to 64 MiB, the tiled average read took 10.2 s instead of 3.0 s, and 4.5 s with all CPUs used. Building overviews took 15.4 s and grew the file from 480 to 630 MiB.

**Resampling choice**
- The rasterio default is nearest, which "may not be suitable for continuous data". The docs suggest bilinear or cubic for continuous data, and average when numerical properties should be kept — [rasterio resampling](https://rasterio.readthedocs.io/en/stable/topics/resampling.html)
- rio-tiler also defaults to nearest — [rio-tiler reader.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/reader.py)
- For complex types, non-nearest resampling goes through the warping code — [GDAL rasterio.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/gcore/rasterio.cpp)

**NoData edges**
- When a mask exists, GDAL reads it and passes it to the resampling function, so masked pixels are left out — [GDAL rasterio.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/gcore/rasterio.cpp). GDAL describes average as using only non-NoData pixels — [gdal_translate](https://gdal.org/en/stable/programs/gdal_translate.html)
- Local test (one row: three pixels of 0, then five of 1000, halved in size):
  - NoData **not** declared: average gave 0, **500**, 1000, 1000. Cubic gave 494 and **1046** (overshoot). This makes a dark or bright edge line.
  - NoData = 0 declared: all methods gave 0, 1000, 1000, 1000. No false edge values.
  - Internal mask or alpha band: colours were also correct. The mask itself, read with average or bilinear, gave 128 at the edge (partial transparency). Reading an internal mask with cubic gave values of 1 instead of 255.

**Not enlarging**
- rio-tiler keeps the original size when the image is smaller than `max_size` — [rio-tiler utils.py](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/utils.py)

### Inferences
- Add to rule 4: "Use average for continuous data, nearest for palette or class data, and nearest for the mask."
- Make the 256 px thumbnail by shrinking the 2048 px preview in Pillow. This avoids a second full decode (about 3 seconds in the test).
- Compute percentiles from the decimated preview. Use nearest-type or average samples consistently; average slightly narrows the range of extreme values.
- Do not build overviews for a single preview: it cost more (15 s) than reading once (3 s). Build them, or convert to COG, only if users will zoom in.
- "Decimated read" must be described as saving memory, not decoding time.
- A mask read with nearest gives a hard edge. For smooth edges, average the mask and keep the value as alpha. Do not use cubic for masks.

### Gaps
- No published benchmark for this exact image size was found; the timings are local only.
- Reads were not repeated through rasterio, and peak memory was not measured.

## PNG, JPEG or WebP for previews?

### Takeaway
PNG is safe and lossless but large. Lossy WebP keeps transparency and is far smaller. A 256 px PNG thumbnail is fine; WebP is the better default for the 2048 px preview unless exact pixel values matter.

### Cited Findings
- WebP lossy is 25–34% smaller than JPEG at equal quality (SSIM). This is Google's own, old study (tools from 2011) — [WebP study](https://developers.google.com/speed/webp/docs/webp_study)
- WebP lossless is 26% smaller than PNG, according to Google. Maximum size is 16,383 x 16,383. Lossy, lossless and alpha work in Chrome 23+, Edge 18+, Firefox 65+ and Safari 14+ — [WebP FAQ](https://developers.google.com/speed/webp/faq)
- Pillow defaults: PNG compression level 6, JPEG quality 75, WebP quality 80. WebP alpha quality is 100 (lossless) by default. JPEG modes listed are L, RGB and CMYK only, so no alpha — [Pillow formats](https://pillow.readthedocs.io/en/stable/handbook/image-file-formats.html)
- Local test, synthetic 2048 x 2048 RGB with noise, encoded by GDAL: PNG 5,815 KiB (1.5 s); JPEG quality 85: 631 KiB; WebP quality 80: 313 KiB; WebP lossless: 4,148 KiB.

### Inferences
- PNG compresses poorly because satellite images contain noise. The exact ratios depend on the image; only the order (PNG much larger) should be relied on.
- JPEG is not suitable when transparency is needed.
- For palette or class maps, lossless output (PNG or lossless WebP) is better, because lossy coding blurs colour edges.
- Reasonable rule: "Thumbnail PNG or WebP; preview WebP quality 80–85; use a lossless format for palette images."
- Previews for analysis should carry a note that values are stretched and not original measurements.

### Gaps
- No source supports 256 px or 2048 px as the right sizes. They are reasonable design choices.
- No independent, recent comparison on satellite imagery was found.

## How should GeoTIFF uploads be accepted safely?

### Takeaway
Rule 6 matches official guidance but is not enough alone. Since 2026 FastAPI and Starlette have a built-in body limit, which should be used. Add pixel, band, memory and time limits, process files outside the web worker, and watch the libtiff version: current rasterio wheels use 4.7.1 and a security-relevant fix is in 4.7.2.

### Cited Findings

**FastAPI/Starlette upload behaviour**
- `UploadFile` is held in memory up to a limit, then moved to disk — [FastAPI request files](https://fastapi.tiangolo.com/tutorial/request-files/). The limit is 1 MB (`spool_max_size`) — [Starlette formparsers.py](https://raw.githubusercontent.com/Kludex/starlette/main/starlette/formparsers.py)
- `max_part_size` (1 MB) applies to non-file parts only. File size is not limited by the parser — [Starlette formparsers.py](https://raw.githubusercontent.com/Kludex/starlette/main/starlette/formparsers.py)
- **New in 2026:** Starlette 1.6.0 (8 Aug 2026) added `max_body_size` and `RequestBodyLimitMiddleware` — [Starlette 1.6.0 release](https://github.com/Kludex/starlette/releases/tag/1.6.0). It counts real received bytes, so a false or missing `Content-Length` does not bypass it, and returns 413 — [Starlette middleware docs](https://raw.githubusercontent.com/Kludex/starlette/main/docs/middleware.md)
- FastAPI added configurable body limits in 0.164.0 (18 Nov 2026) — [FastAPI release notes](https://raw.githubusercontent.com/fastapi/fastapi/master/docs/en/docs/release-notes.md). The default is no limit — [FastAPI applications.py](https://raw.githubusercontent.com/fastapi/fastapi/master/fastapi/applications.py)
- Temporary files are closed when parsing is interrupted by the limit — [Starlette PR 3431](https://github.com/Kludex/starlette/pull/3431)
- CVE-2026-54283: form limits were ignored for URL-encoded forms; fixed in Starlette 1.3.1 — [OSV](https://osv.dev/vulnerability/CVE-2026-54283)
- CVE-2026-155725: slow multipart text decoding could block the server; upgrade to Starlette 1.11.0 or later (from a search summary, advisory not opened) — [Tenable](https://www.tenable.com/cve/CVE-2026-155725); the related parser change is in the [Starlette 1.11.0 release](https://github.com/Kludex/starlette/releases/tag/1.11.0)

**Driver restriction and sidecars**
- A VRT file can be disguised as .tif, and VRT can open other files or datasets — [GDAL security](https://gdal.org/en/stable/user/security.html)
- `rasterio.open(driver=...)` accepts a name or list of names for reading — [rasterio source](https://raw.githubusercontent.com/rasterio/rasterio/main/rasterio/__init__.py)
- Local test: a VRT renamed to `evil.tif` opened as VRT by default and was rejected when only GTiff was allowed.
- `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` hides all sibling files. `TRUE` only skips the directory listing — [GDAL config options](https://gdal.org/en/stable/user/configoptions.html). Local test: with `TRUE`, the .aux.xml file was **still read**; with `EMPTY_DIR` it was not.

**Network and isolation**
- GDAL can reach the network through `/vsicurl/` and similar paths. Advice: build without curl if not needed, use a separate low-privilege account, restrict file access, limit CPU time and memory, and check dimensions and band count right after opening — [GDAL security](https://gdal.org/en/stable/user/security.html)
- `GDAL_SKIP` can remove drivers, but must be set before drivers are registered — [GDAL config options](https://gdal.org/en/stable/user/configoptions.html). rasterio 1.4.3 and later register drivers once per process, so it only works before the first open — [rasterio changes](https://raw.githubusercontent.com/rasterio/rasterio/main/CHANGES.txt)

**Decompression bombs**
- GDAL advises that very large dimensions with a small file may be suspicious, though not always — [GDAL security](https://gdal.org/en/stable/user/security.html)
- Local test: a 60,000 x 60,000 x 3 band TIFF (10.8 GB uncompressed) used only 432 KiB on disk. A constant 20,000 x 20,000 band used 159 KiB. A 500 MB file limit does not stop these.
- GDAL itself only refuses images above about 2.1 billion pixels per side — [GDAL gtiffdataset_read.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/frmts/gtiff/gtiffdataset_read.cpp)
- Pillow has its own limit of about 89.5 million pixels: warning above it, error above twice that — [Pillow Image.py](https://raw.githubusercontent.com/python-pillow/Pillow/main/src/PIL/Image.py). The docs describe it for `Image.open()` — [Pillow reference](https://pillow.readthedocs.io/en/stable/reference/Image.html)
- rio-tiler 10 (beta) adds a 1 GB limit on output arrays, which shows the same concern in similar tools — [rio-tiler changes](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/CHANGES.md)

**Vulnerabilities**
- rasterio 1.5.2 builds its wheels with libtiff **4.7.1**, with no patch step for it — [rasterio 1.5.2 build config](https://raw.githubusercontent.com/rasterio/rasterio/1.5.2/ci/config.sh)
- libtiff 4.7.2 fixes several memory errors, including an integer overflow and heap overflow in `TIFFReadRGBAImage()` (issue 787) and out-of-bounds writes with YCbCr data — [libtiff 4.7.2 changes](https://libtiff.gitlab.io/libtiff/releases/v4.7.2.html)
- CVE-2026-4775 (YCbCr, possible code execution) refers to the same issue 787. Debian fixed it with a patch on top of 4.7.1 — [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2026-4775)
- CVE-2026-12912 (PixarLog, CVSS 7.3) is fixed in 4.7.2 — [Debian tracker](https://security-tracker.debian.org/tracker/CVE-2026-12912). It needs a special decode setting that normal readers do not use — [Red Hat](https://access.redhat.com/security/cve/CVE-2026-12912)
- CVE-2025-9900: abnormally large image height leads to a memory write, with possible code execution — [OSV](https://osv.dev/vulnerability/CVE-2025-9900). Ubuntu patched it in GDAL's bundled libtiff — [USN-8345-1](https://ubuntu.com/security/notices/USN-8345-1)
- Other 2026 GDAL flaws are in the HDF-EOS and netCDF drivers — [USN-8812-1](https://ubuntu.com/security/notices/USN-8812-1), [CVE-2026-49014](https://advisories.gitlab.com/pypi/gdal/CVE-2026-49014/)

**OWASP guidance**
- Allow only needed extensions; do not trust Content-Type; use signatures only with other checks; use a random name such as a UUID; set a size limit and consider size after decompression; store outside the web root; re-encode images; use least-privilege permissions; use antivirus or a sandbox if available — [OWASP File Upload](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)

**Async and threads**
- A normal `def` endpoint runs in a thread pool. Blocking code inside `async def` blocks the server — [FastAPI async](https://fastapi.tiangolo.com/async/)
- rasterio releases the Python lock during `GDALRasterIO`, so threads can run in parallel. Datasets cannot be shared between processes, and forking after GDAL starts can deadlock; "spawn" is the safest mode — [rasterio concurrency](https://rasterio.readthedocs.io/en/stable/topics/concurrency.html)
- GDAL datasets are generally not thread-safe: use one dataset per thread. GDAL 3.10+ has a read-only thread-safe mode — [GDAL multi-threading](https://gdal.org/en/stable/user/multithreading.html). rasterio 1.5 exposes it as `thread_safe=True` — [rasterio source](https://raw.githubusercontent.com/rasterio/rasterio/main/rasterio/__init__.py)

### Inferences
- **Highest-priority finding:** GDAL sends non-JPEG YCbCr TIFFs through the libtiff RGBA interface, and rasterio 1.5.2 wheels carry libtiff 4.7.1. So a crafted upload may reach the CVE-2026-4775 code. This link was reasoned from source code and **not proven by a test**. Options: use a newer wheel when released, use a system or conda build with patched libtiff, reject files whose `SOURCE_COLOR_SPACE` is YCbCr without JPEG compression before reading pixels, and process files in an isolated process.
- Restricting to GTiff already blocks the HDF-EOS and netCDF drivers and VRT for uploaded files.
- Suggested wording for rule 6: set `max_body_size` a little above 500 MB on the upload route (multipart overhead counts), and a small limit elsewhere. Also set a limit at the reverse proxy. Count bytes while copying to the final file and delete partial files on failure.
- With `UploadFile`, the file is first written to the system temp folder and then copied, so disk use can be about twice the upload. Check free space. For large files, reading `request.stream()` directly avoids this.
- Pixel limit: 10,980 x 10,980 is 120.6 million pixels, so the limit must be above this. About 500 million pixels (width x height), plus limits on band count and on width x height x bands x bytes per sample, would be a reasonable starting value. This number is a proposal, not a sourced value.
- Because reads are decimated, a large image costs CPU time more than memory. A time limit (for example 60 s in a separate process that can be killed) is therefore as important as the pixel limit. A thread cannot be stopped safely.
- Check dimensions right after opening and before any `read()`. Also check that the file really decodes: opening succeeds with damaged pixel data, so errors at read time must also give a clean "invalid file" response.
- Set `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR`, not `TRUE`. Store each upload in its own folder as an extra protection.
- Never build a path from the user's filename, and keep the original name only as escaped text. A name such as `/vsicurl/...` must never reach `rasterio.open`.
- The 500 MB limit is a policy choice; no source sets this value.
- Do not send the original upload back inline from the same site. Serve only the generated pictures, plus a download with `Content-Disposition: attachment` if needed.

### Gaps
- Whether the CVE-2026-4775 code can really be triggered through rasterio was not tested.
- The rasterio project has published no statement about these libtiff CVEs that this research found. The full list of wheels per platform was not checked; the build file is the only evidence.
- CVSS for CVE-2026-155725 was not confirmed.
- The GDAL security page says it is a work in progress and not written by security experts.
