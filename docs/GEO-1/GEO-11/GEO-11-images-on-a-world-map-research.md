# Warp on the server, then choose the library

Both OpenLayers and MapLibre can show the image at the position that its CRS gives, if the server first reprojects ("warps") it to Web Mercator (EPSG:3857), the CRS of most web basemaps. **We recommend OpenLayers for this app**: it is smaller, does not need WebGL, and can ask the server for one new picture per view. MapLibre is the better choice if a sharp vector basemap matters more. Placing the present, unwarped picture by its four corners is not exact: the error was up to 484 m for a Sentinel-2 tile at 45° north. A missing CRS can sometimes be recovered, but only if the position data is still somewhere in the file. Coordinate numbers alone give a list of candidates, not an answer. The library and the basemap are decisions for the project owner.

**Evidence labels.** A link to a website means a published source or source code. **[Local test]** means measured on one computer, with GDAL 3.13.4 where GDAL is used; the link goes to the note with the details. "Main session" tests have no separate note. **[Inference]** is our own reasoning. **No map was drawn with either library**, so there is no visual or speed comparison of the two.

State: 28 December 2026.

## OpenLayers fits better, unless the basemap is vector

| Topic | OpenLayers 10.11.0 | MapLibre GL JS 6.23.1 |
| --- | --- | --- |
| Image in another CRS | **Pro:** [can warp images in the browser](https://openlayers.org/doc/tutorials/raster-reprojection.html), and the map itself can use UTM or a polar CRS | **Con:** ["does not reproject tile content"](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/custom-crs.md). Other CRSs are experimental, and the basemap must use the same CRS |
| New picture for each view | **Pro:** a [loader function](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/source/Image.js) asks for the visible area. **Con:** it cannot cancel old requests by itself | **Pro:** [`updateImage`](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/src/source/image_source.ts) changes picture and corners together, and cancels the old request. **Con:** corners are rounded, by up to about one screen pixel [Inference] |
| Graphics hardware | **Pro:** normal image and tile layers [use Canvas 2D](https://github.com/openlayers/openlayers/blob/v10.11.0/src/ol/renderer/canvas/ImageLayer.js), not WebGL | **Con:** [needs WebGL2](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/docs/guides/v5-to-v6-migration-guide.md). Without it, creating the map fails |
| Download size (gzip) | **Pro:** [about 72 kB](https://deno.bundlejs.com/?q=ol@10.11.0/Map.js,ol@10.11.0/View.js,ol@10.11.0/layer/Tile.js,ol@10.11.0/layer/Image.js,ol@10.11.0/source/OSM.js,ol@10.11.0/source/ImageStatic.js) | **Con:** about 261 kB, plus a 143 kB worker file [[Local test](GEO-11-maplibre-for-image-on-map-research.md)] |
| Vector basemap | **Con:** needs [`ol-mapbox-style`](https://github.com/openlayers/ol-mapbox-style), which gets fonts from another service by default. Users report [blurry lines](https://github.com/openlayers/openlayers/issues/13710) | **Pro:** its main strength. Sharp at every zoom |
| Licence and upkeep | [BSD-2-Clause](https://registry.npmjs.org/ol). Active, a minor version every 2 to 4 months | [BSD-3-Clause](https://github.com/maplibre/maplibre-gl-js/blob/v6.23.1/LICENSE.txt). Very active, [43 stable releases in 2026](https://registry.npmjs.org/maplibre-gl) |

Raster basemaps, TypeScript types and React work with both. The two sizes come from different tools, so they are not an exact ratio.

**Reason for the recommendation [Inference].** When the server warps the image, both libraries only draw a finished picture, so position is not the difference. OpenLayers also leaves a way to show polar images later, in a polar map view. Its weak point is a history of [bugs in browser warping](https://github.com/openlayers/openlayers/issues/16218). A server warp avoids them.

**MapLibre would be better if** the owner chooses a vector basemap (OpenFreeMap or a Protomaps file), or wants a globe view, and all users have WebGL2. So decide the basemap and the library together.

## Four-corner placement misses by hundreds of metres

A UTM rectangle has slightly curved edges in Web Mercator. Stretching a picture between four corners makes only the corners correct. These are the largest errors anywhere in the image, in ground metres, calculated with MapLibre's formulas and compared with GDAL [[Local test](GEO-11-maplibre-for-image-on-map-research.md)]:

| Unwarped image, placed by its corners | Largest error |
| --- | --- |
| UTM drone image, 500 m wide, 21° N | less than 0.01 m |
| UTM image, 10 km, 45° N | 4 m |
| Sentinel-2 tile (110 km), about 21° N | 186 m |
| Same, about 45° N | **484 m (48 pixels)** |
| Same, about 60° N | 816 m |
| EPSG:4326 image, 10° × 10°, 40–50° N | **24 km** |
| Any image already warped to EPSG:3857 | 0 m, before corner rounding |

For a Sentinel-2 tile at 14.9° north, the error is up to 66 m [Local test, main session]. It is lower because of the latitude, and because only the middle of the edges was measured. **A test with only a small drone image would hide the problem.**

For MapLibre, the server warp is necessary. For OpenLayers it is a strong recommendation: the browser needs an extra library (proj4js) for most CRSs, does not cover every CRS, and its single-image source [does not support rotated images](https://github.com/openlayers/openlayers/issues/4949). GDAL handles these cases, and its default approximation error is [0.125 pixel](https://gdal.org/en/stable/programs/gdalwarp.html).

## One picture per view is enough for a few users

The app already loads a sharp picture when movement stops. On a map, the browser sends the visible area, and `gdalwarp` returns one WebP.

| Method, 334 MB Sentinel-2 image [[Local test](GEO-11-basemaps-and-warping-research.md)] | Time | For | Against |
| --- | --- | --- | --- |
| One 1500 × 900 picture per view | 0.35 to 0.74 s | Simple. No extra files | A new request after each movement. Empty edges while panning |
| 24 tiles on request, 4 to 8 processes | 0.8 to 1.1 s | Finished tiles stay in place and in the browser cache | Many processes per view |
| All tiles made at upload | 18.7 s once | Fast afterwards | 3,073 files, and a longer upload |

**Update, 28 December 2026:** the owner chose tiles on request, because the browser can keep and reuse them. A later test was also faster: 12 tiles of 512 pixels took 0.4 to 0.6 s. See [the design](GEO-11-map-tiles-design.md). The first recommendation was: **one picture per view.** Change to tiles only if panning feels slow. The server work can be reused [Inference].

**Large files without overviews (smaller copies of the image) need care.** The full view of a 4.8 GB test file took 63 s without overviews and 0.33 s with them [[Local test](GEO-11-basemaps-and-warping-research.md)]. The present limit is 60 s. In a second test on a similar file, just after it was written, the same step took 7.7 s [Local test, main session]. So the time depends mostly on the disk and its cache.

There are two ways to avoid this:

- **Warp the small copy that the upload already makes (recommended).** The full view then never reads the large file. It keeps its position data: the 210 control points of a Sentinel-1 file were still there after the image was made smaller [Local test, main session]. Zoomed views read only the visible part: 0.4 s for a quarter of the image side, with the file in the disk cache. The first zoom steps on a very large file can still be slow.
- **Create overviews at upload.** This took another 63 s and 960 MB of disk space. They can go into a [separate `.ovr` file](https://gdal.org/en/stable/programs/gdaladdo.html), but the present `EMPTY_DIR` setting hides that file from GDAL.

## Only a self-hosted basemap keeps the location private

Each tile request tells the provider the place, the time and the network address. The map moves to the image automatically, so **opening an image is enough to send its location** [Inference]. The provider does not receive the image.

| Basemap | Cost and key | Licence points | Private? |
| --- | --- | --- | --- |
| [openstreetmap.org](https://operations.osmfoundation.org/policies/tiles/) (raster) | Free, no key | Visible attribution. No offline use. Access can end without notice | No |
| [OpenFreeMap](https://openfreemap.org/) (vector) | Free, no key | Commercial use allowed. No guarantee | No, but [normal logs keep no network or tile address](https://openfreemap.org/privacy/) |
| [CARTO](https://docs.carto.com/faqs/carto-basemaps) | Free key, up to 1 million tiles a month for commercial use | No cache on our server | No |
| [Stadia Maps](https://stadiamaps.com/pricing/) | Free plan, then from $20 a month | Free plan: no commercial use, but [demonstration is allowed](https://stadiamaps.com/terms-of-service/) | No |
| [MapTiler](https://www.maptiler.com/cloud/pricing/) (also satellite) | Free plan, then from $30 a month. Key needed | Free plan: non-commercial use, tests and prototypes | No |
| [EOxCloudless](https://cloudless.eox.at/documentation/license) (satellite) | Free for non-commercial use | Commercial use needs a licence | No |
| [Protomaps file](https://docs.protomaps.com/basemaps/downloads) on our server (vector) | Free | Attribution needed | **Yes** |
| [Natural Earth](https://www.naturalearthdata.com/about/terms-of-use/) on our server | Free | Public domain | **Yes** |

A full Protomaps planet is about 120 GB, but the whole world to zoom 6 was [46 MB in a 2023 build](https://til.simonwillison.net/gis/pmtiles). Natural Earth country borders are under 5 MB. Neither shows streets. A vector style also needs its fonts and icons on our server.

We suggest a server setting: own files, a provider address, or none. The responsible person should check the licence terms; this is not legal advice.

## A missing CRS can be read or narrowed, but not guessed

| Group | Evidence | What the app should do |
| --- | --- | --- |
| **1. Exact: the data is there, but not in the usual place** | Ground control points (GCPs) with their own CRS. A CRS without an EPSG code. A full CRS name in a text label. | Show the map. Say where the position comes from |
| | Companion files (`.aux.xml`, `.prj`) | Not possible now: the app accepts one file. GDAL also ignores a `.prj` next to a TIFF |
| **2. Narrowing only** | Coordinate numbers, a Sentinel-2 tile ID in the file name, one GPS point from a drone photo, image matching | Show the badge and no map. Later, offer a short list that the user must confirm |
| **3. Impossible** | No CRS, position, control points, GPS or useful name. A local site grid | Show the badge and the plain image |

**Group 1 is real.** Two Sentinel-1 GRD files have no normal CRS, but each has 210 control points in WGS 84. A simple check would wrongly show "No CRS detected". The method also matters: default `gdalwarp` missed the points by up to **280 m** (76 m RMS), while `-tps` (thin plate spline) passed through all of them. With `-tps`, the full view took 0.4 s with overviews and 4.2 s without [Local test, main session]. The accuracy between the points was not measured.

Satellite images with RPC data (a camera model) are between groups 1 and 2. GDAL can place them, but a wrong ground height moves the image. Mark them "Approximate position", or leave them out of the first version.

**Group 2 cannot be applied automatically.** One ordinary UTM coordinate was valid in **422 different CRSs** [[Local test](../GEO-1-missing-crs-research.md)]. A wrong datum is harder to see: it moved test points by 35 to 488 m, so the image still looks almost right. Image matching needs [the approximate centre first](https://isprs-annals.copernicus.org/articles/XI-1-2026/159/2026/isprs-annals-XI-1-2026-159-2026.pdf).

**The server must check before it warps.** If a file has coordinates but no CRS, `gdalwarp` reports success and writes the image in a wrong place [[Local test](../GEO-1-missing-crs-research.md)].

## Known limits

**Poles.** Web Mercator ends at about 85.05° north and south. Anything beyond cannot be shown. The app should say so.

**180° line.** For images that cross it, GDAL's automatic extent becomes as wide as the world. A view with explicit bounds worked in GDAL [[Local test](GEO-11-basemaps-and-warping-research.md)], but was not tested in either library.

**Old national datums.** Exact conversion can need grid files that are not installed here. GDAL then uses a less exact method without a warning. For NAD27, that method had a stated accuracy of 7 m. The options `-to ONLY_BEST=YES -to ALLOW_BALLPARK=NO` find these cases [[Local test](GEO-11-basemaps-and-warping-research.md)]. CRSs based on WGS 84 are not affected.

**Basemap accuracy.** Basemaps can be [several metres wrong](GEO-11-basemaps-and-warping-research.md). Test the position with calculated coordinates, not by eye.

**WebGL.** With MapLibre, keep the plain view as a fallback. Neither library was tested on a virtual or remote desktop.

## Open points

The project owner needs to decide:

1. **Library:** OpenLayers (recommended) or MapLibre.
2. **Basemap:** own files, a provider, or a setting for both. This depends on how sensitive the image locations are.
3. **Approximate positions:** show files with control points or RPC on the map with a note, or not at all?
4. **CRS but no position, or a local grid:** the image cannot be placed, but "No CRS detected" is not accurate. Is a different badge text wanted?
5. **User-selected CRS:** wanted later, or not?
6. **Large files:** is it enough to warp the small copy, or should the server also create overviews? Overviews need a longer time limit, more disk space and a change to the `EMPTY_DIR` rule.

`REQUIREMENTS.md` still assumes no map and must be updated after these decisions. Still to measure: a real scene near 5000 MB (the 4.8 GB file was an enlarged copy), and several users at once.
