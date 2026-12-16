package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// entryLayout places an entry of the list. In a list that stands beside
// the element it is one line: the name on the left, the symbol of its
// warnings or errors directly behind the name, and its kind on the right.
// The name matters more: the kind gets what it needs but not more than
// 40 % of the row, and nothing in a list too narrow for both. Where the
// list is a page of its own, as on a phone, an entry takes two lines, as
// the lists of a phone do: the name has the whole width, and below it
// stand the kind and the description, which often says more than a name.
type entryLayout struct {
	b *Browser
}

func (l *entryLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	const narrow = 340
	name, mark, kind, second := objects[0].(*widget.Label), objects[1], objects[2].(*widget.RichText), objects[3]
	setVisible(kind, !l.b.compact)
	setVisible(second, l.b.compact)
	if l.b.compact {
		height := name.MinSize().Height
		room := markAfter(mark, name.Text, theme.TextSize(), name.TextStyle, size.Width)
		name.Move(fyne.NewPos(0, 0))
		name.Resize(fyne.NewSize(room, height))
		second.Move(fyne.NewPos(0, height-l.overlap()))
		second.Resize(fyne.NewSize(size.Width, second.MinSize().Height))
		return
	}
	width := fyne.MeasureText(mutedText(kind), theme.TextSize(), fyne.TextStyle{}).Width + 4*theme.InnerPadding()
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

// overlap is how far the second line of an entry is moved into the space
// below the first one: the two belong together.
func (*entryLayout) overlap() float32 { return theme.InnerPadding() }

func (l *entryLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	height := objects[0].MinSize().Height
	if l.b.compact {
		height += objects[3].MinSize().Height - l.overlap()
	}
	return fyne.NewSize(0, height)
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
