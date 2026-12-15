package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/model"
)

// place is an element of a data set.
type place struct {
	dataset *model.Dataset
	ref     model.Ref
}

// visit is a place as the navigation history keeps it.
type visit struct {
	place
	// fromList says that the element was chosen in the list while the
	// compact arrangement showed the list alone. Back leads there again.
	fromList bool
}

// The window is used in two arrangements. A wide window shows the list and
// the detail of the selected element side by side. A window that is narrower
// or lower than these limits, as on a phone, shows one of the two at a time.
const (
	compactWidth  = 720
	compactHeight = 480
	// the size the content needs at least; below it the texts are cut off
	leastWidth  = 300
	leastHeight = 320
)

// Browser is the main view: the open data sets, the searchable list of
// their elements and the detail of the selected element with its values.
type Browser struct {
	win     fyne.Window
	content *fyne.Container

	datasets []*model.Dataset
	current  *model.Dataset
	filtered []int // indices into the entries of the current data set
	detail   model.Detail
	history  []visit
	at       int // position in the history
	// listByBack says that the list of the compact arrangement is shown
	// because the user went back from an element chosen in it
	listByBack bool

	loading int // data sets being read
	// background runs work away from the user interface and then done on
	// it. Tests replace it to run both at once.
	background    func(work, done func())
	lastClipboard string          // the clipboard text that was looked up last
	lastDir       string          // where the last file was chosen
	imports       map[string]bool // folders with copies of picked files, see localPath
	syncing       bool            // the list selection is being set by the program
	compact       bool            // one pane at a time
	onList        bool            // in the compact arrangement: the list is shown, not the detail
	touch         bool            // a phone or tablet
	baseTheme     fyne.Theme      // the theme the application was given, see applyAppearance

	menu, home, back, forward, pages *widget.Button
	open                             *widget.Button // in the empty window
	edit, undo, redo, export         *widget.Button
	editing                          bool // values can be changed
	editBar                          *fyne.Container
	changes                          *widget.Label // how many changes, and whether a file holds them
	activity                         *widget.Activity
	status                           *widget.Label
	toolbar                          fyne.CanvasObject
	bars                             *fyne.Container // the toolbar and the bar of the edit mode
	sheets                           []*sheet        // the dialogs that are shown, see dialog.go

	browser     fyne.CanvasObject // everything below the toolbar
	panes       *container.Split
	listPane    fyne.CanvasObject
	detailPane  fyne.CanvasObject
	welcome     *fyne.Container
	welcomeText *widget.Label
	// the filters of the list, see filter.go
	kindRow      fyne.CanvasObject
	kindBar      *fyne.Container
	shownKinds   []string         // the kinds that have a switch
	shownSets    []*model.Dataset // the data sets that have a switch
	kindChips    map[string]*chip // by kind; "" is the switch for all kinds
	chosenKinds  map[string]bool
	setRow       fyne.CanvasObject // shown with several data sets
	setBar       *fyne.Container
	setChips     []*chip                 // one per open data set
	excluded     map[*model.Dataset]bool // data sets the list leaves out
	withMessages *chip
	onlyMessages bool
	hits         []model.Hit // what the list shows, outside the comparison

	// the comparison, see compare.go
	comparing     bool
	compareBar    fyne.CanvasObject
	different     *chip
	endCompare    *widget.Button
	onlyDifferent bool
	common        []model.Common // the objects that can be compared
	shownCommon   []int          // those of them the list shows

	warning     fyne.CanvasObject // what is wrong with the data set, in one line
	warningMark *widget.Icon
	warningLink *widget.Hyperlink
	search      *field
	clear       *eraser        // empties the search field
	listBack    *widget.Button // leaves the list when it is a page of its own
	list        *widget.List
	noHits      fyne.CanvasObject // in place of a list without entries
	count       *widget.Label

	kind               *widget.RichText // the kind of the shown element, above its name
	title, description *widget.Label
	origin             *widget.Label // the data set of the shown element, with several open
	// moduleRow offers the modules of a description file that has several
	moduleRow    *fyne.Container
	moduleChoice *widget.Select
	titleMark    *widget.Icon      // behind the title when the element has warnings or errors
	heading      fyne.CanvasObject // title and description, above the rows
	rows         *widget.List
	nameWidth    float32
	full         *widget.Label     // the whole content of the selected row
	fullBox      fyne.CanvasObject // shown while a row is selected
	values       *valuePanel
	properties   fyne.CanvasObject
	split        *container.Split
	splitOffset  float64 // as set by the program; the user may have moved the divider since
	listTop      *fyne.Container
	detailArea   *fyne.Container
}

