package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// background fills its space with the background colour of the theme.
//
// A window does that itself, but on Android (seen in the emulator with a
// light system theme, with a minimal Fyne 2.8.4 program as well) the window
// stays black behind the widgets, which leaves dark text on black. With its
// own background below everything the view does not depend on that.
type background struct {
	widget.BaseWidget
}

func newBackground() *background {
	b := &background{}
	b.ExtendBaseWidget(b)
	return b
}

func (b *background) CreateRenderer() fyne.WidgetRenderer {
	return &backgroundRenderer{rect: canvas.NewRectangle(theme.Color(theme.ColorNameBackground))}
}

type backgroundRenderer struct {
	rect *canvas.Rectangle
}

func (r *backgroundRenderer) Layout(size fyne.Size) { r.rect.Resize(size) }
func (r *backgroundRenderer) MinSize() fyne.Size    { return fyne.Size{} }
func (r *backgroundRenderer) Destroy()              {}

func (r *backgroundRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.rect}
}

// Refresh is called when the theme changes, for example when the system
// switches between light and dark.
func (r *backgroundRenderer) Refresh() {
	r.rect.FillColor = theme.Color(theme.ColorNameBackground)
	r.rect.Refresh()
}
