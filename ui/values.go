package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/model"
)

var modeTexts = []string{textModePhysical, textModeDecimal, textModeHex, textModeBinary}

// valuePanel shows the values of an element: a table for numbers, a text
// for strings, and the controls that choose source, number format and the
// plane of objects with more than two dimensions.
type valuePanel struct {
	content fyne.CanvasObject

	source  *widget.Select
	mode    *widget.Select
	planes  *fyne.Container
	legend  *widget.Label
	summary *widget.Label
	header  fyne.CanvasObject // everything above the values
	message *widget.Label
	text    *container.Scroll
	table   *widget.Table
	body    *fyne.Container // table, text and chart

	// the chart of the values, and the button that shows and hides it
	chart       *chartView
	chartButton *widget.Button
	choices     *fyne.Container
	hasChart    bool  // the shown values can be drawn
	chartChoice *bool // what the user chose; nil: a chart where it fits beside the table
	tableWidth  float32
	// onResize is called when the panel needs another height
	onResize func()

	// the line for a new value, shown in the edit mode
	editing  bool
	editor   *fyne.Container
	hint     *widget.Label // what to do when there is nothing to type into
	inputRow fyne.CanvasObject
	cell     *widget.Label // which value the input is for
	input    *widget.Entry
	selected *widget.TableCellID // the cell chosen in the table
	// onValue and onText take what the user typed: for value index of the
	// shown element in the shown mode, or as the text of a text object
	onValue func(index int, text string, mode model.Mode)
	onText  func(text string)

	views    []model.ValueView
	view     *model.ValueView // the source that is shown, nil without values
	shown    model.Mode       // the mode the user chose; it is kept between elements
	position []int            // along the third and further dimensions
	grid     model.Grid
}

func newValuePanel() *valuePanel {
	p := &valuePanel{}
	p.summary = widget.NewLabel("")
	p.summary.Truncation = fyne.TextTruncateEllipsis
	p.summary.TextStyle.Bold = true
	p.message = widget.NewLabel("")
	p.message.Wrapping = fyne.TextWrapWord
	p.message.Selectable = true
	p.text = container.NewVScroll(p.message)

	p.source = widget.NewSelect(nil, func(string) { p.sourceChanged() })
	p.mode = widget.NewSelect(modeTexts, nil)
	p.mode.PlaceHolder = longest(modeTexts)
	p.mode.SetSelected(textModePhysical)
	p.mode.OnChanged = func(string) { p.modeChanged() }
	p.planes = container.NewHBox()
	p.legend = widget.NewLabel("")
	p.legend.Truncation = fyne.TextTruncateEllipsis

	p.table = widget.NewTableWithHeaders(
		func() (int, int) { return p.grid.Rows, p.grid.Cols },
		newCell,
		func(id widget.TableCellID, o fyne.CanvasObject) {
			text := ""
			if id.Row >= 0 && id.Row < p.grid.Rows && id.Col >= 0 && id.Col < p.grid.Cols {
				text = p.grid.Cell(id.Row, id.Col)
			}
			setCell(o, text, p.oldText(id), id.Col == p.grid.TextCol)
		})
	p.table.CreateHeader = newCell
	p.table.UpdateHeader = func(id widget.TableCellID, o fyne.CanvasObject) {
		setCell(o, p.headerText(id), p.oldText(id), id.Row < 0 && id.Col == p.grid.TextCol)
	}

	p.table.OnSelected = func(id widget.TableCellID) {
		p.selected = &id
		p.syncEditor()
	}

	p.hint = widget.NewLabel("")
	p.hint.Truncation = fyne.TextTruncateEllipsis
	p.hint.Importance = widget.LowImportance
	p.cell = widget.NewLabel("")
	p.cell.TextStyle.Bold = true
	p.input = widget.NewEntry()
	p.input.OnSubmitted = func(string) { p.submit() }
	p.inputRow = container.NewBorder(nil, nil, p.cell, widget.NewButton(textApply, p.submit), p.input)
	p.editor = container.NewStack(p.hint, p.inputRow)
	p.editor.Hide()

	p.chart = newChartView()
	p.chartButton = widget.NewButton(textChart, p.toggleChart)
	// the choices scroll sideways when the panel is narrower than they are
	p.choices = container.NewHBox(p.chartButton, p.source, p.mode, p.planes)
	p.header = container.NewVBox(p.summary, container.NewHScroll(p.choices), p.legend, p.editor)
	p.body = container.New(&valuesLayout{p: p}, p.table, p.text, p.chart)
	p.content = container.NewBorder(p.header, nil, nil, nil, p.body)
	p.set(nil)
	return p
}

