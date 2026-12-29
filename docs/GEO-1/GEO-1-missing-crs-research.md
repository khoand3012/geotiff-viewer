# Detecting or deriving a missing CRS

State: 28 December 2026. Labels used in this file:

- **[sourced]**: from a page that was read. The link is given.
- **[snippet]**: from a search result summary only. The page itself was not read. Weaker.
- **[local test]**: tested on this computer with GDAL 3.13.4, PROJ 9.9.1 and EPSG database v13.108, on small files made for the test.
- **[inference]**: a conclusion, not a direct finding.

## Is there any way to detect or derive the CRS?

### Takeaway
Sometimes. If the position data is really in the file (or a companion file), it can be read exactly. If only coordinate numbers are left, they give a list of candidates, not an answer. If there are no coordinates at all, nothing in the TIFF structure can give the position.

### Cited Findings

**(a) Exact: the information is there, but a check for "a CRS with an EPSG code" misses it**

| Where | How to use it | Reliability | Failure modes | Effort |
|---|---|---|---|---|
| CRS defined by parameters, with no EPSG code | GDAL builds the CRS by itself. Do not demand an EPSG code | High | Datum may be unnamed | None |
| GCPs with their own CRS | `gdalwarp` uses them by default | Good, depends on the points | Few or bad points give a bent or shifted image | Low |
| RPC coefficients (tag 50844) | `gdalwarp` uses them | Approximate | Wrong height moves the image | Low, or medium with a DEM |
| CRS name or ESRI PE string in a citation, which GDAL reports as `ENGCRS` | Read the name, look it up in PROJ | High if the match is exact | Free-text names do not match | Medium |
| Companion `.aux.xml` or ESRI `.xml` | GDAL reads them if they are next to the file | High | The user uploads one file, so they are not there | Medium: needs a multi-file upload |
| Companion `.prj` | GDAL does **not** read it for a TIFF. Pass it with `-s_srs` | High if it is the right file | As above | Medium |

**(b) Narrowing: gives candidates, not proof**

| Evidence | What it gives | Main failure mode | Effort |
|---|---|---|---|
| Size of the coordinate numbers | Degrees or metres; a list of hundreds of CRSs | Many places accept the same numbers | Low |
| Numbers plus a country or area from the user | About 20 to 30 projected CRSs | Zone and datum still open | Medium |
| Sentinel-2 tile ID in the file name | Exact UTM zone, for an unchanged original file | File renamed, cropped or reprojected | Low |
| Landsat path/row in the file name | Approximate scene area, not the CRS | Zone is in the metadata, not in the name | Medium |
| EXIF GPS of a drone photo | One camera point | No image corners, scale or rotation from the point alone | Medium |
| Image matching with reference imagery | An estimated position | Needs an approximate location; fails on water and plants | High |

**(c) Impossible from the file alone** [inference]

- No CRS, no geotransform, no GCPs, no RPC, no GPS and no useful name.
- Telling which UTM zone is right from the numbers only.
- Telling the datum from the numbers only.
- An engineering (local site) CRS with no link to the Earth.

### Inferences
- The honest answer to the user's question is: "Yes, if the data is in an unusual place. No, if it is really missing. In between we can only suggest."
- Class (a) can be applied automatically. Class (b) must be confirmed by a person.

### Gaps
- No source was found that measures how often real files fall into each class.

## What does GDAL report, and what can be placed on a map?

### Takeaway
Do not decide from the exit code of `gdalwarp`. When the source has coordinates but no CRS, `gdalwarp -t_srs EPSG:3857` returns exit 0 and writes a file that claims to be EPSG:3857, in a wrong position. The server must check the CRS before it warps.

### Cited Findings

**Results of `gdalinfo -json` and `gdalwarp -t_srs EPSG:3857`** [local test]

