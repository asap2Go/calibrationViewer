// Command icon renders Icon.svg to Icon.png, the application icon that the
// fyne packager needs. Run it from the root of the repository after
// changing the drawing:
//
//	go run ./tools/icon
//
// It uses Fyne's own SVG renderer and needs no display.
package main

import (
	"image/png"
	"log/slog"
	"os"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/software"
	"fyne.io/fyne/v2/test"
)

const size = 1024 // pixels; the packager scales it down for every platform

func main() {
	test.NewApp() // a canvas needs an application; this one has no display
	icon := canvas.NewImageFromFile("Icon.svg")
	icon.FillMode = canvas.ImageFillStretch
	c := software.NewCanvas()
	c.SetPadded(false)
	c.SetContent(icon)
	c.Resize(fyne.NewSize(size, size))

	out, err := os.Create("Icon.png")
	if err != nil {
		fail("Icon.png could not be created", err)
	}
	if err := png.Encode(out, c.Capture()); err != nil {
		fail("the picture could not be written", err)
	}
	if err := out.Close(); err != nil {
		fail("Icon.png could not be closed", err)
	}
}

// fail logs what went wrong and ends the command.
func fail(what string, err error) {
	slog.Error(what, "err", err)
	os.Exit(1)
}
