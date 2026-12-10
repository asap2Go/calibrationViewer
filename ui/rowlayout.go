package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// entryLayout places the name of a list entry on the left, the symbol of
// its warnings or errors directly behind the name, and its kind on the
// right. The name matters more: the kind gets what it needs but not more
// than 40 % of the row, and nothing in a list too narrow for both.
type entryLayout struct{}

func (entryLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	const narrow = 340
	name, mark, kind := objects[0].(*widget.Label), objects[1], objects[2].(*widget.Label)
	width := fyne.MeasureText(kind.Text, theme.TextSize(), kind.TextStyle).Width + 4*theme.InnerPadding()
	if most := size.Width * 0.4; width > most {
		width = most
	}
	if size.Width < narrow {
		width = 0
	}
	room := markAfter(mark, name.Text, theme.TextSize(), name.TextStyle, size.Width-width)
	name.Move(fyne.NewPos(0, 0))
	name.Resize(fyne.NewSize(room, size.Height))
	kind.Move(fyne.NewPos(size.Width-width, 0))
	kind.Resize(fyne.NewSize(width, size.Height))
}

func (entryLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, fyne.Max(objects[0].MinSize().Height, objects[2].MinSize().Height))
}

// nameValueLayout places the first object in a column whose width is shared
// by all rows, and the other objects in the rest of the row, on top of each
// other. The column never takes more than 45 % of the row. With span set
// the first object takes the whole row.
type nameValueLayout struct {
	nameWidth *float32
	span      bool
}

func (l *nameValueLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) == 0 {
		return
	}
	name := *l.nameWidth
	if most := size.Width * 0.45; name > most {
		name = most
	}
	if l.span {
		name = size.Width
	}
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(name, size.Height))
	for _, o := range objects[1:] {
		o.Move(fyne.NewPos(name, 0))
		o.Resize(fyne.NewSize(size.Width-name, size.Height))
	}
}

func (l *nameValueLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var height float32
	for _, o := range objects {
		if h := o.MinSize().Height; h > height {
			height = h
		}
	}
	return fyne.NewSize(0, height)
}
