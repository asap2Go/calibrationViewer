package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/model"
)

// Values can only be changed after the user has switched the edit mode on,
// so that nothing is changed by a slip of the finger. The mode shows a row
// with undo, redo and export below the toolbar, and a line for the new
// value in the value panel. Changes live in memory until they are exported
// into a new file.

// buildEditBar builds the row that the edit mode shows below the toolbar.
func (b *Browser) buildEditBar() fyne.CanvasObject {
	b.undo = widget.NewButtonWithIcon(textUndo, theme.ContentUndoIcon(), b.undoChange)
	b.redo = widget.NewButtonWithIcon(textRedo, theme.ContentRedoIcon(), b.redoChange)
	b.export = widget.NewButtonWithIcon(textExport, theme.DocumentSaveIcon(), b.showExportDialog)
	b.changes = widget.NewLabel("")
	b.changes.Truncation = fyne.TextTruncateEllipsis
	b.editBar = container.NewBorder(nil, nil, container.NewHBox(b.undo, b.redo, b.export), nil, b.changes)
	b.editBar.Hide()
	return b.editBar
}

// setEditing switches the edit mode. It stays off for a data set whose
// values cannot be changed.
func (b *Browser) setEditing(on bool) {
	b.editing = on && b.current != nil && b.current.Editable()
	b.edit.Importance = widget.MediumImportance
	if b.editing {
		b.edit.Importance = widget.HighImportance
	}
	b.edit.Refresh()
	setVisible(b.editBar, b.editing)
	b.values.setEditing(b.editing)
	b.updateEditBar()
	b.content.Refresh()
	b.fitSplit() // the line for the new value takes room in the value panel
}

// updateEditBar shows what can be undone, redone and exported.
func (b *Browser) updateEditBar() {
	enable := func(button *widget.Button, on bool) {
		if on {
			button.Enable()
		} else {
			button.Disable()
		}
	}
	d := b.current
	enable(b.edit, d != nil && d.Editable())
	enable(b.undo, b.editing && d.CanUndo())
	enable(b.redo, b.editing && d.CanRedo())
	enable(b.export, b.editing && d.CanExport())
	text := ""
	if b.editing {
		text = d.ChangeSummary()
	}
	b.changes.SetText(text)
}

// changed takes the answer of the model to a new value: it says why the
// value was refused, or shows everything the change affects.
func (b *Browser) changed(before int, err error) {
	if err != nil {
		b.showNote(textNotChanged, sentence(err.Error()))
		return
	}
	status := ""
	if c, ok := b.current.LastChange(); ok && b.current.Changes() > before {
		status = c.Text
	}
	b.dataChanged(status)
}

// sentence makes a message of the library start with a capital letter.
func sentence(text string) string {
	for i, r := range text {
		return string(unicode.ToUpper(r)) + text[i+len(string(r)):]
	}
	return text
}

func (b *Browser) undoChange() {
	if b.current == nil || !b.editing {
		return
	}
	if c, ok := b.current.Undo(); ok {
		b.reveal(c, textUndone)
	}
}

func (b *Browser) redoChange() {
	if b.current == nil || !b.editing {
		return
	}
	if c, ok := b.current.Redo(); ok {
		b.reveal(c, textRedone)
	}
}

// reveal shows the element of a change that was undone or redone, so that
// the user sees what happened.
func (b *Browser) reveal(c model.Change, text string) {
	b.navigate(b.current, c.Ref)
	b.showDetail()
	b.dataChanged(fmt.Sprintf(text, c.Text))
}

// dataChanged shows the current data set again after its values changed:
// the values and messages of the shown element, the symbols in the list
// and the numbers above it. The place of the user stays.
func (b *Browser) dataChanged(status string) {
	d := b.current
	b.showFindings(d)
	if b.comparing {
		b.common = model.Comparable(b.sources())
	}
	b.buildFilters()
	b.fillList()
	b.syncList()
	if detail, views, ok := b.detailOf(place{d, b.detail.Ref}); ok {
		b.detail = detail
		b.showTitleMark(place{d, detail.Ref})
		b.fitNames()
		b.rows.Refresh()
		b.values.reload(views)
	}
	b.updateEditBar()
	b.status.SetText(status)
}

// ask shows a question with one way to go on and one to cancel.
func (b *Browser) ask(title, text, confirm string, yes func()) {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustomConfirm(title, confirm, textCancel, label, func(ok bool) {
		if ok {
			yes()
		}
	}, b.win)
	d.Resize(b.fit(fyne.NewSize(520, d.MinSize().Height)))
	d.Show()
}

// closeCurrent closes the data set that is shown. Changes that are in no
// file would be lost with it, so the user is asked first.
func (b *Browser) closeCurrent() {
	switch {
	case b.current == nil:
	case b.current.Unexported():
		b.ask(textCloseTitle, fmt.Sprintf(textCloseQuestion, b.current.Name), textCloseAnyway, b.closeNow)
	default:
		b.closeNow()
	}
}

