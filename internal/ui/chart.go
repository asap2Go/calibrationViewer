package ui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/image/vector"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// chartView draws a chart: a line for a curve, a surface for a map. The
// value under the pointer, or the one that was tapped, is written above
// the chart. A surface is turned by dragging.
type chartView struct {
	widget.BaseWidget
	chart      model.Chart
	turn, tilt float64 // the view on a surface, in degrees
	scene      scene
	pointed    int // the mark that is pointed at, -1 for none
	// pointChanged shows the value that is pointed at; set by the renderer
	pointChanged func()
}

var (
	_ desktop.Hoverable = (*chartView)(nil)
	_ fyne.Tappable     = (*chartView)(nil)
	_ fyne.Draggable    = (*chartView)(nil)
)

func newChartView() *chartView {
	c := &chartView{turn: chartDefaultTurn, tilt: chartDefaultTilt, pointed: -1}
	c.ExtendBaseWidget(c)
	return c
}

// set shows another chart.
func (c *chartView) set(chart model.Chart) {
	c.chart = chart
	c.pointed = -1
	c.Refresh()
}

func (c *chartView) MinSize() fyne.Size { return fyne.NewSize(120, 90) }

// nearest returns the mark at a place, -1 when none is close.
func (c *chartView) nearest(at fyne.Position) int {
	const reach = 28
	best, distance := -1, float32(reach*reach)
	for i, m := range c.scene.marks {
		dx, dy := m.at.X-at.X, m.at.Y-at.Y
		if d := dx*dx + dy*dy; d < distance {
			best, distance = i, d
		}
	}
	return best
}

func (c *chartView) point(i int) {
	if i == c.pointed {
		return
	}
	c.pointed = i
	if c.pointChanged != nil {
		c.pointChanged()
	}
}

func (c *chartView) MouseIn(e *desktop.MouseEvent)    { c.point(c.nearest(e.Position)) }
func (c *chartView) MouseMoved(e *desktop.MouseEvent) { c.point(c.nearest(e.Position)) }
func (c *chartView) MouseOut()                        { c.point(-1) }
func (c *chartView) Tapped(e *fyne.PointEvent)        { c.point(c.nearest(e.Position)) }

// Dragged turns a surface: sideways around its upright axis, up and down
// between a look from the side and one from above.
func (c *chartView) Dragged(e *fyne.DragEvent) {
	if !c.chart.Surface() {
		return
	}
	const perUnit, flattest, steepest = 0.5, 8, 80
	c.turn = math.Mod(c.turn-float64(e.Dragged.DX)*perUnit, 360)
	c.tilt = math.Min(math.Max(c.tilt+float64(e.Dragged.DY)*perUnit, flattest), steepest)
	c.pointed = -1
	c.Refresh()
}

func (c *chartView) DragEnd() {}

// pointText says which value is pointed at: its axis points and the value.
func (c *chartView) pointText() string {
	if c.pointed < 0 || c.pointed >= len(c.scene.marks) {
		return ""
	}
	m := c.scene.marks[c.pointed]
	short := func(name string) string { // without the unit
		name, _, _ = strings.Cut(name, " [")
		return name
	}
	parts := []string{fmt.Sprintf(textChartPlace, short(c.chart.X.Name), c.chart.X.Text(m.col))}
	if c.chart.Surface() {
		parts = append(parts, fmt.Sprintf(textChartPlace, short(c.chart.Y.Name), c.chart.Y.Text(m.row)))
	}
	return strings.Join(parts, ", ") + ": " + c.chart.Text(m.row, m.col)
}

func (c *chartView) CreateRenderer() fyne.WidgetRenderer {
	r := &chartRenderer{chart: c}
	r.raster = canvas.NewRaster(r.paint)
	r.ring = canvas.NewCircle(color.Transparent)
	r.ring.StrokeWidth = 2
	r.readout = canvas.NewText("", color.Black)
	r.readout.TextStyle.Bold = true
	c.pointChanged = r.showPoint
	r.build()
	return r
}

type chartRenderer struct {
	chart   *chartView
	raster  *canvas.Raster
	ring    *canvas.Circle // around the value that is pointed at
	readout *canvas.Text   // that value in words
	heads   []fyne.CanvasObject
	objects []fyne.CanvasObject
}

