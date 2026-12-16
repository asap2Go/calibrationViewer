package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// The tests use the demo files of the calibrationReader checkout next to
// this repository (see README).
const demoDir = "../../../calibrationReader/testing/"

var demo = model.Files{
	A2L:  demoDir + "ASAP2_Demo_V171.a2l",
	Data: demoDir + "ASAP2_Demo_V171.hex",
	CDF:  demoDir + "ASAP2_Demo_V171.cdfx",
}

func characteristic(name string) model.Ref { return model.Ref{Kind: "CHARACTERISTIC", Name: name} }

// newBrowser builds the main view in a window of the test driver, with the
// theme of the desktop.
func newBrowser(t *testing.T) (*Browser, fyne.Window) {
	t.Helper()
	return newBrowserWithTheme(t, Theme())
}

func newBrowserWithTheme(t *testing.T, th fyne.Theme) (*Browser, fyne.Window) {
	t.Helper()
	test.NewTempApp(t).Settings().SetTheme(th)
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	b := NewBrowser(w)
	// no goroutines in tests: what would run in the background runs at once
	b.background = func(work, done func()) {
		work()
		done()
	}
	w.SetContent(b.Content())
	w.Resize(fyne.NewSize(1280, 800))
	return b, w
}

// loadInto reads a data set and shows it, as Open does in the background.
func loadInto(t *testing.T, b *Browser, files model.Files) *model.Dataset {
	t.Helper()
	if _, err := os.Stat(demo.A2L); err != nil {
		t.Skip("the demo files of calibrationReader are not next to this repository")
	}
	d, err := model.Load(files)
	b.loading++
	b.loaded(d, err)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// capture writes the window as PNG into the folder named by SCREENSHOT_DIR,
// to look at the user interface without a display.
func capture(t *testing.T, w fyne.Window, name string) {
	t.Helper()
	dir := os.Getenv("SCREENSHOT_DIR")
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, w.Canvas().Capture()); err != nil {
		t.Fatal(err)
	}
}

// menuItem returns the entry of the menu with the given text.
func menuItem(t *testing.T, b *Browser, text string) *fyne.MenuItem {
	t.Helper()
	for _, item := range b.mainMenu().Items {
		if item.Label == text {
			return item
		}
	}
	t.Fatalf("the menu has no entry %q", text)
	return nil
}

// chooseInMenu does what choosing an entry of the menu does.
func chooseInMenu(t *testing.T, b *Browser, text string) {
	t.Helper()
	item := menuItem(t, b, text)
	if item.Disabled {
		t.Fatalf("the menu entry %q is disabled", text)
	}
	item.Action()
}

// listRow fills a row of the list of elements as the list does and
// returns its name and what stands on its right.
func listRow(b *Browser, id int) (name, kind string) {
	row := b.list.CreateItem().(*fyne.Container)
	row.Resize(fyne.NewSize(400, 30))
	b.list.UpdateItem(id, row)
	return row.Objects[0].(*widget.Label).Text, mutedText(row.Objects[2].(*widget.RichText))
}

// on reports whether a switch of a filter is on.
func on(c *chip) bool { return c.On }

// rowNamed returns the index of the property row with the given name.
func rowNamed(t *testing.T, b *Browser, name string) int {
	t.Helper()
	for i, r := range b.detail.Rows {
		if r.Name == name {
			return i
		}
	}
	t.Fatalf("%v has no row %q", b.detail.Ref, name)
	return -1
}

// renderRow fills a row of the property list as the list does.
func renderRow(b *Browser, id int) (name, value *widget.Label, link *widget.Hyperlink) {
	c := b.rows.CreateItem().(*fyne.Container)
	b.rows.UpdateItem(id, c)
	return c.Objects[0].(*widget.Label), c.Objects[1].(*widget.Label), c.Objects[2].(*widget.Hyperlink)
}

func TestEmptyWindow(t *testing.T) {
	b, w := newBrowser(t)
	capture(t, w, "empty")
	if !b.welcome.Visible() || b.browser.Visible() {
		t.Error("the empty window does not show the welcome text")
	}
	for name, button := range map[string]*widget.Button{"home": b.home, "back": b.back, "forward": b.forward} {
		if !button.Disabled() {
			t.Errorf("%s is enabled without a data set", name)
		}
	}
	if !menuItem(t, b, textClose).Disabled || menuItem(t, b, textOpen).Disabled || !b.open.Visible() {
		t.Error("without a data set: one can be closed, or none can be opened")
	}
	// files that are no data set are refused with a message
	b.OpenPaths([]string{"notes.txt"})
	if w.Canvas().Overlays().Top() == nil {
		t.Error("no message for a file of an unknown kind")
	}
}

func TestOverviewAndList(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	capture(t, w, "overview")
	if b.welcome.Visible() || !b.browser.Visible() || menuItem(t, b, textClose).Disabled {
		t.Error("the data set is not shown")
	}
	if mutedText(b.kind) != "OVERVIEW" || b.title.Text != "ASAP2_Demo_V171" || b.setRow.Visible() || b.origin.Visible() {
		t.Errorf("title %q, or a single data set is offered as a choice", b.title.Text)
	}
	if w.Canvas().Overlays().Top() != nil {
		t.Error("a message is shown although nothing concerns the data set as a whole")
	}
	if all := b.kindChips[""]; b.count.Text != "341 of 341 elements" || all.Text != "All (341)" || !on(all) {
		t.Errorf("count %q, switch for all kinds %q", b.count.Text, all.Text)
	}
	// an element without values has the whole detail view for its properties
	if len(b.detailArea.Objects) != 1 || b.detailArea.Objects[0] != b.properties {
		t.Error("the overview shows a value panel")
	}

	// search and kind narrow the list
	b.search.SetText("cuboid COM_AXIS")
	if b.count.Text != "2 of 341 elements" {
		t.Errorf("after searching: %q", b.count.Text)
	}
	test.Tap(b.kindChips["CHARACTERISTIC"])
	if len(b.hits) != 1 || b.count.Text != "1 of 341 elements" {
		t.Fatalf("after choosing the kind: %q", b.count.Text)
	}
	row := b.list.CreateItem().(*fyne.Container)
	b.list.UpdateItem(0, row)
	if name, kind := row.Objects[0].(*widget.Label).Text, mutedText(row.Objects[2].(*widget.RichText)); name != "ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS" || kind != "Characteristic" {
		t.Errorf("list row: %q %q", name, kind)
	}
	// selecting it shows it
	b.list.Select(0)
	if b.detail.Ref != characteristic("ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS") || mutedText(b.kind) != "CHARACTERISTIC" || b.title.Text != "ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS" {
		t.Errorf("shown: %v, %q", b.detail.Ref, b.title.Text)
	}
	if b.description.Text != "CUBOID with COM_AXIS, FIX _AXIS, STD_AXIS" {
		t.Errorf("description %q", b.description.Text)
	}
	if len(b.detailArea.Objects) != 1 || b.detailArea.Objects[0] != b.split {
		t.Error("a characteristic is shown without value panel")
	}
	_ = d
}

func TestLinksAndHistory(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	start := characteristic("ASAM.C.MAP.COM_AXIS.FIX_AXIS")
	b.navigate(d, start)

	// a plain row
	name, value, link := renderRow(b, rowNamed(t, b, "Address"))
	if name.Text != "Address" || value.Text != "0x810440" || !value.Visible() || link.Visible() {
		t.Errorf("plain row: %q %q", name.Text, value.Text)
	}
	// rows below a keyword are indented
	name, _, _ = renderRow(b, rowNamed(t, b, "AXIS_PTS_REF"))
	if name.Text != indent+"AXIS_PTS_REF" {
		t.Errorf("indented row: %q", name.Text)
	}
	// a row that names another element is a link to it
	_, value, link = renderRow(b, rowNamed(t, b, "Deposit"))
	if link.Text != "RL.FNC.SWORD.ROW_DIR" || !link.Visible() || value.Visible() {
		t.Fatalf("link row: %q", link.Text)
	}
	test.Tap(link)
	layout := model.Ref{Kind: "RECORD_LAYOUT", Name: "RL.FNC.SWORD.ROW_DIR"}
	if b.detail.Ref != layout {
		t.Fatalf("after following the link: %v", b.detail.Ref)
	}
	capture(t, w, "record_layout")
	// the record layout lists who uses it; those rows lead back
	heading := -1
	for i, r := range b.detail.Rows {
		if r.Heading && strings.HasPrefix(r.Name, "Referenced by ") {
			heading = i
		}
	}
	if heading < 0 {
		t.Fatal("the record layout does not list its users")
	}
	name, value, link = renderRow(b, heading)
	if !name.TextStyle.Bold || value.Visible() || link.Visible() {
		t.Error("the heading is shown like a property")
	}

	// selecting a row shows its whole content
	b.rows.Select(rowNamed(t, b, "FNC_VALUES"))
	if !strings.HasPrefix(b.full.Text, "FNC_VALUES") || !b.fullBox.Visible() {
		t.Errorf("full text: %q", b.full.Text)
	}
	capture(t, w, "row_selected")

	// history
	if b.back.Disabled() || !b.forward.Disabled() {
		t.Error("history buttons after following a link")
	}
	test.Tap(b.back)
	if b.detail.Ref != start || b.forward.Disabled() {
		t.Errorf("after going back: %v", b.detail.Ref)
	}
	test.Tap(b.back) // to the overview
	if b.detail.Kind != model.KindOverview || !b.back.Disabled() {
		t.Errorf("at the start of the history: %v", b.detail.Ref)
	}
	test.Tap(b.forward)
	test.Tap(b.forward)
	if b.detail.Ref != layout || !b.forward.Disabled() {
		t.Errorf("after going forward: %v", b.detail.Ref)
	}
	// going somewhere else from the middle drops what was ahead
	test.Tap(b.back)
	b.navigate(d, model.Ref{Kind: "COMPU_METHOD", Name: "CM.IDENTICAL"})
	if !b.forward.Disabled() || len(b.history) != 3 {
		t.Errorf("history after branching: %d places", len(b.history))
	}
	// an element that does not exist is not shown
	b.navigate(d, characteristic("missing"))
	if b.detail.Name != "CM.IDENTICAL" {
		t.Errorf("shown: %v", b.detail.Ref)
	}
}