// Sizes of the chart in the panel.
const (
	chartBeside = 640 // width of the panel from which table and chart stand side by side
	chartHeight = 260 // height a chart asks for
)

// valuesLayout places what shows the values: the text of a text object,
// or the table, with the chart beside it in a wide panel and in its place
// in a narrow one.
type valuesLayout struct {
	p     *valuePanel
	shown [2]bool // chart and table, as they were placed last
}

func (l *valuesLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return l.p.table.MinSize().Max(l.p.text.MinSize())
}

func (l *valuesLayout) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	p := l.p
	hasGrid := p.view != nil && p.view.HasGrid()
	chart := hasGrid && p.hasChart && p.chartOn(size.Width)
	beside := chart && size.Width >= chartBeside
	setVisible(p.text, !hasGrid)
	setVisible(p.table, hasGrid && (!chart || beside))
	setVisible(p.chart, chart)
	importance := widget.MediumImportance
	if chart {
		importance = widget.HighImportance
	}
	if p.chartButton.Importance != importance {
		p.chartButton.Importance = importance
		p.chartButton.Refresh()
	}
	p.text.Move(fyne.NewPos(0, 0))
	p.text.Resize(size)
	table := size
	if beside {
		// the table gets what its columns need, the chart at least 45 %
		table.Width = fyne.Min(p.tableWidth, size.Width*0.55)
		p.chart.Move(fyne.NewPos(table.Width+theme.Padding(), 0))
		p.chart.Resize(fyne.NewSize(size.Width-table.Width-theme.Padding(), size.Height))
	} else {
		p.chart.Move(fyne.NewPos(0, 0))
		p.chart.Resize(size)
	}
	p.table.Move(fyne.NewPos(0, 0))
	p.table.Resize(table)
	// a chart that comes or goes changes the height the panel asks for
	if shown := [2]bool{chart, p.table.Visible()}; shown != l.shown {
		l.shown = shown
		if p.onResize != nil {
			p.onResize()
		}
	}
}

// chartOn reports whether a panel of the given width shows the chart of
// values that have one.
func (p *valuePanel) chartOn(width float32) bool {
	if p.chartChoice != nil {
		return *p.chartChoice
	}
	return width >= chartBeside
}

// toggleChart shows or hides the chart. The choice holds from then on.
func (p *valuePanel) toggleChart() {
	on := !(p.hasChart && p.chart.Visible())
	p.chartChoice = &on
	p.body.Refresh()
}

// loadChart draws the shown values, if they can be drawn.
func (p *valuePanel) loadChart() {
	p.hasChart = false
	if p.view != nil && p.view.HasGrid() {
		var chart model.Chart
		if chart, p.hasChart = p.view.Chart(p.position); p.hasChart {
			p.chart.set(chart)
		}
	}
	if p.hasChart != p.chartButton.Visible() {
		setVisible(p.chartButton, p.hasChart)
		p.choices.Refresh()
	}
	p.body.Refresh() // the layout shows and hides table, text and chart
}

// A cell of the table is its value, and in a table of changes also what
// it held before: the old value struck through in the colour of an error,
// the new one behind it in the colour that stands out.

// newCell builds a cell: the value and, hidden until needed, the old one.
func newCell() fyne.CanvasObject {
	value := widget.NewLabel("")
	value.TextStyle.Monospace = true
	old := widget.NewLabel("")
	old.TextStyle = fyne.TextStyle{Monospace: true, Strikethrough: true}
	old.Importance = widget.DangerImportance
	old.Hide()
	return container.New(cellLayout{}, value, old)
}

