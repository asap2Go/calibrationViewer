// calibrationViewer shows the content of ECU calibration data sets
// (description files in A2L, data files in Intel HEX or Motorola S19, CDF
// files), of diagnostic data (ODX, PDX) and of AUTOSAR descriptions (ARXML).
// Files and folders given on the command line are opened at start.
package main

import (
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/asap2Go/calibrationViewer/internal/ui"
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