func TestValues(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	p := b.values
	b.navigate(d, characteristic("ASAM.C.MAP.COM_AXIS.FIX_AXIS"))
	capture(t, w, "map")
	if !p.table.Visible() || p.text.Visible() || p.summary.Text != "MAP, 8 x 3, SWORD, unit hours, limits -32268 ... 32267" {
		t.Fatalf("map: %q", p.summary.Text)
	}
	if strings.Join(p.source.Options, "|") != "Data file|CDF file" || p.source.Selected != "Data file" || p.mode.Disabled() {
		t.Errorf("sources %v, selected %q", p.source.Options, p.source.Selected)
	}
	cell := func(row, col int) string {
		c := p.table.CreateCell()
		p.table.UpdateCell(widget.TableCellID{Row: row, Col: col}, c)
		return c.(*fyne.Container).Objects[0].(*widget.Label).Text
	}
	header := func(row, col int) string {
		c := p.table.CreateHeader()
		p.table.UpdateHeader(widget.TableCellID{Row: row, Col: col}, c)
		return c.(*fyne.Container).Objects[0].(*widget.Label).Text
	}
	if cell(1, 2) != "11" || header(-1, 7) != "15" || header(2, -1) != "3" || p.legend.Text != "X [hours] across, Y [hours] down" || !p.legend.Visible() {
		t.Errorf("physical: %q %q %q %q", cell(1, 2), header(-1, 7), header(2, -1), p.legend.Text)
	}
	// a single value has no headers to explain, and no line for it
	b.navigate(d, characteristic("ASAM.C.SCALAR.UBYTE.IDENTICAL"))
	if p.legend.Visible() || p.view.Summary != "VALUE, UBYTE, unit hours, limits 0 ... 256" {
		t.Errorf("a scalar: legend %q, summary %q", p.legend.Text, p.view.Summary)
	}
	b.step(-1)
	p.mode.SetSelected(textModeHex)
	capture(t, w, "map_hex")
	if cell(1, 2) != "0x000B" || header(-1, 7) != "0x0F" || header(2, -1) != "3" {
		t.Errorf("hex: %q %q %q", cell(1, 2), header(-1, 7), header(2, -1))
	}
	p.mode.SetSelected(textModeBinary)
	if cell(1, 2) != "00000000 00001011" {
		t.Errorf("binary: %q", cell(1, 2))
	}
	p.mode.SetSelected(textModeDecimal)
	if cell(1, 2) != "11" {
		t.Errorf("decimal: %q", cell(1, 2))
	}

	// the CDF file holds physical values only; the chosen mode is kept for
	// the data file
	p.mode.SetSelected(textModeHex)
	p.source.SetSelected("CDF file")
	if !p.mode.Disabled() || cell(1, 2) != "11" || p.summary.Text != "MAP, 8 x 3, unit hours" {
		t.Errorf("CDF file: %q, %q", cell(1, 2), p.summary.Text)
	}
	p.source.SetSelected("Data file")
	if p.mode.Disabled() || cell(1, 2) != "0x000B" {
		t.Errorf("back to the data file: %q", cell(1, 2))
	}

	// the mode stays when another element is shown; a cuboid offers its planes
	b.navigate(d, characteristic("ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS"))
	capture(t, w, "cuboid_hex")
	if len(p.planes.Objects) != 1 || cell(0, 0) != "0x0008" {
		t.Fatalf("cuboid: %d plane choices, %q", len(p.planes.Objects), cell(0, 0))
	}
	plane := p.planes.Objects[0].(*widget.Select)
	if strings.Join(plane.Options, "|") != "Z = 0x02|Z = 0x04|Z = 0x0F|Z = 0x1F" || plane.Selected != "Z = 0x02" {
		t.Errorf("planes: %v, selected %q", plane.Options, plane.Selected)
	}
	plane.SetSelected("Z = 0x04")
	if cell(0, 0) != "0x0020" {
		t.Errorf("second plane: %q", cell(0, 0))
	}
	p.mode.SetSelected(textModePhysical)
	plane = p.planes.Objects[0].(*widget.Select)
	if plane.Selected != "Z = 4" || cell(0, 0) != "32" {
		t.Errorf("second plane in physical values: %q %q", plane.Selected, cell(0, 0))
	}

	// a text is shown as text
	b.navigate(d, characteristic("ASAM.C.ASCII.UBYTE.NUMBER_42"))
	if p.table.Visible() || !p.text.Visible() || p.message.Text != "ASAM Test" || len(p.planes.Objects) != 0 {
		t.Errorf("text: %q", p.message.Text)
	}
	// a block of the data file is shown byte by byte
	b.navigate(d, model.Ref{Kind: model.KindMemory, Name: "0x00810000 - 0x0082FFFF"})
	capture(t, w, "memory")
	if !p.table.Visible() || !p.mode.Disabled() || header(1, -1) != "0x00810010" || header(-1, 16) != "Text" || cell(0, 0) != "14" {
		t.Errorf("memory block: %q %q %q", header(1, -1), header(-1, 16), cell(0, 0))
	}
}

// The value panel gets the height its values need, until the user moves
// the divider.
func TestSplitFollowsValues(t *testing.T) {
	b, _ := newBrowser(t)
	d := loadInto(t, b, demo)
	b.navigate(d, characteristic("ASAM.C.SCALAR.UBYTE.IDENTICAL"))
	scalar := b.split.Offset
	b.navigate(d, model.Ref{Kind: model.KindMemory, Name: "0x00810000 - 0x0082FFFF"})
	dump := b.split.Offset
	if !(scalar > dump) || dump != 0.3 {
		t.Errorf("share of the properties: %.2f for a scalar, %.2f for a memory block", scalar, dump)
	}
	b.split.SetOffset(0.6) // as dragging the divider does
	b.navigate(d, characteristic("ASAM.C.SCALAR.UBYTE.IDENTICAL"))
	if b.split.Offset != 0.6 {
		t.Errorf("the divider moved to %.2f after the user set it", b.split.Offset)
	}
}

// The values keep the height they need when the window gets another one,
// as it does when a phone is turned or the window is resized.
func TestSplitFollowsWindowHeight(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	b.navigate(d, characteristic("ASAM.C.CURVE.STD_AXIS"))
	w.Resize(fyne.NewSize(390, 560))
	low := b.split.Offset
	w.Resize(fyne.NewSize(390, 844))
	tall := b.split.Offset
	if !(tall > low) {
		t.Errorf("share of the properties: %.2f in a low window, %.2f in a tall one", low, tall)
	}
	b.split.SetOffset(0.4) // as dragging the divider does
	w.Resize(fyne.NewSize(390, 700))
	if b.split.Offset != 0.4 {
		t.Errorf("the divider moved to %.2f after the user set it", b.split.Offset)
	}
}

