package model

import (
	"math"
	"strconv"
	"strings"
)

// Chart holds a table of values as numbers, for a diagram: a line for one
// row of values, a surface for several rows.
type Chart struct {
	// X and Y are the axes along the columns and the rows. Y has no
	// points for a line.
	X, Y Scale
	// Z holds the values, Z[row][col]. A value that is no number is NaN.
	Z [][]float64
	// ZName names the values, with their unit.
	ZName string
	// Text writes a value as the table does.
	Text func(row, col int) string

	// A chart of changes also has the state before them. Old holds the
	// values that changed and NaN for the others, OldX and OldY the
	// places of the axis points when an axis changed. Series and
	// OldSeries name the two states.
	Old               [][]float64
	OldX, OldY        []float64
	Series, OldSeries string
}

// Scale is an axis of a chart.
type Scale struct {
	// Name names the axis, with its unit.
	Name string
	// At is the place of every point along the axis.
	At []float64
	// Even says that the places are the numbers of the points, 0, 1, 2
	// and so on: the axis holds texts, does not ascend, or does not exist.
	Even bool
	// Text writes a point as the table does.
	Text func(i int) string
}

// Surface reports whether the chart has several rows.
func (c *Chart) Surface() bool { return len(c.Y.At) > 1 }

// Changes reports whether the chart has a state before changes.
func (c *Chart) Changes() bool { return c.Old != nil }

// Before returns the place and the value of a point before the changes,
// and whether any of them differs from what the point is now.
func (c *Chart) Before(row, col int) (x, y, z float64, changed bool) {
	x, z = c.X.At[col], c.Z[row][col]
	if c.Surface() {
		y = c.Y.At[row]
	}
	if c.Old == nil {
		return x, y, z, false
	}
	if old := c.Old[row][col]; !math.IsNaN(old) {
		z, changed = old, true
	}
	if c.OldX != nil && c.OldX[col] != x {
		x, changed = c.OldX[col], true
	}
	if c.OldY != nil && c.OldY[row] != y {
		y, changed = c.OldY[row], true
	}
	return x, y, z, changed
}

// maxChartPoints is the size up to which a table is drawn.
const maxChartPoints = 1 << 16

// chartData is what a chart is made of: an array as arrayGrid lays it out.
type chartData struct {
	dims []int
	// value returns value i of the array, NaN for a text.
	value func(i int) float64
	// points returns the points of an axis as numbers, nil when it has
	// none or holds texts.
	points func(dim int) []float64
	// label writes a point of an axis and text a value, as the table does.
	label func(dim, i int) string
	text  func(i int) string
	// units are the units of the axes, unit the one of the values.
	units []string
	unit  string
	// hasAxes says that the array has axes; without them the points are
	// counted.
	hasAxes bool
}

// chart returns the chart of the plane of the array. The second result is
// false when there is nothing to draw: fewer than two numbers.
func (s chartData) chart(plane []int) (Chart, bool) {
	rows, cols, offset := planeOf(s.dims, plane)
	if rows*cols < 2 || rows*cols > maxChartPoints {
		return Chart{}, false
	}
	// one column is a line just as one row is: along Y
	xDim, yDim := 0, 1
	index := func(r, c int) int { return offset + r*cols + c }
	if cols == 1 {
		xDim, cols, rows = 1, rows, 1
		index = func(_, c int) int { return offset + c }
	}
	c := Chart{X: s.scale(xDim, cols), ZName: "Value"}
	if unit := strings.TrimSpace(s.unit); unit != "" {
		c.ZName += " " + bracketed(unit)
	}
	if rows > 1 {
		c.Y = s.scale(yDim, rows)
	}
	numbers := 0
	c.Z = make([][]float64, rows)
	for r := range c.Z {
		c.Z[r] = make([]float64, cols)
		for k := range c.Z[r] {
			v := s.value(index(r, k))
			if math.IsInf(v, 0) {
				v = math.NaN()
			}
			if !math.IsNaN(v) {
				numbers++
			}
			c.Z[r][k] = v
		}
	}
	c.Text = func(r, k int) string { return s.text(index(r, k)) }
	return c, numbers >= 2
}

// scale makes the axis of a dimension with n points.
func (s chartData) scale(dim, n int) Scale {
	out := Scale{Name: "Index", Text: func(i int) string { return s.label(dim, i) }}
	if s.hasAxes {
		out.Name = axisName(dim, s.units)
	} else if len(s.dims) > 1 {
		out.Name = "Index " + axisLetter(dim)
	}
	if points := s.points(dim); len(points) >= n && ascending(points[:n]) {
		out.At = points[:n]
		return out
	}
	return even(out, n)
}

