package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// setMark shows the symbol of a warning or an error in the colour the
// theme has for it, or hides the icon when there is nothing to report.
func setMark(icon *widget.Icon, s model.Severity) {
	switch s {
	case model.Error:
		icon.SetResource(theme.NewErrorThemedResource(theme.ErrorIcon()))
	case model.Warning:
		icon.SetResource(theme.NewWarningThemedResource(theme.WarningIcon()))
	default:
		icon.Hide()
		return
	}
	icon.Show()
}

// importance returns the emphasis a text about a warning or an error gets.
func importance(s model.Severity) widget.Importance {
	switch s {
	case model.Error:
		return widget.DangerImportance
	case model.Warning:
		return widget.WarningImportance
	}
	return widget.MediumImportance
}

// markAfter places a symbol directly behind a text that starts at the left
// edge of a row, on its first line: at the end of the text, or at the end
// of the room when the text is longer. It returns the width that is left
// for the text.
func markAfter(mark fyne.CanvasObject, text string, size float32, style fyne.TextStyle, room float32) float32 {
	if !mark.Visible() {
		return room
	}
	side := theme.IconInlineSize()
	room -= side + theme.Padding()
	measured := fyne.MeasureText(text, size, style)
	x := fyne.Min(measured.Width+2*theme.InnerPadding(), room)
	mark.Resize(fyne.NewSquareSize(side))
	mark.Move(fyne.NewPos(x, (measured.Height+2*theme.InnerPadding()-side)/2))
	return room
}

// titleLayout lays out the title of an element, which may take several
// lines, and the symbol behind it.
type titleLayout struct{}

func (titleLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	title, mark := objects[0].(*widget.Label), objects[1]
	room := markAfter(mark, title.Text, theme.Size(title.SizeName), title.TextStyle, size.Width)
	title.Move(fyne.NewPos(0, 0))
	title.Resize(fyne.NewSize(room, size.Height))
}

func (titleLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, objects[0].MinSize().Height)
}
