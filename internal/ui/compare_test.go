package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// The comparison is reached through the menu. It lists the objects that
// two sources hold and shows how they differ.
func TestCompare(t *testing.T) {
	b, w := newBrowser(t)
	if !menuItem(t, b, textCompare).Disabled {
		t.Error("a comparison is offered without data sets")
	}
	loadInto(t, b, model.Files{A2L: demo.A2L})
	loadInto(t, b, model.Files{A2L: demo.A2L, Data: demo.Data})
	if !menuItem(t, b, textCompare).Disabled {
		t.Error("a comparison is offered with one source of values")
	}
	second := loadInto(t, b, model.Files{A2L: demo.A2L, Data: demo.Data})
	if item := menuItem(t, b, textCompare); item.Disabled || item.Checked {
		t.Fatal("no comparison is offered with two data files")
	}
	// the second data file gets another value
	m := characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS")
	if err := second.SetValue(m, 6, "105", model.Physical); err != nil { // 6 before
		t.Fatal(err)
	}
	b.dataChanged("")

	chooseInMenu(t, b, textCompare)
	if !b.comparing || !menuItem(t, b, textCompare).Checked || !b.compareBar.Visible() || b.kindRow.Visible() || !b.withMessages.Disabled() {
		t.Fatal("the comparison did not start")
	}
	// the map, the three maps calculated from it and the one at its address
	if b.count.Text != "111 of 111 objects that two sources hold" || b.different.Text != "Only different (5)" || on(b.different) {
		t.Errorf("list of the comparison: %q, %q", b.count.Text, b.different.Text)
	}
	if name, state := listRow(b, 0); name != "ASAM.C.ARRAY.SWORD.MATRIX_DIM_3_4.COLUMN_DIR" || state != "equal" {
		t.Errorf("first row: %q %q", name, state)
	}
	if b.detail.Kind != model.KindOverview {
		t.Errorf("the overview was replaced by %v", b.detail.Ref)
	}
	capture(t, w, "compare_list")
	test.Tap(b.different)
	if !on(b.different) || b.count.Text != "5 of 111 objects that two sources hold" {
		t.Errorf("only the different ones: %q", b.count.Text)
	}
	b.search.SetText("dependent")
	if name, state := listRow(b, 0); b.listLength() != 3 || name != "ASAM.C.DEPENDENT.MAP_1" || state != "different" {
		t.Fatalf("search in the comparison: %d rows, %q %q", b.listLength(), name, state)
	}
	b.search.SetText("")
	if name, _ := listRow(b, 3); name != m.Name {
		t.Fatalf("fourth of the different ones: %q", name)
	}

	// choosing an object shows the difference first, then every source
	b.list.Select(3)
	p := b.values
	if b.detail.Ref != (model.Ref{Kind: model.KindComparison, Name: m.Name}) || mutedText(b.kind) != "COMPARISON" || b.title.Text != m.Name || b.origin.Visible() {
		t.Fatalf("shown: %v, %q", b.detail.Ref, b.title.Text)
	}
	const delta, first, changed = "Changes from [2] to [3]", "[2] ASAP2_Demo_V171", "[3] ASAP2_Demo_V171"
	if strings.Join(p.source.Options, "|") != delta+"|"+first+"|"+changed || p.source.Selected != delta || !p.mode.Disabled() {
		t.Errorf("sources %q, selected %q", p.source.Options, p.source.Selected)
	}
	if p.summary.Text != "1 of 20 values differ, largest difference 99" || p.legend.Text != "X across, Y down. Struck through: [2], after it: [3]" {
		t.Errorf("changes: %q, %q", p.summary.Text, p.legend.Text)
	}
	// the cell that changed: the old value struck through, the new one
	// standing out behind it; all others as they are
	cell := func(row, col int) (value, old *widget.Label) {
		c := p.table.CreateCell().(*fyne.Container)
		c.Resize(fyne.NewSize(80, 30))
		p.table.UpdateCell(widget.TableCellID{Row: row, Col: col}, c)
		return c.Objects[0].(*widget.Label), c.Objects[1].(*widget.Label)
	}
	value, old := cell(1, 2)
	if value.Text != "105" || value.Importance != widget.HighImportance || !old.Visible() || old.Text != "6" || !old.TextStyle.Strikethrough || old.Importance != widget.DangerImportance {
		t.Errorf("changed cell: %q after %q (shown %v)", value.Text, old.Text, old.Visible())
	}
	if old.Position().X+old.Size().Width > value.Position().X+value.Size().Width-cellWidth("105")+1 || old.Position().X < 0 {
		t.Errorf("the old value at %v, %v wide, in a cell of 80", old.Position().X, old.Size().Width)
	}
	if value, old := cell(0, 0); value.Text != "0" || value.Importance != widget.MediumImportance || old.Visible() {
		t.Errorf("unchanged cell: %q, old value shown %v", value.Text, old.Visible())
	}
	if r := b.detail.Rows[rowNamed(t, b, changed)+2]; r.Name != changed || r.Value != "1 of 20 values differ, largest difference 99" {
		t.Errorf("last row: %+v", r)
	}
	capture(t, w, "compare_difference")
	p.source.SetSelected(changed)
	if p.grid.Cell(1, 2) != "105" || p.mode.Disabled() {
		t.Errorf("the changed source: %q", p.grid.Cell(1, 2))
	}
	p.source.SetSelected(first)
	if p.grid.Cell(1, 2) != "6" {
		t.Errorf("the first source: %q", p.grid.Cell(1, 2))
	}
	// nothing can be changed from here, also in the edit mode
	test.Tap(b.edit)
	p.table.Select(widget.TableCellID{Row: 1, Col: 2})
	if !b.editing || p.editor.Visible() {
		t.Error("a comparison offers to change a value")
	}
	test.Tap(b.edit)

	// the comparison is a step of the history
	test.Tap(b.back)
	if b.detail.Kind != model.KindOverview || !b.comparing {
		t.Errorf("back: %v", b.detail.Ref)
	}
	test.Tap(b.forward)
	if b.detail.Kind != model.KindComparison || p.source.Selected != delta {
		t.Errorf("forward: %v", b.detail.Ref)
	}

	// it follows the values: without the change nothing differs
	second.Undo()
	b.dataChanged("")
	if b.different.Text != "Only different (0)" || b.listLength() != 0 || p.summary.Text != "All 20 values are equal" {
		t.Errorf("after undo: %q, %d rows, %q", b.different.Text, b.listLength(), p.summary.Text)
	}
	test.Tap(b.different)
	// and the data sets: without the third one there is one source left
	test.Tap(b.setChips[2])
	if b.listLength() != 0 || b.count.Text != "0 of 0 objects that two sources hold" {
		t.Errorf("one source: %q", b.count.Text)
	}
	test.Tap(b.setChips[2])
	if b.listLength() != 111 {
		t.Errorf("two sources again: %d rows", b.listLength())
	}

	// the end gives the list back to the elements; what is shown stays
	test.Tap(b.endCompare)
	if b.comparing || b.compareBar.Visible() || !b.kindRow.Visible() || b.withMessages.Disabled() || len(b.hits) == 0 || b.detail.Kind != model.KindComparison {
		t.Errorf("after the end: %d listed, shown %v", len(b.hits), b.detail.Ref)
	}
	// started from an object, the comparison shows that object
	b.navigate(second, m)
	chooseInMenu(t, b, textCompare)
	if b.detail.Ref != (model.Ref{Kind: model.KindComparison, Name: m.Name}) {
		t.Errorf("started from the map: %v", b.detail.Ref)
	}
	// on a phone it leads to the list, and from there to the difference
	chooseInMenu(t, b, textCompare)
	w.Resize(fyne.NewSize(390, 844))
	b.navigate(second, second.Entries()[0].Ref)
	chooseInMenu(t, b, textCompare)
	capture(t, w, "phone_compare_list")
	if !b.onList || !b.compareBar.Visible() {
		t.Error("phone: the comparison does not show its list")
	}
	b.list.Select(0)
	capture(t, w, "phone_compare_difference")
	if b.onList || b.detail.Kind != model.KindComparison {
		t.Errorf("phone: shown %v", b.detail.Ref)
	}
	// home ends the comparison
	test.Tap(b.home)
	if b.comparing || b.detail.Kind != model.KindOverview {
		t.Errorf("home: %v", b.detail.Ref)
	}
	// a comparison whose data sets are gone says so instead of showing nothing
	w.Resize(fyne.NewSize(1280, 800))
	chooseInMenu(t, b, textCompare)
	b.list.Select(0)
	test.Tap(b.endCompare)
	b.navigate(second, m)
	test.Tap(b.setChips[1])
	test.Tap(b.back)
	if b.detail.Kind != model.KindComparison || b.description.Text != textNotComparable || len(b.detail.Rows) != 0 {
		t.Errorf("a comparison without its sources: %q", b.description.Text)
	}
	// with one source left the menu says that nothing can be compared
	chooseInMenu(t, b, textCompare)
	if b.comparing || w.Canvas().Overlays().Top() == nil {
		t.Error("a comparison started with one source")
	}
	w.Canvas().Overlays().Top().Hide()

	// closing a data set ends the comparison
	test.Tap(b.setChips[1])
	chooseInMenu(t, b, textCompare)
	b.list.Select(0)
	chooseInMenu(t, b, textClose)
	if b.comparing || b.detail.Kind == model.KindComparison || !menuItem(t, b, textCompare).Disabled {
		t.Errorf("after closing a data set: comparing %v, shown %v", b.comparing, b.detail.Ref)
	}
}

// A data set with a data file and a CDF file has two sources of its own.
func TestCompareWithinDataset(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	b.navigate(d, characteristic("ASAM.C.SCALAR.FLOAT32_IEEE.IDENTICAL"))
	chooseInMenu(t, b, textCompare)
	if !b.comparing || b.count.Text != "86 of 86 objects that two sources hold" || b.setRow.Visible() {
		t.Fatalf("comparison within a data set: %q", b.count.Text)
	}
	p := b.values
	if b.detail.Kind != model.KindComparison || p.source.Selected != "Changes from data file to CDF file" || !strings.HasPrefix(p.summary.Text, "Different, largest difference") {
		t.Errorf("shown %v, %q, %q", b.detail.Ref, p.source.Selected, p.summary.Text)
	}
	capture(t, w, "compare_data_and_cdf")
	// two texts
	b.search.SetText("ASAM.C.ASCII.UBYTE.NUMBER_42")
	b.list.Select(0)
	if !p.table.Visible() || p.grid.Cell(0, 0) != "ASAM Test" || p.grid.Old(0, 0) != "" {
		t.Errorf("texts: %q", p.grid.Cell(0, 0))
	}
}
