package ui

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

const (
	onlyInFirst  = "ASAM.C.SCALAR.UBYTE.IDENTICAL"
	onlyInSecond = "ONLY.IN.THE.SECOND"
	inBoth       = "ASAM.C.SCALAR.FLOAT32_IEEE.IDENTICAL"
)

// twoModules writes the demo description file with its module twice and
// returns the path. In the second module, Other, one object has another
// name.
func twoModules(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(demo.A2L)
	if err != nil {
		t.Skip("the demo files of calibrationReader are not next to this repository")
	}
	s := string(text)
	begin, end := strings.Index(s, "/begin MODULE"), strings.LastIndex(s, "/end MODULE")+len("/end MODULE")
	second := strings.Replace(s[begin:end], onlyInFirst, onlyInSecond, -1)
	second = strings.Replace(second, "/begin MODULE Example", "/begin MODULE Other", 1)
	path := filepath.Join(t.TempDir(), "two_modules.a2l")
	if err := os.WriteFile(path, []byte(s[:end]+"\r\n"+second+s[end:]), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// inHistory reports whether the history holds an element of that name.
func inHistory(b *Browser, name string) bool {
	for _, v := range b.history {
		if v.ref.Name == name {
			return true
		}
	}
	return false
}

// A description file with several modules gets a choice below the title:
// the list, the search and the shown element follow it.
func TestModuleChoice(t *testing.T) {
	b, w := newBrowser(t)
	one := loadInto(t, b, demo)
	if b.moduleRow.Visible() {
		t.Error("a description file with one module has a choice of modules")
	}
	d := loadInto(t, b, model.Files{A2L: twoModules(t), Data: demo.Data})
	if !b.moduleRow.Visible() || !reflect.DeepEqual(b.moduleChoice.Options, []string{"1  Example", "2  Other"}) || b.moduleChoice.Selected != "1  Example" {
		t.Fatalf("the choice of modules: visible %v, %q, chosen %q", b.moduleRow.Visible(), b.moduleChoice.Options, b.moduleChoice.Selected)
	}
	capture(t, w, "modules_overview")

	// an element both modules hold stays, one only the first holds does not
	b.navigate(d, characteristic(onlyInFirst))
	b.navigate(d, characteristic(inBoth))
	b.moduleChoice.SetSelected("2  Other")
	if d.Module() != 1 || b.current != d || b.detail.Ref != characteristic(inBoth) || b.moduleChoice.Selected != "2  Other" {
		t.Fatalf("after choosing the second module: module %d, shown %v, chosen %q", d.Module(), b.detail.Ref, b.moduleChoice.Selected)
	}
	if inHistory(b, onlyInFirst) || !inHistory(b, inBoth) {
		t.Errorf("the history holds the object of the first module: %v, the shown one: %v", inHistory(b, onlyInFirst), inHistory(b, inBoth))
	}
	b.goBack() // to the overview, not to an element that is gone
	if b.detail.Kind != model.KindOverview || b.current != d {
		t.Errorf("back leads to %v", b.detail.Ref)
	}

	// the list and the search are those of the second module
	b.excluded[one] = true
	b.search.SetText(onlyInSecond)
	if len(b.hits) == 0 {
		t.Fatal("the search does not find the object of the second module")
	}
	b.list.Select(0)
	if b.detail.Ref != characteristic(onlyInSecond) || !b.moduleRow.Visible() {
		t.Fatalf("shown %v", b.detail.Ref)
	}
	capture(t, w, "modules_second")
	b.search.SetText(onlyInFirst)
	for i := range b.hits {
		if name, _ := listRow(b, i); name == onlyInFirst {
			t.Error("the search finds the object of the first module")
		}
	}
	b.search.SetText("")
	delete(b.excluded, one)

	// back in the first module the object of the second one is gone: the overview
	b.navigate(d, characteristic(onlyInSecond))
	b.moduleChoice.SetSelected("1  Example")
	if d.Module() != 0 || b.detail.Kind != model.KindOverview || inHistory(b, onlyInSecond) {
		t.Errorf("back in the first module: module %d, shown %v", d.Module(), b.detail.Ref)
	}

	// the other data set has no choice, and coming back shows it again
	b.navigate(one, characteristic(inBoth))
	if b.moduleRow.Visible() {
		t.Error("the data set with one module shows the choice")
	}
	b.navigate(d, characteristic(inBoth))
	if !b.moduleRow.Visible() || b.moduleChoice.Selected != "1  Example" {
		t.Errorf("the data set with two modules: visible %v, chosen %q", b.moduleRow.Visible(), b.moduleChoice.Selected)
	}

	// a comparison belongs to no module
	chooseInMenu(t, b, textCompare)
	if b.detail.Kind == model.KindComparison && b.moduleRow.Visible() {
		t.Error("a comparison shows the choice of modules")
	}
}

// Changes of values stay when another module is chosen, and are taken
// back from there: the data file is the same.
func TestModuleChoiceKeepsChanges(t *testing.T) {
	b, _ := newBrowser(t)
	d := loadInto(t, b, model.Files{A2L: twoModules(t), Data: demo.Data})
	b.navigate(d, characteristic(onlyInFirst))
	b.setEditing(true)
	b.values.onValue(0, "33", model.Physical)
	if d.Changes() != 1 {
		t.Fatalf("%d changes after one", d.Changes())
	}
	b.moduleChoice.SetSelected("2  Other")
	if !b.editing || d.Changes() != 1 || !d.CanUndo() {
		t.Fatalf("after the change of module: editing %v, %d changes", b.editing, d.Changes())
	}
	b.navigate(d, characteristic(onlyInSecond))
	if got := b.values.grid.Cell(0, 0); got != "33" {
		t.Errorf("the changed value reads %q in the other module", got)
	}
	b.undoChange() // its element is not in this module: the value still goes back
	if d.Changes() != 0 {
		t.Errorf("%d changes after undo", d.Changes())
	}
	b.navigate(d, characteristic(onlyInSecond))
	if got := b.values.grid.Cell(0, 0); got != "20" {
		t.Errorf("after undo the value reads %q", got)
	}
}

// The choice fits a phone.
func TestModuleChoiceOnAPhone(t *testing.T) {
	b, w := newBrowser(t)
	w.Resize(fyne.NewSize(360, 640))
	d := loadInto(t, b, model.Files{A2L: twoModules(t), Data: demo.Data})
	b.navigate(d, characteristic(inBoth))
	b.showDetail()
	if !b.compact || !b.moduleRow.Visible() || !fits(b.moduleRow) || !fits(b.content) {
		t.Errorf("compact %v, choice visible %v, inside the window %v", b.compact, b.moduleRow.Visible(), fits(b.moduleRow))
	}
	capture(t, w, "modules_phone")
	b.moduleChoice.SetSelected("2  Other")
	if d.Module() != 1 || b.onList || b.detail.Ref != characteristic(inBoth) {
		t.Errorf("after the choice: module %d, list shown %v, element %v", d.Module(), b.onList, b.detail.Ref)
	}
}
