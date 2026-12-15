package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// walk calls visit for o and everything below it.
func walk(t *testing.T, o fyne.CanvasObject, visit func(fyne.CanvasObject)) {
	visit(o)
	switch x := o.(type) {
	case *fyne.Container:
		for _, c := range x.Objects {
			walk(t, c, visit)
		}
	case fyne.Widget:
		for _, c := range test.TempWidgetRenderer(t, x).Objects() {
			walk(t, c, visit)
		}
	}
}

// labelIn returns the label with the given text in the dialog on top.
func labelIn(t *testing.T, w fyne.Window, text string) *widget.Label {
	t.Helper()
	var found *widget.Label
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatalf("no dialog with the text %q", text)
	}
	walk(t, top, func(o fyne.CanvasObject) {
		if l, ok := o.(*widget.Label); ok && l.Text == text {
			found = l
		}
	})
	if found == nil {
		t.Fatalf("the dialog has no text %q", text)
	}
	return found
}

// Messages are read: title and text stand in the middle, in a larger
// size than the texts of the window, below a symbol.
func TestNoteIsCentredAndLarge(t *testing.T) {
	b, w := newBrowser(t)
	b.showNote(noteError, textOpenFailed, "notes.txt is no file of a data set.")
	capture(t, w, "note_error")
	title, text := labelIn(t, w, textOpenFailed), labelIn(t, w, "notes.txt is no file of a data set.")
	if title.Alignment != fyne.TextAlignCenter || text.Alignment != fyne.TextAlignCenter || !title.TextStyle.Bold {
		t.Errorf("alignment of title and text: %v, %v", title.Alignment, text.Alignment)
	}
	window := theme.Size(theme.SizeNameText)
	if size := theme.Size(text.SizeName); size < window+2 {
		t.Errorf("the text of a message has size %v, the window %v", size, window)
	}
	if size := theme.Size(title.SizeName); size <= theme.Size(text.SizeName) {
		t.Errorf("the title of a message has size %v", size)
	}
	icons := 0
	walk(t, w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if _, ok := o.(*widget.Icon); ok {
			icons++
		}
	})
	if icons != 1 {
		t.Errorf("%d symbols in a message", icons)
	}
	// the dialog is in the middle of the window
	pop := b.topSheet().pop
	at, size := fyne.CurrentApp().Driver().AbsolutePositionForObject(pop.Content), pop.Content.Size()
	if left, right := at.X, w.Canvas().Size().Width-at.X-size.Width; left < 100 || left-right > 1 || right-left > 1 {
		t.Errorf("the dialog has %v to its left and %v to its right", left, right)
	}
	tapInDialog(t, w, textOK)
	if w.Canvas().Overlays().Top() != nil || len(b.sheets) != 0 {
		t.Error("OK does not close a message")
	}
}

