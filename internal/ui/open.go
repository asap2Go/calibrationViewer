package ui

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// fit returns the wanted size of a file dialog, or what the window has room for.
func (b *Browser) fit(want fyne.Size) fyne.Size {
	const margin = 24
	window := b.win.Canvas().Size()
	return fyne.NewSize(fyne.Min(want.Width, window.Width-margin), fyne.Min(want.Height, window.Height-margin))
}

// openForm is the content of the dialog that asks for the files of a data
// set: one field for each kind of file. The files of calibration data form
// one data set; ODX files and ARXML files form one of their own each.
type openForm struct {
	b       *Browser
	fields  []*fileField
	content fyne.CanvasObject
}

// fileField is the path of one file of the data set. As soon as the path
// names a file, the file is read in the background, so that it is usually
// ready when the user has chosen the others. The field says what the file
// holds, or why it cannot be read.
type fileField struct {
	b      *Browser
	kind   model.FileKind
	entry  *field
	status *widget.Label
	part   *model.Part // the file of the path, being read or read; nil without a file
	row    fyne.CanvasObject
}

// odxExtensions are those of the kinds of ODX file and of PDX archives.
var odxExtensions = []string{".pdx", ".odx", ".odx-d", ".odx-c", ".odx-cs", ".odx-f", ".odx-fd", ".odx-e", ".odx-v", ".odx-m"}

func (b *Browser) newOpenForm() *openForm {
	f := &openForm{b: b, fields: []*fileField{
		b.newFileField(model.DescriptionFile, textFileA2L, ".a2l"),
		b.newFileField(model.DataFile, textFileData, ".hex", ".s19"),
		b.newFileField(model.CDFFile, textFileCDF, ".cdfx", ".cdf"),
		b.newFileField(model.ODXFile, textFileODX, odxExtensions...),
		b.newFileField(model.ARXMLFile, textFileARXML, ".arxml"),
	}}
	hint := newMuted(textOpenHint, theme.SizeNameText)
	hint.Wrapping = fyne.TextWrapWord
	// label above field: that fits a phone as well as a wide window
	rows := []fyne.CanvasObject{}
	for i, field := range f.fields {
		if i == 3 {
			rows = append(rows, widget.NewSeparator())
		}
		rows = append(rows, field.row)
	}
	f.content = container.NewVBox(append(rows, hint)...)
	return f
}

// closed is called when the dialog is left: with ok the chosen files become
// data sets, otherwise what was read is dropped.
func (f *openForm) closed(ok bool) {
	var calibration []*model.Part
	for _, field := range f.fields {
		path := cleanPath(field.entry.Text)
		part := field.part
		switch {
		case path == "":
			continue
		case !ok:
			f.b.discard(path)
			continue
		case part == nil:
			// not a file: reading it now gives the message for the user
			part = model.Read(field.kind, path)
		}
		if field.kind == model.ODXFile || field.kind == model.ARXMLFile {
			f.b.openParts([]*model.Part{part})
		} else {
			calibration = append(calibration, part)
		}
	}
	f.b.openParts(calibration)
}

// showOpenDialog asks for the files of a data set and opens it.
func (b *Browser) showOpenDialog() {
	form := b.newOpenForm()
	var fields []*field
	for _, f := range form.fields {
		fields = append(fields, f.entry)
	}
	b.showSheet(sheetSpec{title: textOpenTitle, content: form.content, width: formWidth, confirm: textOpenConfirm, cancel: textCancel,
		done: form.closed, fields: fields})
}

// cleanPath removes the blanks and quotation marks around a pasted path.
func cleanPath(text string) string {
	return strings.Trim(strings.TrimSpace(text), `"`)
}

