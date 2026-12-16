package ui

import (
	"image/color"
	"math"
	"sort"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// A scene is a chart laid out for a size: what to paint, what to write
// and where the values are. It is made anew whenever the chart, the size
// or the view on a surface changes.
type scene struct {
	shapes []shape // in the order they are painted
	labels []label
	marks  []mark
}

// shape is a filled polygon, or a line when it has a width.
type shape struct {
	path   []fyne.Position
	width  float32
	closed bool // a line that returns to its first point
	// plain marks a polygon whose edges need not be smooth, because its
	// outline is painted over them: the patches of a surface
	plain  bool
	colour color.Color
}

// label is a text at a place. alignX and alignY say which point of the
// text is at the place: 0 its left or upper edge, 0.5 its middle, 1 its
// right or lower edge.
type label struct {
	text           string
	at             fyne.Position
	alignX, alignY float32
	// head marks the texts of the line above the chart, which make way
	// for the value that is pointed at.
	head bool
	// swatch is the colour of the series the text names; nil without.
	swatch color.Color
}

// mark is the place of a value in the scene.
type mark struct {
	at       fyne.Position
	row, col int
}

// chartColours are the colours of a chart, taken from the theme.
type chartColours struct {
	text, grid, axis, surface color.Color
	line, old                 color.Color
	dark                      bool
}

func currentChartColours() chartColours {
	c := chartColours{
		text:    theme.Color(theme.ColorNameForeground),
		surface: theme.Color(theme.ColorNameBackground),
		line:    theme.Color(theme.ColorNamePrimary),
		old:     theme.Color(theme.ColorNameError),
	}
	r, g, b, _ := c.surface.RGBA()
	c.dark = 299*r+587*g+114*b < 500*0x8000
	c.grid, c.axis = faded(c.text, 0.16), faded(c.text, 0.55)
	return c
}

// faded returns a colour with a share of its opacity.
func faded(c color.Color, share float64) color.Color {
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A = uint8(float64(n.A) * share)
	return n
}

// sequentialBlue is one hue from light to dark, for magnitudes.
var sequentialBlue = []color.NRGBA{
	{0xcc, 0xe3, 0xfd, 0xff}, {0xb6, 0xd5, 0xf8, 0xff}, {0x9d, 0xc8, 0xf7, 0xff}, {0x84, 0xb9, 0xf3, 0xff},
	{0x6a, 0xab, 0xf1, 0xff}, {0x51, 0x9c, 0xed, 0xff}, {0x33, 0x8c, 0xed, 0xff}, {0x25, 0x7d, 0xe0, 0xff},
	{0x23, 0x70, 0xcd, 0xff}, {0x1b, 0x64, 0xbe, 0xff}, {0x17, 0x57, 0xac, 0xff}, {0x0f, 0x4a, 0x96, 0xff},
	{0x0e, 0x3d, 0x7e, 0xff},
}

// magnitude returns the colour of a share between 0 and 1 of a range.
// Small values recede towards the background: they are light on a light
// one and dark on a dark one.
func (c chartColours) magnitude(share float64) color.Color {
	if math.IsNaN(share) {
		share = 0
	}
	share = math.Min(math.Max(share, 0), 1)
	if c.dark {
		share = 1 - share
	}
	at := share * float64(len(sequentialBlue)-1)
	i := int(at)
	if i >= len(sequentialBlue)-1 {
		return sequentialBlue[len(sequentialBlue)-1]
	}
	a, b, f := sequentialBlue[i], sequentialBlue[i+1], at-float64(i)
	mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*f + 0.5) }
	return color.NRGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 0xff}
}

func chartTextSize() float32 { return theme.CaptionTextSize() }

func chartTextWidth(text string) float32 {
	return fyne.MeasureText(text, chartTextSize(), fyne.TextStyle{}).Width
}

func chartTextHeight() float32 {
	return fyne.MeasureText("0", chartTextSize(), fyne.TextStyle{}).Height
}