// even places the points of an axis by their number.
func even(s Scale, n int) Scale {
	s.Even = true
	s.At = make([]float64, n)
	for i := range s.At {
		s.At[i] = float64(i)
	}
	return s
}

// ascending reports whether every number is greater than the one before.
func ascending(points []float64) bool {
	for i, p := range points {
		if math.IsNaN(p) || math.IsInf(p, 0) || i > 0 && p <= points[i-1] {
			return false
		}
	}
	return true
}

// withOld adds the state before changes to a chart of the same size.
func (c Chart) withOld(old Chart, series, oldSeries string) Chart {
	if len(old.Z) != len(c.Z) || len(old.Z[0]) != len(c.Z[0]) {
		return c
	}
	c.Series, c.OldSeries = series, oldSeries
	c.Old = make([][]float64, len(c.Z))
	for r := range c.Z {
		c.Old[r] = make([]float64, len(c.Z[r]))
		for k := range c.Old[r] {
			c.Old[r][k] = math.NaN()
			if was := old.Z[r][k]; !sameNumber(was, c.Z[r][k]) {
				c.Old[r][k] = was
			}
		}
	}
	c.X, c.OldX = c.X.withOld(old.X)
	if c.Surface() {
		c.Y, c.OldY = c.Y.withOld(old.Y)
	}
	return c
}

// withOld returns the axis and the places its points had before, nil when
// they are the same. Both states are placed the same way: by number when
// one of them has to be.
func (s Scale) withOld(old Scale) (Scale, []float64) {
	if s.Even || old.Even {
		if !s.Even {
			s = even(s, len(s.At))
		}
		return s, nil
	}
	was, changed := make([]float64, len(s.At)), false
	for i, p := range s.At {
		was[i] = p
		if !sameNumber(old.At[i], p) {
			was[i], changed = old.At[i], true
		}
	}
	if !changed {
		return s, nil
	}
	return s, was
}

// Chart returns the values as numbers for a diagram, at the position
// plane of the third and further dimensions. The second result is false
// when the view has nothing to draw: texts, bytes, a single value.
func (v *ValueView) Chart(plane []int) (Chart, bool) {
	if v.chart == nil {
		return Chart{}, false
	}
	return v.chart(v.full(plane))
}

// tickStep returns the round distance (1, 2 or 5 times a power of ten)
// that divides the range from lo to hi into at most `most` parts.
func tickStep(lo, hi float64, most int) float64 {
	if most < 1 {
		most = 1
	}
	raw := (hi - lo) / float64(most)
	pow := math.Pow(10, math.Floor(math.Log10(raw)))
	for _, f := range []float64{1, 2, 5} {
		if f*pow >= raw*(1-1e-9) {
			return f * pow
		}
	}
	return 10 * pow
}

// ticksIn returns the multiples of step from lo to hi.
func ticksIn(lo, hi, step float64) []float64 {
	var ticks []float64
	slack := step * 1e-9
	for i := math.Ceil((lo - slack) / step); i*step <= hi+slack; i++ {
		ticks = append(ticks, i*step+0) // +0: no negative zero
	}
	return ticks
}

// Ticks returns round numbers that divide the range from lo to hi into at
// most `most` parts, and their distance.
func Ticks(lo, hi float64, most int) (ticks []float64, step float64) {
	if !(hi > lo) {
		return []float64{lo}, 1
	}
	step = tickStep(lo, hi, most)
	return ticksIn(lo, hi, step), step
}

// Bounds widens the range from lo to hi to round numbers and returns
// them with the ticks between them. A range without extent gets one.
func Bounds(lo, hi float64, most int) (from, to float64, ticks []float64, step float64) {
	if !(hi > lo) {
		pad := math.Abs(lo) / 10
		if pad == 0 {
			pad = 1
		}
		lo, hi = lo-pad, lo+pad
	}
	step = tickStep(lo, hi, most)
	slack := step * 1e-9
	from = math.Floor((lo+slack)/step)*step + 0
	to = math.Ceil((hi-slack)/step)*step + 0
	return from, to, ticksIn(from, to, step), step
}

// TickText writes a tick with the decimal places its distance needs.
func TickText(v, step float64) string {
	if v == 0 {
		return "0"
	}
	if a := math.Abs(v); a >= 1e9 || a < 1e-6 {
		return strconv.FormatFloat(v, 'g', 4, 64)
	}
	decimals := 0
	if step > 0 && step < 1 {
		decimals = int(math.Ceil(-math.Log10(step) - 1e-9))
	}
	return strconv.FormatFloat(v, 'f', decimals, 64)
}