// The filters above the list work together: several kinds at once, and
// the search within them.
func TestKindFilter(t *testing.T) {
	b, w := newBrowser(t)
	loadInto(t, b, demo)
	// what a user looks for most comes first, written as words
	var texts []string
	for _, o := range b.kindBar.Objects[:6] {
		texts = append(texts, o.(*chip).Text)
	}
	want := []string{"All (341)", "Characteristic (107)", "Measurement (31)", "Axis points (3)", "System constant (3)", "CDF object (86)"}
	if !reflect.DeepEqual(texts, want) {
		t.Errorf("switches: %q", texts)
	}
	if len(b.kindBar.Objects) != 1+len(b.current.Kinds())-2 {
		t.Errorf("%d switches for %d kinds", len(b.kindBar.Objects), len(b.current.Kinds()))
	}
	for _, kind := range []string{model.KindOverview, model.KindMessages} {
		if b.kindChips[kind] != nil {
			t.Errorf("a switch for %s", kind)
		}
	}
	test.Tap(b.kindChips["MEASUREMENT"])
	if !on(b.kindChips["MEASUREMENT"]) || on(b.kindChips[""]) || b.count.Text != "31 of 341 elements" {
		t.Errorf("measurements: %q", b.count.Text)
	}
	test.Tap(b.kindChips["CHARACTERISTIC"])
	if !on(b.kindChips["MEASUREMENT"]) || !on(b.kindChips["CHARACTERISTIC"]) || b.count.Text != "138 of 341 elements" {
		t.Errorf("measurements and characteristics: %q", b.count.Text)
	}
	capture(t, w, "two_kinds")
	b.search.SetText("ubyte")
	if len(b.hits) == 0 || len(b.hits) >= 138 {
		t.Errorf("search within two kinds: %d", len(b.hits))
	}
	for _, h := range b.hits {
		if kind := h.Entry().Kind; kind != "MEASUREMENT" && kind != "CHARACTERISTIC" {
			t.Errorf("listed: %s %s", kind, h.Entry().Name)
		}
	}
	b.search.SetText("")
	test.Tap(b.kindChips["MEASUREMENT"]) // off again
	if on(b.kindChips["MEASUREMENT"]) || b.count.Text != "107 of 341 elements" {
		t.Errorf("characteristics: %q", b.count.Text)
	}
	test.Tap(b.kindChips[""])
	if !on(b.kindChips[""]) || on(b.kindChips["CHARACTERISTIC"]) || b.count.Text != "341 of 341 elements" {
		t.Errorf("all: %q", b.count.Text)
	}
	// the same on a phone: the switches are on the page with the list
	w.Resize(fyne.NewSize(390, 844))
	test.Tap(b.pages)
	test.Tap(b.kindChips["MEASUREMENT"])
	capture(t, w, "phone_kinds")
	if !b.kindRow.Visible() || b.count.Text != "31 of 341 elements" {
		t.Errorf("phone: %q", b.count.Text)
	}
}

func TestSeveralDatasets(t *testing.T) {
	b, w := newBrowser(t)
	full := loadInto(t, b, demo)
	shown := characteristic("ASAM.C.MAP.COM_AXIS.FIX_AXIS")
	b.navigate(full, shown)
	test.Tap(b.kindChips["CHARACTERISTIC"])

	// a second data set of the same name: the description alone
	a2lOnly := loadInto(t, b, model.Files{A2L: demo.A2L})
	if !b.setRow.Visible() || len(b.setChips) != 2 || b.setChips[0].Text != "[1] ASAP2_Demo_V171" || b.setChips[1].Text != "[2] ASAP2_Demo_V171" || !on(b.setChips[0]) || !on(b.setChips[1]) {
		t.Fatalf("switches for the data sets: %d", len(b.setChips))
	}
	// the element and the kind stay; the list has the characteristics of both
	if c := b.kindChips["CHARACTERISTIC"]; b.current != a2lOnly || b.detail.Ref != shown || !on(c) || c.Text != "Characteristic (214)" || b.count.Text != "214 of 593 elements" {
		t.Errorf("after loading the second data set: %v, %q, %q", b.detail.Ref, c.Text, b.count.Text)
	}
	if !b.origin.Visible() || b.origin.Text != "Data set [2] ASAP2_Demo_V171" {
		t.Errorf("the data set of the shown element: %q", b.origin.Text)
	}
	// the same element of both stands together, each with its data set
	first, _ := listRow(b, 0)
	second, kind := listRow(b, 1)
	if !strings.HasPrefix(first, "[1] ASAM.") || second != "[2]"+first[3:] || kind != "Characteristic" {
		t.Errorf("rows: %q, %q, %q", first, second, kind)
	}
	// without data file there are no values
	if b.detailArea.Objects[0] != b.properties {
		t.Error("values are shown without a data file")
	}
	capture(t, w, "second_dataset")

	// one of the data sets alone, together with the kind
	test.Tap(b.setChips[0])
	if on(b.setChips[0]) || !on(b.setChips[1]) || b.count.Text != "107 of 252 elements" || b.kindChips["CHARACTERISTIC"].Text != "Characteristic (107)" {
		t.Errorf("the second data set alone: %q", b.count.Text)
	}
	for _, h := range b.hits {
		if h.Dataset != a2lOnly {
			t.Fatal("an element of the data set that is switched off is listed")
		}
	}
	if b.kindChips[model.KindCDF] != nil {
		t.Error("a switch for a kind that only the other data set has")
	}
	test.Tap(b.setChips[1]) // one data set always stays
	if !on(b.setChips[1]) || len(b.hits) != 107 {
		t.Errorf("the last data set was switched off: %d listed", len(b.hits))
	}
	test.Tap(b.setChips[0])
	if !on(b.setChips[0]) || b.count.Text != "214 of 593 elements" {
		t.Errorf("both again: %q", b.count.Text)
	}

	// an entry of the other data set shows that data set
	b.list.Select(0)
	if b.current != full || b.detail.Kind != "CHARACTERISTIC" || b.origin.Text != "Data set [1] ASAP2_Demo_V171" || len(b.detailArea.Objects) != 1 || b.detailArea.Objects[0] != b.split {
		t.Errorf("an entry of the first data set: %v, %q", b.detail.Ref, b.origin.Text)
	}
	inFirst := b.detail.Ref

	// the data file alone has other kinds of element
	hexOnly := loadInto(t, b, model.Files{Data: demo.Data})
	if c := b.kindChips[model.KindMemory]; b.current != hexOnly || b.detail.Kind != model.KindOverview || c == nil || c.Text != "Memory block (6)" || len(b.setChips) != 3 {
		t.Errorf("data file alone: %v", b.detail.Ref)
	}
	// each data set starts with its overview
	test.Tap(b.kindChips[""])
	for i, d := range []*model.Dataset{full, a2lOnly, hexOnly} {
		if h := b.hits[2*i]; h.Dataset != d || h.Entry().Kind != model.KindOverview {
			t.Errorf("entry %d: %s of data set %s", 2*i, h.Entry().Kind, b.setMark(h.Dataset))
		}
	}

	// back through the history across data sets
	test.Tap(b.back)
	if b.current != full || b.detail.Ref != inFirst {
		t.Errorf("back to the first data set: %v", b.detail.Ref)
	}
	test.Tap(b.back)
	if b.current != a2lOnly || b.detail.Ref != shown || b.origin.Text != "Data set [2] ASAP2_Demo_V171" {
		t.Errorf("back to the second data set: %v", b.detail.Ref)
	}

	// closing a data set shows a neighbour and forgets its places
	chooseInMenu(t, b, textClose)
	if len(b.datasets) != 2 || b.current != hexOnly || len(b.setChips) != 2 || b.origin.Text != "Data set [2] ASAP2_Demo_V171" {
		t.Errorf("after closing: %d data sets, %q", len(b.datasets), b.origin.Text)
	}
	for _, p := range b.history {
		if p.dataset == a2lOnly {
			t.Error("the history still has a place in the closed data set")
		}
	}
	// what is left is listed, even if it was switched off
	test.Tap(b.setChips[0])
	chooseInMenu(t, b, textClose)
	if len(b.datasets) != 1 || b.current != full || len(b.hits) != len(full.Entries()) || b.setRow.Visible() || b.origin.Visible() {
		t.Errorf("after closing the second: %d data sets, %d listed", len(b.datasets), len(b.hits))
	}
	chooseInMenu(t, b, textClose)
	if len(b.datasets) != 0 || !b.welcome.Visible() || !menuItem(t, b, textClose).Disabled || !b.back.Disabled() || len(b.history) != 0 {
		t.Errorf("after closing all: %d data sets, %d places", len(b.datasets), len(b.history))
	}
}

