package model

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func chartOf(t *testing.T, d *Dataset, name string, source int, plane ...int) (Chart, bool) {
	t.Helper()
	views := d.Values(Ref{"CHARACTERISTIC", name})
	if source >= len(views) {
		t.Fatalf("%s has %d sources", name, len(views))
	}
	return views[source].Chart(plane)
}

// A curve is a line over its axis points, a map a surface over both
// axes, a cuboid a surface for every plane; the numbers are those of the
// table.
func TestChartOfCurveMapAndCuboid(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	for _, source := range []int{0, 1} {
		curve, ok := chartOf(t, d, "ASAM.C.CURVE.STD_AXIS", source)
		if !ok || curve.Surface() || curve.Changes() {
			t.Fatalf("source %d: the curve is no line: %+v", source, curve)
		}
		grid := d.Values(Ref{"CHARACTERISTIC", "ASAM.C.CURVE.STD_AXIS"})[source].Grid(Physical, nil)
		if len(curve.X.At) != grid.Cols || len(curve.Z) != 1 || len(curve.Z[0]) != grid.Cols || curve.X.Even {
			t.Fatalf("source %d: the curve has %d places for %d columns, even %v", source, len(curve.X.At), grid.Cols, curve.X.Even)
		}
		for c := 0; c < grid.Cols; c++ {
			if got, want := formatPhysical(curve.Z[0][c], -1), formatPhysical(parse(t, grid.Cell(0, c)), -1); got != want {
				t.Errorf("source %d, point %d: the chart has %s, the table %s", source, c, got, want)
			}
			if curve.Text(0, c) != grid.Cell(0, c) || curve.X.Text(c) != grid.ColHeader(c) {
				t.Errorf("source %d, point %d: texts %q at %q, the table has %q at %q", source, c, curve.Text(0, c), curve.X.Text(c), grid.Cell(0, c), grid.ColHeader(c))
			}
		}
		surface, ok := chartOf(t, d, "ASAM.C.MAP.STD_AXIS.STD_AXIS", source)
		grid = d.Values(Ref{"CHARACTERISTIC", "ASAM.C.MAP.STD_AXIS.STD_AXIS"})[source].Grid(Physical, nil)
		if !ok || !surface.Surface() || len(surface.Y.At) != grid.Rows || len(surface.X.At) != grid.Cols || len(surface.Z) != grid.Rows {
			t.Fatalf("source %d: the map is no surface of %d x %d: %+v", source, grid.Cols, grid.Rows, surface)
		}
		if surface.Text(grid.Rows-1, grid.Cols-1) != grid.Cell(grid.Rows-1, grid.Cols-1) || surface.Y.Text(1) != grid.RowHeader(1) {
			t.Errorf("source %d: the last value of the map is %q, the table has %q", source, surface.Text(grid.Rows-1, grid.Cols-1), grid.Cell(grid.Rows-1, grid.Cols-1))
		}
	}
	const cuboid = "ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS"
	view := d.Values(Ref{"CHARACTERISTIC", cuboid})[0]
	first, ok1 := view.Chart(nil)
	second, ok2 := view.Chart([]int{1})
	if !ok1 || !ok2 || !first.Surface() || fmt.Sprint(first.Z) == fmt.Sprint(second.Z) {
		t.Fatalf("the planes of the cuboid: %v %v\n%v\n%v", ok1, ok2, first.Z, second.Z)
	}
	if got, want := second.Text(0, 0), view.Grid(Physical, []int{1}).Cell(0, 0); got != want {
		t.Errorf("plane 1 of the cuboid begins with %q, the table with %q", got, want)
	}
}

func parse(t *testing.T, text string) float64 {
	t.Helper()
	var v float64
	if _, err := fmt.Sscan(text, &v); err != nil {
		t.Fatalf("%q is no number", text)
	}
	return v
}