// NewBrowser builds the main view for the given window. Files dropped onto
// the window are opened.
func NewBrowser(win fyne.Window) *Browser {
	b := &Browser{win: win, nameWidth: 160, imports: map[string]bool{},
		chosenKinds: map[string]bool{}, excluded: map[*model.Dataset]bool{}}
	b.background = func(work, done func()) {
		go func() {
			work()
			fyne.Do(done)
		}()
	}
	englishOnce.Do(useEnglish)
	os.RemoveAll(importRoot()) // what a run that was killed left behind
	b.touch = fyne.CurrentDevice().IsMobile()
	b.baseTheme = fyne.CurrentApp().Settings().Theme()
	if _, ok := b.baseTheme.(sized); !ok {
		b.baseTheme = sized{b.baseTheme} // for the texts of the dialogs
	}
	b.applyAppearance()

	b.bars = b.buildBars()
	b.welcome = b.buildWelcome()

	b.listPane = b.buildList()
	b.detailPane = b.buildDetail()
	b.panes = container.NewHSplit(b.listPane, b.detailPane)
	b.panes.SetOffset(0.32)
	b.browser = b.panes
	b.setCompact(false)
	// The bars reach the edges of the window; what is below them keeps a
	// distance, and the background lies below everything.
	win.SetPadded(false)
	b.content = container.NewStack(newBackground(), container.NewBorder(b.bars, nil, nil, nil,
		container.NewPadded(container.New(&adaptiveLayout{b}, b.welcome, b.browser))))

	win.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		paths := make([]string, len(uris))
		for i, u := range uris {
			paths[i] = filepath.FromSlash(u.Path())
		}
		b.OpenPaths(paths)
	})
	// a dialog must be answered first: the shortcuts wait for that
	behind := func(fn func()) func(fyne.Shortcut) {
		return func(fyne.Shortcut) {
			if b.topSheet() == nil {
				fn()
			}
		}
	}
	shortcut := func(key fyne.KeyName, mod fyne.KeyModifier, fn func()) {
		win.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: key, Modifier: mod}, behind(fn))
	}
	shortcut(fyne.KeyF, fyne.KeyModifierShortcutDefault, b.focusSearch)
	shortcut(fyne.KeyO, fyne.KeyModifierShortcutDefault, b.showOpenDialog)
	shortcut(fyne.KeyHome, fyne.KeyModifierAlt, b.goHome)
	shortcut(fyne.KeyLeft, fyne.KeyModifierAlt, func() { b.goBack() })
	shortcut(fyne.KeyRight, fyne.KeyModifierAlt, func() { b.goForward() })
	win.Canvas().AddShortcut(&fyne.ShortcutUndo{}, behind(b.undoChange))
	win.Canvas().AddShortcut(&fyne.ShortcutRedo{}, behind(b.redoChange))
	win.SetCloseIntercept(b.quit)
	win.Canvas().SetOnTypedKey(b.typedKey)

	fyne.CurrentApp().Lifecycle().SetOnEnteredForeground(func() { fyne.Do(b.cameToFront) })

	b.setCurrent(nil)
	return b
}

// Content returns the view, to be set as the content of the window.
func (b *Browser) Content() fyne.CanvasObject { return b.content }

// adaptiveLayout gives its objects the whole space, like a stack, and
// tells the browser which arrangement fits that space. Its minimum size is
// fixed, so that a window can be made as small as a phone.
type adaptiveLayout struct {
	b *Browser
}

func (l *adaptiveLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if size.Width > 0 && size.Height > 0 {
		if compact := size.Width < compactWidth || size.Height < compactHeight; compact != l.b.compact {
			l.b.setCompact(compact)
		}
	}
	for _, o := range objects {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
	}
	// A text that wraps at the new width has another height than the one
	// it was just given room for: it reports the height for its old width
	// until it is laid out. So what stands below it is placed again.
	if h := l.b.heading; h.MinSize().Height != h.Size().Height {
		l.b.properties.Refresh()
	}
	l.b.welcome.Layout.Layout(l.b.welcome.Objects, size)
}