// setCell fills a cell. With an old value the cell shows a change.
func setCell(o fyne.CanvasObject, text, old string, leading bool) {
	c := o.(*fyne.Container)
	value, before := c.Objects[0].(*widget.Label), c.Objects[1].(*widget.Label)
	value.Alignment = fyne.TextAlignTrailing
	if leading {
		value.Alignment = fyne.TextAlignLeading
	}
	value.Importance = widget.MediumImportance
	if old != "" {
		value.Importance = widget.HighImportance
	}
	value.SetText(text)
	before.SetText(old)
	setVisible(before, old != "")
	c.Layout.Layout(c.Objects, c.Size()) // the texts have new widths
}

// cellWidth is the width a text needs in a cell.
func cellWidth(text string) float32 {
	return fyne.MeasureText(text, theme.TextSize(), fyne.TextStyle{Monospace: true}).Width + 2*theme.InnerPadding()
}

// cellLayout gives the value the whole cell. An old value stands directly
// in front of the value, which is written from the right.
type cellLayout struct{}

func (cellLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	value, old := objects[0].(*widget.Label), objects[1].(*widget.Label)
	value.Move(fyne.NewPos(0, 0))
	value.Resize(size)
	if !old.Visible() {
		return
	}
	width := cellWidth(old.Text)
	x := size.Width - cellWidth(value.Text) - width
	if value.Alignment == fyne.TextAlignLeading || x < 0 {
		// from the left: the old value first, the value after it
		x = 0
		value.Move(fyne.NewPos(width, 0))
		value.Resize(fyne.NewSize(fyne.Max(size.Width-width, 0), size.Height))
	}
	old.Move(fyne.NewPos(x, 0))
	old.Resize(fyne.NewSize(width, size.Height))
}

func (cellLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return objects[0].MinSize()
}

// oldText returns what a cell or a header cell held before, in a table of
// changes.
func (p *valuePanel) oldText(id widget.TableCellID) string {
	if p.grid.Old == nil || id.Row >= p.grid.Rows || id.Col >= p.grid.Cols {
		return ""
	}
	return p.grid.Old(id.Row, id.Col)
}

// longest returns the longest of the texts. A select is as wide as its
// placeholder, so the longest option is set as placeholder.
func longest(texts []string) string {
	out := ""
	for _, t := range texts {
		if len(t) > len(out) {
			out = t
		}
	}
	return out
}

// setEditing shows or hides the line for a new value.
func (p *valuePanel) setEditing(on bool) {
	p.editing = on
	p.syncEditor()
}

// syncEditor fills the line for a new value with the value it would
// change, or says what the user has to do first.
func (p *valuePanel) syncEditor() {
	v := p.view
	show := p.editing && v != nil && v.Edit != model.NoEdit
	if show != p.editor.Visible() {
		setVisible(p.editor, show)
		p.header.Refresh()
	}
	if !show {
		return
	}
	hint := ""
	switch {
	case v.Edit == model.EditText:
		p.cell.SetText(textEditText)
		p.input.SetText(v.Text)
	case p.currentMode() != model.Physical && p.currentMode() != model.Decimal:
		hint = textEditMode
	case p.selected == nil || p.grid.Index == nil || p.selected.Row >= p.grid.Rows || p.selected.Col >= p.grid.Cols:
		hint = textEditSelect
	default:
		p.cell.SetText(p.cellName(*p.selected))
		p.input.SetText(p.grid.Cell(p.selected.Row, p.selected.Col))
	}
	p.hint.SetText(hint)
	setVisible(p.hint, hint != "")
	setVisible(p.inputRow, hint == "")
	p.editor.Refresh()
}

// cellName says which value a cell holds, by the axis points above and
// beside it.
func (p *valuePanel) cellName(id widget.TableCellID) string {
	var parts []string
	if p.grid.Cols > 1 {
		parts = append(parts, "X "+p.grid.ColHeader(id.Col))
	}
	if p.grid.Rows > 1 {
		parts = append(parts, "Y "+p.grid.RowHeader(id.Row))
	}
	if len(parts) == 0 {
		return textEditValue
	}
	return strings.Join(parts, ", ")
}

