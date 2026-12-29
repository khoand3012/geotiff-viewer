package gdal

import "context"

// HillshadeOptions says how to light elevation.
type HillshadeOptions struct {
	Azimuth      float64 // where the light comes from, in degrees from north
	Altitude     float64 // of the light above the horizon, in degrees
	Exaggeration float64 // of the elevation
	Scale        float64 // the unit of the elevation for one unit of the position
}

// Hillshade writes the elevation of in to the file dst as light and shadow, 1 to
// 255, with NoData 0. The edges of the data get values too.
func (c Client) Hillshade(ctx context.Context, in Input, dst string, o HillshadeOptions) error {
	_, err := c.run(ctx, in, "", "gdaldem", "hillshade", "-q", "-compute_edges",
		"-az", formatFloat(o.Azimuth), "-alt", formatFloat(o.Altitude),
		"-z", formatFloat(o.Exaggeration), "-s", formatFloat(o.Scale), in.Path, dst)
	return err
}