// Escape, Enter and the back key of a phone do in a dialog what they do
// in every application.
func TestDialogKeys(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	key := func(name fyne.KeyName) { b.typedKey(&fyne.KeyEvent{Name: name}) }
	open := func() bool { return w.Canvas().Overlays().Top() != nil }

	for _, name := range []fyne.KeyName{fyne.KeyReturn, fyne.KeyEnter, fyne.KeyEscape, mobile.KeyBack} {
		b.showNote(noteInfo, textCompareTitle, textNothingCommon)
		key(name)
		if open() || len(b.sheets) != 0 {
			t.Fatalf("%s does not close a message", name)
		}
	}
	// a question that loses something is not answered by Enter
	yes := 0
	b.ask(textCloseTitle, textQuitQuestion, textQuitAnyway, func() { yes++ })
	capture(t, w, "question")
	key(fyne.KeyReturn)
	if !open() || yes != 0 {
		t.Fatal("Enter answered a question that loses something")
	}
	key(fyne.KeyEscape)
	if open() || yes != 0 {
		t.Fatalf("Escape: dialog open %v, confirmed %d times", open(), yes)
	}
	b.ask(textCloseTitle, textQuitQuestion, textQuitAnyway, func() { yes++ })
	tapInDialog(t, w, textQuitAnyway)
	if open() || yes != 1 {
		t.Fatalf("the button: dialog open %v, confirmed %d times", open(), yes)
	}
	// the back key leaves the dialog and not the element below it
	b.navigate(d, characteristic("ASAM.C.SCALAR.UBYTE.IDENTICAL"))
	b.showSettings()
	key(mobile.KeyBack)
	if open() || b.detail.Ref != characteristic("ASAM.C.SCALAR.UBYTE.IDENTICAL") {
		t.Errorf("back with a dialog: dialog open %v, shown %v", open(), b.detail.Ref)
	}
	key(mobile.KeyBack)
	if b.detail.Kind != "OVERVIEW" {
		t.Errorf("back without a dialog: %v", b.detail.Ref)
	}
	// Escape leaves a dialog also while the cursor is in one of its fields,
	// which gets the keys then
	chooseInMenu(t, b, textOpen)
	focused, ok := w.Canvas().Focused().(*field)
	if !ok {
		t.Fatalf("the open dialog puts the cursor into %v", w.Canvas().Focused())
	}
	focused.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if open() || len(b.datasets) != 1 {
		t.Errorf("Escape in a field: dialog open %v, %d data sets", open(), len(b.datasets))
	}
	// in the search field it takes the search back
	b.search.SetText("curve")
	b.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if b.search.Text != "" || len(b.hits) != len(d.Entries()) {
		t.Errorf("Escape in the search field: %q, %d listed", b.search.Text, len(b.hits))
	}
	// a dialog that was hidden from outside is not in the way
	b.showSettings()
	w.Canvas().Overlays().Top().Hide()
	if b.topSheet() != nil {
		t.Error("a hidden dialog still takes the keys")
	}
}

// A dialog never needs more than the window has: a long text scrolls, and
// buttons whose texts do not fit next to each other stand on top of each
// other, the one that goes on first.
func TestDialogFitsTheWindow(t *testing.T) {
	b, w := newBrowser(t)
	inside := func(what string) *widget.PopUp {
		t.Helper()
		if b.topSheet() == nil {
			t.Fatalf("%s: no dialog", what)
		}
		pop := b.topSheet().pop
		at, size, window := fyne.CurrentApp().Driver().AbsolutePositionForObject(pop.Content), pop.Content.Size(), w.Canvas().Size()
		if at.X < 0 || at.Y < 0 || at.X+size.Width > window.Width || at.Y+size.Height > window.Height || !fits(pop.Content) {
			t.Errorf("%s: at %v with %v (needs %v) in a window of %v", what, at, size, pop.Content.MinSize(), window)
		}
		return pop
	}
	long := strings.TrimSpace(strings.Repeat("Description file: VAR_CHARACTERISTIC NLLM: no CHARACTERISTIC or AXIS_PTS of this name\n\n", 40))
	b.showNote(noteWarning, textWarning, long)
	capture(t, w, "note_long")
	inside("a long message")
	tapInDialog(t, w, textOK)

	w.Resize(fyne.NewSize(390, 844))
	b.showNote(noteWarning, textWarning, long)
	inside("a long message on a phone")
	tapInDialog(t, w, textOK)
	b.showNote(noteSuccess, textExportDone, "The new file was passed to the system.")
	capture(t, w, "phone_note")
	inside("a message on a phone")
	tapInDialog(t, w, textOK)

	b.ask(textCloseTitle, textQuitQuestion, textQuitAnyway, func() {})
	capture(t, w, "phone_question")
	pop := inside("a question on a phone")
	cancel, confirm := findButton(t, pop, textCancel), findButton(t, pop, textQuitAnyway)
	if confirm.Importance != widget.DangerImportance {
		t.Error("the button that loses the changes does not look like it")
	}
	if confirm.Size().Width < confirm.MinSize().Width || cancel.Size().Width < cancel.MinSize().Width {
		t.Errorf("buttons: %v needs %v, %v needs %v", confirm.Size(), confirm.MinSize(), cancel.Size(), cancel.MinSize())
	}
	if confirm.Position().Y >= cancel.Position().Y && confirm.Position().Y+confirm.Size().Height > cancel.Position().Y && confirm.Position().X < cancel.Position().X+cancel.Size().Width && cancel.Position().X < confirm.Position().X+confirm.Size().Width {
		t.Errorf("the buttons cover each other: %v %v and %v %v", confirm.Position(), confirm.Size(), cancel.Position(), cancel.Size())
	}
	tapInDialog(t, w, textCancel)
}

