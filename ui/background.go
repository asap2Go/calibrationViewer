package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// fill paints its space in a colour that follows the theme.
type fill struct {
	widget.BaseWidget
	colour func() color.Color
}

func newFill(colour func() color.Color) *fill {
	f := &fill{colour: colour}
	f.ExtendBaseWidget(f)
	return f
}

// newBackground fills its space with the background colour of the theme.
//
// A window does that itself, but on Android (seen in the emulator with a
// light system theme, with a minimal Fyne 2.8.4 program as well) the window
// stays black behind the widgets, which leaves dark text on black. With its
// own background below everything the view does not depend on that.
func newBackground() *fill {
	return newFill(func() color.Color { return theme.Color(theme.ColorNameBackground) })
}

// newBarFill is the background of the toolbar: a shade away from the
// content below it, as the bar at the top of an application is.
func newBarFill() *fill {
	return newFill(func() color.Color { return theme.Color(theme.ColorNameHeaderBackground) })
}

// newModeFill is the background of the bar of the edit mode: tinted with
// the colour that marks what is switched on, so that the mode is seen.
func newModeFill() *fill {
	return newFill(func() color.Color { return mix(theme.ColorNamePrimary, theme.ColorNameBackground, 0.22) })
}

func (f *fill) CreateRenderer() fyne.WidgetRenderer {
	return &fillRenderer{fill: f, rect: canvas.NewRectangle(f.colour())}
}

type fillRenderer struct {
	fill *fill
	rect *canvas.Rectangle
}

func (r *fillRenderer) Layout(size fyne.Size) { r.rect.Resize(size) }
func (r *fillRenderer) MinSize() fyne.Size    { return fyne.Size{} }
func (r *fillRenderer) Destroy()              {}

func (r *fillRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.rect}
}

// Refresh is called when the theme changes, for example when the system
// switches between light and dark.
func (r *fillRenderer) Refresh() {
	r.rect.FillColor = r.fill.colour()
	r.rect.Refresh()
}