// Sizes of the marks of a chart.
const (
	chartLineWidth   = 2
	chartDotRadius   = 4  // of the value points of a line
	chartRingWidth   = 2  // of background around a point, to set it off
	chartMostDots    = 48 // a line with more values has no points drawn
	chartSwatch      = 14 // length of the line in front of a series name
	chartDefaultTurn = 35.0
	chartDefaultTilt = 28.0
)

// buildScene lays a chart out for a size. turn and tilt are the view on
// a surface in degrees.
func buildScene(c *model.Chart, size fyne.Size, turn, tilt float64, col chartColours) scene {
	if len(c.Z) == 0 || size.Width < 60 || size.Height < 50 {
		return scene{}
	}
	var s scene
	s.heading(c, size, col)
	if c.Surface() {
		s.surface(c, size, turn, tilt, col)
	} else {
		s.line(c, size, col)
	}
	// a text that would reach out of the chart is moved into it
	height := chartTextHeight()
	for i := range s.labels {
		l := &s.labels[i]
		width := chartTextWidth(l.text)
		x := fyne.Min(fyne.Max(l.at.X-l.alignX*width, 0), fyne.Max(size.Width-width, 0))
		y := fyne.Min(fyne.Max(l.at.Y-l.alignY*height, 0), fyne.Max(size.Height-height, 0))
		l.at, l.alignX, l.alignY = fyne.NewPos(x, y), 0, 0
	}
	return s
}

// heading writes the line above the chart: what the values are, and in a
// chart of changes the two states.
func (s *scene) heading(c *model.Chart, size fyne.Size, col chartColours) {
	s.labels = append(s.labels, label{text: c.ZName, head: true})
	if !c.Changes() {
		return
	}
	x := chartTextWidth(c.ZName) + 16
	for _, series := range []struct {
		name   string
		colour color.Color
	}{{c.OldSeries, col.old}, {c.Series, col.line}} {
		name := fitText(series.name, (size.Width-chartTextWidth(c.ZName))/2-chartSwatch-24)
		if name == "" {
			continue
		}
		s.labels = append(s.labels, label{text: name, at: fyne.NewPos(x+chartSwatch+4, 0), head: true, swatch: series.colour})
		x += chartSwatch + 4 + chartTextWidth(name) + 16
	}
}

// fitText cuts a text to a width, with an ellipsis for what is left out.
func fitText(text string, width float32) string {
	if chartTextWidth(text) <= width {
		return text
	}
	runes := []rune(text)
	for n := len(runes) - 1; n > 0; n-- {
		if cut := string(runes[:n]) + "…"; chartTextWidth(cut) <= width {
			return cut
		}
	}
	return ""
}

// span is the range of the numbers that were added to it.
type span struct {
	lo, hi float64
	any    bool
}

func (s *span) add(v float64) {
	if math.IsNaN(v) {
		return
	}
	if !s.any || v < s.lo {
		s.lo = v
	}
	if !s.any || v > s.hi {
		s.hi = v
	}
	s.any = true
}

// spans returns the ranges of the places and of the values of a chart,
// with the state before changes.
func spans(c *model.Chart) (x, y, z span) {
	for r := range c.Z {
		for k := range c.Z[r] {
			x.add(c.X.At[k])
			if c.Surface() {
				y.add(c.Y.At[r])
			}
			z.add(c.Z[r][k])
			if ox, oy, oz, changed := c.Before(r, k); changed {
				x.add(ox)
				y.add(oy)
				z.add(oz)
			}
		}
	}
	return x, y, z
}

// widest returns the width of the widest of the texts.
func widest(texts []string) float32 {
	var w float32
	for _, t := range texts {
		w = fyne.Max(w, chartTextWidth(t))
	}
	return w
}

// tick is a mark on an axis: a place along it and what is written there.
type tick struct {
	at   float64
	text string
}

