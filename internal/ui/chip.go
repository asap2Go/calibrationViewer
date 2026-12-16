package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// chip is a switch of a filter. It has round ends, as such switches have
// in the applications of phones and desktops, and so does not look like a
// button that does something: it is on, in the colour of what is chosen,
// or off.
//
// It is a widget of its own because a button takes the shape of its ends
// from the theme, for all buttons at once. A theme for a part of the
// window (container.ThemeOverride) would change that, but Fyne loads the
// fonts once more for every such part.
type chip struct {
	widget.BaseWidget
	Text     string
	Icon     fyne.Resource // in front of the text; nil for none
	On       bool
	OnTapped func()

	disabled, hovered bool
}

func newChip(icon fyne.Resource, tapped func()) *chip {
	c := &chip{Icon: icon, OnTapped: tapped}
	c.ExtendBaseWidget(c)
	return c
}

// Set gives the switch its text and its state.
func (c *chip) Set(text string, on bool) {
	if c.Text != text || c.On != on {
		c.Text, c.On = text, on
		c.Refresh()
	}
}

func (c *chip) Disabled() bool { return c.disabled }

func (c *chip) Enable()  { c.setDisabled(false) }
func (c *chip) Disable() { c.setDisabled(true) }

func (c *chip) setDisabled(disabled bool) {
	if c.disabled != disabled {
		c.disabled = disabled
		c.Refresh()
	}
}

func (c *chip) Tapped(*fyne.PointEvent) {
	if !c.disabled && c.OnTapped != nil {
		c.OnTapped()
	}
}

func (c *chip) MouseIn(*desktop.MouseEvent) {
	c.hovered = true
	c.Refresh()
}

func (c *chip) MouseMoved(*desktop.MouseEvent) {}

func (c *chip) MouseOut() {
	c.hovered = false
	c.Refresh()
}

func (c *chip) CreateRenderer() fyne.WidgetRenderer {
	r := &chipRenderer{chip: c, back: canvas.NewRectangle(color.Transparent), hover: canvas.NewRectangle(color.Transparent),
		icon: canvas.NewImageFromResource(nil), text: canvas.NewText("", color.Black)}
	r.icon.FillMode = canvas.ImageFillContain
	r.Refresh()
	return r
}

type chipRenderer struct {
	chip        *chip
	back, hover *canvas.Rectangle
	icon        *canvas.Image
	text        *canvas.Text
}

func (r *chipRenderer) Destroy() {}

func (r *chipRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.back, r.hover, r.icon, r.text}
}

// side is the room at the ends of a switch: more than a button has, the
// ends are round.
func (r *chipRenderer) side() float32 { return 2 * theme.InnerPadding() }

func (r *chipRenderer) iconWidth() float32 {
	if r.chip.Icon == nil {
		return 0
	}
	return theme.IconInlineSize() + theme.Padding()
}

// MinSize is as high as a button, so that switches and buttons stand in
// one row.
func (r *chipRenderer) MinSize() fyne.Size {
	text := fyne.MeasureText(r.chip.Text, theme.TextSize(), r.text.TextStyle)
	line := fyne.MeasureText("M", theme.TextSize(), r.text.TextStyle).Height
	return fyne.NewSize(text.Width+r.iconWidth()+2*r.side(), line+2*theme.InnerPadding())
}

func (r *chipRenderer) Layout(size fyne.Size) {
	for _, shape := range []*canvas.Rectangle{r.back, r.hover} {
		shape.Resize(size)
		shape.CornerRadius = size.Height / 2
	}
	x := r.side()
	if r.chip.Icon != nil {
		side := theme.IconInlineSize()
		r.icon.Resize(fyne.NewSquareSize(side))
		r.icon.Move(fyne.NewPos(x, (size.Height-side)/2))
		x += r.iconWidth()
	}
	text := r.text.MinSize()
	r.text.Resize(text)
	r.text.Move(fyne.NewPos(x, (size.Height-text.Height)/2))
}

func (r *chipRenderer) Refresh() {
	c := r.chip
	back, front := theme.ColorNameButton, theme.ColorNameForeground
	icon := c.Icon
	switch {
	case c.disabled:
		back, front = theme.ColorNameDisabledButton, theme.ColorNameDisabled
		if icon != nil {
			icon = theme.NewDisabledResource(icon)
		}
	case c.On:
		back, front = theme.ColorNamePrimary, theme.ColorNameForegroundOnPrimary
		if icon != nil {
			icon = theme.NewInvertedThemedResource(icon)
		}
	case icon != nil:
		icon = theme.NewThemedResource(icon)
	}
	r.back.FillColor = theme.Color(back)
	r.hover.FillColor = color.Transparent
	if c.hovered && !c.disabled {
		r.hover.FillColor = theme.Color(theme.ColorNameHover)
	}
	r.icon.Resource = icon
	setVisible(r.icon, icon != nil)
	r.text.Text = c.Text
	r.text.Color = theme.Color(front)
	r.text.TextSize = theme.TextSize()
	r.Layout(c.Size())
	canvas.Refresh(c)
}

// eraser is the cross at the end of the search field that empties it. It
// is shown while there is something to empty and keeps its room when
// there is not: a field lays its parts out once, so a part that came and
// went would have the width it had when it was hidden.
type eraser struct {
	widget.BaseWidget
	Active   bool
	OnTapped func()
}

func newEraser(tapped func()) *eraser {
	e := &eraser{OnTapped: tapped}
	e.ExtendBaseWidget(e)
	return e
}

// SetActive shows or hides the cross.
func (e *eraser) SetActive(active bool) {
	if e.Active != active {
		e.Active = active
		e.Refresh()
	}
}

func (e *eraser) Tapped(*fyne.PointEvent) {
	if e.Active && e.OnTapped != nil {
		e.OnTapped()
	}
}

func (e *eraser) CreateRenderer() fyne.WidgetRenderer {
	icon := widget.NewIcon(theme.ContentClearIcon())
	setVisible(icon, e.Active)
	return &eraserRenderer{eraser: e, icon: icon}
}

type eraserRenderer struct {
	eraser *eraser
	icon   *widget.Icon
}

func (r *eraserRenderer) Destroy()                     {}
func (r *eraserRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.icon} }

func (r *eraserRenderer) MinSize() fyne.Size {
	return fyne.NewSquareSize(theme.IconInlineSize() + 2*theme.Padding())
}

func (r *eraserRenderer) Layout(size fyne.Size) {
	side := theme.IconInlineSize()
	r.icon.Resize(fyne.NewSquareSize(side))
	r.icon.Move(fyne.NewPos((size.Width-side)/2, (size.Height-side)/2))
}

func (r *eraserRenderer) Refresh() {
	setVisible(r.icon, r.eraser.Active)
	r.icon.Refresh()
}
