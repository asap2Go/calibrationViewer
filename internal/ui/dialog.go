package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// All dialogs of the program are built here, so that they look and behave
// alike: a symbol that says what kind of message it is, the title and the
// text in the middle, then the content, and the buttons across the width.
// That is how the systems the program runs on show their own messages.
// Escape and the back key of a phone leave a dialog without doing
// anything, Enter confirms a message.
//
// The dialogs of Fyne are not used for them: they write the title at the
// top left in the size of every other text and offer no place for a
// symbol. The file dialogs are still Fyne's.

// noteKind is what a message is about; it decides the symbol.
type noteKind int

const (
	noteInfo noteKind = iota
	noteSuccess
	noteWarning
	noteError
)

func (k noteKind) icon() fyne.Resource {
	switch k {
	case noteSuccess:
		return theme.NewSuccessThemedResource(theme.ConfirmIcon())
	case noteWarning:
		return theme.NewWarningThemedResource(theme.WarningIcon())
	case noteError:
		return theme.NewErrorThemedResource(theme.ErrorIcon())
	}
	return theme.NewPrimaryThemedResource(theme.InfoIcon())
}

// Sizes of a dialog.
const (
	sheetMargin  = 12  // between a dialog and the edge of the window
	sheetPadding = 20  // around the content of a dialog
	sheetGap     = 12  // between the parts of a dialog
	sheetIcon    = 40  // side of the symbol
	noteWidth    = 460 // of a message
	formWidth    = 640 // of a dialog with fields
	noteButton   = 160 // width of the one button of a message
)

// sheetSpec describes a dialog.
type sheetSpec struct {
	icon    fyne.Resource     // above the title; nil for none
	title   string            // in the middle
	text    string            // in the middle below the title; it scrolls when it is long
	content fyne.CanvasObject // below the text; nil for none
	width   float32           // what the dialog takes if the window has it
	confirm string            // the button that goes on
	cancel  string            // the button that does not; "" for a message, which has one button
	danger  bool              // going on loses something
	enter   bool              // Enter goes on
	done    func(ok bool)     // called when the dialog is left
	fields  []*field          // the text fields of the content; the first one gets the cursor where a keyboard is at hand
}

// sheet is a dialog that is shown.
type sheet struct {
	pop     *widget.PopUp
	overlay fyne.CanvasObject // what the canvas shows for the pop-up
	enter   bool
	leave   func(ok bool)
}

// showSheet shows a dialog above the window.
func (b *Browser) showSheet(spec sheetSpec) *sheet {
	s := &sheet{enter: spec.enter}
	s.leave = func(ok bool) {
		s.pop.Hide()
		b.dropSheet(s)
		if spec.done != nil {
			spec.done(ok)
		}
	}

	var parts []fyne.CanvasObject
	if spec.icon != nil {
		parts = append(parts, container.NewCenter(container.NewGridWrap(fyne.NewSquareSize(sheetIcon), widget.NewIcon(spec.icon))))
	}
	title := widget.NewLabel(spec.title)
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle.Bold = true
	title.SizeName = sizeNoteTitle
	title.Wrapping = fyne.TextWrapWord
	parts = append(parts, title)
	var text *widget.Label
	var scroll *container.Scroll
	if spec.text != "" {
		text = widget.NewLabel(spec.text)
		text.SizeName = sizeNoteText
		text.Alignment = fyne.TextAlignCenter
		text.Wrapping = fyne.TextWrapWord
		scroll = container.NewVScroll(text)
		parts = append(parts, scroll)
	}
	if spec.content != nil {
		parts = append(parts, spec.content)
	}
	confirm := widget.NewButton(spec.confirm, func() { s.leave(true) })
	confirm.Importance = widget.HighImportance
	if spec.danger {
		confirm.Importance = widget.DangerImportance
	}
	buttons := container.New(&sheetButtons{})
	if spec.cancel != "" {
		buttons.Add(widget.NewButton(spec.cancel, func() { s.leave(false) }))
	}
	buttons.Add(confirm)
	parts = append(parts, buttons)

	content := container.New(layout.NewCustomPaddedLayout(sheetPadding, sheetPadding, sheetPadding, sheetPadding),
		container.New(layout.NewCustomPaddedVBoxLayout(sheetGap), parts...))
	s.pop = widget.NewModalPopUp(content, b.win.Canvas())

	// The height follows from the width: texts take the lines they need
	// at the width the dialog gets, and say so only once they have it.
	window := b.win.Canvas().Size()
	width := fyne.Min(spec.width, window.Width-2*sheetMargin)
	content.Resize(fyne.NewSize(width, content.MinSize().Height))
	if scroll != nil {
		// a long text gets what the window leaves and scrolls
		const least = 60
		room := window.Height - 2*sheetMargin - content.MinSize().Height
		scroll.SetMinSize(fyne.NewSize(0, fyne.Min(text.MinSize().Height, fyne.Max(room, least))))
	}
	content.Resize(fyne.NewSize(width, content.MinSize().Height))
	s.pop.Resize(fyne.NewSize(width, content.MinSize().Height))

	s.pop.Show()
	s.overlay = b.win.Canvas().Overlays().Top()
	b.sheets = append(b.sheets, s)
	// what was typed into before must not take the keys of the dialog
	b.win.Canvas().Unfocus()
	for _, f := range spec.fields {
		f.onEscape = func() { s.leave(false) } // also while the cursor is in a field
	}
	if len(spec.fields) > 0 && !b.touch {
		b.win.Canvas().Focus(spec.fields[0])
	}
	return s
}

