package ui

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// chartTexts returns the texts the chart shows.
func chartTexts(c *chartView) []string {
	var out []string
	for _, o := range test.WidgetRenderer(c).Objects() {
		if text, ok := o.(*canvas.Text); ok && text.Visible() && text.Text != "" {
			out = append(out, text.Text)
		}
	}
	return out
}

func has(texts []string, text string) bool {
	for _, t := range texts {
		if t == text {
			return true
		}
	}
	return false
}

// lines and areas count the shapes of a scene.
func lines(s scene) (n int) {
	for _, sh := range s.shapes {
		if sh.width >= chartLineWidth && len(sh.path) > 2 {
			n++
		}
	}
	return n
}

// A curve is drawn as a line beside its table, a map as a surface. What
// has no numbers to draw has no chart and no button for one.
func TestChartBesideTable(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	p := b.values
	b.navigate(d, characteristic("ASAM.C.CURVE.STD_AXIS"))
	capture(t, w, "chart_curve")
	if !p.chart.Visible() || !p.table.Visible() || !p.chartButton.Visible() || p.chartButton.Importance != widget.HighImportance {
		t.Fatalf("a curve in a wide window: chart %v, table %v, button %v", p.chart.Visible(), p.table.Visible(), p.chartButton.Visible())
	}
	if p.chart.Position().X < p.table.Size().Width || p.chart.Size().Height < 200 {
		t.Errorf("the chart at %v with %v beside a table of %v", p.chart.Position(), p.chart.Size(), p.table.Size())
	}
	scene := p.chart.scene
	if lines(scene) != 1 || len(scene.marks) != p.grid.Cols || p.chart.chart.Surface() {
		t.Errorf("the curve: %d lines, %d places for %d values", lines(scene), len(scene.marks), p.grid.Cols)
	}
	if texts := chartTexts(p.chart); !has(texts, "Value [hours]") || !has(texts, "X [hours]") {
		t.Errorf("the texts of the curve: %q", texts)
	}
	// values rise with the curve: the first place is left of and below the last
	if first, last := scene.marks[0].at, scene.marks[len(scene.marks)-1].at; first.X >= last.X {
		t.Errorf("the curve runs from %v to %v", first, last)
	}

	b.navigate(d, characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS"))
	capture(t, w, "chart_map")
	scene = p.chart.scene
	patches := 0
	for _, sh := range scene.shapes {
		if sh.width == 0 && len(sh.path) == 4 {
			patches++
		}
	}
	if !p.chart.chart.Surface() || patches != (p.grid.Rows-1)*(p.grid.Cols-1) || len(scene.marks) != p.grid.Rows*p.grid.Cols {
		t.Errorf("the map: %d patches and %d places for %d x %d values", patches, len(scene.marks), p.grid.Cols, p.grid.Rows)
	}
	if texts := chartTexts(p.chart); !has(texts, "Value [hours]") || !has(texts, "X [hours]") || !has(texts, "Y") {
		t.Errorf("the texts of the map: %q", texts)
	}

	for _, name := range []string{"ASAM.C.SCALAR.UBYTE.IDENTICAL", "ASAM.C.ASCII.UBYTE.NUMBER_42"} {
		b.navigate(d, characteristic(name))
		if p.chart.Visible() || p.chartButton.Visible() {
			t.Errorf("%s has a chart", name)
		}
	}
	b.navigate(d, model.Ref{Kind: model.KindOverview, Name: d.Name})
	b.navigate(d, characteristic("ASAM.C.CURVE.STD_AXIS"))
	if !p.chart.Visible() {
		t.Error("the chart did not come back with the curve")
	}

	// the button hides the chart, and that holds for the next element
	test.Tap(p.chartButton)
	if p.chart.Visible() || !p.table.Visible() || p.chartButton.Importance == widget.HighImportance || p.table.Size().Width < p.body.Size().Width {
		t.Errorf("chart switched off: chart %v, table %v of %v", p.chart.Visible(), p.table.Size(), p.body.Size())
	}
	b.navigate(d, characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS"))
	if p.chart.Visible() {
		t.Error("the chart came back with the next element")
	}
	test.Tap(p.chartButton)
	if !p.chart.Visible() || !p.table.Visible() {
		t.Error("the chart cannot be switched on again")
	}
}

// The chart follows the plane of a cuboid, the source and a changed value.
func TestChartFollowsValues(t *testing.T) {
	b, _ := newBrowser(t)
	d := loadInto(t, b, demo)
	p := b.values
	b.navigate(d, characteristic("ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS"))
	first := p.chart.chart.Z[0][0]
	p.planes.Objects[0].(*widget.Select).SetSelectedIndex(1)
	if second := p.chart.chart.Z[0][0]; second == first || p.chart.chart.Text(0, 0) != p.grid.Cell(0, 0) {
		t.Errorf("plane 1 begins with %v like plane 0; the table has %q", second, p.grid.Cell(0, 0))
	}
	p.source.SetSelected("CDF file")
	if !p.chart.Visible() || p.chart.chart.Text(0, 0) != p.grid.Cell(0, 0) {
		t.Errorf("the CDF file: chart %v with %q, table %q", p.chart.Visible(), p.chart.chart.Text(0, 0), p.grid.Cell(0, 0))
	}

	curve := characteristic("ASAM.C.CURVE.STD_AXIS")
	b.navigate(d, curve)
	b.setEditing(true)
	p.table.Select(widget.TableCellID{Row: 0, Col: 1})
	p.input.SetText("77")
	p.submit()
	if p.chart.chart.Z[0][1] != 77 {
		t.Errorf("after the change the chart has %v", p.chart.chart.Z[0][1])
	}
	b.undoChange()
	if p.chart.chart.Z[0][1] == 77 {
		t.Error("the chart kept a value that was taken back")
	}
}

// The value under the pointer, or the one that is tapped, is written in
// place of the line above the chart. A surface is turned by dragging.
func TestChartPointingAndTurning(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	p := b.values
	b.navigate(d, characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS"))
	c := p.chart
	m := c.scene.marks[len(c.scene.marks)-1]
	c.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: m.at.AddXY(3, -2)}})
	capture(t, w, "chart_pointing")
	want := "X = " + p.grid.ColHeader(m.col) + ", Y = " + p.grid.RowHeader(m.row) + ": " + p.grid.Cell(m.row, m.col)
	if texts := chartTexts(c); !has(texts, want) || has(texts, "Value [hours]") {
		t.Errorf("pointing at the last value: %q, want %q", texts, want)
	}
	c.MouseOut()
	if texts := chartTexts(c); has(texts, want) || !has(texts, "Value [hours]") {
		t.Errorf("after the pointer left: %q", texts)
	}
	c.Tapped(&fyne.PointEvent{Position: c.scene.marks[0].at})
	if texts := chartTexts(c); !has(texts, "X = "+p.grid.ColHeader(0)+", Y = "+p.grid.RowHeader(0)+": "+p.grid.Cell(0, 0)) {
		t.Errorf("tapping the first value: %q", texts)
	}

	before := c.scene.marks[0].at
	c.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 120, DY: 40}})
	capture(t, w, "chart_turned")
	if after := c.scene.marks[0].at; after == before || c.turn == chartDefaultTurn || c.tilt <= chartDefaultTilt {
		t.Errorf("dragging: the first value stays at %v, turn %v, tilt %v", after, c.turn, c.tilt)
	}
	c.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DY: 4000}})
	if c.tilt > 80 {
		t.Errorf("the surface was tilted to %v degrees", c.tilt)
	}

	b.navigate(d, characteristic("ASAM.C.CURVE.STD_AXIS"))
	before = c.scene.marks[0].at
	c.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 120}})
	if c.scene.marks[0].at != before {
		t.Error("a line was moved by dragging")
	}
}