// The toolbar: symbols of one size without a frame, large enough for a
// finger with the theme of a phone, the navigation on the left and the
// actions on the right.
func TestToolbar(t *testing.T) {
	for name, th := range map[string]fyne.Theme{"desktop": Theme(), "phone": theme.DefaultTheme()} {
		b, w := newBrowserWithTheme(t, th)
		loadInto(t, b, demo)
		w.Resize(fyne.NewSize(390, 844))
		buttons := []*widget.Button{b.menu, b.back, b.forward, b.home, b.pages, b.edit}
		least := float32(32)
		if name == "phone" {
			least = 44
		}
		for i, button := range buttons {
			if button.Importance != widget.LowImportance || button.Text != "" {
				t.Errorf("%s: button %d has importance %v and text %q", name, i, button.Importance, button.Text)
			}
			if size := button.Size(); size != buttons[0].Size() || size.Width < least || size.Height < least {
				t.Errorf("%s: button %d is %v, the first one %v", name, i, size, buttons[0].Size())
			}
		}
		place := fyne.CurrentApp().Driver().AbsolutePositionForObject
		if place(b.home).X > 195 || place(b.pages).X < 195 || place(b.edit).X+b.edit.Size().Width < 390-12 {
			t.Errorf("%s: home at %v, search at %v, edit at %v", name, place(b.home).X, place(b.pages).X, place(b.edit).X)
		}
		// the bar reaches the edges of the window
		if bar := b.bars; place(bar).X != 0 || place(bar).Y != 0 || bar.Size().Width != 390 {
			t.Errorf("%s: the bar is at %v and %v wide", name, place(bar), bar.Size().Width)
		}
	}
}