// sheetButtons places the buttons of a dialog: next to each other with
// the same width, or on top of each other, the one that goes on first,
// when their texts do not fit that way. A single button stands in the
// middle; it takes the whole width of a narrow dialog.
type sheetButtons struct{}

func (sheetButtons) widest(objects []fyne.CanvasObject) (width, height float32) {
	height = toolSide() // as high as the buttons of the toolbar: a finger hits them
	for _, o := range objects {
		width, height = fyne.Max(width, o.MinSize().Width), fyne.Max(height, o.MinSize().Height)
	}
	return width, height
}

func (l sheetButtons) stacked(objects []fyne.CanvasObject, width float32) bool {
	widest, _ := l.widest(objects)
	return len(objects) > 1 && float32(len(objects))*widest+float32(len(objects)-1)*theme.Padding() > width
}

func (l sheetButtons) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	_, height := l.widest(objects)
	gap := theme.Padding()
	switch {
	case len(objects) == 1:
		width := fyne.Min(size.Width, fyne.Max(noteButton, objects[0].MinSize().Width))
		objects[0].Resize(fyne.NewSize(width, height))
		objects[0].Move(fyne.NewPos((size.Width-width)/2, 0))
	case l.stacked(objects, size.Width):
		for i := range objects {
			o := objects[len(objects)-1-i]
			o.Resize(fyne.NewSize(size.Width, height))
			o.Move(fyne.NewPos(0, float32(i)*(height+gap)))
		}
	default:
		width := (size.Width - float32(len(objects)-1)*gap) / float32(len(objects))
		for i, o := range objects {
			o.Resize(fyne.NewSize(width, height))
			o.Move(fyne.NewPos(float32(i)*(width+gap), 0))
		}
	}
}

// MinSize is the height the buttons need the way they were placed last;
// before that they are taken to stand next to each other.
func (l sheetButtons) MinSize(objects []fyne.CanvasObject) fyne.Size {
	_, height := l.widest(objects)
	if len(objects) > 1 && objects[0].Position().Y != objects[1].Position().Y {
		return fyne.NewSize(0, float32(len(objects))*height+float32(len(objects)-1)*theme.Padding())
	}
	return fyne.NewSize(0, height)
}

// topSheet returns the dialog the user sees on top, or nil. Dialogs that
// were closed in another way than by their buttons are forgotten here.
func (b *Browser) topSheet() *sheet {
	shown := b.win.Canvas().Overlays().List()
	kept := b.sheets[:0]
	for _, s := range b.sheets {
		for _, o := range shown {
			if o == s.overlay && o.Visible() {
				kept = append(kept, s)
				break
			}
		}
	}
	for i := len(kept); i < len(b.sheets); i++ {
		b.sheets[i] = nil
	}
	b.sheets = kept
	// a menu or a file dialog above a dialog takes the keys itself
	for i := len(shown) - 1; i >= 0 && len(kept) > 0; i-- {
		if shown[i].Visible() {
			if shown[i] == kept[len(kept)-1].overlay {
				return kept[len(kept)-1]
			}
			break
		}
	}
	return nil
}

func (b *Browser) dropSheet(s *sheet) {
	kept := b.sheets[:0]
	for _, other := range b.sheets {
		if other != s {
			kept = append(kept, other)
		}
	}
	b.sheets = kept
}

// showNote shows a message the user has to confirm.
func (b *Browser) showNote(kind noteKind, title, text string) {
	b.showSheet(sheetSpec{icon: kind.icon(), title: title, text: text, width: noteWidth, confirm: textOK, enter: true})
}

// ask shows a question with one way to go on, which loses something, and
// one to cancel.
func (b *Browser) ask(title, text, confirm string, yes func()) {
	b.showSheet(sheetSpec{icon: noteWarning.icon(), title: title, text: text, width: noteWidth,
		confirm: confirm, cancel: textCancel, danger: true, done: func(ok bool) {
			if ok {
				yes()
			}
		}})
}

// typedKey takes the keys no field wants: those that leave a dialog, and
// the back key of a phone.
func (b *Browser) typedKey(ev *fyne.KeyEvent) {
	s := b.topSheet()
	switch ev.Name {
	case fyne.KeyEscape:
		if s != nil {
			s.leave(false)
		}
	case fyne.KeyReturn, fyne.KeyEnter:
		if s != nil && s.enter {
			s.leave(true)
		}
	case mobile.KeyBack:
		if s != nil {
			s.leave(false)
		} else {
			b.backKey()
		}
	}
}
