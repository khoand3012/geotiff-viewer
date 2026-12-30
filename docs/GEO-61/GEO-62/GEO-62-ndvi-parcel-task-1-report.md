# GEO-62: 4-band Sentinel-2 images for NDVI

Date: 30 December 2026. Done by the session that leads the work.

GDAL 3.13.4 (the image of the app) read the bands B02, B03, B04 and B08 of each scene from `sentinel-cogs`, cut 20 x 20 km, and wrote one COG with DEFLATE.

| File | Size | Corner | EPSG |
| --- | --- | --- | --- |
| `S2A_51PTS_20240416_0_L2A_4band_20km.tif` | 30.7 MB | 250000, 1670000 | 32651 |
| `S2B_51PTS_20241127_0_L2A_4band_20km.tif` | 30.5 MB | 250000, 1670000 | 32651 |
| `S2B_32TNR_20241228_0_L2A_4band_20km.tif` | 18.4 MB | 550000, 5030000 | 32632 |

**Checked:** each file has 2000 x 2000 pixels of 10 m, uint16, NoData 0 and the band names blue, green, red, nir. A second read of the source by pixel window gave the same values for every pixel of all 12 bands.

**Where:** `E:\gis-onboard\reference\sentinel-2`, with the scene, archive folder, date and credit in its README. They are not in Git here.

**Cloud** in each area was measured with the scene classification of Sentinel-2 (classes 8, 9 and 10): 0.00%, 0.39% and 0.02%. The scene of 22 November 2024 was not used: it has 2.98% cloud and 22% shadow in this area.