// The second demo description declares an EPK that the data file does not
// hold.
func TestEPKWarning(t *testing.T) {
	b, w := newBrowser(t)
	loadInto(t, b, model.Files{A2L: demoDir + "ASAP2_Demo_V171_allKeywords.a2l", Data: demo.Data})
	capture(t, w, "epk_warning")
	if w.Canvas().Overlays().Top() == nil {
		t.Error("no message for the wrong EPK")
	}
	// the line above the list says how much is wrong and leads to the list of it
	var messages int
	if n, _ := fmt.Sscanf(b.warningLink.Text, "%d messages about the files, 36 elements with errors, 28 elements with warnings", &messages); n != 1 || !b.warning.Visible() {
		t.Errorf("warning: %q", b.warningLink.Text)
	}
	w.Canvas().Overlays().Top().Hide()
	b.warningLink.OnTapped() // a tap on its text
	// How many messages the description file gives depends on the version of
	// calibrationReader: the list holds as many as the line says, the one
	// about the EPK among them.
	listed, epk := 0, false
	for _, row := range b.detail.Rows[1:] {
		if row.Heading {
			break
		}
		listed++
		epk = epk || strings.Contains(row.Value, "EPK")
	}
	if b.detail.Ref.Kind != model.KindMessages || !epk || listed != messages || messages < 4 {
		t.Errorf("the line %q leads to %v with %d messages, the one about the EPK among them: %v", b.warningLink.Text, b.detail.Ref, listed, epk)
	}
	capture(t, w, "messages")
}

// Elements with a warning or an error carry a symbol behind their name, in
// the list and in the title, and say what is wrong in their first rows.
func TestWarningSymbols(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	if w.Canvas().Overlays().Top() != nil {
		t.Error("a message at loading, although nothing concerns the data set as a whole")
	}
	if b.warningLink.Text != "16 elements with warnings" || !b.warning.Visible() {
		t.Errorf("line above the list: %q", b.warningLink.Text)
	}
	// the list
	b.search.SetText("ASAM_I_AXIS_PTS_UBYTE_8")
	row := b.list.CreateItem().(*fyne.Container)
	row.Resize(fyne.NewSize(400, 30))
	b.list.UpdateItem(0, row)
	name, mark := row.Objects[0].(*widget.Label), row.Objects[1].(*widget.Icon)
	if name.Text != "ASAM_I_AXIS_PTS_UBYTE_8" || !mark.Visible() || mark.Resource == nil {
		t.Fatalf("row of an axis with warnings: %q, symbol shown %v", name.Text, mark.Visible())
	}
	textEnd := fyne.MeasureText(name.Text, theme.TextSize(), name.TextStyle).Width
	if x := mark.Position().X; x < textEnd || x > textEnd+3*theme.InnerPadding() {
		t.Errorf("the symbol is at %v, the name ends at %v", x, textEnd)
	}
	b.search.SetText("ASAM.C.SCALAR.UBYTE.IDENTICAL")
	b.list.UpdateItem(0, row)
	if mark.Visible() {
		t.Error("a sound element has a symbol")
	}
	// in a narrow row the symbol stays visible and the name gives way
	b.search.SetText("ASAM_I_AXIS_PTS_UBYTE_8")
	row.Resize(fyne.NewSize(150, 30))
	b.list.UpdateItem(0, row)
	if end := mark.Position().X + mark.Size().Width; !mark.Visible() || end > 150 || name.Size().Width > mark.Position().X {
		t.Errorf("narrow row: symbol ends at %v, name is %v wide", end, name.Size().Width)
	}
	b.search.SetText("")

	// the element
	axis := model.Ref{Kind: "AXIS_PTS", Name: "ASAM_I_AXIS_PTS_UBYTE_8"}
	b.navigate(d, axis)
	if !b.titleMark.Visible() {
		t.Error("no symbol behind the title")
	}
	first, value, _ := renderRow(b, 0)
	if first.Text != "Warning" || first.Importance != widget.WarningImportance || value.Text != "5 of 10 values are outside the limits 4 ... 210" {
		t.Errorf("first row: %q %q, importance %v", first.Text, value.Text, first.Importance)
	}
	if later, _, _ := renderRow(b, 2); later.Importance != widget.MediumImportance {
		t.Errorf("a property row has importance %v", later.Importance)
	}
	capture(t, w, "element_with_warning")
	b.navigate(d, characteristic("ASAM.C.SCALAR.UBYTE.IDENTICAL"))
	if b.titleMark.Visible() {
		t.Error("a sound element has a symbol behind its title")
	}

	// the affected elements of all kinds: a switch of its own next to the
	// search field, with their number
	if b.withMessages.Text != "16" || on(b.withMessages) || b.withMessages.Disabled() {
		t.Fatalf("switch for the messages: %q", b.withMessages.Text)
	}
	test.Tap(b.withMessages)
	if len(b.hits) != 16 || b.count.Text != "16 of 341 elements" || !on(b.withMessages) {
		t.Errorf("%d affected elements listed, %q", len(b.hits), b.count.Text)
	}
	capture(t, w, "affected_elements")
	// it works together with the kinds
	test.Tap(b.kindChips["AXIS_PTS"])
	if len(b.hits) == 0 || len(b.hits) >= 16 {
		t.Errorf("%d affected axes listed", len(b.hits))
	}
	for _, h := range b.hits {
		if e := h.Entry(); e.Kind != "AXIS_PTS" || e.Severity == model.Fine {
			t.Errorf("listed: %s %s", e.Kind, e.Name)
		}
	}
	test.Tap(b.kindChips[""])
	// the switch stays when another data set is loaded; that one has no findings
	loadInto(t, b, model.Files{A2L: demo.A2L})
	if b.withMessages.Text != "16" || len(b.hits) != 16 || b.warning.Visible() {
		t.Errorf("with a description only: %q, %d listed", b.withMessages.Text, len(b.hits))
	}
	test.Tap(b.setChips[0]) // without the first data set nothing is left
	if b.withMessages.Text != "0" || len(b.hits) != 0 || b.withMessages.Disabled() {
		t.Errorf("description only: %q, %d listed", b.withMessages.Text, len(b.hits))
	}
	test.Tap(b.withMessages)
	if on(b.withMessages) || !b.withMessages.Disabled() || len(b.hits) != 252 {
		t.Errorf("switched off: %d listed", len(b.hits))
	}

	// a phone shows the same
	b.setCurrent(d)
	b.navigate(d, axis)
	w.Resize(fyne.NewSize(390, 844))
	if !b.titleMark.Visible() || b.titleMark.Position().X+b.titleMark.Size().Width > b.properties.Size().Width {
		t.Errorf("phone: symbol at %v in a title of %v", b.titleMark.Position().X, b.properties.Size().Width)
	}
	capture(t, w, "phone_element_with_warning")
	b.togglePage()
	capture(t, w, "phone_affected_elements")
}

// A file is read as soon as its field names it, and the field says what
// came of it.
func TestOpenDialog(t *testing.T) {
	b, w := newBrowser(t)
	chooseInMenu(t, b, textOpen)
	capture(t, w, "open_dialog")
	if w.Canvas().Overlays().Top() == nil {
		t.Error("no dialog")
	}
	if got := cleanPath(` "C:\data sets\ecu.a2l" `); got != `C:\data sets\ecu.a2l` {
		t.Errorf("cleanPath: %q", got)
	}
	if _, err := os.Stat(demo.A2L); err != nil {
		t.Skip("the demo files of calibrationReader are not next to this repository")
	}

	form := b.newOpenForm()
	description, data := form.fields[0], form.fields[1]
	description.entry.SetText(demo.A2L[:len(demo.A2L)-1]) // still typing
	if description.part != nil || description.status.Text != "" {
		t.Errorf("a path that names no file: %q", description.status.Text)
	}
	description.entry.SetText(` "` + demo.A2L + `" `) // as pasted from the file manager
	if description.part == nil || description.status.Text != "250 elements" || description.status.Importance != widget.SuccessImportance {
		t.Fatalf("description file: %q", description.status.Text)
	}
	// a file that is not what the field is for
	data.entry.SetText(demo.A2L)
	if data.status.Text == "" || data.status.Importance != widget.DangerImportance {
		t.Errorf("description file as data file: %q, importance %v", data.status.Text, data.status.Importance)
	}
	data.entry.SetText(demo.Data)
	if data.status.Text != "137,324 bytes in 3 blocks" || data.status.Importance != widget.SuccessImportance {
		t.Errorf("data file: %q", data.status.Text)
	}
	read := description.part
	form.closed(true)
	if b.current == nil || !reflect.DeepEqual(b.current.Files, model.Files{A2L: demo.A2L, Data: demo.Data}) || b.detail.Ref.Kind != model.KindOverview {
		t.Fatalf("after confirming: %+v", b.current)
	}
	if description.part != read {
		t.Error("the description file was read again")
	}

	// cancelling opens nothing, and so does a form without files
	again := b.newOpenForm()
	again.fields[0].entry.SetText(demo.A2L)
	again.closed(false)
	b.newOpenForm().closed(true)
	if len(b.datasets) != 1 || b.loading != 0 {
		t.Errorf("%d data sets, %d loading", len(b.datasets), b.loading)
	}
	// a path that names no file is reported when the user confirms
	missing := b.newOpenForm()
	missing.fields[0].entry.SetText(demoDir + "missing.a2l")
	missing.closed(true)
	if len(b.datasets) != 1 || w.Canvas().Overlays().Top() == nil {
		t.Error("a missing file was not reported")
	}
}

