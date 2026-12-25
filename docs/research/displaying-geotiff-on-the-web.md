# Keep server-made pictures, fix nine gaps

GeoTIFF images are usually not sent to the browser as they are. Either a server converts them to PNG, JPEG or WebP pictures or tiles, or a JavaScript library decodes them in the browser. The products we reviewed commonly use a small static thumbnail together with tiles for full detail. **The current design in `REQUIREMENTS.md` is sound for phase 1 and should stay**: the server makes a thumbnail and one large picture, and no map is needed. However, the display rules miss some valid files, mainly files with a colour table, a mask, an alpha band or NaN values. The upload rules also need exact limits and a note about a known weakness in the TIFF library. This report suggests nine changes now, eight points for the tech lead, and five notes for phase 2. None of them adds a new user feature to phase 1.

**Evidence labels.** A link means the statement has a source. **[Local test]** means one researcher ran it on synthetic files with GDAL 3.13.4 on 25 December 2026. rasterio was not installed, so nothing was tested through rasterio. **[Inference]** means our own reasoning. **[Not verified]** means the claim was seen only in search results.

## Five display methods exist, and static pictures fit phase 1

A plain `<img>` tag is not enough. MDN lists [Safari as the only browser with native TIFF support](https://developer.mozilla.org/en-US/docs/Web/Media/Guides/Formats/Image_types). This leaves five methods.

| Method | How it works | Fit for this app [Inference] |
| --- | --- | --- |
| Static pictures | The server makes one small picture at upload | **Best for phase 1.** Simple, and works with no CRS. Detail is limited |
| Tiles made in advance | The server cuts the whole image into small squares at each zoom level | Possible for phase 2. Creates many files |
| Tiles made on request | The server reads and converts each tile when it is needed | Good for phase 2. Reuses FastAPI |
| Map server, such as GeoServer | A separate service sends map pictures | Poor. One more service to run, and requests need a CRS |
| Decoding in the browser | A library such as geotiff.js or OpenLayers reads the file | Poor for phase 1. Uploaded files have unknown layouts |

Static tiles are [faster to load, but the choices are fixed in advance](https://github.com/developmentseed/titiler/blob/main/docs/src/user_guide/dynamic_tiling.md). Tiles made on request let the user change bands and brightness, but they are slower and more complex. Browser decoding works best with Cloud Optimized GeoTIFFs (COGs), which have internal tiles and small overview copies. Without that layout, the browser [may download the whole file or large parts of it](https://cogeo.org/in-depth.html). Its main advantage is that no server is needed. This app already has one [Inference].

Real products support the two-picture design. The STAC guidelines describe a [`thumbnail` under 600 × 600 pixels for lists and a larger `overview` for one item](https://github.com/radiantearth/stac-spec/blob/master/best-practices.md). OpenAerialMap makes a [PNG thumbnail of up to 1000 pixels, keeps 8-bit RGB unchanged, and stretches other data from the 2nd to the 98th percentile](https://github.com/hotosm/openaerialmap/blob/main/backend/uploader-api/pipeline/metadata/metadata.py). It uses tiles for detail.

**Evidence about popularity is weak.** We found no survey that ranks these methods. Download counts and GitHub stars cannot be compared between them. The documents should say "a common design in the products we reviewed", not "the most popular method".

## Needed now: nine changes for correctness and safety

The main rules match known tools. QGIS also [uses bands 1, 2 and 3 by default](https://raw.githubusercontent.com/qgis/QGIS/master/src/core/raster/qgsrasterrendererregistry.cpp), and [stretches multi-band data that is not 8-bit](https://raw.githubusercontent.com/qgis/QGIS/master/src/core/raster/qgsrasterlayer.cpp) for each band. The changes below cover the cases that the rules miss. The suggested text is our proposal.

| # | Where | Suggested text |
| --- | --- | --- |
| 1 | REQUIREMENTS section 5, rule 1 (new first step). CLAUDE.md, Rendering, bands | "If band 1 has a colour table, use the table to get the colours. Do not stretch it." |
| 2 | REQUIREMENTS section 5, rules 1 and 3. CLAUDE.md, Rendering, bands and NoData | "Do not count alpha bands when choosing bands. Take transparency from the file's mask: declared NoData, internal mask or alpha band." |
| 3 | REQUIREMENTS section 5, rules 2 and 3. CLAUDE.md, Rendering, stretch and NoData | "Treat NaN and infinity as missing, even if not declared. Leave them out of the percentiles. If a band has only one value, show it as mid-grey. If there are no valid pixels, show a transparent picture and a message." |
| 4 | REQUIREMENTS section 5, rule 4. CLAUDE.md, Rendering, decimated reads | "Use average resampling for normal images. Use nearest for colour-table images and for masks." |
| 5 | REQUIREMENTS section 7, "Very large images", and section 2, question 3. CLAUDE.md, Uploads, limits | "Reject images above 500 million pixels (width × height). Check this after opening the file and before reading pixels." |
| 6 | REQUIREMENTS section 6, design table, and section 7, "Large files". CLAUDE.md, Proposed architecture and Uploads | "Use Python 3.12 or later, and FastAPI 0.164.0 or later. Set the built-in request body limit slightly above 500 MB on the upload route. Also count the file bytes. Run image work in normal `def` endpoints, not `async def`." |
| 7 | REQUIREMENTS section 6, API table, 422. CLAUDE.md, Uploads, validation | "422 also covers files that open but have damaged pixel data, and images above the pixel limit." |
| 8 | REQUIREMENTS section 7 (new "TIFF library" item). CLAUDE.md, Uploads | "Check the libtiff version when installing rasterio. Prefer a build with libtiff 4.7.2 or a patched 4.7.1. Until then, reject YCbCr files that do not use JPEG compression, before reading pixels." |
| 9 | REQUIREMENTS sections 5 (introduction), 9 and 10 | Add the test cases listed below. Run the section 9 files again after the rules change |

**Changes 1 to 3 prevent wrong pictures.** In a colour-table file, [each pixel value is an index into the table](https://gdal.org/en/stable/user/raster_data_model.html), not a brightness. The current rule "one or two bands: grey" would show meaningless greys. This is the most visible error in the current rules [Inference]. For transparency, GDAL uses [mask files, NoData and 8-bit alpha bands](https://raw.githubusercontent.com/OSGeo/gdal/master/gcore/gdalrasterband.cpp), not only NoData. Using a mask is not guessing, so the current "do not guess" rule stays.

NaN needs its own rule. When NaN was not declared, GDAL marked those pixels as valid, and one NaN made the normal percentile result NaN [Local test]. A band with one value has equal low and high percentiles, so a simple stretch divides by zero [Local test].

Also add a short known limit to section 5, rule 3. The app accepts one file at a time, but [masks can be in a separate `.msk` file and location data in `.aux.xml` or world files](https://gdal.org/en/stable/drivers/raster/gtiff.html). That information is lost when only the `.tif` is uploaded [Inference].

**Change 4 prevents poor small pictures.** The rasterio default is nearest, which [may not be suitable for continuous data](https://rasterio.readthedocs.io/en/stable/topics/resampling.html). The current rule does not name a method, so a developer could use the default by accident. Average also needs the correct mask. With undeclared NoData, it created false values at the edge (500 between 0 and 1000). With declared NoData, it did not [Local test].

**Changes 5 to 7 make the limits real.** A TIFF of 60,000 × 60,000 pixels with 3 bands used only 432 KiB on disk, but is 10.8 GB when expanded [Local test]. The file size limit does not stop such a file. Section 7 already asks for a pixel limit, but gives no number. The Sentinel-2 test image has 120.6 million pixels, so the limit must be higher. The value of 500 million is a proposal, not a sourced figure.

The versions matter for three reasons. [rasterio 1.5.2 needs Python 3.12 or later](https://pypi.org/project/rasterio/). FastAPI added [configurable body limits in 0.164.0](https://raw.githubusercontent.com/fastapi/fastapi/master/docs/en/docs/release-notes.md), and [the default is no limit](https://raw.githubusercontent.com/fastapi/fastapi/master/fastapi/applications.py). Blocking work inside `async def` [blocks the server](https://fastapi.tiangolo.com/async/). One more reason to use a recent version is CVE-2026-155725, a reported slow-parsing problem in Starlette. It is said to be fixed in 1.11.0. **[Not verified: seen only in a search summary; the advisory was not opened.]**

**Change 8 covers a possible risk, not a proven one.** The rasterio 1.5.2 wheels are [built with libtiff 4.7.1](https://raw.githubusercontent.com/rasterio/rasterio/1.5.2/ci/config.sh). [Version 4.7.2 fixes several memory errors](https://libtiff.gitlab.io/libtiff/releases/v4.7.2.html), including [CVE-2026-4775, with possible code execution](https://security-tracker.debian.org/tracker/CVE-2026-4775). GDAL reads YCbCr files without JPEG compression [through the affected libtiff interface](https://raw.githubusercontent.com/OSGeo/gdal/master/frmts/gtiff/gtiffdataset_read.cpp). So a harmful file may reach the weak code [Inference; not tested]. Rejecting these files reduces the risk, but does not remove it. Some other colour types use the same interface. A patched library is the real fix. The existing rules, local use and only synthetic or open data, also lower the risk.

**Change 9 proves the new rules.** The seven files in section 9 do not list a colour table, an alpha band, an internal mask or NaN. Add small synthetic files, made by the test code:

| New test | Expected result |
| --- | --- |
| Colour-table file | Correct colours, not grey |
| Grey + alpha, and RGB with an internal mask | Correct colours and transparent areas |
| Float file with undeclared NaN | NaN areas are transparent. The rest has normal brightness |
| Band with one value, and file with only NoData | No crash. Mid-grey, or transparent with a message |
| Small file with a very large pixel count | Rejected quickly with a clear message |
| File with damaged pixel data | 422, and no file or list entry remains |
| VRT file renamed to `.tif` | Rejected by the existing driver rule |

Section 5 says that its rules "were tested on the seven files". After the rules change, that sentence is not correct until the files are tested again. In section 10, add colour tables, masks and NaN to the list of automated tests.

## Worth deciding: eight points for the tech lead

These are choices, not errors. The recommendations are ours [Inference].

| # | Decision | Where | Recommendation |
| --- | --- | --- | --- |
| 1 | Is one picture enough, or is zoom needed? | REQUIREMENTS section 2, question 1 | Keep one picture. Add the fact below to help the decision |
| 2 | PNG or WebP for the large picture? | REQUIREMENTS section 5, picture table | Keep PNG in phase 1 |
| 3 | Thumbnail of 256 or 512 pixels? | REQUIREMENTS section 5, picture table | Keep 256, unless it looks soft on high-density screens |
| 4 | Make the thumbnail from the large picture? | REQUIREMENTS section 6, upload steps. CLAUDE.md, upload flow | Yes. It avoids reading the file twice |
| 5 | Run image work in a separate process with a time limit? | REQUIREMENTS section 7 | Not needed for one local user with open data. Required before wider use |
| 6 | What to do with complex-number data, such as some radar files? | REQUIREMENTS section 5 | Reject with a clear message in phase 1 |
| 7 | Stretch 8-bit images with low contrast? | REQUIREMENTS section 5, rule 2 | No. Record it as a known limit |
| 8 | Hide neighbouring files from GDAL? | REQUIREMENTS section 7, "File check" | Yes. Set `GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` |

**Decision 1 has the largest effect.** For the Sentinel-2 test image, a 2048-pixel picture shows about 19% of the detail in each direction, or about 3.5% of the pixels [our calculation]. If users must inspect small objects, one picture is not enough. If they only need to recognise the scene, it is.

**Decision 2 depends on where the app runs.** In one test, a 2048-pixel PNG was 5,815 KiB and a WebP at quality 80 was 313 KiB, about 18 times smaller [Local test, one synthetic image]. WebP also [supports transparency in current browsers](https://developers.google.com/speed/webp/faq). On a local machine, the smaller size brings little benefit. PNG keeps exact values and is safe for colour-table images. Choose WebP if the app moves to a network.

**Decision 4 is mainly about speed.** Without overviews, reading a small version saves memory, but GDAL [still processes the full-resolution data](https://raw.githubusercontent.com/OSGeo/gdal/master/gcore/rasterio.cpp) for average resampling. One read took about 3 seconds for an image with the same pixel size as the Sentinel-2 test, with 3 bands and 16-bit values. With a small GDAL cache, it took 10.2 seconds [Local test]. The 10-second target in section 7 looks possible, but must be measured with the real file through rasterio.

**Decision 5 depends on trust.** GDAL advises [limits on CPU time and memory, and a separate low-privilege account](https://gdal.org/en/stable/user/security.html) for untrusted files. A thread cannot be stopped safely, so a time limit needs a separate process [Inference].

**Decisions 7 and 8 need a short explanation.** QGIS [stretches single-band 8-bit data to its minimum and maximum](https://raw.githubusercontent.com/qgis/QGIS/master/src/core/raster/qgsrasterlayer.cpp), so the same file can look brighter there. For decision 8, the value must be `EMPTY_DIR`. With `TRUE`, GDAL still read the neighbouring `.aux.xml` file [Local test]. The UUID file names already make this risk small [Inference].

Two smaller facts may also help. Colour tags are not proof of natural colour, because GDAL [writes RGB tags automatically for 3 or 4 bands of 8-bit data](https://raw.githubusercontent.com/OSGeo/gdal/master/doc/source/drivers/raster/gtiff.rst). A file with the wrong band order can therefore appear without the "Band order assumed" note [Inference]. Also, FastAPI's `UploadFile` [stores larger uploads in a temporary file](https://fastapi.tiangolo.com/tutorial/request-files/). Copying it to `data/` can use about twice the disk space for a short time [Inference].

## Phase 2 only: five notes about zoom

Add these to REQUIREMENTS section 3 only if the tech lead agrees to zoom. In CLAUDE.md, the "Scope" section already says not to build tiles before then. No change is needed there now.

| # | Note for phase 2 | Reason |
| --- | --- | --- |
| 1 | Use a pixel-based viewer, not a web map | Some files have no CRS. [OpenSeadragon](https://openseadragon.github.io/docs/OpenSeadragon.TileSource.html) has no CRS concept. OpenLayers supports [pixel units](https://openlayers.org/en/latest/examples/static-image.html) |
| 2 | Add one tile endpoint that uses rio-tiler's `ImageReader` | It works with [pixel coordinates, for files with or without location data](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/CHANGES.md) |
| 3 | Build overviews in a separate `.ovr` file | This [leaves the original unchanged](https://gdal.org/en/stable/programs/gdaladdo.html). `EMPTY_DIR` hides neighbouring files, so test the two settings together [Inference] |
| 4 | Save the low and high stretch values for each image | Tiles and thumbnail then match. OpenAerialMap [uses the same ranges for both](https://github.com/hotosm/openaerialmap/blob/main/backend/uploader-api/pipeline/metadata/metadata.py) |
| 5 | Do not use `gdal2tiles` | It is [deprecated from GDAL 3.13](https://gdal.org/en/stable/programs/gdal2tiles.html). Use `gdal raster tile` if tiles are made in advance |

Do not build overviews in phase 1. In the test, building them took 15.4 seconds, while one direct read took about 3 seconds [Local test]. They are useful only when many tiles are read [Inference].

Two ready-made tools do not fit. The MapLibre COG plugin accepts [only EPSG:3857 files](https://github.com/geomatico/maplibre-cog-protocol). TiTiler's standard tile route is built around map grids, and code reading suggests that it will not work with `ImageReader` [Inference; not run]. TiTiler also takes [file paths from a `?url=` parameter by default](https://github.com/developmentseed/titiler/blob/main/docs/src/user_guide/getting_started.md). An endpoint that uses the image `id` is safer [Inference].

## Conclusion

The research does not support a change of architecture. It shows that the risk is in unusual but valid files, and in small files that expand to a very large size. Most of the changes belong in build step 1, the Python function, so they cost least if the documents change before coding starts.

Three things remain unknown. No test has used rasterio itself. This research did not test whether the libtiff weakness can be reached through rasterio. The picture sizes and the pixel limit are design choices with no source behind them. Step 1 can answer the first point, and the tech lead can decide the last.
