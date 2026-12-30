package gdal

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Point is a position: pixel and line of an image, or x and y in a CRS.
type Point struct{ X, Y float64 }

// TransformOptions says where the points go.
type TransformOptions struct {
	To            CRS
	ControlPoints bool // as in WarpOptions
	Inverse       bool // from positions in To to pixels
}

// ErrNotConverted: GDAL gave no usable result for one of the points.
var ErrNotConverted = errors.New("GDAL cannot convert these points")

// Transform converts pixel positions of the image to positions in a CRS, or, with
// Inverse, the other way.
func (c Client) Transform(ctx context.Context, in Input, points []Point, o TransformOptions) ([]Point, error) {
	var args []string
	if o.Inverse {
		args = append(args, "-i")
	}
	if o.To != "" {
		args = append(args, "-t_srs", string(o.To))
	}
	args = append(args, "-output_xy")
	if o.ControlPoints {
		args = append(args, "-tps")
	}
	var stdin strings.Builder
	for _, p := range points {
		fmt.Fprintf(&stdin, "%g %g\n", p.X, p.Y)
	}
	out, err := c.run(ctx, in, stdin.String(), "gdaltransform", append(args, in.Path)...)
	if err != nil {
		return nil, err
	}
	return parsePoints(string(out), len(points))
}

// parsePoints reads n points from the output of gdaltransform. For a point that
// it cannot convert, GDAL writes other text, nan or inf, and still succeeds.
func parsePoints(out string, n int) ([]Point, error) {
	fields := strings.Fields(out)
	if len(fields) != 2*n {
		return nil, ErrNotConverted
	}
	values := make([]float64, len(fields))
	for i, field := range fields {
		v, err := strconv.ParseFloat(field, 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, ErrNotConverted
		}
		values[i] = v
	}
	points := make([]Point, n)
	for i := range points {
		points[i] = Point{X: values[2*i], Y: values[2*i+1]}
	}
	return points, nil
}