func (r *chartRenderer) Destroy()                     {}
func (r *chartRenderer) MinSize() fyne.Size           { return r.chart.MinSize() }
func (r *chartRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *chartRenderer) Layout(size fyne.Size) {
	r.raster.Resize(size)
	r.build()
}

func (r *chartRenderer) Refresh() {
	r.build()
	r.raster.Refresh()
	canvas.Refresh(r.chart)
}

// build lays the chart out for the size of the widget and makes the
// texts of the scene.
func (r *chartRenderer) build() {
	c := r.chart
	col := currentChartColours()
	c.scene = buildScene(&c.chart, c.Size(), c.turn, c.tilt, col)
	r.objects, r.heads = []fyne.CanvasObject{r.raster}, nil
	size, height := chartTextSize(), chartTextHeight()
	for _, l := range c.scene.labels {
		text := canvas.NewText(l.text, col.text)
		text.TextSize = size
		width := chartTextWidth(l.text)
		text.Move(fyne.NewPos(l.at.X-l.alignX*width, l.at.Y-l.alignY*height))
		text.Resize(fyne.NewSize(width, height))
		r.objects = append(r.objects, text)
		if l.head {
			r.heads = append(r.heads, text)
		}
		if l.swatch != nil {
			swatch := canvas.NewRectangle(l.swatch)
			swatch.Move(fyne.NewPos(l.at.X-chartSwatch-4, l.at.Y+height/2-chartLineWidth/2))
			swatch.Resize(fyne.NewSize(chartSwatch, chartLineWidth))
			r.objects = append(r.objects, swatch)
			r.heads = append(r.heads, swatch)
		}
	}
	r.readout.Color, r.readout.TextSize = col.text, size
	r.ring.StrokeColor = col.text
	r.objects = append(r.objects, r.readout, r.ring)
	r.showPoint()
}

// showPoint marks the value that is pointed at and writes it in place of
// the line above the chart.
func (r *chartRenderer) showPoint() {
	c := r.chart
	text := c.pointText()
	for _, o := range r.heads {
		setVisible(o, text == "")
	}
	setVisible(r.readout, text != "")
	setVisible(r.ring, text != "")
	if text != "" {
		const radius = chartDotRadius + chartRingWidth + 1
		at := c.scene.marks[c.pointed].at
		r.ring.Move(fyne.NewPos(at.X-radius, at.Y-radius))
		r.ring.Resize(fyne.NewSize(2*radius, 2*radius))
		r.readout.Text = fitText(text, c.Size().Width)
		r.readout.Resize(fyne.NewSize(c.Size().Width, chartTextHeight()))
		r.readout.Refresh()
		r.ring.Refresh()
	}
	canvas.Refresh(c)
}

// paint draws the shapes of the scene into a picture of w by h pixels.
func (r *chartRenderer) paint(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	size := r.chart.Size()
	if size.Width <= 0 || w <= 0 || h <= 0 {
		return img
	}
	p := painter{img: img, scale: float32(w) / size.Width}
	for _, s := range r.chart.scene.shapes {
		switch {
		case s.width > 0:
			p.stroke(s.path, s.width, s.closed, s.colour)
		case s.plain:
			p.plain(s.path, s.colour)
		default:
			p.fill(s.path, s.colour)
		}
	}
	return img
}

// painter fills polygons into a picture, with smooth edges.
type painter struct {
	img    *image.RGBA
	scale  float32 // pixels per unit of the scene
	raster vector.Rasterizer
}

// fill paints a polygon given in units of the scene.
func (p *painter) fill(path []fyne.Position, colour color.Color) {
	pixels := make([]fyne.Position, len(path))
	for i, at := range path {
		pixels[i] = fyne.NewPos(at.X*p.scale, at.Y*p.scale)
	}
	p.polygon(pixels, colour)
}