// newFileField builds a labelled field for the path of a file with a button
// that lets the user pick a file with one of the given extensions.
func (b *Browser) newFileField(kind model.FileKind, label string, extensions ...string) *fileField {
	f := &fileField{b: b, kind: kind, entry: newField(), status: widget.NewLabel("")}
	f.entry.OnChanged = f.changed
	f.status.Truncation = fyne.TextTruncateEllipsis
	browse := widget.NewButtonWithIcon(textBrowse, theme.FolderOpenIcon(), func() {
		fd := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
			b.picked(&f.entry.Entry, file, err)
		}, b.win)
		fd.SetFilter(storage.NewExtensionFileFilter(extensions))
		if b.lastDir != "" {
			if dir, err := storage.ListerForURI(storage.NewFileURI(b.lastDir)); err == nil {
				fd.SetLocation(dir)
			}
		}
		fd.Resize(b.fit(fyne.NewSize(900, 600)))
		fd.Show()
	})
	buttons := container.NewHBox(browse)
	if (kind == model.ODXFile || kind == model.ARXMLFile) && !b.touch {
		// files that belong together are often a folder; a picked folder
		// of a phone is no path the program could read
		buttons.Add(widget.NewButtonWithIcon(textFolder, theme.FolderIcon(), func() {
			fd := dialog.NewFolderOpen(func(dir fyne.ListableURI, err error) {
				fyne.Do(func() {
					switch {
					case err != nil:
						b.showNote(noteError, textOpenFailed, err.Error())
					case dir != nil:
						path := filepath.FromSlash(dir.Path())
						b.lastDir = path
						f.entry.SetText(path)
					}
				})
			}, b.win)
			if b.lastDir != "" {
				if dir, err := storage.ListerForURI(storage.NewFileURI(b.lastDir)); err == nil {
					fd.SetLocation(dir)
				}
			}
			fd.Resize(b.fit(fyne.NewSize(900, 600)))
			fd.Show()
		}))
	}
	title := widget.NewLabel(label)
	title.TextStyle.Bold = true
	f.row = container.NewVBox(
		container.NewBorder(nil, nil, title, nil, f.status),
		container.NewBorder(nil, nil, nil, buttons, f.entry))
	return f
}

// changed starts reading the file as soon as the path names one.
func (f *fileField) changed(text string) {
	path := cleanPath(text)
	if f.part != nil && f.part.Path == path {
		return
	}
	f.part = nil
	f.status.Importance = widget.MediumImportance
	f.status.SetText("")
	if info, err := os.Stat(path); path == "" || err != nil || (info.IsDir() && f.kind != model.ODXFile && f.kind != model.ARXMLFile) {
		return
	}
	part := model.Read(f.kind, path)
	f.part = part
	f.status.SetText(textReading)
	f.b.background(func() { <-part.Done() }, func() {
		if f.part != part {
			return // the user has chosen another file meanwhile
		}
		// what the file holds, in the colour of what went well, or why
		// it cannot be read
		f.status.Importance = widget.SuccessImportance
		if part.Err() != nil {
			f.status.Importance = widget.DangerImportance
		}
		f.status.SetText(part.Summary())
	})
}

// importRoot is the folder for copies of picked files.
func importRoot() string {
	return filepath.Join(filepath.FromSlash(fyne.CurrentApp().Storage().RootURI().Path()), "calibrationViewer-imports")
}

// picked takes the answer of the file dialog: a file, an error, or neither
// when the user cancelled. Android answers on another thread than the one
// of the user interface (seen in the emulator: Fyne logs an error for every
// widget call made there). So only the content of the file is taken here,
// while it is open; the widgets and the browser are changed inside fyne.Do.
func (b *Browser) picked(entry *widget.Entry, file fyne.URIReadCloser, err error) {
	var path, copyDir string
	if err == nil && file != nil {
		path, copyDir, err = localPath(file)
		file.Close()
	}
	fyne.Do(func() {
		switch {
		case err != nil:
			b.showNote(noteError, textOpenFailed, err.Error())
		case copyDir != "":
			b.imports[copyDir] = true
			entry.SetText(path)
		case path != "":
			b.lastDir = filepath.Dir(path)
			entry.SetText(path)
		}
	})
}

// localPath returns the path of a picked file. On a desktop that is the
// file itself. On iOS and Android a picked file is a document of another
// application and has no path this program may open, so its content is
// copied into the storage of the application, under its own name. In that
// case copyDir is the folder made for the copy; it is removed when the data
// set of the file is closed.
func localPath(file fyne.URIReadCloser) (path, copyDir string, err error) {
	uri := file.URI()
	if uri.Scheme() == "file" {
		return filepath.FromSlash(uri.Path()), "", nil
	}
	if err := os.MkdirAll(importRoot(), 0o700); err != nil {
		return "", "", err
	}
	copyDir, err = os.MkdirTemp(importRoot(), "")
	if err != nil {
		return "", "", err
	}
	path = filepath.Join(copyDir, filepath.Base(filepath.FromSlash(uri.Name())))
	out, err := os.Create(path)
	if err == nil {
		_, err = io.Copy(out, file)
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		os.RemoveAll(copyDir)
		return "", "", err
	}
	return path, copyDir, nil
}

// forget removes the copies of the picked files of a data set.
func (b *Browser) forget(d *model.Dataset) {
	b.discard(d.Files.Paths()...)
}

// discard removes those of the files that are copies of picked files.
func (b *Browser) discard(paths ...string) {
	for _, path := range paths {
		if dir := filepath.Dir(path); b.imports[dir] {
			os.RemoveAll(dir)
			delete(b.imports, dir)
		}
	}
}