// What cannot be drawn has no chart: a single value, a text, bytes, a
// memory block. Values of texts have none, an axis of texts is placed by
// the numbers of its points, and so is an axis that does not ascend.
func TestChartOnlyOfNumbers(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	for _, r := range []Ref{
		{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"},
		{"CHARACTERISTIC", "ASAM.C.ASCII.UBYTE.NUMBER_42"},
		{"BLOB", "ASAM.C.BLOB.TRANSFORMER_TEST"},
		{"CHARACTERISTIC", "ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE"},
	} {
		views := d.Values(r)
		if len(views) == 0 {
			t.Fatalf("%v has no values", r)
		}
		if c, ok := views[0].Chart(nil); ok {
			t.Errorf("%v has a chart: %+v", r, c)
		}
	}
	for _, e := range d.entries {
		if e.Kind == KindMemory {
			if _, ok := d.Values(e.Ref)[0].Chart(nil); ok {
				t.Errorf("the memory block %s has a chart", e.Name)
			}
		}
	}
	// the points of this axis are out of order: placed by their numbers
	axis := d.Values(Ref{"AXIS_PTS", "ASAM_I_AXIS_PTS_UBYTE_8"})[0]
	c, ok := axis.Chart(nil)
	if !ok || c.Surface() || !c.X.Even || c.X.Name != "Index" || c.X.At[3] != 3 {
		t.Errorf("the axis points: %v %+v", ok, c)
	}
	block, ok := d.Values(Ref{"CHARACTERISTIC", "ASAM.C.ARRAY.SWORD.MATRIX_DIM_3_4.ROW_DIR"})[0].Chart(nil)
	if !ok || !block.Surface() || !block.X.Even || block.X.Name != "Index X" || block.Y.Name != "Index Y" {
		t.Errorf("the matrix: %v %+v", ok, block)
	}
}

// The chart of a comparison has both states: the values that changed and
// the places of changed axis points, nothing for what stayed.
func TestChartOfChanges(t *testing.T) {
	a := load(t, Files{A2L: demoA2L, Data: demoHex})
	b := load(t, Files{A2L: demoA2L, Data: demoHex})
	const curve, surface = "ASAM.C.CURVE.STD_AXIS", "ASAM.C.MAP.STD_AXIS.STD_AXIS"
	if err := b.SetValue(Ref{"CHARACTERISTIC", curve}, 2, "99", Physical); err != nil {
		t.Fatal(err)
	}
	if err := b.SetValue(Ref{"CHARACTERISTIC", surface}, 0, "77", Physical); err != nil {
		t.Fatal(err)
	}
	sources := Sources([]*Dataset{a, b}, []string{"a", "b"}, []string{"[1]", "[2]"})
	changes := func(name string) Chart {
		t.Helper()
		_, views, ok := Compare(sources, name)
		if !ok {
			t.Fatalf("%s cannot be compared", name)
		}
		for i := range views {
			if c, ok := views[i].Chart(nil); ok && c.Changes() {
				return c
			}
		}
		t.Fatalf("%s has no chart of changes", name)
		return Chart{}
	}
	c := changes(curve)
	was := a.Values(Ref{"CHARACTERISTIC", curve})[0]
	old, _ := was.Chart(nil)
	for i := range c.Z[0] {
		_, _, z, changed := c.Before(0, i)
		if changed != (i == 2) || z != old.Z[0][i] {
			t.Errorf("point %d: before %v (changed %v), the first data set has %v", i, z, changed, old.Z[0][i])
		}
	}
	if c.Z[0][2] != 99 || c.OldX != nil || c.Series == "" || c.OldSeries == "" || c.Series == c.OldSeries {
		t.Errorf("the curve: now %v, old places %v, states %q and %q", c.Z[0][2], c.OldX, c.OldSeries, c.Series)
	}
	if text := c.Text(0, 2); !strings.HasPrefix(text, old.Text(0, 2)+" -> 99") {
		t.Errorf("the changed point reads %q", text)
	}
	m := changes(surface)
	if _, _, _, changed := m.Before(0, 0); !changed || m.Z[0][0] != 77 || !math.IsNaN(m.Old[1][1]) {
		t.Errorf("the map: %v, old %v", m.Z[0], m.Old)
	}
}

func TestTicks(t *testing.T) {
	for _, c := range []struct {
		lo, hi float64
		most   int
		want   string
	}{
		{0, 100, 5, "[0 20 40 60 80 100]"},
		{0, 1, 4, "[0 0.5 1.0]"},
		{-3, 7, 5, "[-2 0 2 4 6]"},
		{0.12, 0.19, 4, "[0.12 0.14 0.16 0.18]"},
		{1000, 6500, 6, "[1000 2000 3000 4000 5000 6000]"},
		{5, 5, 4, "[5]"},
	} {
		ticks, step := Ticks(c.lo, c.hi, c.most)
		texts := make([]string, len(ticks))
		for i, v := range ticks {
			texts[i] = TickText(v, step)
		}
		if got := fmt.Sprint(texts); got != c.want {
			t.Errorf("ticks from %v to %v: %s, want %s", c.lo, c.hi, got, c.want)
		}
	}
	for _, c := range []struct{ lo, hi, from, to float64 }{
		{3, 97, 0, 100}, {-0.4, 0.4, -0.4, 0.4}, {5, 5, 4.4, 5.6}, {0, 0, -1, 1}, {-12, 250, -50, 250},
	} {
		from, to, ticks, _ := Bounds(c.lo, c.hi, 6)
		if math.Abs(from-c.from) > 1e-9 || math.Abs(to-c.to) > 1e-9 || len(ticks) < 2 || ticks[0] != from || math.Abs(ticks[len(ticks)-1]-to) > 1e-9 {
			t.Errorf("bounds of %v ... %v: %v ... %v with %v, want %v ... %v", c.lo, c.hi, from, to, ticks, c.from, c.to)
		}
	}
	if got := TickText(1.5e12, 5e11); got != "1.5e+12" {
		t.Errorf("a large tick reads %q", got)
	}
}