func (l *adaptiveLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(leastWidth, leastHeight)
}

// setCompact switches between the two arrangements. In the compact one the
// buttons of the toolbar lose their texts, a further button leads to the
// list, and the entries of the list take two lines.
func (b *Browser) setCompact(compact bool) {
	b.compact = compact
	for button, text := range map[*widget.Button]string{b.edit: textEdit, b.undo: textUndo, b.redo: textRedo, b.export: textExport} {
		if compact {
			text = ""
		}
		button.SetText(text)
	}
	setVisible(b.pages, compact)
	b.list.Refresh() // the height of an entry is another one
	b.showPanes()
	b.toolbar.Refresh()
}

// showPanes shows list and detail side by side, or the one of them that is
// chosen in the compact arrangement. There the list is a page of its own,
// as the search of an application on a phone is: its first row holds the
// way back and the search field, and takes the place of the toolbar.
func (b *Browser) showPanes() {
	alone := b.compact && b.onList
	setVisible(b.listPane, !b.compact || b.onList)
	setVisible(b.detailPane, !b.compact || !b.onList)
	setVisible(b.listBack, alone)
	if b.bars.Visible() == alone {
		setVisible(b.bars, !alone)
		b.content.Refresh() // what is below the bars moves
	}
	b.listTop.Refresh()
	b.panes.Refresh()
	b.updateHistoryButtons() // where back leads depends on what is shown
	b.syncList()             // and so does whether the list marks the shown element
}

func setVisible(o fyne.CanvasObject, visible bool) {
	switch {
	case visible && !o.Visible():
		o.Show()
	case !visible && o.Visible():
		o.Hide()
	}
}

// togglePage changes between list and detail in the compact arrangement.
func (b *Browser) togglePage() {
	b.onList = !b.onList
	b.listByBack = false
	b.showPanes()
}

// searchTapped is the button with the magnifier of the compact
// arrangement: it leads to the list, ready to type a search text.
func (b *Browser) searchTapped() {
	if !b.onList {
		b.togglePage()
	}
	b.win.Canvas().Focus(b.search)
}

// focusSearch puts the cursor into the search field, wherever that is.
func (b *Browser) focusSearch() {
	if b.current == nil {
		return
	}
	if b.compact {
		b.searchTapped()
		return
	}
	b.win.Canvas().Focus(b.search)
}

// leaveList is the way back in the first row of the list where the list
// is a page of its own. It goes back like the button of the toolbar, which
// is not shown there, and always leaves the list: with nothing to go back
// to it shows the element again.
func (b *Browser) leaveList() {
	if !b.goBack() {
		b.showDetail()
	}
}

// showDetail brings the detail to the front in the compact arrangement.
func (b *Browser) showDetail() {
	if b.onList {
		b.togglePage()
	}
}

// Back leads the way that was gone. In a wide window that is the history
// of the elements. In the compact arrangement the list is a stop on that
// way too: from an element that was chosen in the list back leads to the
// list, which still holds the search, and from there to what was shown
// before. A list that was only looked at leads back to the element it
// was opened from.

// listVisited reports whether the shown element was chosen in the list
// of the compact arrangement, which back leads to.
func (b *Browser) listVisited() bool {
	return b.compact && !b.onList && b.at >= 0 && b.at < len(b.history) && b.history[b.at].fromList
}

// canGoBack reports whether goBack leads anywhere.
func (b *Browser) canGoBack() bool {
	if b.compact && b.onList {
		return b.current != nil && (!b.listByBack || b.at > 0)
	}
	return b.at > 0 || b.listVisited()
}

// goBack goes one step back and reports whether there was one.
func (b *Browser) goBack() bool {
	switch {
	case !b.canGoBack():
		return false
	case b.listVisited():
		b.onList, b.listByBack = true, true
		b.showPanes()
	case b.compact && b.onList && !b.listByBack:
		b.showDetail()
	default:
		b.step(-1)
	}
	return true
}

