package model

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The names of the object that only one of the two modules of
// twoModules holds. Both lie at the same address of the data file.
var (
	onlyInFirst  = Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"}
	onlyInSecond = Ref{"CHARACTERISTIC", "ONLY.IN.THE.SECOND"}
)

// twoModules writes the demo description file with its module twice and
// returns the path. In the second module one object has another name.
func twoModules(t testing.TB) string {
	t.Helper()
	needDemo(t)
	text, err := os.ReadFile(demoA2L)
	if err != nil {
		t.Fatal(err)
	}
	s := string(text)
	begin, end := strings.Index(s, "/begin MODULE"), strings.LastIndex(s, "/end MODULE")+len("/end MODULE")
	second := strings.Replace(s[begin:end], onlyInFirst.Name, onlyInSecond.Name, -1)
	second = strings.Replace(second, "/begin MODULE Example", "/begin MODULE Other", 1)
	if !strings.Contains(second, "/begin MODULE Other") {
		t.Fatal("the module of the demo is not named Example any more")
	}
	path := filepath.Join(t.TempDir(), "two_modules.a2l")
	if err := os.WriteFile(path, []byte(s[:end]+"\r\n"+second+s[end:]), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// A data set shows one module of its description file, the first one
// after loading, and says that there are more.
func TestFirstModuleIsShown(t *testing.T) {
	d := load(t, Files{A2L: twoModules(t), Data: demoHex})
	if got := d.Modules(); !reflect.DeepEqual(got, []string{"Example", "Other"}) || d.Module() != 0 {
		t.Fatalf("modules %q, shown %d", got, d.Module())
	}
	want := []Message{{Warning, "Description file: it holds 2 modules. Shown is module 1, Example; the choice of the module is below the title."}}
	if got := d.General(); !reflect.DeepEqual(got, want) {
		t.Errorf("general messages %+v, want %+v", got, want)
	}
	if !d.Has(onlyInFirst) || d.Has(onlyInSecond) {
		t.Errorf("object of the first module: %v, of the second: %v", d.Has(onlyInFirst), d.Has(onlyInSecond))
	}
	one := load(t, Files{A2L: demoA2L, Data: demoHex})
	if got := one.Modules(); !reflect.DeepEqual(got, []string{"Example"}) || len(one.General()) != 0 {
		t.Errorf("the demo: modules %q, general messages %+v", got, one.General())
	}
	if none := load(t, Files{Data: demoHex}); none.Modules() != nil || none.SelectModule(0) == nil {
		t.Errorf("a data file alone: modules %q", none.Modules())
	}
}

// Another module is shown with its elements, values and messages, found
// by the search, and the first one comes back as it was.
func TestSelectModule(t *testing.T) {
	d := load(t, Files{A2L: twoModules(t), Data: demoHex})
	first := load(t, Files{A2L: demoA2L, Data: demoHex})
	if err := d.SelectModule(1); err != nil {
		t.Fatal(err)
	}
	if d.Module() != 1 || d.Has(onlyInFirst) || !d.Has(onlyInSecond) {
		t.Fatalf("shown %d, object of the first module: %v, of the second: %v", d.Module(), d.Has(onlyInFirst), d.Has(onlyInSecond))
	}
	if got := shown(t, d, onlyInSecond, 0, Physical); got != "20" {
		t.Errorf("the object of the second module reads %q", got)
	}
	// the first hit: other objects have names that begin with this one
	if hits := d.Filter(ask(strings.ToLower(onlyInSecond.Name))); len(hits) == 0 || d.Entries()[hits[0]].Ref != onlyInSecond {
		t.Errorf("the search finds %d entries for the object of the second module, and not this one first", len(hits))
	}
	if hits := d.Filter(ask(strings.ToLower(onlyInFirst.Name))); len(hits) != 0 {
		t.Errorf("the search finds the object of the first module %d times", len(hits))
	}
	if general := texts(d.General()); len(general) != 1 || !strings.Contains(general[0], "Shown is module 2, Other;") {
		t.Errorf("general messages %q", general)
	}
	if len(d.Entries()) != len(first.Entries()) {
		t.Errorf("%d entries, the module alone has %d", len(d.Entries()), len(first.Entries()))
	}
	errorsNow, warningsNow := d.Affected()
	if e, w := first.Affected(); errorsNow != e || warningsNow != w {
		t.Errorf("%d elements with errors and %d with warnings, the module alone has %d and %d", errorsNow, warningsNow, e, w)
	}
	// every link of the shown module leads to one of its elements
	detail, ok := d.Detail(onlyInSecond)
	if !ok {
		t.Fatal("no detail of the object of the second module")
	}
	links := 0
	for _, row := range detail.Rows {
		if row.Link != nil {
			links++
			if !d.Has(*row.Link) {
				t.Errorf("link to %v, which the module does not hold", *row.Link)
			}
		}
	}
	if links == 0 {
		t.Error("the object of the second module has no links")
	}

	if err := d.SelectModule(0); err != nil {
		t.Fatal(err)
	}
	if d.Module() != 0 || !d.Has(onlyInFirst) || d.Has(onlyInSecond) {
		t.Errorf("back in the first module: shown %d, its object %v, the other %v", d.Module(), d.Has(onlyInFirst), d.Has(onlyInSecond))
	}
	if err := d.SelectModule(2); err == nil || d.Module() != 0 {
		t.Errorf("a module the file does not have: %v, shown %d", err, d.Module())
	}
	if err := d.SelectModule(-1); err == nil {
		t.Error("module -1 is accepted")
	}
}

// The data file belongs to all modules: a change made in one module shows
// in the other, and can be taken back from there.
func TestChangesStayWithTheModule(t *testing.T) {
	d := load(t, Files{A2L: twoModules(t), Data: demoHex})
	original := image(d)
	if err := d.SetValue(onlyInFirst, 0, "33", Physical); err != nil {
		t.Fatal(err)
	}
	if err := d.SelectModule(1); err != nil {
		t.Fatal(err)
	}
	if got := shown(t, d, onlyInSecond, 0, Physical); got != "33" {
		t.Errorf("the changed value reads %q in the other module", got)
	}
	if !d.CanUndo() || d.Changes() != 1 || !d.Unexported() {
		t.Errorf("after the change of module: undo %v, %d changes, unexported %v", d.CanUndo(), d.Changes(), d.Unexported())
	}
	if c, ok := d.Undo(); !ok || c.Ref != onlyInFirst {
		t.Errorf("undo: %v, %+v", ok, c.Ref)
	}
	if got := shown(t, d, onlyInSecond, 0, Physical); got != "20" || !reflect.DeepEqual(image(d), original) {
		t.Errorf("after undo the value reads %q", got)
	}
	if _, ok := d.Redo(); !ok {
		t.Error("no redo")
	}
	if err := d.SelectModule(0); err != nil {
		t.Fatal(err)
	}
	if got := shown(t, d, onlyInFirst, 0, Physical); got != "33" || d.Changes() != 1 {
		t.Errorf("back in the first module the value reads %q, %d changes", got, d.Changes())
	}
}