// axisTicks returns the ticks of an axis of places from lo to hi that is
// length long on the screen, at most `most` of them. They are the points
// of the axis where their texts have room next to each other: those are
// the places where values are stored. Otherwise they are round numbers,
// or for an axis that is placed by the numbers of its points every n-th
// point.
func axisTicks(s *model.Scale, lo, hi float64, length float32, most int) []tick {
	const between = 12 // room between two texts
	texts := make([]string, len(s.At))
	for i := range texts {
		texts[i] = s.Text(i)
	}
	room := min(max(int(length/(widest(texts)+between)), 2), most)
	var out []tick
	if s.Even {
		every := (len(s.At) + room - 1) / room
		for i := 0; i < len(s.At); i += every {
			out = append(out, tick{float64(i), texts[i]})
		}
		return out
	}
	closest := math.Inf(1)
	for i := 1; i < len(s.At); i++ {
		closest = math.Min(closest, s.At[i]-s.At[i-1])
	}
	if len(s.At) <= room && float32(closest/(hi-lo))*length >= widest(texts)+between {
		for i, at := range s.At {
			out = append(out, tick{at, texts[i]})
		}
		return out
	}
	rounded := []string{model.TickText(lo, (hi-lo)/10), model.TickText(hi, (hi-lo)/10)}
	ticks, step := model.Ticks(lo, hi, min(max(int(length/(widest(rounded)+between)), 2), most))
	for _, v := range ticks {
		out = append(out, tick{v, model.TickText(v, step)})
	}
	return out
}

// line lays out the chart of one row of values: the values over their
// axis, with the state before changes behind them.
func (s *scene) line(c *model.Chart, size fyne.Size, col chartColours) {
	th := chartTextHeight()
	xs, _, zs := spans(c)
	if !zs.any {
		return
	}
	if !(xs.hi > xs.lo) {
		xs.lo, xs.hi = xs.lo-0.5, xs.hi+0.5
	}
	top, bottom := th+10, size.Height-2*th-16
	from, to, zTicks, zStep := model.Bounds(zs.lo, zs.hi, max(int((bottom-top)/(2.4*th)), 2))
	zTexts := make([]string, len(zTicks))
	for i, v := range zTicks {
		zTexts[i] = model.TickText(v, zStep)
	}
	left, right := widest(zTexts)+10, size.Width-14
	if right-left < 40 || bottom-top < 24 {
		return
	}
	px := func(x float64) float32 { return left + float32((x-xs.lo)/(xs.hi-xs.lo))*(right-left) }
	py := func(z float64) float32 { return bottom - float32((z-from)/(to-from))*(bottom-top) }

	for i, v := range zTicks {
		s.stroke(col.grid, 1, fyne.NewPos(left, py(v)), fyne.NewPos(right, py(v)))
		s.labels = append(s.labels, label{text: zTexts[i], at: fyne.NewPos(left-6, py(v)), alignX: 1, alignY: 0.5})
	}
	s.stroke(col.axis, 1, fyne.NewPos(left, bottom), fyne.NewPos(right, bottom))
	for _, t := range axisTicks(&c.X, xs.lo, xs.hi, right-left, 12) {
		s.stroke(col.axis, 1, fyne.NewPos(px(t.at), bottom), fyne.NewPos(px(t.at), bottom+4))
		s.labels = append(s.labels, label{text: t.text, at: fyne.NewPos(px(t.at), bottom+th/2+2), alignX: 0.5})
	}
	s.labels = append(s.labels, label{text: c.X.Name, at: fyne.NewPos((left+right)/2, bottom+3*th/2+4), alignX: 0.5})

	n := len(c.Z[0])
	series := func(colour color.Color, point func(i int) (x, z float64, dot bool)) {
		var path, dots []fyne.Position
		flush := func() {
			if len(path) > 1 {
				s.shapes = append(s.shapes, shape{path: path, width: chartLineWidth, colour: colour})
			}
			path = nil
		}
		for i := 0; i < n; i++ {
			x, z, dot := point(i)
			if math.IsNaN(z) {
				flush() // a value that is no number leaves a gap
				continue
			}
			at := fyne.NewPos(px(x), py(z))
			path = append(path, at)
			if dot {
				dots = append(dots, at)
			}
		}
		flush()
		if n > chartMostDots {
			return
		}
		for _, at := range dots {
			s.shapes = append(s.shapes, disc(at, chartDotRadius+chartRingWidth, col.surface), disc(at, chartDotRadius, colour))
		}
	}
	if c.Changes() {
		series(col.old, func(i int) (float64, float64, bool) {
			x, _, z, changed := c.Before(0, i)
			return x, z, changed
		})
	}
	series(col.line, func(i int) (float64, float64, bool) { return c.X.At[i], c.Z[0][i], true })
	for i := 0; i < n; i++ {
		if z := c.Z[0][i]; !math.IsNaN(z) {
			s.marks = append(s.marks, mark{at: fyne.NewPos(px(c.X.At[i]), py(z)), col: i})
		}
	}
}