// canGoForward reports whether goForward leads anywhere.
func (b *Browser) canGoForward() bool {
	return b.at+1 < len(b.history) || b.compact && b.onList && b.listByBack
}

// goForward takes a step of goBack again: from the list that back led to
// it shows the element that was left, otherwise the next one.
func (b *Browser) goForward() {
	if b.compact && b.onList && b.listByBack {
		b.showDetail()
		return
	}
	b.step(1)
}

// backKey handles the back button of a phone: it goes back, and leaves
// the application when there is nothing to go back to.
func (b *Browser) backKey() {
	if b.goBack() {
		return
	}
	if d, ok := fyne.CurrentApp().Driver().(mobile.Driver); ok {
		d.GoBack()
	}
}

// buildList builds the left side: the search field, the switches for the
// kinds of element and for the data sets, and the list of elements.
func (b *Browser) buildList() fyne.CanvasObject {
	// one line; it leads to the list of all warnings and errors
	b.warningMark = widget.NewIcon(nil)
	b.warningLink = widget.NewHyperlink("", nil)
	b.warningLink.Truncation = fyne.TextTruncateEllipsis
	b.warningLink.OnTapped = func() {
		if b.current != nil {
			b.navigate(b.current, model.Ref{Kind: model.KindMessages, Name: b.current.Name})
			b.showDetail()
		}
	}
	b.warning = container.NewBorder(nil, nil, b.warningMark, nil, b.warningLink)
	// the parts of the field are set before it is drawn for the first
	// time: it takes them into its picture only then
	b.search = newField()
	b.search.onEscape = b.searchEscape
	b.search.PlaceHolder = textSearch
	b.search.Icon = theme.SearchIcon()
	b.clear = newEraser(func() {
		b.search.SetText("")
		b.win.Canvas().Focus(b.search)
	})
	b.search.ActionItem = b.clear
	b.search.OnChanged = func(string) {
		b.syncClear()
		b.applyFilter()
	}
	b.listBack = widget.NewButtonWithIcon("", theme.NavigateBackIcon(), b.leaveList)
	b.listBack.Importance = widget.LowImportance
	b.listBack.Hide()
	b.withMessages = newChip(theme.WarningIcon(), func() {
		b.onlyMessages = !b.onlyMessages
		b.filtersChanged()
	})
	b.kindBar = container.NewHBox()
	b.setBar = container.NewHBox()
	b.kindRow = switchRow(b.kindBar)
	b.setRow = switchRow(b.setBar)
	b.count = widget.NewLabel("")

	b.list = widget.NewList(
		b.listLength,
		func() fyne.CanvasObject {
			name := widget.NewLabel("")
			name.Truncation = fyne.TextTruncateEllipsis
			kind := newMuted("", theme.SizeNameText)
			alignMuted(kind, fyne.TextAlignTrailing)
			kind.Truncation = fyne.TextTruncateEllipsis
			second := newMuted("", theme.SizeNameText)
			second.Truncation = fyne.TextTruncateEllipsis
			return container.New(&entryLayout{b}, name, widget.NewIcon(nil), kind, second)
		},
		b.listRow)
	b.list.OnSelected = b.listSelected
	nothing := widget.NewLabel(textNoHits)
	nothing.Alignment = fyne.TextAlignCenter
	nothing.Wrapping = fyne.TextWrapWord
	b.noHits = container.NewVBox(widget.NewLabel(""), nothing, container.NewCenter(widget.NewButton(textResetFilters, b.resetFilters)))
	b.noHits.Hide()
	b.warning.Hide()
	b.listTop = container.NewVBox(container.NewBorder(nil, nil, b.listBack, b.withMessages, b.search),
		b.kindRow, b.buildCompareBar(), b.setRow, b.warning)
	return container.NewBorder(b.listTop, b.count, nil, nil, container.NewStack(b.list, b.noHits))
}

// searchEscape is Escape in the search field. It takes the search back:
// it empties the field, and in an empty field it leaves the list where
// the list is a page of its own.
func (b *Browser) searchEscape() {
	switch {
	case b.search.Text != "":
		b.search.SetText("")
	case b.compact && b.onList:
		b.leaveList()
	default:
		b.win.Canvas().Unfocus()
	}
}

