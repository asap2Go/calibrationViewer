// calibrationViewer shows the content of ECU calibration data sets:
// description files (A2L), data files (Intel HEX, Motorola S19) and CDF
// files. Files given on the command line are opened at start.
package main

import (
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/asap2Go/calibrationViewer/ui"
)

func main() {
	a := app.NewWithID("io.github.asap2go.calibrationviewer")
	a.Settings().SetTheme(ui.Theme())
	w := a.NewWindow("calibrationViewer")
	b := ui.NewBrowser(w)
	w.SetContent(b.Content())
	w.Resize(fyne.NewSize(1280, 800))
	if len(os.Args) > 1 {
		b.OpenPaths(os.Args[1:])
	}
	w.ShowAndRun()
}