// In a comparison the chart shows both states: the old one in the colour
// of the struck through values, named above the chart.
func TestChartOfComparison(t *testing.T) {
	b, w := newBrowser(t)
	loadInto(t, b, model.Files{A2L: demo.A2L, Data: demo.Data})
	second := loadInto(t, b, model.Files{A2L: demo.A2L, Data: demo.Data})
	curve, surface := characteristic("ASAM.C.CURVE.STD_AXIS"), characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS")
	if err := second.SetValue(curve, 3, "90", model.Physical); err != nil {
		t.Fatal(err)
	}
	if err := second.SetValue(surface, 6, "105", model.Physical); err != nil {
		t.Fatal(err)
	}
	b.dataChanged("")
	chooseInMenu(t, b, textCompare)
	p := b.values
	old := currentChartColours().old
	coloured := func() (n int) {
		for _, sh := range p.chart.scene.shapes {
			if sh.colour == old {
				n++
			}
		}
		return n
	}

	compared(t, b, curve.Name)
	capture(t, w, "chart_changes_curve")
	if !p.chart.Visible() || !p.chart.chart.Changes() || lines(p.chart.scene) != 2 || coloured() != 2 {
		t.Fatalf("changes of a curve: chart %v, %d lines, %d shapes of the old state", p.chart.Visible(), lines(p.chart.scene), coloured())
	}
	if texts := chartTexts(p.chart); !has(texts, "[1]") || !has(texts, "[2]") {
		t.Errorf("the states are not named: %q", texts)
	}
	compared(t, b, surface.Name)
	capture(t, w, "chart_changes_map")
	if coloured() != 2 { // the way of the value and where it was
		t.Errorf("changes of a map: %d shapes of the old state", coloured())
	}
	// the source itself has one state
	p.source.SetSelected(p.source.Options[len(p.source.Options)-1])
	if p.chart.chart.Changes() || coloured() != 0 {
		t.Errorf("source %q is drawn with %d shapes of an old state", p.source.Selected, coloured())
	}
}