// syncClear shows the cross that empties the search field while there is
// something to empty.
func (b *Browser) syncClear() {
	b.clear.SetActive(b.search.Text != "")
}

// buildDetail builds the right side: the properties of the shown element
// and, when it has values, the value panel below them.
func (b *Browser) buildDetail() fyne.CanvasObject {
	b.kind = newMuted("", theme.SizeNameCaptionText)
	b.kind.Truncation = fyne.TextTruncateEllipsis
	b.title = widget.NewLabel("")
	b.title.TextStyle.Bold = true
	b.title.SizeName = theme.SizeNameSubHeadingText
	b.title.Wrapping = fyne.TextWrapBreak // a long name takes a second line in a narrow window
	b.title.Selectable = true
	b.titleMark = widget.NewIcon(nil)
	b.titleMark.Hide()
	titled := container.New(titleLayout{}, b.title, b.titleMark)
	b.origin = widget.NewLabel("")
	b.origin.Truncation = fyne.TextTruncateEllipsis
	b.origin.Hide()
	b.moduleChoice = widget.NewSelect(nil, func(string) { b.selectModule(b.moduleChoice.SelectedIndex()) })
	b.moduleChoice.PlaceHolder = " " // as wide as the row leaves it, not as the longest name
	b.moduleRow = container.NewBorder(nil, nil, widget.NewLabel(textModule), nil, b.moduleChoice)
	b.moduleRow.Hide()
	b.description = widget.NewLabel("")
	b.description.Wrapping = fyne.TextWrapWord

	b.rows = widget.NewList(
		func() int { return len(b.detail.Rows) },
		func() fyne.CanvasObject {
			name := widget.NewLabel("")
			name.Truncation = fyne.TextTruncateEllipsis
			value := widget.NewLabel("")
			value.Truncation = fyne.TextTruncateEllipsis
			link := widget.NewHyperlink("", nil)
			link.Truncation = fyne.TextTruncateEllipsis
			return container.New(&nameValueLayout{nameWidth: &b.nameWidth}, name, value, link)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if id < 0 || id >= len(b.detail.Rows) {
				return
			}
			b.updateRow(b.detail.Rows[id], o.(*fyne.Container))
		})
	b.rows.OnSelected = func(id widget.ListItemID) {
		if id >= 0 && id < len(b.detail.Rows) {
			r := b.detail.Rows[id]
			b.full.SetText(strings.TrimSpace(r.Name + "\n" + r.Value))
			b.fullBox.Show()
			b.properties.Refresh()
		}
	}
	b.full = widget.NewLabel("")
	b.full.Wrapping = fyne.TextWrapWord
	b.full.Selectable = true
	fullScroll := container.NewVScroll(b.full)
	fullScroll.SetMinSize(fyne.NewSize(0, 2*b.full.MinSize().Height))
	b.fullBox = container.NewVBox(widget.NewSeparator(), fullScroll)
	b.fullBox.Hide()

	b.heading = container.New(&headingLayout{}, b.kind, titled, b.origin, b.moduleRow, b.description, widget.NewSeparator())
	b.properties = container.NewBorder(b.heading,
		b.fullBox, nil, nil, b.rows)
	b.values = newValuePanel()
	b.values.onValue = func(index int, text string, mode model.Mode) {
		before := b.current.Changes()
		b.changed(before, b.current.SetValue(b.detail.Ref, index, text, mode))
	}
	b.values.onText = func(text string) {
		before := b.current.Changes()
		b.changed(before, b.current.SetString(b.detail.Ref, text))
	}
	b.values.onResize = func() { b.fitSplit() }
	b.split = container.NewVSplit(b.properties, b.values.content)
	b.splitOffset = b.split.Offset
	b.detailArea = container.New(&detailLayout{b: b}, b.properties)
	return b.detailArea
}

// detailLayout gives its object the whole space, like a stack. When that
// space is wide and low, as on a phone held sideways, it puts the values
// next to the properties instead of below them. A new height places the
// divider anew: what the values need is another share of it.
type detailLayout struct {
	b      *Browser
	height float32
}