// The clipboard is looked up on a desktop when the window comes to the
// front, if the user switched that on, and never on a phone.
func TestClipboard(t *testing.T) {
	b, _ := newBrowser(t)
	clipboard := fyne.CurrentApp().Clipboard()
	prefs := fyne.CurrentApp().Preferences()
	clipboard.SetContent("ASAM.C.CURVE.STD_AXIS")
	prefs.SetBool(keyFollowClipboard, true)
	b.cameToFront() // without a data set: nothing to look up in
	prefs.SetBool(keyFollowClipboard, false)
	d := loadInto(t, b, demo)
	scalar := characteristic("ASAM.C.SCALAR.UBYTE.IDENTICAL")
	b.navigate(d, scalar)

	// nothing happens unless it is switched on
	b.cameToFront()
	if b.detail.Ref != scalar {
		t.Errorf("the clipboard was read without being switched on: %v", b.detail.Ref)
	}
	prefs.SetBool(keyFollowClipboard, true)
	b.cameToFront()
	if b.detail.Ref != characteristic("ASAM.C.CURVE.STD_AXIS") || b.status.Text != "From the clipboard: ASAM.C.CURVE.STD_AXIS" {
		t.Errorf("switched on: %v, %q", b.detail.Ref, b.status.Text)
	}
	// the same text again does not pull the user back
	b.navigate(d, scalar)
	b.cameToFront()
	if b.detail.Ref != scalar {
		t.Errorf("the same text was looked up twice: %v", b.detail.Ref)
	}
	// of several names the first
	clipboard.SetContent("compare ASAM.C.CURVE.STD_AXIS with ASAM.C.SCALAR.UBYTE.IDENTICAL")
	b.cameToFront()
	if b.detail.Ref != characteristic("ASAM.C.CURVE.STD_AXIS") || b.status.Text != "From the clipboard: ASAM.C.CURVE.STD_AXIS (1 more name in it)" {
		t.Errorf("two names: %v, %q", b.detail.Ref, b.status.Text)
	}
	// a text that names nothing changes nothing
	b.navigate(d, scalar)
	clipboard.SetContent("  std_axis curve\nsecond line")
	b.cameToFront()
	if b.search.Text != "" || b.detail.Ref != scalar {
		t.Errorf("a text without a name: search %q, shown %v", b.search.Text, b.detail.Ref)
	}
	// a phone does not read the clipboard
	b.touch = true
	clipboard.SetContent("ASAM.C.CURVE.STD_AXIS")
	b.cameToFront()
	if b.detail.Ref != scalar {
		t.Errorf("a phone read the clipboard: %v", b.detail.Ref)
	}
}

// fits reports whether an object has the room it needs.
func fits(o fyne.CanvasObject) bool {
	return o.MinSize().Width <= o.Size().Width+0.5 && o.MinSize().Height <= o.Size().Height+0.5
}

// The window must be usable from a phone held upright to a wide desktop:
// with the compact theme of the desktop and with the standard theme, which
// phones and tablets get and which needs more room for everything.
func TestWindowSizes(t *testing.T) {
	t.Run("desktop theme", func(t *testing.T) { testWindowSizes(t, Theme(), "size_") })
	t.Run("mobile theme", func(t *testing.T) { testWindowSizes(t, theme.DefaultTheme(), "size_mobile_") })
}

func testWindowSizes(t *testing.T, th fyne.Theme, prefix string) {
	b, w := newBrowserWithTheme(t, th)
	d := loadInto(t, b, demo)
	cuboid := characteristic("ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS")
	b.navigate(d, cuboid)
	for _, c := range []struct {
		name          string
		width, height float32
		compact       bool
		sideways      bool // values next to the properties
	}{
		{"desktop", 1280, 800, false, false},
		{"tablet", 820, 1180, false, false},
		{"small_window", 560, 620, true, false},
		{"phone", 390, 844, true, false},
		{"phone_sideways", 844, 390, true, true},
		{"small_phone", 320, 568, true, false},
	} {
		w.Resize(fyne.NewSize(c.width, c.height))
		capture(t, w, prefix+c.name)
		if b.compact != c.compact || b.split.Horizontal != c.sideways {
			t.Errorf("%s: compact %v, values next to the properties %v", c.name, b.compact, b.split.Horizontal)
		}
		// nothing needs more room than it has
		parts := map[string]fyne.CanvasObject{"content": b.content, "toolbar": b.toolbar, "detail": b.detailPane,
			"properties": b.properties, "values": b.values.content, "choices": b.values.header}
		if !c.compact {
			parts["list"] = b.listPane
		}
		for name, o := range parts {
			if !fits(o) {
				t.Errorf("%s: %s is %v and needs %v", c.name, name, o.Size(), o.MinSize())
			}
		}
		if b.detailPane.Size().Width > c.width || b.values.content.Size().Width > c.width {
			t.Errorf("%s: the detail is wider than the window", c.name)
		}
		// one pane at a time in the compact arrangement, with a button to change
		if c.compact != b.pages.Visible() || c.compact == b.listPane.Visible() || !b.detailPane.Visible() {
			t.Errorf("%s: list visible %v, detail visible %v, button visible %v", c.name, b.listPane.Visible(), b.detailPane.Visible(), b.pages.Visible())
		}
		// the steps are symbols everywhere; the mode has its name where there is room
		if b.home.Text != "" || b.back.Text != "" || (b.edit.Text == "") != c.compact {
			t.Errorf("%s: button texts %q %q %q", c.name, b.home.Text, b.back.Text, b.edit.Text)
		}
		if b.detail.Ref != cuboid {
			t.Errorf("%s: the shown element changed to %v", c.name, b.detail.Ref)
		}
	}
}

