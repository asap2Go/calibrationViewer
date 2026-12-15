package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// field is a text field that hands Escape on. A field keeps the keys it
// is given to itself, so without this Escape would do nothing while the
// cursor stands in a field: a dialog with a field could not be left with
// it, and a search could not be taken back.
type field struct {
	widget.Entry
	onEscape func()
}

func newField() *field {
	f := &field{}
	f.Wrapping = fyne.TextWrap(fyne.TextTruncateClip) // one line, as widget.NewEntry makes it
	f.ExtendBaseWidget(f)
	return f
}

func (f *field) TypedKey(ev *fyne.KeyEvent) {
	if ev.Name == fyne.KeyEscape && f.onEscape != nil {
		f.onEscape()
		return
	}
	f.Entry.TypedKey(ev)
}