func (l *detailLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	const lowHeight, wideWidth = 440, 560
	b := l.b
	if sideways := size.Height > 0 && size.Height < lowHeight && size.Width >= wideWidth; sideways != b.split.Horizontal {
		b.split.Horizontal = sideways
		b.splitOffset = b.split.Offset // the divider is placed anew
		b.fitSplit()
		b.split.Refresh()
	} else if size.Height != l.height {
		b.fitSplit()
	}
	l.height = size.Height
	for _, o := range objects {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
	}
}

func (l *detailLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(leastWidth, leastHeight-100)
}

func displayName(name string) string {
	if name == "" {
		return textNoName
	}
	return name
}

// indent is put in front of the name of a row for every level of depth.
const indent = "      "

// updateRow fills a row of the property list.
func (b *Browser) updateRow(r model.Row, c *fyne.Container) {
	name, value, link := c.Objects[0].(*widget.Label), c.Objects[1].(*widget.Label), c.Objects[2].(*widget.Hyperlink)
	name.TextStyle.Bold = r.Heading
	name.Importance = importance(r.Severity)
	name.SetText(strings.Repeat(indent, r.Depth) + r.Name)
	switch {
	case r.Heading:
		value.Hide()
		link.Hide()
	case r.Link != nil:
		target := *r.Link
		link.SetText(displayName(r.Value))
		link.OnTapped = func() { b.navigate(b.current, target) }
		link.Show()
		value.Hide()
	default:
		value.SetText(r.Value)
		value.Show()
		link.Hide()
	}
	layout := c.Layout.(*nameValueLayout)
	layout.span = r.Heading
	layout.Layout(c.Objects, c.Size())
}

// OpenPaths opens the given files: as one data set, or as several when
// there is more than one file of a kind.
func (b *Browser) OpenPaths(paths []string) {
	groups, err := model.GroupFiles(paths)
	if err != nil {
		b.showNote(noteError, textOpenFailed, err.Error())
		return
	}
	for _, files := range groups {
		b.Open(files)
	}
}

// Open reads a data set in the background and shows it when it is loaded.
func (b *Browser) Open(files model.Files) {
	var parts []*model.Part
	for kind, path := range []string{files.A2L, files.Data, files.CDF} {
		if path != "" {
			parts = append(parts, model.Read(model.FileKind(kind), path))
		}
	}
	b.openParts(parts)
}

// openParts makes a data set of files that are being read already and
// shows it when it is complete.
func (b *Browser) openParts(parts []*model.Part) {
	if len(parts) == 0 {
		return
	}
	b.loading++
	b.status.SetText(fmt.Sprintf(textLoading, filepath.Base(parts[0].Path)))
	b.activity.Show()
	b.activity.Start()
	var d *model.Dataset
	var err error
	b.background(func() { d, err = model.Combine(parts...) }, func() { b.loaded(d, err) })
}

// loaded takes the result of reading a data set.
func (b *Browser) loaded(d *model.Dataset, err error) {
	if b.loading--; b.loading == 0 {
		b.activity.Stop()
		b.activity.Hide()
		b.status.SetText("")
	}
	if err != nil {
		b.showNote(noteError, textOpenFailed, err.Error())
		return
	}
	b.add(d)
}

// add shows a loaded data set and tells the user what is wrong with it.
func (b *Browser) add(d *model.Dataset) {
	b.datasets = append(b.datasets, d)
	b.setCurrent(d)
	b.showDetail() // the overview
	if len(d.Warnings) > 0 {
		b.showNote(noteWarning, textWarning, strings.Join(d.Warnings, "\n\n"))
	}
}

// closeNow closes the data set that is shown, with all its changes.
func (b *Browser) closeNow() {
	if b.current == nil {
		return
	}
	var next *model.Dataset
	for i, d := range b.datasets {
		if d == b.current {
			b.datasets = append(b.datasets[:i], b.datasets[i+1:]...)
			if i < len(b.datasets) {
				next = b.datasets[i]
			} else if i > 0 {
				next = b.datasets[i-1]
			}
			break
		}
	}
	// the history forgets the closed data set
	kept, at := b.history[:0], -1
	for i, v := range b.history {
		if v.dataset != b.current {
			kept = append(kept, v)
		}
		if i == b.at {
			at = len(kept) - 1
		}
	}
	b.history, b.at = kept, at
	b.forget(b.current)
	delete(b.excluded, b.current)
	if b.detail.Kind == model.KindComparison {
		b.detail = model.Detail{} // it may not be possible any more
	}
	b.comparing, b.common, b.shownCommon = false, nil, nil
	b.current = nil
	b.setCurrent(next)
}