func TestCompactNavigation(t *testing.T) {
	b, w := newBrowser(t)
	w.Resize(fyne.NewSize(390, 844))
	capture(t, w, "phone_empty")
	if !b.compact || !fits(b.content) {
		t.Fatalf("empty phone window: compact %v, content %v needs %v", b.compact, b.content.Size(), b.content.MinSize())
	}
	// the welcome text takes more lines here, and the button stays below it
	place := fyne.CurrentApp().Driver().AbsolutePositionForObject
	if end, start := place(b.welcomeText).Y+b.welcomeText.MinSize().Height, place(b.open).Y; start < end-0.5 {
		t.Errorf("the open button starts at %v, the text above it ends at %v", start, end)
	}
	if box := b.welcome.Objects[0]; box.Position().X < 0 || box.Position().Y < 0 || box.Position().Y+box.Size().Height > b.welcome.Size().Height {
		t.Errorf("the welcome is at %v with %v in %v", box.Position(), box.Size(), b.welcome.Size())
	}
	d := loadInto(t, b, demo)
	// a loaded data set shows its overview
	if b.onList || !b.detailPane.Visible() || b.listPane.Visible() {
		t.Fatal("the overview is not shown after loading")
	}
	test.Tap(b.pages)
	capture(t, w, "phone_list")
	if !b.onList || !b.listPane.Visible() || b.detailPane.Visible() || !fits(b.listPane) {
		t.Fatalf("list page: list %v needs %v", b.listPane.Size(), b.listPane.MinSize())
	}
	if b.listPane.Size().Width != b.panes.Size().Width || b.panes.Size().Width < 380 {
		t.Errorf("the list is %v wide, the room for it %v", b.listPane.Size().Width, b.panes.Size().Width)
	}
	// choosing an entry shows it
	b.search.SetText("ASAM.C.MAP.COM_AXIS.FIX_AXIS")
	b.list.Select(0)
	capture(t, w, "phone_map")
	if b.onList || b.detail.Ref != characteristic("ASAM.C.MAP.COM_AXIS.FIX_AXIS") || !b.detailPane.Visible() || b.listPane.Visible() {
		t.Fatalf("after choosing an entry: on list %v, shown %v", b.onList, b.detail.Ref)
	}
	// following a link stays on the detail
	_, _, link := renderRow(b, rowNamed(t, b, "Deposit"))
	test.Tap(link)
	if b.onList || b.detail.Kind != "RECORD_LAYOUT" {
		t.Errorf("after following a link: %v", b.detail.Ref)
	}
	// back leads the way that was gone: to the element the link was on,
	// to the search it was chosen in, to what was shown before the search
	// the button is the one that is shown: in the toolbar, or in the first
	// row of the list, which takes the place of the toolbar
	button := func() {
		if b.onList {
			test.Tap(b.listBack)
		} else {
			test.Tap(b.back)
		}
	}
	for name, back := range map[string]func(){"key": b.backKey, "button": button} {
		if b.back.Disabled() {
			t.Fatalf("%s: back is disabled on %v", name, b.detail.Ref)
		}
		back()
		if b.detail.Kind != "CHARACTERISTIC" || b.onList {
			t.Errorf("%s, back once: %v, on list %v", name, b.detail.Ref, b.onList)
		}
		back()
		if !b.onList || !b.listPane.Visible() || b.search.Text != "ASAM.C.MAP.COM_AXIS.FIX_AXIS" || b.listLength() == 0 {
			t.Fatalf("%s, back twice: on list %v, search %q with %d entries", name, b.onList, b.search.Text, b.listLength())
		}
		if b.back.Disabled() || b.forward.Disabled() {
			t.Errorf("%s: in the search an element was left for back is disabled %v, forward %v", name, b.back.Disabled(), b.forward.Disabled())
		}
		// forward (Alt+Right) leads to the element again, and back to the search
		b.goForward()
		if b.onList || b.detail.Kind != "CHARACTERISTIC" {
			t.Errorf("%s, forward from the search: on list %v, %v", name, b.onList, b.detail.Ref)
		}
		back()
		if !b.onList {
			t.Fatalf("%s: back does not lead to the search a second time", name)
		}
		back()
		if b.detail.Kind != model.KindOverview || b.onList || !b.back.Disabled() {
			t.Errorf("%s, back three times: %v, on list %v, back disabled %v", name, b.detail.Ref, b.onList, b.back.Disabled())
		}
		// forward again, for the second round
		test.Tap(b.forward)
		test.Tap(b.forward)
		if b.detail.Kind != "RECORD_LAYOUT" || b.onList {
			t.Fatalf("%s, forward twice: %v", name, b.detail.Ref)
		}
	}
	// a search that was opened from an element and left without a choice
	// leads back to that element
	test.Tap(b.pages)
	if !b.onList || b.back.Disabled() || !b.listBack.Visible() || b.bars.Visible() {
		t.Fatalf("the search: on list %v, back disabled %v, its button shown %v, toolbar shown %v", b.onList, b.back.Disabled(), b.listBack.Visible(), b.bars.Visible())
	}
	test.Tap(b.listBack)
	if b.onList || b.detail.Kind != "RECORD_LAYOUT" || !b.bars.Visible() {
		t.Errorf("back from the search: on list %v, %v", b.onList, b.detail.Ref)
	}
	// the same element chosen in the search again: back leads to the search
	test.Tap(b.pages)
	b.search.SetText("RL.FNC.SWORD.ROW_DIR")
	b.list.Select(0)
	if b.onList || b.detail.Ref.Name != "RL.FNC.SWORD.ROW_DIR" {
		t.Fatalf("chosen again: on list %v, %v", b.onList, b.detail.Ref)
	}
	test.Tap(b.back)
	if !b.onList || b.search.Text != "RL.FNC.SWORD.ROW_DIR" || !b.clear.Active {
		t.Errorf("back to the second search: on list %v, search %q", b.onList, b.search.Text)
	}
	b.search.SetText("")
	b.goHome()
	// the dialogs fit the window
	chooseInMenu(t, b, textOpen)
	capture(t, w, "phone_open_dialog")
	if top := w.Canvas().Overlays().Top(); top == nil || top.MinSize().Width > 390 {
		t.Errorf("the open dialog needs more than the window: %v", top)
	}
	w.Canvas().Overlays().Top().Hide()
	w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
	// growing the window shows both again
	w.Resize(fyne.NewSize(1280, 800))
	if b.compact || !b.listPane.Visible() || !b.detailPane.Visible() || b.pages.Visible() || b.edit.Text != textEdit || !b.bars.Visible() {
		t.Error("the wide arrangement did not come back")
	}
	_ = d
}

// pickedFile is a file as iOS and Android hand it over: a stream with a
// name, but no path.
type pickedFile struct {
	io.Reader
	uri fyne.URI
}

func (p pickedFile) Close() error  { return nil }
func (p pickedFile) URI() fyne.URI { return p.uri }

func TestPickedFileWithoutPath(t *testing.T) {
	b, _ := newBrowser(t)
	entry := widget.NewEntry()
	// cancelling changes nothing
	b.picked(entry, nil, nil)
	// a file of the desktop is used where it is
	local := storage.NewFileURI(filepath.Join(t.TempDir(), "ecu.a2l"))
	b.picked(entry, pickedFile{strings.NewReader(""), local}, nil)
	if entry.Text != filepath.FromSlash(local.Path()) || len(b.imports) != 0 || b.lastDir != filepath.Dir(entry.Text) {
		t.Errorf("local file: %q, folder %q, %d copies", entry.Text, b.lastDir, len(b.imports))
	}
	// a document of another application is copied, under its name
	if _, err := os.Stat(demo.Data); err != nil {
		t.Skip("the demo files of calibrationReader are not next to this repository")
	}
	content, err := os.ReadFile(demo.Data)
	if err != nil {
		t.Fatal(err)
	}
	uri, err := storage.ParseURI("content://com.example.documents/document/ASAP2_Demo_V171.hex")
	if err != nil {
		t.Fatal(err)
	}
	b.picked(entry, pickedFile{bytes.NewReader(content), uri}, nil)
	path := entry.Text
	if filepath.Base(path) != "ASAP2_Demo_V171.hex" || len(b.imports) != 1 {
		t.Fatalf("picked document: %q, %d copies", path, len(b.imports))
	}
	d := loadInto(t, b, model.Files{Data: path})
	if d.Name != "ASAP2_Demo_V171" || !d.HasData() {
		t.Errorf("data set from the copy: %q", d.Name)
	}
	// closing the data set removes the copy
	chooseInMenu(t, b, textClose)
	if _, err := os.Stat(path); !os.IsNotExist(err) || len(b.imports) != 0 {
		t.Errorf("the copy is still there: %v", err)
	}
}

// findButton returns the button with the given text below o.
func findButton(t *testing.T, o fyne.CanvasObject, text string) *widget.Button {
	switch x := o.(type) {
	case *widget.Button:
		if x.Text == text {
			return x
		}
	case *fyne.Container:
		for _, c := range x.Objects {
			if b := findButton(t, c, text); b != nil {
				return b
			}
		}
	case fyne.Widget:
		for _, c := range test.TempWidgetRenderer(t, x).Objects() {
			if b := findButton(t, c, text); b != nil {
				return b
			}
		}
	}
	return nil
}

// tapInDialog taps the button with the given text in the dialog on top.
func tapInDialog(t *testing.T, w fyne.Window, text string) {
	t.Helper()
	top := w.Canvas().Overlays().Top()
	if top == nil {
		t.Fatalf("no dialog with a button %q", text)
	}
	button := findButton(t, top, text)
	if button == nil {
		t.Fatalf("the dialog has no button %q", text)
	}
	test.Tap(button)
}

// A point of an axis whose other points are outside the limits and out of
// order can be corrected (the owner hit a refusal here, December 2026).
func TestEditWrongAxis(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	axis := model.Ref{Kind: "AXIS_PTS", Name: "ASAM_I_AXIS_PTS_UBYTE_8"}
	b.navigate(d, axis)
	test.Tap(b.edit)
	p := b.values
	p.table.Select(widget.TableCellID{Row: 0, Col: 8})
	if p.input.Text != "255" {
		t.Fatalf("the chosen point: %q", p.input.Text)
	}
	p.input.SetText("200")
	p.submit()
	if w.Canvas().Overlays().Top() != nil || p.grid.Cell(0, 8) != "200" || d.Changes() != 1 {
		t.Fatalf("the correction: cell %q, %d changes", p.grid.Cell(0, 8), d.Changes())
	}
	if rows := b.detail.Rows; rows[0].Value != "4 of 10 values are outside the limits 4 ... 210" {
		t.Errorf("the warning after the correction: %q", rows[0].Value)
	}
	capture(t, w, "edit_wrong_axis")
	// the point itself must keep the limits
	p.input.SetText("250")
	p.submit()
	if w.Canvas().Overlays().Top() == nil || p.grid.Cell(0, 8) != "200" || d.Changes() != 1 {
		t.Errorf("a point outside the limits: cell %q, %d changes", p.grid.Cell(0, 8), d.Changes())
	}
	tapInDialog(t, w, textOK)
}