| File | `coordinateSystem` | `geoTransform` | `gcps` | `wgs84Extent` | `gdalwarp` | Can be placed? |
|---|---|---|---|---|---|---|
| CRS + geotransform | yes | yes | no | yes | exit 0, correct | Yes |
| CRS, no geotransform | yes | absent | no | absent | exit 1 | No |
| Geotransform, no CRS | absent | yes | no | absent | **exit 0, wrong**: source numbers copied, labelled EPSG:3857 | No |
| Neither | absent | absent | no | absent | exit 1 | No |
| GCPs with CRS | absent at top level; it is in `gcps.coordinateSystem` | absent | yes | absent | exit 0, correct | Yes |
| GCPs without CRS | absent | absent | yes, with no `coordinateSystem` | absent | **exit 0, wrong**: degrees labelled as metres | No |
| RPC only | absent | absent | no | absent | exit 0, placed near the RPC centre, with or without `-rpc` | Yes, approximately |
| `LOCAL_CS` | present, WKT starts with `ENGCRS` | yes | no | absent | exit 1, "Cannot find coordinate operations" | No |

- "Absent" means that the JSON key is not there at all. [local test]
- The gdalwarp manual says "A source SRS must be available for reprojection to occur" and that the source SRS comes from the input file unless `-s_srs` is given. It does not say what happens when there is none. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html) [sourced]
- The GDAL data model says a dataset normally has either a geotransform, GCPs or neither, and that an empty CRS means nothing is known about it. GCPs have their own CRS, separate from the main one. — [Raster data model](https://gdal.org/en/stable/user/raster_data_model.html) [sourced]
- `gdalwarp` can use polynomials (`-order`) or thin plate spline (`-tps`) for GCPs, and `-rpc` for RPCs. — [gdalwarp](https://gdal.org/en/stable/programs/gdalwarp.html) [sourced]
- RPC maps the image to longitude, latitude and height. A fixed height (`RPC_HEIGHT`) or a height model (`RPC_DEM`) can be given. — [GDAL algorithms API](https://gdal.org/en/stable/api/gdal_alg.html) [sourced]
- In a synthetic RPC file, changing the height by 1000 m moved the output by about 223 m east-west and 230 m north-south in map units. The amount depends on the viewing angle, so this shows the effect, not a typical size. [local test]

**A CRS can be present and the position can still be wrong** [local test]

- An identity geotransform (`0,1,0,0,0,1`) that is written into a file is reported as real. With UTM 51N it was placed at about 118.5 E, 0 N, exit 0.
- A UTM 51N CRS with degree numbers (121, 14) was also accepted and placed at about 118.5 E, 0 N.
- EPSG:4326 with metre numbers (280000, 1450000) failed with exit 1 and hundreds of warning lines.
- GeoKeys that say only "geographic" with no datum gave a CRS named `unknown` with the ellipsoid text `unretrievable - using WGS84`. `gdalwarp` accepted it with exit 0. The datum is then an assumption by GDAL.

### Inferences
- A safe rule for "can be placed": (1) `coordinateSystem` is present, is not `ENGCRS`, and `geoTransform` is present; or (2) `gcps.coordinateSystem` is present; or (3) `metadata.RPC` is present. In all tests, `wgs84Extent` was present only in case 1, so it is a useful second check.
- A check of the main `coordinateSystem` only would wrongly show "No CRS detected" for case 2 and case 3.
- Comparing the resulting longitude and latitude with the CRS area of use would catch the "0 N" cases.
- RPC placement is not "exact". If it is shown, it should be labelled as approximate.

### Gaps
- Geolocation arrays, vertical-only and geocentric CRSs were not tested.
- Files with both GCPs and a geotransform were not tested. GDAL says it is undefined which one wins.

## Where can position data be inside a GeoTIFF?

### Takeaway
GDAL already turns most complete definitions into a CRS. Two useful cases remain that it does not: a CRS name or ESRI PE string that ends up inside an `ENGCRS` name, and EXIF GPS, which is hidden unless it is asked for.

### Cited Findings

| Place | GDAL makes a CRS by itself? | What `gdalinfo -json` shows |
|---|---|---|
| Projected CRS with user-defined parameters (no EPSG code) | Yes | `PROJCRS["unnamed"...]`, no EPSG ID. `gdalsrsinfo -e` suggested EPSG:32651 with 70 % confidence [local test] |
| Only a UTM projection code plus WGS 84 | Yes | Same as above [local test] |
| Citation only, for example `WGS 84 / UTM zone 51N` | No | `ENGCRS["WGS 84 / UTM zone 51N"...]`. The name can be looked up [local test] |
| "Projected", with a base CRS but no projection | No | `ENGCRS["unnamed"...]` [local test] |
| ESRI PE string in `PCSCitationGeoKey`, model type user-defined | Yes | `PROJCRS[...]` [local test] |
| ESRI PE string in a citation, model type projected, PCS user-defined, no other keys | No | `ENGCRS["ESRI PE String = PROJCS[...` [local test] |
| Tiepoint, pixel scale, transformation tags | Position only, no CRS | `geoTransform` or `gcps` [local test] |
| RPC tag 50844 | No CRS, but `gdalwarp` can use it | `metadata.RPC` [local test] |
| EXIF GPS | No | Nothing by default. `gdalinfo -json -mdd EXIF` shows `EXIF_GPSLatitude` and others [local test] |
| XMP | No | Raw XML in the `xml:XMP` domain — [GTiff driver](https://gdal.org/en/stable/drivers/raster/gtiff.html) [sourced] |
| `GDAL_METADATA` tag 42112 | It holds extra metadata items as XML | `metadata` — [GTiff driver](https://gdal.org/en/stable/drivers/raster/gtiff.html) [sourced] |

- The GDAL source code uses an ESRI PE string from `PCSCitationGeoKey` when the model type is not projected, geographic or geocentric. In that branch, a file with keys but no PE string becomes a `LOCAL_CS` named after the citation. — [gt_wkt_srs.cpp](https://raw.githubusercontent.com/OSGeo/gdal/master/frmts/gtiff/gt_wkt_srs.cpp) [sourced; only about 60 % of the file was read]
- Recovery works: the ESRI PE text was taken out of the `ENGCRS` name and given to `gdalsrsinfo -e -o epsg`, which returned EPSG:32651. [local test]
- Name lookup with `projinfo`: `WGS 84 / UTM zone 51N` and `WGS_1984_UTM_Zone_51N` were found. `UTM Zone 51 N with WGS84` and `PCS Name = WGS_1984_UTM_Zone_51N` failed. `UTM zone 51N` returned a UTM definition **without a datum**. [local test]

### Inferences
- A match on a full citation name is evidence from the file itself, so it can be treated as exact. The user should still see that the CRS was read from a text label.
- A name without a datum must not be accepted as exact.
- EXIF GPS gives one point (normally the camera). It can support "photo taken near here", but not a correct image overlay.
- GMLJP2 belongs to JPEG 2000 files, so it does not apply to a TIFF upload.

### Gaps
- The OGC GeoTIFF 1.1 standard could not be opened (time-out on two OGC addresses, HTTP 403 on a mirror). Its text on undefined and user-defined keys is not cited here.
- NITF-derived tags and real drone XMP were not tested.
- It is not known how common the citation-only and PE-string-only files are.

## What do companion files supply?

### Takeaway
A world file gives position but never a CRS. Because this viewer accepts one `.tif`, all companion data is lost unless the upload accepts more files.

### Cited Findings

| File | Gives | Read by GDAL for a TIFF? |
|---|---|---|
| `.tfw`, `.tifw`, `.tiffw`, `.wld` | Geotransform only | Yes [sourced, local test] |
| `.aux.xml` | CRS, geotransform and more | Yes; highest priority by default [sourced, local test] |
| `.xml` (ESRI metadata) | CRS code | Yes, minimal support since GDAL 3.7 [sourced, local test] |
| `.tab` (MapInfo) | Georeferencing | Yes [sourced] |
| `.RPB`, `_RPC.TXT` | RPC | Yes; they win over the tag in the file [sourced; `.RPB` local test] |
| `.prj` | CRS | **No**: a valid `.prj` beside the `.tif` and `.tfw` was ignored [local test] |

- The default order is `.aux.xml`, internal tags, `.tab`, world file, `.xml`. — [GTiff driver](https://gdal.org/en/stable/drivers/raster/gtiff.html) [sourced]

### Inferences
- `.ovr` holds overviews (smaller copies), not a separate position source.
- If multi-file upload is added, a `.prj` must be passed with `-s_srs`, and the world file must keep the same base name as the TIFF.

### Gaps
- `.imd` and vendor `.xml` files were not tested.

## How reliable is a guess from the coordinate numbers?

### Takeaway
Not reliable enough to place an image. One ordinary UTM coordinate was valid in 422 EPSG projected CRSs, in almost 200 different places.

### Cited Findings

EPSG v13.108 has 6,868 active projected CRSs. Each test coordinate was converted back to longitude and latitude in every CRS that could be computed (about 6,500), and counted if it fell inside that CRS's area of use. [local test]

| Coordinate | CRSs that accept it | Different 1-degree cells | WGS 84 / UTM zones that accept it |
|---|---|---|---|
| 280500, 1449500 | 422 | 198 | 60 (all northern) |
| 500000, 4649776 | 762 | 198 | 120 (60 northern, 60 southern) |
| 448262, 5411932 | 771 | 161 | not counted |
| 13466402, 1472120 (Web Mercator size) | 14 | 11 | not counted |

- Example: 280500, 1449500 is 120.98 E in UTM 51N, 102.98 E in UTM 48N and 179.02 W in UTM 1N, all at 13.10 N. As Web Mercator it is 2.52 E, 12.91 N. [local test]
- 121 E, 14 N was inside the area of use of 43 geographic 2D CRSs, including WGS 84, PRS92 and Luzon 1911. [local test]
- If the area is known (120-122 E, 13-15 N), 23 projected CRSs cover all of it and 29 touch it. [local test, pyproj `query_crs_info`]
- Esri's guide: values within ±180 and ±90 suggest degrees, and then the datum must still be found. Six to eight digits suggest a projected CRS. The method is to try candidates against known reference data. If nothing fits, research the source of the data. — [Esri](https://desktop.arcgis.com/en/arcmap/latest/map/projections/identifying-an-unknown-coordinate-system.htm) [sourced]
- The QGIS plugin CRS Guesser needs the user to say where the point should be. Its author says it "is not the preferred way to set the CRS". — [CRS Guesser](https://plugins.qgis.org/plugins/crs-guesser-main) [sourced]
- Other QGIS plugins for this exist: CRSFinder, CRS Finder, IdentifProj. — [IdentifProj](https://plugins.qgis.org/plugins/IdentifProj/) [snippet]

### Inferences
- "Looks like degrees" is a fairly strong hint for the CRS type, but a small local grid can also have numbers below 180. The datum stays unknown.
- Web Mercator numbers give a short list, but not a single answer.
- A guess becomes useful only when the user knows the area. Then the tool can show a short list, and the user can check the result against the basemap.

### Gaps
- The "projfinder" type of website was not found in the search, so it is not described here.

## Do file names help?

### Takeaway
A Sentinel-2 tile ID is the best case: it names the UTM zone. It is still only evidence, because names survive cropping and reprojection.

### Cited Findings
- Sentinel-2 product names contain a tile field `Txxxxx`. Level-1C and Level-2A tiles are in UTM/WGS84. — [SentiWiki](https://sentiwiki.copernicus.eu/web/s2-products) [sourced]
- The first two digits are the UTM zone and the third character is the latitude band. — [CESBIO](https://www.cesbio.cnrs.fr/multitemp/the-sentinel-2-tiles-how-they-work/) [snippet]
- A Landsat Collection 2 name has path and row (for example `183046`), while the UTM zone is listed in the scene metadata. — [EarthExplorer example](https://earthexplorer.usgs.gov/scene/metadata/full/5e81f14f59432a27/LC81830462025041LGN00/) [snippet]
- Landsat Level-1 uses northern UTM zones also for southern scenes, so northings there can be negative. — [USGS](https://usgs.gov/faqs/why-do-landsat-scenes-southern-hemisphere-display-negative-utm-values) [snippet; the page refused the direct request]

### Inferences
- `T51PTS` means zone 51. Band `P` is north of the equator (bands N to X are north), so the candidate is EPSG:32651.
- The tile ID can be cross-checked: the file's coordinates must fall inside that tile. If they do, the suggestion is strong. If not, reject it.
- Original Sentinel-2 images are JPEG 2000 with a CRS. A TIFF with this name has already been converted, so it may also have been reprojected.

### Gaps
- No measured reliability was found for file-name guesses.

## Can the image be matched with reference imagery?

### Takeaway
It works in research when the approximate location is already known. It is not a practical way to find an unknown location anywhere on Earth in this viewer.

### Cited Findings
- A 2026 ISPRS paper matched 4.8 m satellite images without georeferencing to a Sentinel-2 basemap, using SuperPoint, LightGlue and LoFTR. The average error was 8.05 m against Sentinel-2 in seven regions. — [ISPRS Annals 2026](https://isprs-annals.copernicus.org/articles/XI-1-2026/159/2026/isprs-annals-XI-1-2026-159-2026.pdf) [sourced]
- That method still needs the image **centre coordinates** to cut out the basemap area, plus a height model. Some patches over water or vegetation failed, and the authors list desert and ocean as future work. — [same paper](https://isprs-annals.copernicus.org/articles/XI-1-2026/159/2026/isprs-annals-XI-1-2026-159-2026.pdf) [sourced]
- GeoRefiner (December 2026) corrects satellite images that are 5.6 to 35.9 km off. It needs a Sentinel-2 image from a close date and a height model. The mean error was 10.6 m on seven tiles. Only one of nine matchers stayed below 19 m everywhere. — [arXiv 2612.14524](https://arxiv.org/abs/2612.14524) [sourced, abstract only]
- A 2026 benchmark on aerial images says learned matchers still have problems with large rotation and scale differences. — [ISPRS Annals 2026](https://isprs-annals.copernicus.org/articles/XI-2-2026/1/2026/isprs-annals-XI-2-2026-1-2026.pdf) [snippet; the search result did not make clear which of two papers in this volume]

### Inferences
- This gives an estimated position, not the position that the file states. It does not meet the requirement "at the exact coordinate that the file's CRS says".
- It also needs reference imagery, a height model and probably a GPU. The cost is not justified for this feature.

### Gaps
- No failure rate was found for a worldwide search with no location hint.

## How do other products behave, and what is good practice?

### Takeaway
Desktop GIS tools ask the user or show the layer as "unknown". The good practice for this viewer is: read what is really there, suggest if useful, and never apply a guess silently.

### Cited Findings
- **QGIS** has four settings for a layer without a CRS: leave it unknown, ask, use the project CRS, or use a default CRS. An icon marks layers without a CRS. The manual says a wrong choice puts the layer in the wrong place, and suggests checking the metadata or asking the author. — [QGIS manual](https://docs.qgis.org/latest/en/docs/user_manual/working_with_projections/working_with_projections.html) [sourced]
- **ArcGIS Pro** warns that the coordinate system is unknown and still draws the layer. In Esri's example, a map of Austria appears near the coast of Africa. The fix is to find the CRS in the documentation of the source and set it with Define Projection. — [Esri tutorial](https://learn.arcgis.com/en/projects/solve-common-projection-issues/) [sourced]
- **ArcMap**: data with an unknown CRS can be drawn but not projected. Esri says not to use its automatic "assumed geographic" CRS as the real one. — [Esri](https://desktop.arcgis.com/en/arcmap/latest/map/projections/identifying-an-unknown-coordinate-system.htm) [sourced]
- **GDAL** (`gdalwarp`) gives no error and writes wrong output when a geotransform exists without a CRS. [local test]
- **rio-tiler** (used by TiTiler) copies the CRS without a check for "missing" in its main reader. It uses GCPs if they are present. Its separate `ImageReader` shows images in pixel coordinates, without a map. — [rio-tiler source](https://raw.githubusercontent.com/cogeotiff/rio-tiler/main/rio_tiler/io/rasterio.py) [sourced]

### Inferences
- rio-tiler's split supports the planned design: a map view for placed images, and a plain image view for the others.
- Recommended behaviour:
  1. Use the exact sources: CRS + geotransform, or GCPs + CRS.
  2. If the CRS comes from a citation text or RPC, place the image and say so ("CRS read from text label", "Approximate position").
  3. Otherwise show the "No CRS detected" badge and the plain image, with no map.
  4. Optional later step: the user picks a CRS from a short list, sees a preview and confirms. The result is marked "CRS set by user".
- For the badge, separate the reasons if possible: "No CRS", "CRS but no position" and "Local coordinate system". The user's next step is different in each case.

### Gaps
- No official statement was found on how OpenAerialMap, geemap or leafmap handle a missing CRS.
- The exact error that TiTiler returns was not tested.

## How large is the error if the datum is wrong or grids are missing?

### Takeaway
A wrong datum typically moves the image by about 35 to 490 m. This is dangerous because the image still looks almost right. A wrong UTM zone moves it by at least one zone (6 degrees of longitude).

### Cited Findings

Shift when longitude and latitude in the old datum are read as if they were WGS 84 [local test]:

| Datum | Test point | Shift |
|---|---|---|
| NAD27 | Kansas (100 W, 40 N) | 35 m |
| OSGB36 | England (1 W, 52 N) | 115 m |
| ED50 | Germany (10 E, 50 N) | 120 m |
| Kertau 1968 | Kuala Lumpur (101.7 E, 3.1 N) | 163 m |
| PRS92 | Manila (121 E, 14.6 N) | 222 m |
| Luzon 1911 | Manila (121 E, 14.6 N) | 226 m |
| Tokyo | Tokyo (139.7 E, 35.7 N) | 462 m |
| Indian 1960 | Ho Chi Minh City (106.7 E, 10.8 N) | 488 m |

- Shifts in projected coordinates can be different. Esri gives about 200 m in northing between NAD27 and NAD83 in UTM. — [Esri](https://desktop.arcgis.com/en/arcmap/latest/map/projections/identifying-an-unknown-coordinate-system.htm) [sourced]
- Even with the right datum, the conversion has its own accuracy. PROJ lists 0.05 m for PRS92, 15 m for Kertau, 17 m for Luzon 1911 and 26 m for the Indian 1960 operation found. [local test, `projinfo --summary`]
- A "ballpark" transformation is PROJ's fallback when no known operation exists. Its accuracy is unknown, and it ranks below all others. — [PROJ](https://proj.org/en/stable/operations/operations_computation.html) [sourced]
- When a grid file is missing, PROJ marks the operation "at least one grid missing" and can use a less accurate one. — [PROJ](https://proj.org/en/stable/operations/operations_computation.html) [sourced]
- Example without grid files: for NAD27 in Kansas, the operations of 1.5 m needed a missing grid. The best one that could run was listed at 7 m. [local test]
- A CRS with an ellipsoid but no known datum (`+ellps=clrk66`) was converted to WGS 84 with **no shift and no error message**. [local test]
- QGIS shows a warning when a better transformation needs a file that is not installed. — [QGIS manual](https://docs.qgis.org/latest/en/docs/user_manual/working_with_projections/working_with_projections.html) [sourced]

### Inferences
- For files in WGS 84 (most satellite products), none of this matters.
- For old national datums, "exact" means "within the accuracy of the transformation". `projinfo -s <crs> -t EPSG:4326 --summary` can give this number and show "ballpark" or missing grids. The viewer could show a note if the accuracy is worse than a few pixels.
- At one zone apart, the error is about 670 km at the equator (6 x 111 km). This is easy to see on a map. A datum error is not.

### Gaps
- The shifts are for one point per datum. They change with location.
- The effect of installing the PROJ grid files was not tested.