// polygon paints a polygon given in pixels. Only the part of the picture
// around the polygon is worked on, so that many small ones stay fast.
func (p *painter) polygon(path []fyne.Position, colour color.Color) {
	if len(path) < 3 {
		return
	}
	minX, minY, maxX, maxY := path[0].X, path[0].Y, path[0].X, path[0].Y
	for _, at := range path[1:] {
		minX, maxX = fyne.Min(minX, at.X), fyne.Max(maxX, at.X)
		minY, maxY = fyne.Min(minY, at.Y), fyne.Max(maxY, at.Y)
	}
	box := image.Rect(int(math.Floor(float64(minX))), int(math.Floor(float64(minY))),
		int(math.Ceil(float64(maxX)))+1, int(math.Ceil(float64(maxY)))+1).Intersect(p.img.Bounds())
	if box.Empty() {
		return
	}
	x0, y0 := float32(box.Min.X), float32(box.Min.Y)
	p.raster.Reset(box.Dx(), box.Dy())
	p.raster.MoveTo(path[0].X-x0, path[0].Y-y0)
	for _, at := range path[1:] {
		p.raster.LineTo(at.X-x0, at.Y-y0)
	}
	p.raster.ClosePath()
	p.raster.Draw(p.img, box, image.NewUniform(colour), image.Point{})
}

// plain paints a convex polygon in an opaque colour, row by row and
// without smoothing its edges. A surface has hundreds of patches, long
// and thin ones among them: this takes time by their area, not by the
// rectangle around them.
func (p *painter) plain(path []fyne.Position, colour color.Color) {
	c := color.RGBAModel.Convert(colour).(color.RGBA)
	bounds := p.img.Bounds()
	top, bottom := float32(math.Inf(1)), float32(math.Inf(-1))
	for _, at := range path {
		top, bottom = fyne.Min(top, at.Y*p.scale), fyne.Max(bottom, at.Y*p.scale)
	}
	first, last := max(int(math.Ceil(float64(top)-0.5)), bounds.Min.Y), min(int(math.Floor(float64(bottom)-0.5)), bounds.Max.Y-1)
	for y := first; y <= last; y++ {
		// where the edges cross the middle of the row
		middle := float32(y) + 0.5
		left, right := float32(math.Inf(1)), float32(math.Inf(-1))
		for i, a := range path {
			b := path[(i+1)%len(path)]
			ay, by := a.Y*p.scale, b.Y*p.scale
			if (ay <= middle) == (by <= middle) {
				continue
			}
			x := (a.X + (b.X-a.X)*(middle-ay)/(by-ay)) * p.scale
			left, right = fyne.Min(left, x), fyne.Max(right, x)
		}
		from, to := max(int(math.Ceil(float64(left)-0.5)), bounds.Min.X), min(int(math.Floor(float64(right)-0.5)), bounds.Max.X-1)
		row := p.img.Pix[p.img.PixOffset(bounds.Min.X, y):]
		for x := from; x <= to; x++ {
			i := (x - bounds.Min.X) * 4
			row[i], row[i+1], row[i+2], row[i+3] = c.R, c.G, c.B, c.A
		}
	}
}

// stroke paints a line through the points of a path, of a width in units
// of the scene but never thinner than a pixel.
func (p *painter) stroke(path []fyne.Position, width float32, closed bool, colour color.Color) {
	// a slanted line is painted in pieces: the rectangle around a piece
	// is what takes the time
	const piece = 48
	half := fyne.Max(width*p.scale, 1) / 2
	n := len(path)
	segments := n - 1
	if closed {
		segments = n
	}
	for i := 0; i < segments; i++ {
		a, b := path[i], path[(i+1)%n]
		ax, ay, bx, by := a.X*p.scale, a.Y*p.scale, b.X*p.scale, b.Y*p.scale
		length := float32(math.Hypot(float64(bx-ax), float64(by-ay)))
		if length == 0 {
			continue
		}
		nx, ny := -(by-ay)/length*half, (bx-ax)/length*half
		pieces := 1
		if ax != bx && ay != by {
			pieces = int(length/piece) + 1
		}
		for k := 0; k < pieces; k++ {
			f0, f1 := float32(k)/float32(pieces), float32(k+1)/float32(pieces)
			x0, y0, x1, y1 := ax+(bx-ax)*f0, ay+(by-ay)*f0, ax+(bx-ax)*f1, ay+(by-ay)*f1
			p.polygon([]fyne.Position{{X: x0 + nx, Y: y0 + ny}, {X: x1 + nx, Y: y1 + ny}, {X: x1 - nx, Y: y1 - ny}, {X: x0 - nx, Y: y0 - ny}}, colour)
		}
	}
	if half < 1 {
		return // a hairline needs no joints
	}
	for i := 1; i < n-1; i++ {
		joint := disc(fyne.NewPos(path[i].X*p.scale, path[i].Y*p.scale), half, colour)
		p.polygon(joint.path, colour)
	}
}