// Values can be changed only after the edit mode was switched on; every
// change can be taken back and made again.
func TestEditMode(t *testing.T) {
	b, w := newBrowser(t)
	if !b.edit.Disabled() || b.editBar.Visible() {
		t.Error("the edit mode is offered without a data set")
	}
	d := loadInto(t, b, demo)
	scalar := characteristic("ASAM.C.SCALAR.UBYTE.IDENTICAL")
	b.navigate(d, scalar)
	p := b.values
	cell := func(row, col int) string { return p.grid.Cell(row, col) }
	if b.edit.Disabled() || b.editing || b.editBar.Visible() || p.editor.Visible() {
		t.Fatal("the edit mode is on before the user switched it on")
	}
	// without the mode a chosen cell offers nothing
	p.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if p.editor.Visible() {
		t.Error("a line for a new value without the edit mode")
	}
	p.submit()
	if d.Changes() != 0 {
		t.Fatal("a value was changed without the edit mode")
	}

	test.Tap(b.edit)
	if !b.editing || !b.editBar.Visible() || !p.editor.Visible() || b.edit.Importance != widget.HighImportance {
		t.Fatal("the edit mode is not shown")
	}
	if !b.undo.Disabled() || !b.redo.Disabled() || b.export.Disabled() || b.changes.Text != "No changes" {
		t.Errorf("edit bar at first: undo %v, redo %v, export %v, %q", !b.undo.Disabled(), !b.redo.Disabled(), !b.export.Disabled(), b.changes.Text)
	}
	if !p.inputRow.Visible() || p.cell.Text != textEditValue || p.input.Text != "20" {
		t.Errorf("line for the value: %q %q", p.cell.Text, p.input.Text)
	}
	// confirming the value as it is shown changes nothing
	p.submit()
	if d.Changes() != 0 {
		t.Error("the shown value was written")
	}
	p.input.SetText("33")
	p.input.OnSubmitted(p.input.Text)
	if cell(0, 0) != "33" || p.input.Text != "33" || b.status.Text != "ASAM.C.SCALAR.UBYTE.IDENTICAL: 20 → 33" {
		t.Errorf("after setting 33: cell %q, input %q, status %q", cell(0, 0), p.input.Text, b.status.Text)
	}
	if b.undo.Disabled() || !b.redo.Disabled() || b.changes.Text != "1 change, not exported" {
		t.Errorf("edit bar after a change: %q", b.changes.Text)
	}
	capture(t, w, "edit_scalar")

	// a value the library refuses is explained and changes nothing
	p.input.SetText("three")
	p.submit()
	if w.Canvas().Overlays().Top() == nil || cell(0, 0) != "33" || d.Changes() != 1 {
		t.Errorf("a refused value: cell %q, %d changes", cell(0, 0), d.Changes())
	}
	tapInDialog(t, w, textOK)
	// bits are not typed
	p.mode.SetSelected(textModeHex)
	p.table.Select(widget.TableCellID{Row: 0, Col: 0})
	if p.inputRow.Visible() || p.hint.Text != textEditMode {
		t.Errorf("hexadecimal mode: %q", p.hint.Text)
	}
	p.mode.SetSelected(textModePhysical)
	if !p.hint.Visible() || p.hint.Text != textEditSelect {
		t.Errorf("no cell chosen: %q", p.hint.Text)
	}

	// one cell of a map; the place in the table stays
	m := characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS")
	b.navigate(d, m)
	if b.status.Text != "" {
		t.Errorf("status at another element: %q", b.status.Text)
	}
	id := widget.TableCellID{Row: 2, Col: 3}
	p.table.Select(id)
	before := cell(2, 3)
	if p.cell.Text != "X "+p.grid.ColHeader(3)+", Y "+p.grid.RowHeader(2) || p.input.Text != before {
		t.Errorf("line for a map cell: %q %q", p.cell.Text, p.input.Text)
	}
	p.input.SetText("-7")
	p.submit()
	if cell(2, 3) != "-7" || p.selected == nil || *p.selected != id || p.input.Text != "-7" || b.changes.Text != "2 changes, not exported" {
		t.Errorf("map cell: %q, input %q, %q", cell(2, 3), p.input.Text, b.changes.Text)
	}
	capture(t, w, "edit_map")

	// undo and redo show the element they change
	test.Tap(b.undo)
	if b.detail.Ref != m || cell(2, 3) != before || !strings.HasPrefix(b.status.Text, "Undone: ASAM.C.MAP.STD_AXIS.STD_AXIS [11]: ") {
		t.Errorf("undo: %v, cell %q, status %q", b.detail.Ref, cell(2, 3), b.status.Text)
	}
	test.Tap(b.undo)
	if b.detail.Ref != scalar || cell(0, 0) != "20" || !b.undo.Disabled() || b.redo.Disabled() || b.changes.Text != "No changes" {
		t.Errorf("second undo: %v, cell %q, %q", b.detail.Ref, cell(0, 0), b.changes.Text)
	}
	test.Tap(b.redo)
	if b.detail.Ref != scalar || cell(0, 0) != "33" || b.status.Text != "Redone: ASAM.C.SCALAR.UBYTE.IDENTICAL: 20 → 33" {
		t.Errorf("redo: %v, cell %q, status %q", b.detail.Ref, cell(0, 0), b.status.Text)
	}

	// a text is changed as a whole
	ascii := characteristic("ASAM.C.ASCII.UBYTE.NUMBER_42")
	b.navigate(d, ascii)
	if !p.inputRow.Visible() || p.cell.Text != textEditText || p.input.Text != "ASAM Test" {
		t.Errorf("line for a text: %q %q", p.cell.Text, p.input.Text)
	}
	p.input.SetText("changed")
	p.submit()
	if p.message.Text != "changed" || d.Changes() != 2 {
		t.Errorf("text: %q, %d changes", p.message.Text, d.Changes())
	}
	// what cannot be changed gets no line
	b.navigate(d, model.Ref{Kind: "BLOB", Name: "ASAM.C.BLOB.TRANSFORMER_TEST"})
	if p.editor.Visible() {
		t.Error("a line for the bytes of a BLOB")
	}
	b.navigate(d, d.Entries()[0].Ref)
	if p.editor.Visible() {
		t.Error("a line for an element without values")
	}

	// a phone
	b.navigate(d, m)
	p.table.Select(id)
	w.Resize(fyne.NewSize(390, 844))
	if !fits(b.toolbar) || !fits(b.editBar) || !p.editor.Visible() || b.undo.Text != "" {
		t.Errorf("phone: toolbar %v of %v, edit bar %v of %v", b.toolbar.MinSize(), b.toolbar.Size(), b.editBar.MinSize(), b.editBar.Size())
	}
	capture(t, w, "phone_edit_map")
	w.Resize(fyne.NewSize(1280, 800))

	// a data set without data file has nothing to change: the mode goes,
	// and is not back by itself
	loadInto(t, b, model.Files{A2L: demo.A2L})
	if b.editing || !b.edit.Disabled() || b.editBar.Visible() || p.editor.Visible() {
		t.Error("edit mode for a description file alone")
	}
	b.setCurrent(d)
	if b.editing || b.edit.Disabled() {
		t.Error("back at the data set: the mode is on, or cannot be switched on")
	}

	// closing would lose the changes: the user is asked
	chooseInMenu(t, b, textClose)
	if len(b.datasets) != 2 || w.Canvas().Overlays().Top() == nil {
		t.Fatal("a data set with changes was closed without a question")
	}
	tapInDialog(t, w, textCancel)
	if len(b.datasets) != 2 {
		t.Fatal("cancelling closed the data set")
	}
	chooseInMenu(t, b, textClose)
	tapInDialog(t, w, textCloseAnyway)
	if len(b.datasets) != 1 || b.current == d {
		t.Error("the data set is still open")
	}
}

// savedFile stands for a place the save dialog of a phone hands out.
type savedFile struct {
	bytes.Buffer
	closed bool
}

func (s *savedFile) Close() error  { s.closed = true; return nil }
func (s *savedFile) URI() fyne.URI { return storage.NewURI("content://documents/ecu_changed.hex") }