// setCurrent shows a data set, or the empty window for nil. The element
// that was shown stays if the data set has one of the same kind and name.
func (b *Browser) setCurrent(d *model.Dataset) {
	before := b.detail.Ref
	b.current = d
	if d == nil {
		b.detail = model.Detail{}
		b.hits = nil
		b.onList = false
		b.showPanes()
		b.browser.Hide()
		b.welcome.Show()
		b.updateHistoryButtons()
		b.setEditing(false)
		return
	}
	b.welcome.Hide()
	b.browser.Show()
	b.showFindings(d)
	if len(b.included()) == 0 { // the ones that were listed are closed
		b.excluded = map[*model.Dataset]bool{}
	}
	if b.comparing { // the sources may be others now
		b.common = model.Comparable(b.sources())
	}

	target := d.Entries()[0].Ref // the overview
	if d.Has(before) && before.Kind != model.KindOverview || before.Kind == model.KindComparison {
		target = before
	}
	b.filtersChanged()
	b.navigate(d, target)
	b.setEditing(b.editing) // the mode stays if the values of this data set can be changed
}

// showModuleChoice offers the modules of the data set an element belongs
// to, if its description file has several. A comparison has no data set.
func (b *Browser) showModuleChoice(d *model.Dataset, kind string) {
	names := d.Modules()
	if len(names) < 2 || kind == model.KindComparison {
		b.moduleRow.Hide()
		return
	}
	// with their numbers: the names of modules can be the same
	options := make([]string, len(names))
	for i, name := range names {
		options[i] = fmt.Sprintf("%d  %s", i+1, name)
	}
	b.moduleChoice.SetOptions(options)
	b.moduleChoice.SetSelectedIndex(d.Module()) // selectModule does nothing for the shown module
	b.moduleRow.Show()
}

// selectModule shows another module of the current data set. The element
// that is shown stays if the module has one of the same kind and name,
// otherwise the overview is shown. Changes of values stay: the data file
// is the same for all modules.
func (b *Browser) selectModule(index int) {
	d := b.current
	if d == nil || index < 0 || index == d.Module() {
		return
	}
	if err := d.SelectModule(index); err != nil {
		b.showNote(noteError, textOpenFailed, err.Error())
		return
	}
	// the history forgets the elements the module does not hold
	kept, at := b.history[:0], -1
	for i, v := range b.history {
		if v.dataset != d || d.Has(v.ref) || v.ref.Kind == model.KindComparison {
			kept = append(kept, v)
		}
		if i == b.at {
			at = len(kept) - 1
		}
	}
	b.history, b.at = kept, at
	b.setCurrent(d)
}

// showFindings shows above the list how much is wrong with the data set.
func (b *Browser) showFindings(d *model.Dataset) {
	if summary := d.Summary(); summary != "" {
		b.warningLink.SetText(summary)
		setMark(b.warningMark, d.Entries()[1].Severity)
		b.warning.Show()
	} else {
		b.warning.Hide()
	}
	b.listTop.Refresh()
}

// navigate shows an element and remembers it in the history.
func (b *Browser) navigate(d *model.Dataset, ref model.Ref) {
	if d == nil || !d.Has(ref) && ref.Kind != model.KindComparison {
		return
	}
	if b.loading == 0 {
		b.status.SetText("") // what it said belonged to the place before
	}
	here := place{d, ref}
	if b.at < 0 || b.at >= len(b.history) || b.history[b.at].place != here {
		if b.at+1 < len(b.history) {
			b.history = b.history[:b.at+1]
		}
		b.history = append(b.history, visit{place: here})
		b.at = len(b.history) - 1
	}
	b.show(here)
}

// step moves in the history, -1 back and 1 forward, and shows the
// element it leads to.
func (b *Browser) step(by int) {
	if to := b.at + by; to >= 0 && to < len(b.history) {
		b.at = to
		b.show(b.history[to].place)
		b.showDetail()
	}
}

