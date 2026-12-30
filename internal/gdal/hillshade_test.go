package gdal_test

import (
	"context"
	"testing"

	"geotiff-viewer/internal/gdal"
)

func TestHillshadeArgs(t *testing.T) {
	c := record(t, func(ctx context.Context, client gdal.Client) error {
		return client.Hillshade(ctx, gdal.Input{Path: "dem.tif"}, "shade.tif",
			gdal.HillshadeOptions{Azimuth: 315, Altitude: 45, Exaggeration: 2.5, Scale: 0.5})
	})
	checkArgs(t, c, "gdaldem", "hillshade -q -compute_edges -az 315 -alt 45 -z 2.5 -s 0.5 dem.tif shade.tif")
}

func TestWarpElevationArgs(t *testing.T) {
	noData := -99999.0
	c := record(t, func(ctx context.Context, client gdal.Client) error {
		return client.Warp(ctx, gdal.Input{Path: "a.vrt"}, "b.tif", gdal.WarpOptions{
			Format: gdal.GTiff, DataType: gdal.Float32, NoData: &noData, PixelSpace: true, Compress: true, Exact: true})
	})
	checkArgs(t, c, "gdalwarp", "-q -of GTiff -ot Float32 -dstnodata -99999 "+
		"-to SRC_METHOD=NO_GEOTRANSFORM -to DST_METHOD=NO_GEOTRANSFORM -et 0 -co COMPRESS=DEFLATE a.vrt b.tif")
}

func TestTranslateGrayArgs(t *testing.T) {
	c := record(t, func(ctx context.Context, client gdal.Client) error {
		return client.Translate(ctx, gdal.Input{Path: "a.tif"}, "b.vrt", gdal.TranslateOptions{Gray: true})
	})
	checkArgs(t, c, "gdal_translate", "-q -colorinterp gray a.tif b.vrt")
}

func TestTranslateGrayBandsArgs(t *testing.T) {
	c := record(t, func(ctx context.Context, client gdal.Client) error {
		return client.Translate(ctx, gdal.Input{Path: "a.tif"}, "b.tif", gdal.TranslateOptions{
			Bands: []gdal.Band{{Number: 3}, {Number: 4}, {Number: 3, Mask: true}, {Number: 4, Mask: true}},
			Gray:  true,
		})
	})
	checkArgs(t, c, "gdal_translate",
		"-q -b 3 -b 4 -b mask,3 -b mask,4 -colorinterp gray,gray,gray,gray a.tif b.tif")
}