// stroke adds a line through the points.
func (s *scene) stroke(colour color.Color, width float32, points ...fyne.Position) {
	s.shapes = append(s.shapes, shape{path: points, width: width, colour: colour})
}

// disc returns a filled circle.
func disc(at fyne.Position, radius float32, colour color.Color) shape {
	const corners = 16
	path := make([]fyne.Position, corners)
	for i := range path {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / corners)
		path[i] = fyne.NewPos(at.X+radius*float32(cos), at.Y+radius*float32(sin))
	}
	return shape{path: path, colour: colour}
}

// surfaceHeight is the height of the box of a surface, in sides of its
// floor.
const surfaceHeight = 0.7

// view is a look at the box of a surface from the outside: the box is a
// cube around the origin with sides of 1, flattened to surfaceHeight.
type view struct {
	sinTurn, cosTurn, sinTilt, cosTilt float64
	// the box on the screen: place of its middle, size of a unit
	x, y, scaleX, scaleY float32
}

// flat returns where a point of the box lies on a screen with its
// middle at the origin and y upwards, and how far behind the middle.
func (v *view) flat(x, y, z float64) (sx, sy, depth float64) {
	across := x*v.cosTurn + y*v.sinTurn
	away := -x*v.sinTurn + y*v.cosTurn
	z *= surfaceHeight
	return across, away*v.sinTilt + z*v.cosTilt, away*v.cosTilt - z*v.sinTilt
}

func (v *view) pos(x, y, z float64) fyne.Position {
	sx, sy, _ := v.flat(x, y, z)
	return fyne.NewPos(v.x+float32(sx)*v.scaleX, v.y-float32(sy)*v.scaleY)
}

// sign returns -1 for a negative number and 1 for every other.
func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