// submit passes on what the user typed.
func (p *valuePanel) submit() {
	switch v := p.view; {
	case !p.editing || v == nil || !p.inputRow.Visible():
	case v.Edit == model.EditText:
		p.onText(p.input.Text)
	case v.Edit == model.EditCells && p.selected != nil && p.grid.Index != nil:
		// The table shows a value with the decimal places of its format.
		// Confirming what is shown must not store that rounded number.
		if strings.TrimSpace(p.input.Text) != p.grid.Cell(p.selected.Row, p.selected.Col) {
			p.onValue(p.grid.Index(p.selected.Row, p.selected.Col), p.input.Text, p.currentMode())
		}
	}
}

// reload shows the values of the same element again after they changed.
// Source, mode, plane, the place in the table and the chosen cell stay.
func (p *valuePanel) reload(views []model.ValueView) {
	at := -1
	for i := range p.views {
		if &p.views[i] == p.view {
			at = i
		}
	}
	if at < 0 || at >= len(views) || views[at].HasGrid() != p.view.HasGrid() || len(views[at].Dims) != len(p.view.Dims) {
		p.set(views)
		return
	}
	p.views, p.view = views, &views[at]
	p.summary.SetText(p.view.Summary)
	if p.view.HasGrid() {
		p.grid = p.view.Grid(p.currentMode(), p.position)
		p.fitColumns()
		p.table.Refresh()
		p.loadChart()
	} else {
		p.message.SetText(viewText(p.view))
	}
	p.syncEditor()
}

// viewText is what a view without table shows.
func viewText(v *model.ValueView) string {
	if v.Message != "" {
		return v.Message
	}
	return v.Text
}

func (p *valuePanel) headerText(id widget.TableCellID) string {
	switch {
	case id.Row < 0 && id.Col >= 0 && id.Col < p.grid.Cols:
		return p.grid.ColHeader(id.Col)
	case id.Col < 0 && id.Row >= 0 && id.Row < p.grid.Rows:
		return p.grid.RowHeader(id.Row)
	}
	return ""
}

// set shows the values of an element as its sources hold them.
func (p *valuePanel) set(views []model.ValueView) {
	p.views = views
	names := make([]string, len(views))
	for i := range views {
		names[i] = views[i].Source
	}
	p.view = nil
	p.source.Options = names
	p.source.PlaceHolder = longest(names)
	p.source.Selected = ""
	if len(names) > 0 {
		p.source.Selected = names[0]
	}
	if len(names) > 1 {
		p.source.Enable()
	} else {
		p.source.Disable()
	}
	p.source.Refresh()
	if len(views) == 0 {
		p.summary.SetText("")
		p.selected = nil
		p.showMessage(textNoValues)
		p.mode.Disable()
		p.planes.Objects = nil
		p.planes.Refresh()
		return
	}
	p.showView(&views[0])
}

func (p *valuePanel) sourceChanged() {
	for i := range p.views {
		if p.views[i].Source == p.source.Selected && p.view != &p.views[i] {
			p.showView(&p.views[i])
		}
	}
}

func (p *valuePanel) modeChanged() {
	for i, text := range modeTexts {
		if text == p.mode.Selected {
			p.shown = model.Mode(i)
		}
	}
	if p.view != nil {
		p.buildPlanes()
		p.showGrid()
	}
}

// showView shows one source of the values.
func (p *valuePanel) showView(v *model.ValueView) {
	p.view = v
	p.summary.SetText(v.Summary)
	if v.Internal {
		p.mode.Enable()
	} else {
		p.mode.Disable()
	}
	p.position = p.position[:0]
	for i := 2; i < len(v.Dims); i++ {
		p.position = append(p.position, 0)
	}
	p.buildPlanes()
	p.showGrid()
}

// currentMode returns the number format of the shown values: a source
// without internal values is always shown as it is.
func (p *valuePanel) currentMode() model.Mode {
	if p.view == nil || !p.view.Internal {
		return model.Physical
	}
	return p.shown
}