func (b *Browser) updateHistoryButtons() {
	enable := func(button *widget.Button, on bool) {
		if on {
			button.Enable()
		} else {
			button.Disable()
		}
	}
	enable(b.home, b.current != nil)
	enable(b.back, b.canGoBack())
	enable(b.forward, b.canGoForward())
}

// goHome leads back to where a data set starts: its overview, and the list
// with all elements of all open data sets from the top.
func (b *Browser) goHome() {
	if b.current == nil {
		return
	}
	b.chosenKinds, b.excluded = map[string]bool{}, map[*model.Dataset]bool{}
	b.onlyMessages = false
	b.comparing, b.common, b.shownCommon = false, nil, nil
	b.search.Text = "" // without OnChanged: the list is filled once, below
	b.search.Refresh()
	b.syncClear()
	b.filtersChanged()
	b.navigate(b.current, b.current.Entries()[0].Ref)
	b.list.ScrollToTop()
	b.showDetail()
}

// show shows an element of an open data set.
func (b *Browser) show(p place) {
	b.updateHistoryButtons()
	if p.dataset != b.current {
		// setCurrent comes back here through navigate, which finds the
		// place at the current position of the history
		b.detail.Ref = p.ref
		b.setCurrent(p.dataset)
		return
	}
	detail, views, ok := b.detailOf(p)
	if !ok {
		return
	}
	b.detail = detail
	setMuted(b.kind, detail.Kind)
	b.title.SetText(displayName(detail.Name))
	b.showTitleMark(p)
	b.origin.SetText(fmt.Sprintf(textOrigin, b.setLabel(p.dataset)))
	setVisible(b.origin, len(b.datasets) > 1 && detail.Kind != model.KindComparison)
	b.showModuleChoice(p.dataset, detail.Kind)
	b.description.SetText(detail.Description)
	if detail.Description == "" {
		b.description.Hide()
	} else {
		b.description.Show()
	}
	b.fitNames()
	b.rows.UnselectAll()
	b.rows.Refresh()
	b.rows.ScrollToTop()
	b.fullBox.Hide()

	b.values.set(views)
	if len(views) > 0 {
		b.detailArea.Objects = []fyne.CanvasObject{b.split}
		b.fitSplit()
		b.split.Refresh()
	} else {
		b.detailArea.Objects = []fyne.CanvasObject{b.properties}
	}
	b.detailArea.Refresh()
	b.syncList()
}

// showTitleMark puts the symbol of the worst message of an element behind
// its title.
func (b *Browser) showTitleMark(p place) {
	worst := model.Fine
	for _, m := range p.dataset.Messages(p.ref) {
		if m.Severity > worst {
			worst = m.Severity
		}
	}
	if p.ref.Kind == model.KindMessages {
		worst = p.dataset.Entries()[1].Severity
	}
	setMark(b.titleMark, worst)
}

// fitSplit gives the values the height they need, but not more than the
// larger part of the detail view. It leaves the divider alone once the
// user has moved it.
func (b *Browser) fitSplit() {
	const least, most = 0.3, 0.75 // share of the properties
	total := b.detailArea.Size().Height
	if total <= 0 || b.split.Offset != b.splitOffset {
		return
	}
	offset := 0.5 // side by side
	if !b.split.Horizontal {
		offset = 1 - float64(b.values.neededHeight()/total)
		if offset < least {
			offset = least
		}
		if offset > most {
			offset = most
		}
	}
	b.splitOffset = offset
	b.split.SetOffset(offset)
}

// fitNames makes the name column of the property list as wide as the names
// of the shown element, within limits.
func (b *Browser) fitNames() {
	const least, most, sample = 140, 380, 400
	width := float32(least)
	for i, r := range b.detail.Rows {
		if i == sample {
			break
		}
		if r.Heading {
			continue
		}
		w := fyne.MeasureText(strings.Repeat(indent, r.Depth)+r.Name, theme.TextSize(), fyne.TextStyle{}).Width + 2*theme.InnerPadding() + theme.Padding()
		if w > width {
			width = w
		}
	}
	if width > most {
		width = most
	}
	b.nameWidth = width
}