// surface lays out the chart of several rows: the values as heights
// above the plane of both axes, in a box seen from outside. The colour
// of a patch is its height.
func (s *scene) surface(c *model.Chart, size fyne.Size, turn, tilt float64, col chartColours) {
	th := chartTextHeight()
	xs, ys, zs := spans(c)
	if !zs.any {
		return
	}
	// the box is as high as the values reach; a line chart has round
	// ends, here they would leave much of the box empty
	most := max(int(size.Height/(3.5*th)), 2)
	from, to, zTicks, zStep := model.Bounds(zs.lo, zs.hi, most)
	if zs.hi > zs.lo {
		from, to = zs.lo, zs.hi
		zTicks, zStep = model.Ticks(from, to, most)
	}
	zTexts := make([]string, len(zTicks))
	for i, t := range zTicks {
		zTexts[i] = model.TickText(t, zStep)
	}
	unit := func(v float64, r span) float64 { // a place in the box, from -0.5 to 0.5
		if !(r.hi > r.lo) {
			return 0
		}
		return (v-r.lo)/(r.hi-r.lo) - 0.5
	}
	height := func(z float64) float64 { return (z-from)/(to-from) - 0.5 }

	v := view{}
	v.sinTurn, v.cosTurn = math.Sincos(turn * math.Pi / 180)
	v.sinTilt, v.cosTilt = math.Sincos(tilt * math.Pi / 180)
	// the box fills the room that the texts around it leave
	side := fyne.Max(widest(zTexts), 36) + 16
	room := fyne.NewSize(size.Width-2*side, size.Height-(th+8)-(2*th+22))
	if room.Width < 60 || room.Height < 40 {
		return
	}
	var across, up span
	for _, x := range []float64{-0.5, 0.5} {
		for _, y := range []float64{-0.5, 0.5} {
			for _, z := range []float64{-0.5, 0.5} {
				sx, sy, _ := v.flat(x, y, z)
				across.add(sx)
				up.add(sy)
			}
		}
	}
	v.scaleX, v.scaleY = room.Width/float32(across.hi-across.lo), room.Height/float32(up.hi-up.lo)
	v.scaleX = fyne.Min(v.scaleX, 2.2*v.scaleY) // not flatter or steeper than a look at a box can be
	v.scaleY = fyne.Min(v.scaleY, 1.3*v.scaleX)
	v.x = size.Width/2 - float32(across.lo+across.hi)/2*v.scaleX
	v.y = th + 8 + room.Height/2 + float32(up.lo+up.hi)/2*v.scaleY

	// the sides of the box that are behind the surface
	farX, farY := -sign(v.sinTurn)*0.5, sign(v.cosTurn)*0.5
	floor := []fyne.Position{v.pos(-0.5, -0.5, -0.5), v.pos(0.5, -0.5, -0.5), v.pos(0.5, 0.5, -0.5), v.pos(-0.5, 0.5, -0.5)}
	s.shapes = append(s.shapes, shape{path: floor, width: 1, closed: true, colour: col.axis})
	for _, t := range zTicks {
		h := height(t)
		s.stroke(col.grid, 1, v.pos(farX, -farY, h), v.pos(farX, farY, h), v.pos(-farX, farY, h))
	}
	for _, corner := range [][2]float64{{farX, farY}, {farX, -farY}, {-farX, farY}} {
		s.stroke(col.grid, 1, v.pos(corner[0], corner[1], -0.5), v.pos(corner[0], corner[1], 0.5))
	}
	// the values are written at the upright edge that is further left
	edge := [2]float64{farX, -farY}
	if v.pos(-farX, farY, 0).X < v.pos(farX, -farY, 0).X {
		edge = [2]float64{-farX, farY}
	}
	for i, t := range zTicks {
		at := v.pos(edge[0], edge[1], height(t))
		s.stroke(col.axis, 1, at, fyne.NewPos(at.X-4, at.Y))
		s.labels = append(s.labels, label{text: zTexts[i], at: fyne.NewPos(at.X-7, at.Y), alignX: 1, alignY: 0.5})
	}

	// the patches, those behind first
	type patch struct {
		corners []fyne.Position
		depth   float64
		colour  color.Color
	}
	rows, cols := len(c.Z), len(c.Z[0])
	place := func(r, k int) (x, y, z float64) {
		return unit(c.X.At[k], xs), unit(c.Y.At[r], ys), height(c.Z[r][k])
	}
	var patches []patch
	for r := 0; r+1 < rows; r++ {
		for k := 0; k+1 < cols; k++ {
			p := patch{}
			sum, whole := 0.0, true
			for _, at := range [][2]int{{r, k}, {r, k + 1}, {r + 1, k + 1}, {r + 1, k}} {
				z := c.Z[at[0]][at[1]]
				if math.IsNaN(z) {
					whole = false // a value that is no number leaves a hole
					break
				}
				x, y, h := place(at[0], at[1])
				_, _, depth := v.flat(x, y, h)
				p.corners = append(p.corners, v.pos(x, y, h))
				p.depth += depth
				sum += z
			}
			if whole {
				p.colour = col.magnitude((sum/4 - from) / (to - from))
				patches = append(patches, p)
			}
		}
	}
	sort.SliceStable(patches, func(i, j int) bool { return patches[i].depth > patches[j].depth })
	mesh := faded(col.surface, 0.7)
	for _, p := range patches {
		s.shapes = append(s.shapes, shape{path: p.corners, plain: true, colour: p.colour},
			shape{path: p.corners, width: 1, closed: true, colour: mesh})
	}

	// what changed: a line from where a value was to where it is
	for r := 0; r < rows; r++ {
		for k := 0; k < cols; k++ {
			if math.IsNaN(c.Z[r][k]) {
				continue
			}
			x, y, h := place(r, k)
			at := v.pos(x, y, h)
			s.marks = append(s.marks, mark{at: at, row: r, col: k})
			if ox, oy, oz, changed := c.Before(r, k); changed && !math.IsNaN(oz) {
				was := v.pos(unit(ox, xs), unit(oy, ys), height(oz))
				s.stroke(col.old, chartLineWidth, was, at)
				s.shapes = append(s.shapes, disc(was, chartDotRadius, col.old), disc(at, chartDotRadius, col.line))
			}
		}
	}

	// the axes at the edges of the floor that are in front
	s.floorAxis(&v, col, &c.X, xs, func(u float64) (x, y float64) { return u, -farY }, 0, -sign(farY))
	s.floorAxis(&v, col, &c.Y, ys, func(u float64) (x, y float64) { return -farX, u }, -sign(farX), 0)
}

