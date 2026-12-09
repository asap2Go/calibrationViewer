// Package ui holds the widgets of calibrationViewer. It does not create the
// application itself, so it can be tested without a display.
package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	// packages the viewer is going to use; listed here so that "go mod tidy"
	// fetches them with the first build
	_ "fyne.io/fyne/v2/canvas"
	_ "fyne.io/fyne/v2/dialog"
	_ "fyne.io/fyne/v2/layout"
	_ "fyne.io/fyne/v2/storage"
	_ "fyne.io/fyne/v2/theme"

	_ "github.com/asap2Go/calibrationReader"
	_ "github.com/asap2Go/calibrationReader/a2l"
)

// Placeholder is the content of the window until the viewer is implemented.
func Placeholder() fyne.CanvasObject {
	return container.NewCenter(widget.NewLabel("calibrationViewer: the toolkit is set up."))
}