// The colours of a chart belong to the theme: small values recede
// towards the background, in a light theme and in a dark one.
func TestChartColours(t *testing.T) {
	light := func(c color.Color) uint32 {
		r, g, b, _ := c.RGBA()
		return r + g + b
	}
	for _, variant := range []fyne.ThemeVariant{theme.VariantLight, theme.VariantDark} {
		b, w := newBrowserWithTheme(t, fixedVariant{Theme(), variant})
		d := loadInto(t, b, demo)
		b.navigate(d, characteristic("ASAM.C.MAP.COM_AXIS.FIX_AXIS"))
		col := currentChartColours()
		low, high, ground := light(col.magnitude(0)), light(col.magnitude(1)), light(col.surface)
		if col.dark != (variant == theme.VariantDark) || (low < high) != col.dark || (ground < low) != col.dark {
			t.Errorf("variant %v: dark %v, small values %d, large ones %d, background %d", variant, col.dark, low, high, ground)
		}
		if variant == theme.VariantLight {
			capture(t, w, "chart_map_light")
			b.navigate(d, characteristic("ASAM.C.CURVE.STD_AXIS"))
			capture(t, w, "chart_curve_light")
		}
	}
}

// compared chooses an object in the list of the comparison.
func compared(t *testing.T, b *Browser, name string) {
	t.Helper()
	b.search.SetText(name)
	for i := 0; i < b.listLength(); i++ {
		if row, _ := listRow(b, i); row == name {
			b.list.Select(i)
			return
		}
	}
	t.Fatalf("the comparison does not list %s", name)
}