// quit ends the program, after asking when changes would be lost.
func (b *Browser) quit() {
	for _, d := range b.datasets {
		if d.Unexported() {
			b.ask(textCloseTitle, textQuitQuestion, textQuitAnyway, b.win.Close)
			return
		}
	}
	b.win.Close()
}

func recordsText(n int) string {
	if n == 1 {
		return textOneRecord
	}
	return fmt.Sprintf(textRecords, n)
}

// showExportDialog asks where the data file with the changes is to be
// written. It is always a new file.
func (b *Browser) showExportDialog() {
	d := b.current
	if d == nil || !d.CanExport() {
		return
	}
	name := d.ExportName(time.Now())
	if b.touch {
		b.exportThroughSystem(d, name)
		return
	}
	form := b.newExportForm(d, name)
	dlg := dialog.NewCustomConfirm(textExportTitle, textExportConfirm, textCancel, form.content, func(ok bool) {
		if ok {
			b.exportTo(d, cleanPath(form.path.Text))
		}
	}, b.win)
	dlg.Resize(b.fit(fyne.NewSize(680, dlg.MinSize().Height)))
	dlg.Show()
}

// exportForm is the content of the export dialog: the path of the new
// file, proposed next to the original with a name of its own.
type exportForm struct {
	path    *widget.Entry
	content fyne.CanvasObject
}

func (b *Browser) newExportForm(d *model.Dataset, name string) *exportForm {
	f := &exportForm{path: widget.NewEntry()}
	dir := filepath.Dir(d.Files.Data)
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	f.path.SetText(filepath.Join(dir, name))
	folder := widget.NewButton(textExportFolder, func() {
		fd := dialog.NewFolderOpen(func(chosen fyne.ListableURI, err error) {
			if err == nil && chosen != nil {
				f.path.SetText(filepath.Join(filepath.FromSlash(chosen.Path()), filepath.Base(cleanPath(f.path.Text))))
			}
		}, b.win)
		if at, err := storage.ListerForURI(storage.NewFileURI(filepath.Dir(cleanPath(f.path.Text)))); err == nil {
			fd.SetLocation(at)
		}
		fd.Resize(b.fit(fyne.NewSize(900, 600)))
		fd.Show()
	})
	hint := widget.NewLabel(textExportHint)
	hint.Wrapping = fyne.TextWrapWord
	f.content = container.NewVBox(hint, container.NewBorder(nil, nil, nil, folder, f.path))
	return f
}

// exportTo writes the new file and says what came of it.
func (b *Browser) exportTo(d *model.Dataset, path string) {
	records, err := d.Export(path)
	if err != nil {
		b.showNote(textExportFailed, sentence(err.Error()))
		return
	}
	b.updateEditBar()
	b.showNote(textExportDone, fmt.Sprintf(textExported, path, recordsText(records)))
}

// exportThroughSystem is the export on a phone or tablet, where a program
// cannot write next to the original: the file is written into the storage
// of the application first, as a new file like everywhere, and then handed
// to the dialog of the system, which asks the user where to keep it.
func (b *Browser) exportThroughSystem(d *model.Dataset, name string) {
	if err := os.MkdirAll(importRoot(), 0o700); err != nil {
		b.showNote(textExportFailed, err.Error())
		return
	}
	dir, err := os.MkdirTemp(importRoot(), "export")
	if err != nil {
		b.showNote(textExportFailed, err.Error())
		return
	}
	written := filepath.Join(dir, name)
	records, err := d.WriteCopy(written)
	if err != nil {
		os.RemoveAll(dir)
		b.showNote(textExportFailed, sentence(err.Error()))
		return
	}
	fd := dialog.NewFileSave(func(target fyne.URIWriteCloser, err error) {
		b.saved(d, written, records, target, err)
	}, b.win)
	fd.SetFileName(name)
	fd.Show()
}

// saved takes the answer of the save dialog of the system: where to write,
// an error, or neither when the user cancelled. Like picked it may run
// outside the thread of the user interface, so the file is copied here and
// the widgets are changed inside fyne.Do.
func (b *Browser) saved(d *model.Dataset, written string, records int, target fyne.URIWriteCloser, err error) {
	passed := err == nil && target != nil
	if passed {
		var content []byte
		if content, err = os.ReadFile(written); err == nil {
			_, err = target.Write(content)
		}
		if closeErr := target.Close(); err == nil {
			err = closeErr
		}
	}
	os.RemoveAll(filepath.Dir(written))
	fyne.Do(func() {
		switch {
		case err != nil:
			b.showNote(textExportFailed, err.Error())
		case passed:
			// the name is not said: Android hands out a number for the file
			d.MarkExported()
			b.updateEditBar()
			b.showNote(textExportDone, fmt.Sprintf(textExportedAs, recordsText(records)))
		}
	})
}
