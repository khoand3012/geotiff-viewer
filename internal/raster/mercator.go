package raster

import "math"

// Calculations for Web Mercator (EPSG:3857) map tiles. They run no command.

const (
	worldHalf = 20037508.342789244 // metres from the centre to each edge of the world
	tileSize  = 512                // pixels
)

// pixelWidth is the width of one tile pixel at zoom z, in metres.
func pixelWidth(z int) float64 {
	return math.Ldexp(2*worldHalf/tileSize, -z)
}

// TileBounds is the area of a tile: west, south, east, north, in metres.
// Tile y 0 is in the north.
func TileBounds(z, x, y int) [4]float64 {
	side := tileSize * pixelWidth(z)
	west := -worldHalf + float64(x)*side
	north := worldHalf - float64(y)*side
	return [4]float64{west, north - side, west + side, north}
}

// zoomRange gives the zooms for an image. extent is west, south, east, north,
// and resolution is the width of one image pixel, both in metres.
//
// min is the largest zoom where the image fits in the size of one tile. max is
// the first zoom that shows every image pixel, plus 2. Neither is below 0.
func zoomRange(extent [4]float64, resolution float64) (min, max int) {
	const rounding = 1e-6 // against rounding errors at a whole zoom

	longer := math.Max(extent[2]-extent[0], extent[3]-extent[1])
	min = int(math.Floor(math.Log2(2*worldHalf/longer) + rounding))
	if min < 0 {
		min = 0
	}
	max = int(math.Ceil(math.Log2(pixelWidth(0)/resolution)-rounding)) + 2
	if max < 0 { // an image with very large pixels
		max = 0
	}
	if min > max { // a very small image
		min = max
	}
	return min, max
}
