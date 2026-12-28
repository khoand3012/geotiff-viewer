# World basemaps, and warping a GeoTIFF onto a Web Mercator map

State: 28 December 2026. GDAL 3.13.4, PROJ 9.9.1.

Labels used on each claim:

- **[Sourced]**: read on the linked page. Pages were read through a tool that summarises them, so check the exact words before you quote a licence.
- **[Search result]**: seen only in a search result summary. The page itself was not opened. Weaker.
- **[Local test]**: measured on the developer computer (Windows 11, 20 logical processors, files already in the disk cache). Times are real elapsed times and include the start of the process.
- **[Inference]**: a conclusion, not a fact from a source.

This is not legal advice. Licence terms need a check by the person responsible.

## A1. May a small internal demo use the openstreetmap.org raster tiles?

### Takeaway
Yes in practice: the policy does not forbid a small web app, if it shows the attribution, sends a valid `Referer` and does not download in advance. There is no guarantee, and the policy forbids offline use. It is a street map only, with no satellite images.

### Cited Findings
- [Sourced] The only correct address is `https://tile.openstreetmap.org/{z}/{x}/{y}.png`. Make the address configurable, so that it can be changed. — [OSMF tile policy](https://operations.osmfoundation.org/policies/tiles/)
- [Sourced] Attribution must be clearly visible, normally at the bottom right. It must not be hidden behind a button or placed off screen. — [OSMF tile policy](https://operations.osmfoundation.org/policies/tiles/)
- [Sourced] Websites must send a correct `Referer`. Do not set a `Referrer-Policy` that removes it. Programs that are not browsers must send their own `User-Agent`. — [OSMF tile policy](https://operations.osmfoundation.org/policies/tiles/)
- [Sourced] Do not send `no-cache` headers. Respect the cache headers. — [OSMF tile policy](https://operations.osmfoundation.org/policies/tiles/)
- [Sourced] Not allowed: download in advance, tile archives, offline use, headless programs that move the map. A server that passes on and caches the tiles is "not recommended". — [OSMF tile policy](https://operations.osmfoundation.org/policies/tiles/)
- [Sourced] There is no service guarantee. Access can be blocked without notice. Commercial services can lose access at any time. — [OSMF tile policy](https://operations.osmfoundation.org/policies/tiles/)
- [Sourced] When blocked, the user sees a tile with an error text, for example "Referer is required". That block ends automatically when the header is sent. `strict-origin-when-cross-origin` is a suitable `Referrer-Policy`. — [OSM wiki, Blocked tiles](https://wiki.openstreetmap.org/wiki/Blocked_tiles)
- [Sourced] OSMF also has vector tiles at `vector.openstreetmap.org` (Shortbread schema), with similar rules. — [OSMF vector tile policy](https://operations.osmfoundation.org/policies/vector/)
- [Sourced] Do not send personal or confidential data to OSMF services. — [OSMF tile policy](https://operations.osmfoundation.org/policies/tiles/)

### Inferences
- [Inference] The app's own pages must not send `Referrer-Policy: no-referrer`, or the basemap will show "Referer is required".
- [Inference] The `Referer` tells the provider the internal address of the app, for example `http://192.168.1.5:8080/`.

### Gaps
- The policy does not name "small internal demo". "Allowed" is a reading of the rules, not a written permission.

## A2. Which other basemaps are possible?

### Takeaway
OpenFreeMap is the simplest hosted choice: free, no key, commercial use allowed, a clear log policy. For satellite images, every source found needs a key, a paid plan or a licence check. Protomaps or Natural Earth files on the own server are the only choices where no other party sees the viewed place.

### Cited Findings

| Source | Cost and key | Commercial use | Type | Satellite images | Evidence |
| --- | --- | --- | --- | --- | --- |
| openstreetmap.org | Free, no key | No separate rule, access can end at any time | Raster | No | [Sourced] [policy](https://operations.osmfoundation.org/policies/tiles/) |
| OpenFreeMap | Free, no key, no request limit, no guarantee | Allowed | Vector (OpenMapTiles schema) | Not offered on the page | [Sourced] [home page](https://openfreemap.org/) |
| CARTO | Free key. Free up to 1 million tile requests a month for commercial use, 5 million for other use | Allowed inside the limit | Raster and vector | Not mentioned | [Sourced] [FAQ](https://docs.carto.com/faqs/carto-basemaps) |
| Stadia Maps | Free plan: 200,000 credits a month. Paid from $20 a month | Not on the free plan | Raster and vector | Not on the free plan. From the $80 plan | [Sourced] [pricing](https://stadiamaps.com/pricing/) |
| MapTiler Cloud | Free plan: 100,000 API requests and 5,000 sessions a month. Paid from $30 a month. Key needed | Free plan: only non-commercial, tests and prototypes | Raster and vector | Yes. Not clear for the free plan | [Sourced] [pricing](https://www.maptiler.com/cloud/pricing/), [terms](https://www.maptiler.com/terms/cloud/) |
| Esri (ArcGIS Location Platform) | Account needed. 2 million tiles a month free, then $0.15 per 1,000 | By agreement | Raster, 512 pixel tiles | World Imagery exists as a separate service, see below | [Sourced] [static tiles](https://developers.arcgis.com/rest/static-basemap-tiles/) |
| EOxCloudless (Sentinel-2) | Free for non-commercial use | Needs a licence from EOX | Raster | Yes | [Sourced] [licence](https://cloudless.eox.at/documentation/license) |
| Protomaps file on the own server | Free, no key | Open Database License, OSM attribution needed | Vector | No | [Sourced] [downloads](https://docs.protomaps.com/basemaps/downloads) |
| Natural Earth files on the own server | Free, no key | Public domain, no attribution needed | Raster and vector files | No (drawn relief and land cover) | [Sourced] [terms](https://www.naturalearthdata.com/about/terms-of-use/), [rasters](https://www.naturalearthdata.com/downloads/10m-raster-data/) |

**OpenFreeMap**
- [Sourced] Style addresses: `https://tiles.openfreemap.org/styles/liberty`, also `bright` and `positron`. MapLibre uses the address directly. OpenLayers needs the extra package `ol-mapbox-style`. — [Quick start](https://openfreemap.org/quick_start/)
- [Sourced] OpenMapTiles and OpenStreetMap must be credited. MapLibre adds this automatically. The project can also be self-hosted. — [OpenFreeMap](https://openfreemap.org/)

**CARTO**
- [Sourced] Since 25 September 2026, raster tiles without a key show "API KEY REQUIRED" instead of the map. Vector styles still load without a key today, but this may change. — [CARTO FAQ](https://docs.carto.com/faqs/carto-basemaps)
- [Sourced] Older examples on the internet that use CARTO raster tiles without a key therefore no longer work. The key is free and needs no CARTO account. — [CARTO FAQ](https://docs.carto.com/faqs/carto-basemaps)
- [Sourced] Use "by or for a business" counts as commercial. A proxy or cache on the server is forbidden. — [CARTO basemap terms](https://www.carto.com/legal/basemap-terms/)

**Stadia Maps**
- [Sourced] Any use by a for-profit organisation counts as commercial. The free plan also covers development, testing and pure demonstration. Server-side caching is forbidden. — [Stadia terms](https://stadiamaps.com/terms-of-service/)
- [Sourced] On `localhost` and `127.0.0.1` many endpoints work without a key, with strict rate limits. — [Stadia authentication](https://docs.stadiamaps.com/authentication/)

**Esri World Imagery**
- [Sourced] The item says: licensed under the Esri Master License Agreement, attribution "Esri, Vantor, Earthstar Geographics, and the GIS User Community", not intended for export of tiles for offline use. Resolution is 15 m worldwide at small scales, and 1.2 m to 30 cm for most of the world. — [World Imagery item](https://www.arcgis.com/sharing/rest/content/items/10df2279f9684e4a9f6a7f08febac2a9?f=json)
- [Sourced] The general terms allow free use only for internal purposes or non-commercial external purposes. Esri decides what is commercial, and can change or stop free services. — [Esri terms](https://www.esri.com/en-us/legal/terms/web-site-service)

**EOxCloudless**
- [Sourced] The current licence is CC BY-NC-SA 4.0 for non-commercial use. — [EOX licence](https://cloudless.eox.at/documentation/license)
- [Search result] The 2016 mosaic is CC BY 4.0, which allows commercial use. — [EOX non-commercial page](https://cloudless.eox.at/license-non-commercial)

### Inferences
- [Inference] For a demo inside a company, "non-commercial" is a risky reading for MapTiler and EOX. MapTiler allows "research & development", Stadia allows demonstration, and CARTO and OpenFreeMap allow commercial use, so those are the safer hosted choices.
- [Inference] The app's address on the office network is not `localhost`. A Stadia map without a key would work for the developer and fail for a viewer on another computer.

### Gaps
- Whether the old World Imagery address without a key (`services.arcgisonline.com`) may be used by an app without an Esri account: no clear official text was found. Do not treat "it works" as permission.
- Whether the MapTiler free plan includes satellite images: the pricing page does not say. An older announcement says yes. [Search result] — [MapTiler news](https://maptiler.com/news/2023/10/global-high-resolution-satellite-map)

## A3. How large is a self-hosted basemap?

### Takeaway
A world map for low zoom levels is small: about 46 MB for zoom 0 to 6 as a Protomaps file, or 1 to 9 MB of Natural Earth country and coast lines. A full street-level planet is about 120 GB.

### Cited Findings
- [Sourced] The Protomaps planet file (zoom 0 to 15) is about 120 GB. Each more zoom level roughly doubles the size. — [Protomaps downloads](https://docs.protomaps.com/basemaps/downloads)
- [Sourced] `pmtiles extract <address> out.pmtiles --maxzoom=6 --dry-run` on the build of 23 October 2023 reported 46 MB for the whole world. — [Simon Willison](https://til.simonwillison.net/gis/pmtiles)
- [Sourced] `pmtiles extract` downloads only the needed parts of the remote file, and supports `--maxzoom`, `--bbox` and `--region`. — [PMTiles CLI](https://docs.protomaps.com/pmtiles/cli)
- [Sourced] Do not link an app directly to the Protomaps download address. Copy the file to the own storage. — [Protomaps downloads](https://docs.protomaps.com/basemaps/downloads)
- [Local test] Natural Earth download sizes (compressed, from the server's response headers, 28 December 2026):

| File | Size |
| --- | --- |
| [Land, 1:110m](https://naciscdn.org/naturalearth/110m/physical/ne_110m_land.zip) | 0.07 MB |
| [Countries, 1:50m](https://naciscdn.org/naturalearth/50m/cultural/ne_50m_admin_0_countries.zip) | 0.8 MB |
| [Coastline, 1:10m](https://naciscdn.org/naturalearth/10m/physical/ne_10m_coastline.zip) | 3.1 MB |
| [Countries, 1:10m](https://naciscdn.org/naturalearth/10m/cultural/ne_10m_admin_0_countries.zip) | 4.9 MB |
| [Raster Natural Earth 1, 1:50m](https://naciscdn.org/naturalearth/50m/raster/NE1_50M_SR_W.zip) | 88 MB |
| [Raster Natural Earth 1, 1:10m, high resolution](https://naciscdn.org/naturalearth/10m/raster/NE1_HR_LC_SR_W_DR.zip) | 324 MB |

- [Sourced] The largest Natural Earth raster is 21,600 x 10,800 pixels for the whole world. — [Natural Earth](https://www.naturalearthdata.com/downloads/10m-raster-data/)

### Inferences
- [Inference] 21,600 pixels around the equator is about 1.9 km per pixel, close to zoom 6. Below that, the raster is blurry. For an image 5 km wide it gives no useful detail.
- [Inference] From 46 MB (zoom 6) to 120 GB (zoom 15) the real growth is about 2.4 times per level. Rough estimate for the world: 0.3 GB to zoom 8, 1.5 GB to zoom 10. Measure with `--dry-run` before you decide.
- [Inference] A practical mix is a world file to a low zoom plus a detailed extract (`--bbox`) for the areas of interest.
- [Inference] A PMTiles file can be served by the Go server as a normal file, because `http.ServeContent` supports range requests. Fonts and icons of the style must also be hosted locally, or they still contact another server.

### Gaps
- Current (December 2026) size of a low-zoom extract: not measured, because it needs the `pmtiles` program to be downloaded.

## A4. What does a basemap provider learn?

### Takeaway
Every tile request contains the zoom level and position, so the provider can see which place is viewed, from which network address and when. Only a basemap on the own server avoids this. No formal government or standards guidance on this was found.

### Cited Findings
- [Sourced] Matrix documents that requested tiles "can reveal our approximate location" and offers an own tile server as the solution. — [Matrix guide](https://matrix.org/docs/older/map-tile-server/)
- [Sourced] OpenFreeMap: each request has the network address, the requested address (which shows the viewed area), time, `User-Agent` and `Referer`. The normal logs keep no network address and no tile address, and are deleted after 7 days. Error logs may keep both. Cloudflare delivers the tiles. — [OpenFreeMap privacy](https://openfreemap.org/privacy/)
- [Sourced] OSMF: the records of visits include network address, referring page, time and pages accessed. A content delivery network is used, which "could potentially generate a record of your location at a large scale". No tile-specific log rule is given. — [OSMF privacy policy](https://osmfoundation.org/wiki/Privacy_Policy)
- [Sourced] CARTO: receives network address, `Referer`, `User-Agent`, key and time. Network addresses are shortened, and logs are kept 30 days in the United States. — [CARTO terms](https://www.carto.com/legal/basemap-terms/)

### Inferences
- [Inference] The app moves the map to the image automatically. So simply opening an image sends its location to the provider, with no action by the user.
- [Inference] The provider does not receive the image itself. It learns the place, the time, the zoom level and the office network address.
- [Inference] A proxy in the Go server hides the viewer's address and the `Referer`, but not the place. CARTO, Stadia and MapTiler forbid server-side caching, and OSMF does not recommend a proxy.
- [Inference] The basemap should be a server setting with the values "own files", "address of a provider" and "none", so that it can be turned off for sensitive images.

### Gaps
- Log rules of Stadia, MapTiler and Esri for tile requests were not checked in detail.

## A5. How exact are the basemaps?

### Takeaway
A correct image can look shifted by several metres, and sometimes 10 to 20 metres, against a basemap. Do not use the basemap to judge the warp. Compare numbers instead (see B6).

### Cited Findings
- [Sourced] OSM: 1.57 m in one study of a university campus in Saudi Arabia. This is one place only. — [El-Ashmawy 2016](https://journals.vilniustech.lt/index.php/GAC/article/view/2497)
- [Search result] OSM roads: 2.3 m on average in Calgary. 8.5 to 13 m on average for routes in three African cities. — [ICA abstract 2023](https://ica-abs.copernicus.org/articles/6/124/2023/ica-abs-6-124-2023.pdf), [Conetta](https://de.slideshare.net/AlfredoConettaMScBSc/b00624300egm701msc-researchpaperalfredoconetta03may15)
- [Search result] Esri World Imagery: accuracy depends on place and zoom level. Esri bug reports describe a shift of nearly 15 feet as inside the accuracy limits, and one place with 10 to 20 m accuracy. — [Esri bug 112894](https://support.esri.com/en-us/bug/there-is-a-shift-of-nearly-15-feet-between-the-esri-wor-bug-000112894), [Esri community](https://community.esri.com/t5/imagery-and-remote-sensing/why-am-i-seeing-alignment-issues-between-arconline-landsat-and/m-p/720945)
- [Sourced] World Imagery does not state one accuracy value. The "World Imagery with Metadata" map shows it per place. — [World Imagery item](https://www.arcgis.com/sharing/rest/content/items/10df2279f9684e4a9f6a7f08febac2a9?f=json)
- [Search result] Sentinel-2 images themselves have an error: the target is 12.5 m (95%), and a 2022 presentation reports under 7 m over Europe. — [ISPRS 2017](https://isprs-archives.copernicus.org/articles/XLII-1-W1/447/2017/isprs-archives-XLII-1-W1-447-2017.pdf), [ESA presentation 2022](https://earth.esa.int/living-planet-symposium-2022-presentations/23.05.Monday/Santiago_del_Chile/1330-1510/05_Enache.pdf)

### Inferences
- [Inference] One Sentinel-2 pixel is 10 m. Image error and basemap error together can give a visible shift of one or two pixels with a perfect warp.
- [Inference] A shift of 50 to several hundred metres is not a basemap error. It points to a wrong CRS or a wrong datum.
- [Inference] In mainland China, map services can use a shifted national system (GCJ-02). This is general knowledge and was not checked here.

### Gaps
- No single official accuracy value for World Imagery, OSM or Natural Earth worldwide was found.

## B1. Can one gdalwarp command make the picture for each view?

### Takeaway
Yes. One command writes the warped WebP directly, in 0.35 to 0.75 seconds on the 10,980 pixel test image. The condition is that the file has overviews. Without them, the whole view of a 4.8 GB file took 63 seconds, which is over the app's 60 second limit.

### Cited Findings

Command used, for `uint8` red, green, blue:

```
gdalwarp -q -overwrite -t_srs EPSG:3857 -dstalpha -r bilinear \
  -te XMIN YMIN XMAX YMAX -ts 1500 900 -of WEBP -co QUALITY=80 in.tif out.webp
```

**Sentinel-2 test image** (334 MB, UTM 51N, 1024 pixel blocks, internal overviews). Median of 3 runs.

| [Local test] One picture | Time |
| --- | --- |
| Only starting `gdalwarp` | 0.09 s |
| Whole image, 1500 x 900, bilinear | 0.35 s |
| Whole image, nearest | 0.33 s |
| Whole image, `-et 0` (exact) | 0.93 s |
| Whole image, `-ovr NONE` (overviews ignored) | 7.4 s |
| Small area at full detail, 1500 x 900, bilinear | 0.74 s |
| Small area, cubic | 0.78 s |
| Small area, `-et 0` | 1.10 s |

**Files without overviews**, whole image at 1500 x 900:

| [Local test] File | Bilinear | Nearest | Small area at full detail |
| --- | --- | --- | --- |
| Same image, strips, not compressed (362 MB) | 5.7 to 8.6 s | 0.8 s | 0.38 s |
| Same image, tiled, deflate (285 MB) | 6.9 to 7.3 s | 2.2 to 3.2 s | 0.38 s |
| Enlarged copy, 40,000 x 40,000, tiled, not compressed (4.8 GB) | **63 s** | 7.6 s | 0.76 s |
| The 4.8 GB file with an external `.ovr` file | 0.33 s | not tested | not tested |

- [Local test] `-multi -wo NUM_THREADS=ALL_CPUS -wm 1000` did not help on the 4.8 GB file: 62.7 s.
- [Local test] `gdaladdo -ro -r average` (levels 2 to 32, deflate, all processors) on the 4.8 GB file took 63 s and made a 960 MB `.ovr` file. On the 285 MB file it took 2 to 4 s and made 277 MB.
- [Sourced] `-ro` opens the file read-only and writes the overviews to a separate file, so the original does not change. — [gdaladdo](https://gdal.org/en/stable/programs/gdaladdo.html)
- [Local test] **`GDAL_DISABLE_READDIR_ON_OPEN=EMPTY_DIR` hides the `.ovr` file.** With it, the whole view took 7.1 s although the `.ovr` existed. With `FALSE` it took 0.34 s. The app sets `EMPTY_DIR` today.
- [Sourced] `EMPTY_DIR` makes GDAL see only the opened file, so neighbouring files are not loaded. — [GDAL configuration options](https://gdal.org/en/stable/user/configoptions.html)
- [Local test] A small georeferenced copy also works: `gdal_translate -outsize 2048 2048` (nearest) took 4.3 s on the 4.8 GB file and keeps the position. Warping the whole view from this copy took 0.74 s.

**Options**
- [Sourced] `-et` is the allowed error of the fast approximation. Default 0.125 pixel. `-et 0` turns the approximation off. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html)
- [Local test] With nearest resampling, 1.9% of the pixels differ between the default and `-et 0`, because a different neighbour is chosen at a pixel edge. The position differs by 0.125 pixel at most, so this is not visible as a shift.
- [Sourced] `-ovr AUTO` is the default and chooses the overview closest to the target resolution. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html)
- [Sourced] The default resampling is nearest. `-dstalpha` adds an alpha band for pixels without data. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html)
- [Local test] A view fully outside the image succeeds and gives an empty 224 byte WebP. This is not an error.

### Inferences
- [Inference] Overviews matter more than any other choice. Check for them at upload (`gdalinfo -json` lists them per band) and create them when they are missing and the image is larger than about 2048 pixels.
- [Inference] If the server uses `.ovr` files, it must not use `EMPTY_DIR` for the warp. This is safe only if the image's folder contains nothing but files written by the server.
- [Inference] Creating overviews for a 5 GB file needs more than the present 60 second limit, and up to about 20% to 100% more disk space.
- [Inference] The cheap alternative without `.ovr`: use the 2048 pixel copy for far views and the original for near views. Middle views of a very large file then stay slow.
- [Inference] The default `-et` is exact enough for display. `-et 0` costs 0.4 to 0.6 seconds more per view and gives nothing visible.

### Gaps
- Not measured: middle zoom levels without overviews, very large compressed strip files, memory use, several users at the same time, a cold disk cache.
- The 4.8 GB file is an enlarged copy, not a real scene. A compressed 5 GB file will be slower to read.

## B2. In which order: bands, brightness, warp, colour table?

### Takeaway
Warp first, then set the brightness: `gdalwarp -of VRT`, then `gdal_translate -scale` to WebP. A prepared VRT that includes the mask band loses the overviews and is 10 to 15 times slower for the whole view. Colour tables are the exception: expand the colours first and use nearest.

### Cited Findings
- [Local test] `gdalwarp` cannot write 16-bit data to WebP ("Only UInt8 bands supported"). `-ot Byte` only cuts values at 255, so the picture is almost white (mean 253 to 255). A separate brightness step is needed.
- [Local test] The working chain for `uint16`, with alpha from NoData:

```
gdalwarp -q -overwrite -t_srs EPSG:3857 -dstalpha -r bilinear -b 3 -b 2 -b 1 \
  -te ... -ts ... -of VRT in.tif view.vrt
gdal_translate -q -ot Byte -scale_1 LO HI 0 255 -scale_2 ... -scale_3 ... \
  -a_nodata none -colorinterp red,green,blue,alpha -of WEBP -co QUALITY=80 view.vrt out.webp
```

- [Sourced] This VRT chain is described in the GDAL documentation. The warp then runs during the second command. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html)
- [Local test] Scale before or after the warp gives almost the same picture. Mean values differ by 0.02 of 255.

| [Local test] Order, Sentinel-2 image, 1500 x 900 | Whole image | Small area |
| --- | --- | --- |
| Direct warp to WebP (no scale) | 0.35 s | 0.74 s |
| Warp to VRT, then scale and WebP (two commands) | 0.47 s | 0.57 s |
| VRT with bands, scale and `-b mask,1`, then warp | **6.2 s** | 0.47 s |
| VRT with bands and scale, no mask band, then warp | 0.43 s | not tested |

- [Local test] The VRT with `-b mask,1` shows no overviews in `gdalinfo`. This explains the slow result.
- [Local test] Colour table to WebP directly fails ("WEBP driver doesn't support 1 bands"). `gdal_translate -of VRT -expand rgba`, then `gdalwarp -r near -of WEBP` works, with correct colours.

### Inferences
- [Inference] The existing `-scale` values in `display.json` can be reused without change. The map then has the same colours as the present view.
- [Inference] Nearest is needed for a colour table because an average of two class numbers is a different class. After `-expand`, bilinear would mix colours and invent colours that are not in the table.
- [Inference] For photos: bilinear is a good default. When zoomed in past full detail, nearest keeps the pixels sharp, as the present zoom does.
- [Inference] `-r average` is an alternative for files without overviews when zoomed out. It must still read every pixel, so it does not solve the speed problem.

### Gaps
- Not tested: a file with an internal mask, a colour table with NoData in the warp chain, and whether an expanded colour table keeps the overviews.

## B3. One picture per view, or tiles?

### Takeaway
For one or a few users, one picture per view is simpler and as fast as tiles. Tiles feel better when the user pans a lot, because finished tiles stay in place and in the browser cache. Tiles on request are possible, but each needs its own process.

### Cited Findings

| [Local test] Method, Sentinel-2 image | Time | Disk space |
| --- | --- | --- |
| One 1500 x 900 picture | 0.35 to 0.74 s per view | none |
| One tile on request, 256 pixels | 0.25 to 0.27 s | none |
| One tile on request, 512 pixels | 0.29 to 0.35 s | none |
| 24 tiles of 256 pixels, one after the other | 3.7 s | none |
| 24 tiles, 4 processes at the same time | 1.1 s | none |
| 24 tiles, 8 or 20 processes | 0.8 s | none |
| All tiles in advance: `gdal raster tile`, zoom 7 to 14, WebP | 18.7 s once | 3,073 files, 37 MB |
| COG with `TILING_SCHEME=GoogleMapsCompatible`, WebP | 18.3 s once | one file, 34 MB |
| COG in the same scheme, deflate (no quality loss) | 18.1 s once | one file, 423 MB |
| One 256 pixel tile from that WebP COG, `gdal_translate -projwin` | 0.11 s | |
| One 256 pixel tile from a VRT of the whole warped image | 0.16 s | |

- [Sourced] `gdal raster tile` exists since GDAL 3.11. Default scheme `WebMercatorQuad`. `--min-zoom` is by default the same as the maximum zoom, so set it. It uses all processors, and `--skip-blank` leaves out empty tiles. — [gdal raster tile](https://gdal.org/en/stable/programs/gdal_raster_tile.html)
- [Sourced] `gdal2tiles` is deprecated since GDAL 3.13 and by default runs `gdal raster tile`. The old code will be removed in GDAL 3.15. — [gdal2tiles](https://gdal.org/en/stable/programs/gdal2tiles.html)
- [Local test] The help text of the new `gdal` command says that it is still provisional and that its behaviour can change.
- [Sourced] The COG scheme `GoogleMapsCompatible` reprojects to Web Mercator and changes the resolution to the closest zoom level. — [COG driver](https://gdal.org/en/stable/drivers/raster/cog.html)
- [Local test] The COG had 12,288 x 12,544 pixels of 9.55 units (zoom 14). The source is 10,980 x 10,980 pixels. So the pixels are not the original ones.
- [Local test] The COG command warned that the value 0 in valid pixels was changed to 1, because 0 is the NoData value.
- [Search result] A single picture must be made again for every map movement and can hardly be cached. Tiles load only at the new edge, but cause many more requests. These are forum and course texts, not measurements. — [GeoServer mailing list](https://discourse.osgeo.org/t/geoserver-users-tiled-or-singletile/42255), [Penn State](https://courses.ems.psu.edu/geog585/node/706)

### Inferences
- [Inference] A process start costs about 0.09 s. For 20 to 24 tiles this is about 2 seconds of processor time, spread over several processors. Limit the number of GDAL processes at the same time (4 to 8). More gave no gain.
- [Inference] Tiles in advance would take about 4 minutes for the 4.8 GB file (13 times more pixels). This is a long wait at upload, and also stores a second copy.
- [Inference] The one-picture method fits the present design: the app already replaces a blurry picture with a sharp one when movement stops. Request an area a little larger than the screen, so that small movements show no empty edge.
- [Inference] When the map moves fast, cancel the old request and stop its GDAL process, or old views use up the processors.
- [Inference] The view address must be built from rounded values if the browser cache should help.

### Gaps
- No measured study of user experience for one picture against tiles was found.
- Tiles for a file without overviews were not measured. Each zoomed-out tile would read a large part of the file.

## B4. What are the limits of Web Mercator, and what happens at 180 degrees and the poles?

### Takeaway
Web Mercator ends at about 85.06 degrees north and south. A view with explicit `-te` works across 180 degrees. The automatic extent does not: it becomes as wide as the world. Never use the `gdalwarp` default extent or `wgs84Extent` without a check.

### Cited Findings
- [Sourced] EPSG:3857 is valid from 85.06°S to 85.06°N. — [epsg.io](https://epsg.io/3857)
- [Sourced] An output pixel cannot use source pixels from both sides of the antimeridian or a pole when the source is in geographic coordinates. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html)

| [Local test] Case | Automatic extent | `wgs84Extent` of `gdalinfo` | View with explicit `-te` |
| --- | --- | --- | --- |
| EPSG:4326 image from 178° to 182° | Wrong use: 452 x 3 pixels, from -180° to 179.8° | 178 to 182 (goes past 180) | Correct on the east side, on the west side, and across (x up to 20,600,000) |
| UTM 60N image from 178.8° to 182.4° | Wrong use: 452 x 2 pixels, whole world width | 178.8 to **-177.6** (jumps) | Correct in all three views |
| World image in EPSG:4326, -90° to 90° | Correct. Warning: clamped to ±20,037,508.34 | -90 to 90 (outside the map) | Correct |
| Polar image, EPSG:3413 | Correct: 58.3° to 85.05° north, whole world width | **Useless**: all corners at 58.17° | Correct |

"Correct" means that the share of covered pixels matches the calculated share, or is plausible for the polar image.

### Inferences
- [Inference] Everything north or south of 85.06° cannot be shown. A polar image has a hole or a cut edge there. Tell the user when the image goes past this limit.
- [Inference] For an image across 180°, add 360 to negative longitudes when the longitudes jump, then calculate the extent. MapLibre or OpenLayers can then send views with x above 20,037,508, and `gdalwarp` accepted such a value.
- [Inference] Antimeridian and polar files are rare. A clear message is acceptable for a first version.

### Gaps
- Not tested: geographic images from 0° to 360°, and views that include more than one copy of the world.

## B5. Datum shifts: can the image be placed a few metres wrong without a message?

### Takeaway
Yes. For CRSs on WGS 84, there is no shift. For old national datums, PROJ needs grid files that this installation does not have. GDAL then uses a less exact method with **no error and no warning**. `-to ONLY_BEST=YES` or `projinfo` finds this case.

### Cited Findings
- [Local test] The installed PROJ data folder has no grid files for the tested regions.
- [Local test] UTM on WGS 84 to Web Mercator: one operation, accuracy "0 m". No grid needed.
- [Local test] NAD27 (EPSG:4267) to Web Mercator: `gdalwarp` ends with code 0 and prints nothing. `projinfo` shows that the more exact operation (2.15 m) has "at least one grid missing". The best available one has 7 m.
- [Local test] The same file with `-to ONLY_BEST=YES` fails with code 1 and names the missing files (`us_noaa_conus.tif`).
- [Local test] A CRS with an unknown datum (only an ellipsoid) also warps with code 0 and no message. `projinfo` shows "has ballpark transformation, unknown accuracy". `-to ALLOW_BALLPARK=NO` makes it fail with code 1.
- [Sourced] `ALLOW_BALLPARK` (default YES) and `ONLY_BEST` exist since GDAL 3.11. — [GDAL algorithms API](https://gdal.org/en/stable/api/gdal_alg.html)
- [Sourced] A "ballpark" operation is made up by PROJ when no registered one fits. Its accuracy is unknown. — [PROJ operations](https://proj.org/en/stable/operations/operations_computation.html)
- [Sourced] PROJ can download grids from `https://cdn.proj.org` with `PROJ_NETWORK=ON`. It then keeps a local cache of 300 MB at most. The user must allow this. `projsync` downloads the files in advance. — [PROJ network](https://proj.org/en/stable/usage/network.html)
- [Local test] The download is off by default here. With `PROJ_NETWORK=ON` it **failed** on this computer (certificate error), and the transformation then failed completely instead of using the less exact method.

Command to check a file at upload:

```
projinfo -s EPSG:4267 -t EPSG:3857 --spatial-test intersects --bbox W,S,E,N --summary
```

### Inferences
- [Inference] Recommended: try the warp with `-to ONLY_BEST=YES -to ALLOW_BALLPARK=NO`. If it fails, warp without these options and show a note such as "Position approximate: datum grid missing".
- [Inference] The error without a grid is typically a few metres to about 10 m with a registered operation. With a ballpark operation it can be 100 m or more, because the datum shift is left out.
- [Inference] A grid request also goes to another server and shows the region. For private use, install the files with `projsync` or the `proj-data` package.
- [Inference] `gdalwarp -ct` sets the operation by hand. It is not needed for this app.

### Gaps
- The real difference in metres with and without the grid was not measured, because no grids were downloaded.
- Not checked: how many files the users have on such old datums.

## B6. How should the server calculate the image outline?

### Takeaway
Calculate the extent with `gdalwarp -of VRT` followed by `gdalinfo -json`, not from the four corners. It is fast (about 0.1 to 0.2 s) and includes curved edges. Handle 180° and the poles separately (see B4).

### Cited Findings
- [Local test] `gdalinfo -json` gives `wgs84Extent` as a polygon of only the four corners. It is missing when the file has no CRS, and when it has only ground control points.
- [Local test] Sentinel-2 image: the top edge calculated from the corners lies up to 68 units (about 7 pixels) from the real, curved edge.
- [Local test] An image 300 km wide at 60° north: up to 6,083 units.
- [Local test] The true extent from `gdalwarp -of VRT` is `13381219.8, 1616473.2, 13495919.7, 1731888.7`.
- [Sourced] By default, GDAL samples 21 steps along the edges to find the source area. `SAMPLE_GRID=YES` also samples inside. — [GDAL warp options](https://gdal.org/en/stable/api/gdalwarp_cpp.html)

### Inferences
- [Inference] Placing the present unwarped picture on the map by its four corners is **not** exact. The corners are right, but the edges and the middle are shifted. It is acceptable only as a short first preview.
- [Inference] A good automatic test: take a known pixel, calculate its Web Mercator position with `gdaltransform`, and check that the warped picture has the pixel's colour there. This tests the position without a basemap.
- [Inference] To draw the outline, transform about 20 points per edge with `gdaltransform`.

### Gaps
- None important.

## B7. Images with ground control points (GCP) or RPC instead of a normal position

### Takeaway
`gdalwarp` can place both, but the accuracy depends on the points or on a height model. Treat them as "position approximate", or leave them out of the first version.

### Cited Findings
- [Local test] A file with four GCPs and EPSG:4326 warps correctly with no extra option. `gdalinfo -json` then has `gcps`, but no `geoTransform`, `coordinateSystem` or `wgs84Extent`. A check of `coordinateSystem` alone would show "No CRS" for this file, although it can be placed.
- [Local test] A file with no CRS and no position fails with code 1: "There is no affine transformation and no GCPs".
- [Sourced] `-tps` uses a thin plate spline through the points. `-order` sets a polynomial. By default, the order depends on the number of points. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html)
- [Sourced] RPC: without `RPC_HEIGHT` or `RPC_DEM`, GDAL uses the file's `HEIGHT_DEFAULT`, or height 0. A height model (`RPC_DEM`) is the right choice when the ground is not flat. — [GDAL algorithms API](https://gdal.org/en/stable/api/gdal_alg.html), [RPC transformer](https://gdal.org/en/stable/doxygen/gdal__alg_8h.html)
- [Sourced] Where the height model has no value, the transformation fails, unless `RPC_DEM_MISSING_VALUE` is set. Heights above the geoid are converted to the ellipsoid if the model's CRS says so. — [RPC transformer](https://gdal.org/en/stable/doxygen/gdal__alg_8h.html)
- [Sourced] With `RPC_DEM`, gdalwarp uses the exact mode by default (`-et 0`), so it is slower. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html)

### Inferences
- [Inference] The horizontal error from a wrong height is about the height error multiplied by the tangent of the viewing angle. At 20 degrees from vertical, 500 m of wrong height gives about 180 m of shift. So an RPC image without a height model must not be shown as "exact".
- [Inference] A height model adds a new data source, storage and licence question. It is outside a simple first version.

### Gaps
- No RPC file was available, so RPC was not tested.

## Recommended choice, for the developer to decide

### Takeaway
Basemap as a setting: own low-zoom files for sensitive images, OpenFreeMap (vector) or openstreetmap.org (raster) for normal demos. Warp: one `gdalwarp` picture per view, with overviews made at upload when they are missing.

### Cited Findings
- All facts are in the sections above.

### Inferences
- [Inference] Steps at upload: read metadata, check for a CRS, calculate the extent (B6), check the datum operation (B5), create `.ovr` if there are no overviews (B1).
- [Inference] Steps per view: check the numbers of the view, limit the size (for example 2048 pixels), warp to VRT, scale and write WebP (B2). For `uint8` with red, green and blue, one command is enough.
- [Inference] This conflicts with two present rules in `REQUIREMENTS.md`: `EMPTY_DIR` on every command that opens the upload, and the 60 second limit for each command. Both need a decision if overviews are created.
- [Inference] Move to tiles later only if panning feels slow. The same server functions can make a tile, because a tile is only a view with fixed bounds.

### Gaps
- The choice depends on how sensitive the images are. This is a decision for the project owner.