// In a narrow window the chart takes the place of the table when it is
// asked for, and nothing of it lies outside.
func TestChartOnPhone(t *testing.T) {
	b, w := newBrowserWithTheme(t, theme.DefaultTheme())
	b.touch = true
	w.Resize(fyne.NewSize(390, 844))
	d := loadInto(t, b, demo)
	p := b.values
	b.navigate(d, characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS"))
	if p.chart.Visible() || !p.table.Visible() || !p.chartButton.Visible() || p.chartButton.Importance == widget.HighImportance {
		t.Fatalf("a map on a phone: chart %v, table %v, button %v", p.chart.Visible(), p.table.Visible(), p.chartButton.Visible())
	}
	test.Tap(p.chartButton)
	capture(t, w, "phone_chart_map")
	if !p.chart.Visible() || p.table.Visible() || p.chart.Size() != p.body.Size() || p.chart.Size().Height < 150 {
		t.Fatalf("the chart on a phone: chart %v of %v in %v, table %v", p.chart.Visible(), p.chart.Size(), p.body.Size(), p.table.Visible())
	}
	inside(t, p.chart)
	b.navigate(d, characteristic("ASAM.C.CURVE.STD_AXIS"))
	capture(t, w, "phone_chart_curve")
	inside(t, p.chart)
	test.Tap(p.chartButton)
	if p.chart.Visible() || !p.table.Visible() {
		t.Error("the table does not come back")
	}
}

// inside fails when a text of the chart lies outside of it.
func inside(t *testing.T, c *chartView) {
	t.Helper()
	const slack = 2
	for _, o := range test.WidgetRenderer(c).Objects() {
		text, ok := o.(*canvas.Text)
		if !ok || !text.Visible() || text.Text == "" {
			continue
		}
		at, size := text.Position(), text.Size()
		if at.X < -slack || at.Y < -slack || at.X+size.Width > c.Size().Width+slack || at.Y+size.Height > c.Size().Height+slack {
			t.Errorf("%q at %v with %v lies outside the chart of %v", text.Text, at, size, c.Size())
		}
	}
}

// Every object of the demo that can be drawn is laid out in several
// sizes and from every side: all places are numbers inside the chart, and
// every text is inside it too.
func TestChartLayouts(t *testing.T) {
	b, _ := newBrowser(t)
	d := loadInto(t, b, demo)
	col := currentChartColours()
	charts := 0
	for _, e := range d.Entries() {
		for _, v := range d.Values(e.Ref) {
			chart, ok := v.Chart(nil)
			if !ok {
				continue
			}
			charts++
			for _, size := range []fyne.Size{{Width: 280, Height: 180}, {Width: 560, Height: 260}, {Width: 1100, Height: 420}, {Width: 300, Height: 700}} {
				turns := []float64{chartDefaultTurn}
				if chart.Surface() {
					turns = []float64{0, 35, 90, 135, 180, 225, 270, 315}
				}
				for _, turn := range turns {
					s := buildScene(&chart, size, turn, chartDefaultTilt, col)
					if len(s.marks) == 0 {
						t.Errorf("%s (%s) at %v: nothing is drawn", e.Name, v.Source, size)
					}
					for _, m := range s.marks {
						if math.IsNaN(float64(m.at.X+m.at.Y)) || m.at.X < 0 || m.at.Y < 0 || m.at.X > size.Width || m.at.Y > size.Height {
							t.Fatalf("%s (%s) at %v, turned %v: a value at %v", e.Name, v.Source, size, turn, m.at)
						}
					}
					for i, l := range s.labels {
						x0, y0, x1, y1 := l.box()
						if x0 < -2 || y0 < -2 || x1 > size.Width+2 || y1 > size.Height+2 {
							t.Errorf("%s (%s) at %v, turned %v: %q from %v,%v to %v,%v", e.Name, v.Source, size, turn, l.text, x0, y0, x1, y1)
						}
						// where there is room, no text covers another
						for _, other := range s.labels[:i] {
							if ox0, oy0, ox1, oy1 := other.box(); size.Width > 500 && x0 < ox1 && ox0 < x1 && y0 < oy1 && oy0 < y1 {
								t.Errorf("%s (%s) at %v, turned %v: %q covers %q", e.Name, v.Source, size, turn, l.text, other.text)
							}
						}
					}
				}
			}
		}
	}
	if charts < 60 {
		t.Errorf("only %d objects of the demo have a chart", charts)
	}
	if s := buildScene(&model.Chart{}, fyne.NewSize(400, 300), 0, 0, col); len(s.shapes) != 0 {
		t.Error("an empty chart draws something")
	}
	if !strings.HasSuffix(fitText("a long name of a source", 60), "…") || fitText("abc", 400) != "abc" {
		t.Errorf("fitText: %q", fitText("a long name of a source", 60))
	}
}