// Where the list is a page of its own it is the search of the program:
// the way back and the search field in its first row, entries of two
// lines, and a way out of a search that finds nothing.
func TestSearchPage(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	oneLine := b.list.CreateItem().MinSize().Height
	w.Resize(fyne.NewSize(390, 844))
	test.Tap(b.pages)
	if !b.onList || b.bars.Visible() || !b.listBack.Visible() || w.Canvas().Focused() != b.search || b.search.Icon == nil {
		t.Fatalf("search page: on list %v, toolbar %v, way back %v", b.onList, b.bars.Visible(), b.listBack.Visible())
	}
	place := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if at := place(b.listBack); at.Y > 12 || at.X > 12 || place(b.search).Y > 12 || place(b.search).X < at.X+b.listBack.Size().Width {
		t.Errorf("first row: back at %v, search field at %v", at, place(b.search))
	}
	// an entry says what it is and what its description says
	b.search.SetText("ASAM.C.SCALAR.UBYTE.IDENTICAL")
	row := b.list.CreateItem().(*fyne.Container)
	row.Resize(fyne.NewSize(380, row.MinSize().Height))
	b.list.UpdateItem(0, row)
	name, second := row.Objects[0].(*widget.Label), row.Objects[3].(*widget.RichText)
	if row.MinSize().Height < 1.6*oneLine || !second.Visible() || row.Objects[2].Visible() {
		t.Errorf("an entry is %v high, in a wide window %v", row.MinSize().Height, oneLine)
	}
	if name.Text != "ASAM.C.SCALAR.UBYTE.IDENTICAL" || mutedText(second) != "Characteristic  ·  Scalar FW U16 and CDF20 as name" {
		t.Errorf("entry: %q, %q", name.Text, mutedText(second))
	}
	if name.Size().Width < 370 || second.Position().Y < name.MinSize().Height/2 {
		t.Errorf("entry: name %v wide, second line at %v", name.Size().Width, second.Position().Y)
	}
	capture(t, w, "phone_search_hits")
	// the field can be emptied in one step
	drawn := false
	walk(t, b.search, func(o fyne.CanvasObject) { drawn = drawn || o == fyne.CanvasObject(b.clear) })
	if !b.clear.Active || b.clear.Size().Width < 20 || !drawn {
		t.Fatalf("nothing empties the search field: the cross is %v, part of the field %v", b.clear.Size(), drawn)
	}
	test.Tap(b.clear)
	if b.search.Text != "" || b.clear.Active || len(b.hits) != len(d.Entries()) || b.noHits.Visible() {
		t.Errorf("emptied: %q, %d listed", b.search.Text, len(b.hits))
	}
	// a search without a hit says so and leads back to everything
	test.Tap(b.kindChips["MEASUREMENT"])
	b.search.SetText("no such element")
	capture(t, w, "phone_no_hits")
	if b.listLength() != 0 || !b.noHits.Visible() {
		t.Fatalf("%d listed, note shown %v", b.listLength(), b.noHits.Visible())
	}
	tapIn := findButton(t, b.noHits, textResetFilters)
	test.Tap(tapIn)
	if b.search.Text != "" || len(b.chosenKinds) != 0 || len(b.hits) != len(d.Entries()) || b.noHits.Visible() || b.clear.Active {
		t.Errorf("after showing everything: %q, %d kinds, %d listed", b.search.Text, len(b.chosenKinds), len(b.hits))
	}
	// Escape in the empty field leaves the page
	b.search.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if b.onList || !b.bars.Visible() {
		t.Fatal("Escape in the empty search field does not leave the search")
	}
	test.Tap(b.pages)
	// the way back leaves the page, also when there is no step to go back
	test.Tap(b.listBack)
	if b.onList || !b.bars.Visible() || b.detail.Kind != "OVERVIEW" {
		t.Fatalf("back from the search: on list %v, toolbar %v, %v", b.onList, b.bars.Visible(), b.detail.Ref)
	}
	test.Tap(b.pages)
	b.list.Select(3)
	b.history, b.at = b.history[len(b.history)-1:], 0 // as after closing the data sets before
	b.goBack()
	if !b.onList || b.canGoBack() {
		t.Fatalf("on list %v, a step back %v", b.onList, b.canGoBack())
	}
	test.Tap(b.listBack)
	if b.onList || !b.bars.Visible() {
		t.Error("the list cannot be left without a step back")
	}
	// a wide window has the toolbar and entries of one line again
	test.Tap(b.pages)
	w.Resize(fyne.NewSize(1280, 800))
	if !b.bars.Visible() || b.listBack.Visible() || b.list.CreateItem().MinSize().Height != oneLine {
		t.Errorf("wide again: toolbar %v, way back %v", b.bars.Visible(), b.listBack.Visible())
	}
	if !fits(b.content) {
		t.Errorf("content %v needs %v", b.content.Size(), b.content.MinSize())
	}
}

// The welcome stands in the middle of the empty window.
func TestWelcomeIsCentred(t *testing.T) {
	b, w := newBrowser(t)
	for _, size := range []fyne.Size{fyne.NewSize(1280, 800), fyne.NewSize(390, 844), fyne.NewSize(320, 568)} {
		w.Resize(size)
		box, room := b.welcome.Objects[0], b.welcome.Size()
		left, right := box.Position().X, room.Width-box.Position().X-box.Size().Width
		above, below := box.Position().Y, room.Height-box.Position().Y-box.Size().Height
		if left < 8 || left-right > 1 || right-left > 1 || above <= 0 || below < above || box.Size().Height < box.MinSize().Height {
			t.Errorf("%v: %v left, %v right, %v above, %v below, %v high and needs %v", size, left, right, above, below, box.Size().Height, box.MinSize().Height)
		}
	}
}

// The look in the light colours, for the pictures.
func TestLightLook(t *testing.T) {
	b, w := newBrowserWithTheme(t, fixedVariant{Theme(), theme.VariantLight})
	capture(t, w, "light_empty")
	d := loadInto(t, b, demo)
	b.setEditing(true)
	b.navigate(d, characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS"))
	capture(t, w, "light_edit")
	b.showNote(noteWarning, textNotChanged, "The value 70000 is outside the limits -32268 ... 32267.")
	capture(t, w, "light_note")
	tapInDialog(t, w, textOK)
	w.Resize(fyne.NewSize(390, 844))
	test.Tap(b.pages)
	capture(t, w, "light_phone_search")
	if !b.editBar.Visible() == b.editing {
		t.Error("the bar of the edit mode does not follow the mode")
	}
}