// buildPlanes offers the positions along the third and further dimensions.
func (p *valuePanel) buildPlanes() {
	p.planes.Objects = nil
	letters := []string{"Z", "Z4", "Z5"}
	for n := range p.position {
		n, dim := n, n+2
		options := make([]string, p.view.Dims[dim])
		for i := range options {
			options[i] = fmt.Sprintf(textPlanePosition, letters[n%len(letters)], p.view.PlaneLabel(dim, i, p.currentMode()))
		}
		sel := widget.NewSelect(options, nil)
		sel.PlaceHolder = longest(options)
		sel.SetSelectedIndex(p.position[n])
		sel.OnChanged = func(string) {
			if i := sel.SelectedIndex(); i >= 0 && i != p.position[n] {
				p.position[n] = i
				p.showGrid()
			}
		}
		p.planes.Add(sel)
	}
	p.planes.Refresh()
}

func (p *valuePanel) showMessage(text string) {
	p.grid = model.Grid{}
	p.setLegend("")
	p.message.SetText(text)
	p.loadChart()
	p.syncEditor()
}

// showGrid shows the table of the current source, mode and plane, or the
// text of the source when it has no table.
func (p *valuePanel) showGrid() {
	v := p.view
	p.selected = nil
	p.table.UnselectAll()
	if !v.HasGrid() {
		p.showMessage(viewText(v))
		return
	}
	p.grid = v.Grid(p.currentMode(), p.position)
	p.setLegend(p.grid.Legend)
	p.fitColumns()
	p.loadChart()
	p.table.ScrollToTop()
	p.table.ScrollToLeading()
	p.table.Refresh()
	p.syncEditor()
}

// setLegend shows what the headers of the table hold, in a line of its own
// that is only there when there is something to say.
func (p *valuePanel) setLegend(text string) {
	p.legend.SetText(text)
	setVisible(p.legend, text != "")
	p.header.Refresh()
}

// neededHeight returns the height that shows all values, as far as that is
// known without laying them out.
func (p *valuePanel) neededHeight() float32 {
	line := widget.NewLabel("").MinSize().Height + theme.Padding()
	rows := 4 // of a text
	if p.view != nil && p.view.HasGrid() {
		rows = p.grid.Rows + 2 // with the header row and the scroll bar
	}
	need := float32(rows) * line
	switch {
	case !p.hasChart || !p.chart.Visible():
	case p.table.Visible():
		need = fyne.Max(need, chartHeight)
	default:
		need = chartHeight
	}
	return p.header.MinSize().Height + need
}

// fitColumns makes every column as wide as its content. Only the first
// rows and columns are measured, so that large tables stay fast.
func (p *valuePanel) fitColumns() {
	const sampleRows, sampleCols = 40, 64
	g := p.grid
	// a changed cell holds two texts
	width := func(row, col int, text string) float32 {
		w := cellWidth(text) + theme.Padding()
		if g.Old != nil {
			if old := g.Old(row, col); old != "" {
				w += cellWidth(old)
			}
		}
		return w
	}
	rows := g.Rows
	if rows > sampleRows {
		rows = sampleRows
	}
	var head float32
	for r := 0; r < rows; r++ {
		if w := width(r, -1, g.RowHeader(r)); w > head {
			head = w
		}
	}
	p.table.SetColumnWidth(-1, head)
	p.tableWidth = head + float32(g.Cols+2)*theme.Padding() + theme.ScrollBarSize()
	var widest float32
	for c := 0; c < g.Cols; c++ {
		if c >= sampleCols {
			p.table.SetColumnWidth(c, widest)
			p.tableWidth += widest
			continue
		}
		w := width(-1, c, g.ColHeader(c))
		for r := 0; r < rows; r++ {
			if cw := width(r, c, g.Cell(r, c)); cw > w {
				w = cw
			}
		}
		if w > widest {
			widest = w
		}
		p.table.SetColumnWidth(c, w)
		p.tableWidth += w
	}
}
