package ui

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// The pictures of the README are made here, from the demo files, so that
// they can be made again whenever the window changes:
//
//	README_PICTURES=/path/to/calibrationViewer/docs/pictures go test ./internal/ui -run TestReadmePictures
//
// Without the variable the test does nothing, and does not report itself
// as skipped: the test workflow fails on skipped tests. The pictures have
// twice the resolution of the window, which a README shows sharply.
func TestReadmePictures(t *testing.T) {
	dir := os.Getenv("README_PICTURES")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	desktop, phone := fyne.NewSize(1280, 800), fyne.NewSize(390, 844)
	dark := func(th fyne.Theme) fyne.Theme { return fixedVariant{th, theme.VariantDark} }
	light := func(th fyne.Theme) fyne.Theme { return fixedVariant{th, theme.VariantLight} }
	// open builds a window of a size in a theme and returns how to save it
	open := func(th fyne.Theme, size fyne.Size) (*Browser, func(name string)) {
		b, w := newBrowserWithTheme(t, th)
		w.Canvas().(test.WindowlessCanvas).SetScale(2)
		w.Resize(size)
		return b, func(name string) {
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			encoder := png.Encoder{CompressionLevel: png.BestCompression}
			if err := encoder.Encode(f, w.Canvas().Capture()); err != nil {
				t.Fatal(err)
			}
		}
	}
	aMap := characteristic("ASAM.C.MAP.STD_AXIS.STD_AXIS")
	listed := func(b *Browser, name string) int {
		for i := 0; i < b.listLength(); i++ {
			if row, _ := listRow(b, i); row == name {
				return i
			}
		}
		t.Fatalf("the list has no entry %q", name)
		return -1
	}

	// a map with its values and its chart
	b, save := open(dark(Theme()), desktop)
	d := loadInto(t, b, demo)
	b.search.SetText("map")
	b.navigate(d, aMap)
	save("desktop")

	// the edit mode after a change, in the light colours
	b, save = open(light(Theme()), desktop)
	d = loadInto(t, b, demo)
	b.setEditing(true)
	b.navigate(d, aMap)
	b.values.table.Select(widget.TableCellID{Row: 1, Col: 2})
	b.values.input.SetText("105")
	b.values.submit()
	save("edit")

	// two data sets that differ in one value
	b, save = open(dark(Theme()), desktop)
	loadInto(t, b, model.Files{A2L: demo.A2L, Data: demo.Data})
	second := loadInto(t, b, model.Files{A2L: demo.A2L, Data: demo.Data})
	if err := second.SetValue(aMap, 6, "105", model.Physical); err != nil {
		t.Fatal(err)
	}
	b.dataChanged("")
	chooseInMenu(t, b, textCompare)
	test.Tap(b.different)
	b.list.Select(listed(b, aMap.Name))
	save("compare")

	// a phone: the search, an element with its chart, a message
	b, save = open(dark(theme.DefaultTheme()), phone)
	d = loadInto(t, b, demo)
	test.Tap(b.pages)
	b.search.SetText("curve")
	save("phone-search")
	b.list.Select(listed(b, "ASAM.C.CURVE.STD_AXIS"))
	if !b.values.chart.Visible() {
		test.Tap(b.values.chartButton)
	}
	save("phone-element")
	b, save = open(dark(theme.DefaultTheme()), phone)
	loadInto(t, b, model.Files{A2L: demoDir + "ASAP2_Demo_V171_allKeywords.a2l", Data: demo.Data})
	save("phone-message")
	_ = d

	// a service of diagnostic data and a PDU of an AUTOSAR description
	for _, dir := range []string{odxDir, arxmlDir} {
		if _, err := os.Stat(dir); err != nil {
			t.Skip("the test files of the libraries are not next to this repository")
		}
	}
	b, save = open(dark(Theme()), desktop)
	d = loadInto(t, b, model.Files{ODX: []string{odxDir}})
	b.search.SetText("ReadTemp")
	b.navigate(d, model.Ref{Kind: "DIAG-SERVICE", Name: "/BV_Demo/BV_Demo/ReadTemp"})
	save("diagnostic")
	b, save = open(dark(Theme()), desktop)
	d = loadInto(t, b, model.Files{ARXML: []string{arxmlDir}})
	if note := b.win.Canvas().Overlays().Top(); note != nil {
		note.Hide() // the test files hold three links that lead nowhere
	}
	b.search.SetText("EngineAux")
	b.navigate(d, model.Ref{Kind: "I-SIGNAL-I-PDU", Name: "/Demo/Pdus/EngineAux"})
	save("autosar")
}
