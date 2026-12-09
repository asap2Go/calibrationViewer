// Command calibrationViewer is a desktop viewer for ECU calibration data.
// It reads an A2L file with its HEX or S19 file through the calibrationReader
// library and shows the calibration objects with the Fyne toolkit.
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/asap2Go/calibrationViewer/ui"
)

func main() {
	a := app.NewWithID("io.github.asap2go.calibrationviewer")
	w := a.NewWindow("calibrationViewer")
	w.SetContent(ui.Placeholder())
	w.Resize(fyne.NewSize(1100, 700))
	w.ShowAndRun()
}