// floorAxis writes the ticks and the name of an axis along an edge of
// the floor of the box. along gives the place on the floor for a place
// on the edge from -0.5 to 0.5; (outX, outY) points away from the box.
func (s *scene) floorAxis(v *view, col chartColours, axis *model.Scale, r span, along func(u float64) (x, y float64), outX, outY float64) {
	th := chartTextHeight()
	at := func(u float64) fyne.Position {
		x, y := along(u)
		return v.pos(x, y, -0.5)
	}
	// the direction on the screen that leads away from the box
	x0, y0 := along(0)
	a, b := v.pos(x0, y0, -0.5), v.pos(x0+outX, y0+outY, -0.5)
	dx, dy := b.X-a.X, b.Y-a.Y
	if length := float32(math.Hypot(float64(dx), float64(dy))); length > 0 {
		dx, dy = dx/length, dy/length
	} else {
		dx, dy = 0, 1
	}
	if dy < 0.25 {
		dy = 0.25 // texts never go up into the box
	}
	alignX := float32(0.5)
	switch {
	case dx > 0.4:
		alignX = 0
	case dx < -0.4:
		alignX = 1
	}
	first, last := at(-0.5), at(0.5)
	length := float32(math.Hypot(float64(last.X-first.X), float64(last.Y-first.Y)))
	lo, hi := r.lo, r.hi
	if !(hi > lo) {
		lo, hi = lo-0.5, hi+0.5
	}
	ticks := axisTicks(axis, lo, hi, length, 8)
	var texts []string
	for _, t := range ticks {
		p := at((t.at-lo)/(hi-lo) - 0.5)
		s.stroke(col.axis, 1, p, fyne.NewPos(p.X+4*dx, p.Y+4*dy))
		s.below(label{text: t.text, at: fyne.NewPos(p.X+7*dx, p.Y+7*dy), alignX: alignX})
		texts = append(texts, t.text)
	}
	// the name stands beyond the texts of the ticks: below them, or
	// beside them where that is the shorter way
	middle := at(0)
	out := 7 + (th+2)/dy
	if side := float32(math.Abs(float64(dx))); side > 0 {
		out = fyne.Min(out, 7+(widest(texts)+8)/side)
	}
	s.below(label{text: axis.Name, at: fyne.NewPos(middle.X+out*dx, middle.Y+out*dy), alignX: alignX})
}

// box returns the corners of a text: left, top, right, bottom.
func (l label) box() (x0, y0, x1, y1 float32) {
	w, h := chartTextWidth(l.text), chartTextHeight()
	x0, y0 = l.at.X-l.alignX*w, l.at.Y-l.alignY*h
	return x0, y0, x0 + w, y0 + h
}

// below adds a text, moved down as far as it takes to stand clear of the
// texts that are there: at a corner of the floor the ticks of two axes
// meet.
func (s *scene) below(l label) {
	const between = 2
	for moved := true; moved; {
		moved = false
		x0, y0, x1, y1 := l.box()
		for _, other := range s.labels {
			if ox0, oy0, ox1, oy1 := other.box(); x0 < ox1+between && ox0 < x1+between && y0 < oy1 && oy0 < y1 {
				l.at.Y += oy1 - y0
				moved = true
				break
			}
		}
	}
	s.labels = append(s.labels, l)
}