func TestExport(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	original, _ := os.ReadFile(demo.Data)
	b.setEditing(true)
	b.navigate(d, characteristic("ASAM.C.SCALAR.UWORD.IDENTICAL"))
	b.values.table.Select(widget.TableCellID{})
	b.values.input.SetText("400")
	b.values.submit()
	if !d.Unexported() {
		t.Fatal("no change to export")
	}

	// the dialog proposes a new file next to the original
	form := b.newExportForm(d, "ecu_changed.hex")
	dir, _ := filepath.Abs(filepath.Dir(demo.Data))
	if form.path.Text != filepath.Join(dir, "ecu_changed.hex") {
		t.Errorf("proposed path: %q", form.path.Text)
	}
	test.Tap(b.export)
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("no export dialog")
	}
	capture(t, w, "export_dialog")
	tapInDialog(t, w, textCancel)

	out := filepath.Join(t.TempDir(), "changed.hex")
	b.exportTo(d, out)
	written, err := os.ReadFile(out)
	if err != nil || bytes.Equal(written, original) || b.changes.Text != "1 change, exported" {
		t.Fatalf("export: %v, %q", err, b.changes.Text)
	}
	tapInDialog(t, w, textOK)
	// the same name again: refused, and the file stays
	b.values.input.SetText("401")
	b.values.submit()
	b.exportTo(d, out)
	if now, _ := os.ReadFile(out); !bytes.Equal(now, written) || !d.Unexported() || b.changes.Text != "2 changes, not exported" {
		t.Errorf("export over an existing file: %q", b.changes.Text)
	}
	tapInDialog(t, w, textOK)
	if now, _ := os.ReadFile(demo.Data); !bytes.Equal(now, original) {
		t.Fatal("the original data file was changed")
	}

	// on a phone the file goes through the dialog of the system
	write := func() string {
		dir, err := os.MkdirTemp(t.TempDir(), "export")
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "ecu_changed.hex")
		if _, err := d.WriteCopy(path); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// the user cancels: nothing is kept, nothing counts as exported
	path := write()
	b.saved(d, path, 1, nil, nil)
	if _, err := os.Stat(filepath.Dir(path)); err == nil || !d.Unexported() || w.Canvas().Overlays().Top() != nil {
		t.Error("a cancelled export left something behind")
	}
	path = write()
	want, _ := os.ReadFile(path)
	target := &savedFile{}
	b.saved(d, path, 1, target, nil)
	if !bytes.Equal(target.Bytes(), want) || !target.closed || d.Unexported() || b.changes.Text != "2 changes, exported" {
		t.Errorf("export through the system: %d bytes of %d, closed %v, %q", target.Len(), len(want), target.closed, b.changes.Text)
	}
	if _, err := os.Stat(filepath.Dir(path)); err == nil {
		t.Error("the copy in the storage of the application stayed")
	}
	tapInDialog(t, w, textOK)

	// nothing left to lose: the data set closes without a question
	chooseInMenu(t, b, textClose)
	if len(b.datasets) != 0 {
		t.Error("a data set whose changes are exported was not closed")
	}
}

// A title that needs a second line after the window got narrower in one
// step, as when a tablet is turned, must push the rows below it down.
func TestTitleWrapsAfterResize(t *testing.T) {
	b, w := newBrowser(t)
	d := loadInto(t, b, demo)
	b.navigate(d, characteristic("ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS"))
	oneLine := b.title.MinSize().Height
	w.Resize(fyne.NewSize(390, 844))
	if b.title.MinSize().Height <= oneLine {
		t.Fatal("the title still fits one line")
	}
	if below := b.description.Position().Y; below < b.title.MinSize().Height-1 {
		t.Errorf("the description starts at %v, the title is %v high", below, b.title.MinSize().Height)
	}
	capture(t, w, "title_wrapped")
}

// Opening, closing, the comparison and the settings are in the menu at the
// start of the toolbar; the home button leads back to the start of the data set.
func TestMenuAndHome(t *testing.T) {
	b, w := newBrowser(t)
	var labels []string
	for _, item := range b.mainMenu().Items {
		labels = append(labels, item.Label)
	}
	if got := strings.Join(labels, "|"); got != textOpen+"|"+textClose+"||"+textCompare+"||"+textSettings {
		t.Errorf("menu entries: %s", got)
	}
	test.Tap(b.menu)
	capture(t, w, "menu_empty")
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("the button shows no menu")
	}
	w.Canvas().Overlays().Top().Hide()

	d := loadInto(t, b, demo)
	if menuItem(t, b, textClose).Disabled || b.home.Disabled() || b.welcome.Visible() {
		t.Error("with a data set: it cannot be closed, or home is disabled")
	}
	// somewhere deep in the data set, with a search and a kind chosen
	curve := characteristic("ASAM.C.CURVE.STD_AXIS")
	test.Tap(b.kindChips["CHARACTERISTIC"])
	test.Tap(b.withMessages)
	b.search.SetText("curve")
	b.navigate(d, curve)
	if len(b.hits) == len(d.Entries()) {
		t.Fatal("the list is not filtered")
	}
	test.Tap(b.home)
	if b.detail.Kind != model.KindOverview || b.search.Text != "" || !on(b.kindChips[""]) || on(b.kindChips["CHARACTERISTIC"]) || on(b.withMessages) || len(b.hits) != len(d.Entries()) {
		t.Errorf("home: shown %v, search %q, %d listed", b.detail.Ref, b.search.Text, len(b.hits))
	}
	// it is a step like any other: back leads to where the user was
	test.Tap(b.back)
	if b.detail.Ref != curve {
		t.Errorf("back after home: %v", b.detail.Ref)
	}

	// on a phone the button with the magnifier leads to the list with the
	// search field, and home (Alt+Home there) from the list to the overview
	w.Resize(fyne.NewSize(390, 844))
	if b.pages.Icon.Name() != theme.SearchIcon().Name() {
		t.Errorf("the button to the list shows %s", b.pages.Icon.Name())
	}
	test.Tap(b.pages)
	capture(t, w, "phone_search")
	if !b.onList || !b.search.Visible() || !b.kindRow.Visible() || w.Canvas().Focused() != b.search {
		t.Fatal("the magnifier does not lead to search field and kinds")
	}
	b.goHome()
	capture(t, w, "phone_home")
	if b.onList || b.detail.Kind != model.KindOverview {
		t.Errorf("home on a phone: on the list %v, shown %v", b.onList, b.detail.Ref)
	}
	test.Tap(b.menu)
	capture(t, w, "phone_menu")
	w.Canvas().Overlays().Top().Hide()
}

// The settings take effect at once and are kept.
func TestSettings(t *testing.T) {
	b, w := newBrowser(t)
	prefs := fyne.CurrentApp().Preferences()
	background := func() color.Color { return theme.Color(theme.ColorNameBackground) }
	of := func(v fyne.ThemeVariant) color.Color { return b.baseTheme.Color(theme.ColorNameBackground, v) }

	chooseInMenu(t, b, textSettings)
	capture(t, w, "settings")
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("no settings dialog")
	}
	w.Canvas().Overlays().Top().Hide()

	f := b.newSettingsForm()
	if f.appearance.SelectedIndex() != 0 || f.follow == nil || f.follow.Checked {
		t.Fatalf("settings at the first start: appearance %d, follow %v", f.appearance.SelectedIndex(), f.follow)
	}
	// the versions: a test binary has no version of the program, but the
	// readers it was built with
	if len(f.versions) < 4 || f.versions[0] != "calibrationViewer "+textNoVersion || !strings.HasPrefix(f.versions[1], "calibrationReader ") {
		t.Errorf("versions: %q", f.versions)
	}
	if got := versions("1.0.0", []model.Library{{Name: "odxReader", Version: "v2.0.0"}}); strings.Join(got, "|") != "calibrationViewer 1.0.0|odxReader v2.0.0" {
		t.Errorf("versions: %q", got)
	}
	f.appearance.SetSelectedIndex(2)
	if prefs.String(keyAppearance) != "dark" || background() != of(theme.VariantDark) {
		t.Errorf("dark: preference %q, background %v", prefs.String(keyAppearance), background())
	}
	capture(t, w, "settings_dark")
	f.appearance.SetSelectedIndex(1)
	if prefs.String(keyAppearance) != "light" || background() != of(theme.VariantLight) {
		t.Errorf("light: preference %q, background %v", prefs.String(keyAppearance), background())
	}
	// the choice is shown again, and a new start uses it
	if again := b.newSettingsForm(); again.appearance.SelectedIndex() != 1 {
		t.Errorf("the dialog shows choice %d for light", again.appearance.SelectedIndex())
	}
	fyne.CurrentApp().Settings().SetTheme(b.baseTheme)
	prefs.SetString(keyAppearance, "dark")
	NewBrowser(w)
	if background() != of(theme.VariantDark) {
		t.Error("a new start does not use the chosen appearance")
	}
	f.appearance.SetSelectedIndex(0)
	if prefs.String(keyAppearance) != "" || fyne.CurrentApp().Settings().Theme() != b.baseTheme {
		t.Errorf("as the system: preference %q", prefs.String(keyAppearance))
	}

	// following the clipboard starts with what is copied from now on
	fyne.CurrentApp().Clipboard().SetContent("copied before")
	f.follow.SetChecked(true)
	if !prefs.Bool(keyFollowClipboard) || b.lastClipboard != "copied before" {
		t.Errorf("follow: preference %v, last text %q", prefs.Bool(keyFollowClipboard), b.lastClipboard)
	}
	f.follow.SetChecked(false)
	if prefs.Bool(keyFollowClipboard) {
		t.Error("following the clipboard cannot be switched off")
	}
	// a phone does not read the clipboard and has no such choice
	b.touch = true
	if b.newSettingsForm().follow != nil {
		t.Error("a phone offers to follow the clipboard")
	}
	w.Resize(fyne.NewSize(390, 844))
	b.showSettings()
	capture(t, w, "phone_settings")
	if top := w.Canvas().Overlays().Top(); top == nil || top.MinSize().Width > 390 {
		t.Errorf("the settings need more than the window: %v", top)
	}
}
