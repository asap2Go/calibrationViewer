package model

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func commonNamed(list []Common, name string) *Common {
	for i := range list {
		if list[i].Name == name {
			return &list[i]
		}
	}
	return nil
}

func viewFrom(views []ValueView, source string) *ValueView {
	for i := range views {
		if views[i].Source == source {
			return &views[i]
		}
	}
	return nil
}

func TestSources(t *testing.T) {
	whole := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	described := load(t, Files{A2L: demoA2L})
	values := load(t, Files{CDF: demoCDF})
	bytes := load(t, Files{Data: demoHex})
	sets := []*Dataset{whole, described, values, bytes}
	var got []string
	for _, s := range Sources(sets, []string{"a", "b", "c", "d"}, []string{"[1]", "[2]", "[3]", "[4]"}) {
		got = append(got, s.Label+" / "+s.Short)
	}
	// a description alone and a data file alone hold no values of objects
	if want := []string{"a, data file / [1] data file", "a, CDF file / [1] CDF file", "c / [3]"}; !reflect.DeepEqual(got, want) {
		t.Errorf("sources: %q", got)
	}
	// one data set needs no mark, and without marks the labels are used
	if s := Sources(sets[:1], []string{"a"}, []string{""}); s[0].Short != "data file" || s[1].Short != "CDF file" {
		t.Errorf("without mark: %q, %q", s[0].Short, s[1].Short)
	}
	if s := Sources(sets[2:3], []string{"c"}, nil); s[0].Short != "c" {
		t.Errorf("without marks: %q", s[0].Short)
	}
}

// The data file and the CDF file of the demo are two sources of the same
// objects, and they do not agree everywhere.
func TestCompareSourcesOfOneDataset(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	sources := Sources([]*Dataset{d}, []string{"demo"}, nil)
	list := Comparable(sources)
	if len(list) != 86 {
		t.Fatalf("%d objects in both sources", len(list))
	}
	for i := 1; i < len(list); i++ {
		if list[i-1].Name >= list[i].Name {
			t.Fatalf("not sorted: %s before %s", list[i-1].Name, list[i].Name)
		}
	}
	if c := commonNamed(list, "ASAM.C.MAP.STD_AXIS.STD_AXIS"); c == nil || c.Differs || c.Description != "Map with 2x standard axis" {
		t.Errorf("a map that is the same: %+v", c)
	}
	// a verbal conversion: the data file gives the text the CDF file holds
	if c := commonNamed(list, "ASAM.C.SCALAR.SWORD.TAB_VERB_DEFAULT_VALUE"); c == nil || c.Differs {
		t.Errorf("a text of a conversion: %+v", c)
	}
	if c := commonNamed(list, "ASAM.C.ASCII.UBYTE.NUMBER_42"); c == nil || c.Differs {
		t.Errorf("a text object: %+v", c)
	}
	if c := commonNamed(list, "ASAM.C.SCALAR.FLOAT32_IEEE.IDENTICAL"); c == nil || !c.Differs {
		t.Errorf("a scalar that differs: %+v", c)
	}
	different := FilterCommon(list, "", true)
	if len(different) == 0 || len(different) >= len(list) {
		t.Errorf("%d of %d differ", len(different), len(list))
	}
	for _, i := range different {
		if !list[i].Differs {
			t.Errorf("%s listed as different", list[i].Name)
		}
	}
	if got := FilterCommon(list, "MAP std_axis", false); len(got) == 0 || len(got) >= len(list) {
		t.Errorf("search: %d", len(got))
	} else {
		for _, i := range got {
			if text := strings.ToLower(list[i].Name + " " + list[i].Description); !strings.Contains(text, "map") || !strings.Contains(text, "std_axis") {
				t.Errorf("found %s", list[i].Name)
			}
		}
	}

	detail, views, ok := Compare(sources, "ASAM.C.MAP.STD_AXIS.STD_AXIS")
	if !ok || detail.Ref != (Ref{KindComparison, "ASAM.C.MAP.STD_AXIS.STD_AXIS"}) || detail.Description != "Map with 2x standard axis" {
		t.Fatalf("comparison: %v, %+v", ok, detail.Ref)
	}
	if r := findRow(detail.Rows, "demo, data file"); r == nil || !strings.HasPrefix(r.Value, "MAP, 4 x 5, SWORD") {
		t.Errorf("row of the first source: %+v", r)
	}
	// the last row says how the second source differs from the first
	if r := detail.Rows[len(detail.Rows)-1]; r.Name != "demo, CDF file" || r.Value != "all 20 values are equal" {
		t.Errorf("row of the difference: %+v", r)
	}
	if h := findRow(detail.Rows, "Compared with demo, data file"); h == nil || !h.Heading {
		t.Errorf("heading: %+v", h)
	}
	if len(views) != 3 || views[1].Source != "demo, data file" || views[2].Source != "demo, CDF file" {
		t.Fatalf("views: %d", len(views))
	}
	changes := viewFrom(views, "Changes from demo data file to demo CDF file")
	if changes == nil || changes.Summary != "All 20 values are equal" || changes.Internal || changes.Edit != NoEdit {
		t.Fatalf("changes: %+v", changes)
	}
	// nothing changed: the values as they are, and no cell with an old value
	g := changes.Grid(Physical, nil)
	const legend = "[X across, Y down. Struck through: demo data file, after it: demo CDF file]"
	if got, want := gridText(g, 2, 3), []string{legend + " 1 2 3", "red 0 1 2", "orange 4 5 6"}; !reflect.DeepEqual(got, want) {
		t.Errorf("table of the changes: %q", got)
	}
	if g.Old == nil || g.Old(1, 2) != "" || g.Old(-1, 0) != "" || g.Old(0, -1) != "" || g.Old(-1, -1) != "" {
		t.Error("an old value where nothing changed")
	}
	// the views of the sources cannot be edited from the comparison
	for _, v := range views {
		if v.Edit != NoEdit {
			t.Errorf("%s can be edited", v.Source)
		}
	}

	_, views, _ = Compare(sources, "ASAM.C.SCALAR.FLOAT32_IEEE.IDENTICAL")
	if g := views[0].Grid(Physical, nil); !strings.HasPrefix(views[0].Summary, "Different, largest difference ") || g.Old(0, 0) == "" || g.Old(0, 0) == g.Cell(0, 0) {
		t.Errorf("a scalar: %q, %q after %q", views[0].Summary, g.Cell(0, 0), g.Old(0, 0))
	}
	// the points of an axis differ: both are written
	_, views, _ = Compare(sources, "ASAM.C.CURVE.RES_AXIS")
	if g := views[0].Grid(Physical, nil); !strings.HasSuffix(views[0].Summary, "of the X axis differ") || g.Old(-1, 1)+g.Old(-1, 2) == "" || g.Old(-1, 1) == g.ColHeader(1) || g.Old(0, 1) != "" {
		t.Errorf("axis points: %q, headers %q after %q, %q after %q", views[0].Summary, g.ColHeader(1), g.Old(-1, 1), g.ColHeader(2), g.Old(-1, 2))
	}
	_, views, _ = Compare(sources, "ASAM.C.ASCII.UBYTE.NUMBER_42")
	if g := views[0].Grid(Physical, nil); views[0].Summary != "Equal" || g.Rows*g.Cols != 1 || g.Cell(0, 0) != "ASAM Test" || g.Old(0, 0) != "" {
		t.Errorf("a text: %+v", views[0])
	}
	// sizes that do not fit: no table, but the sources can still be looked at
	_, views, _ = Compare(sources, "ASAM.C.AXIS_PTS.RESCALE")
	if !strings.HasPrefix(views[0].Message, "Not comparable: the sizes differ") || views[0].HasGrid() || !views[1].HasGrid() {
		t.Errorf("unlike sizes: %+v", views[0])
	}

	if _, _, ok := Compare(sources, "ASAM.M.SCALAR.UBYTE.IDENTICAL"); ok {
		t.Error("a measurement was compared")
	}
	if _, _, ok := Compare(sources[:1], "ASAM.C.MAP.STD_AXIS.STD_AXIS"); ok {
		t.Error("compared within one source")
	}
}

// Two data sets of the same description: nothing differs until a value
// is changed in one of them.
func TestCompareDatasets(t *testing.T) {
	first := load(t, Files{A2L: demoA2L, Data: demoHex})
	second := load(t, Files{A2L: demoA2L, Data: demoHex})
	sets, labels := []*Dataset{first, second}, []string{"demo", "demo (2)"}
	list := Comparable(Sources(sets, labels, nil))
	if len(list) == 0 || len(FilterCommon(list, "", true)) != 0 {
		t.Fatalf("%d objects, %d differ", len(list), len(FilterCommon(list, "", true)))
	}
	// only what has values is compared
	for _, c := range list {
		if first.calibrationObject(c.Name) == nil {
			t.Fatalf("%s is no calibration object", c.Name)
		}
	}

	m := Ref{"CHARACTERISTIC", "ASAM.C.MAP.STD_AXIS.STD_AXIS"}
	if err := second.SetValue(m, 6, "105", Physical); err != nil { // 6 before
		t.Fatal(err)
	}
	ascii := Ref{"CHARACTERISTIC", "ASAM.C.ASCII.UBYTE.NUMBER_42"}
	if err := second.SetString(ascii, "Changed"); err != nil {
		t.Fatal(err)
	}
	sources := Sources(sets, labels, nil)
	list = Comparable(sources)
	var different []string
	for _, i := range FilterCommon(list, "", true) {
		different = append(different, list[i].Name)
	}
	// with the map, the maps calculated from it and the one at the same
	// address have changed
	want := []string{ascii.Name, "ASAM.C.DEPENDENT.MAP_1", "ASAM.C.DEPENDENT.MAP_2", "ASAM.C.DEPENDENT.MAP_3", m.Name, m.Name + ".DISCRETE"}
	if !reflect.DeepEqual(different, want) {
		t.Errorf("different after two changes: %q", different)
	}

	detail, views, ok := Compare(sources, m.Name)
	if !ok || len(views) != 3 {
		t.Fatalf("comparison: %v, %d views", ok, len(views))
	}
	if r := detail.Rows[len(detail.Rows)-1]; r.Name != "demo (2)" || r.Value != "1 of 20 values differ, largest difference 99" {
		t.Errorf("row of the difference: %+v", r)
	}
	changes := views[0]
	if changes.Source != "Changes from demo to demo (2)" || changes.Summary != "1 of 20 values differ, largest difference 99" {
		t.Errorf("changes: %q, %q", changes.Source, changes.Summary)
	}
	// the cell that changed has the new value, and the old one with it
	g := changes.Grid(Physical, nil)
	const legend = "[X across, Y down. Struck through: demo, after it: demo (2)]"
	if got, want := gridText(g, 2, 4), []string{legend + " 1 2 3 4", "red 0 1 2 3", "orange 4 5 105 7"}; !reflect.DeepEqual(got, want) {
		t.Errorf("table of the changes: %q", got)
	}
	if g.Old(1, 2) != "6" || g.Old(1, 1) != "" || g.Old(0, 0) != "" || g.Old(-1, 2) != "" || g.Old(1, -1) != "" {
		t.Errorf("old values: %q in the changed cell, %q next to it", g.Old(1, 2), g.Old(1, 1))
	}
	// the other way round old and new change places
	_, views, _ = Compare(Sources([]*Dataset{second, first}, []string{"changed", "original"}, nil), m.Name)
	if g := views[0].Grid(Physical, nil); views[0].Source != "Changes from changed to original" || g.Cell(1, 2) != "6" || g.Old(1, 2) != "105" {
		t.Errorf("turned: %q, %q after %q", views[0].Source, g.Cell(1, 2), g.Old(1, 2))
	}

	_, views, _ = Compare(sources, ascii.Name)
	if g := views[0].Grid(Physical, nil); views[0].Summary != "Different" || g.Cell(0, 0) != "Changed" || g.Old(0, 0) != "ASAM Test" {
		t.Errorf("texts: %q, %q after %q", views[0].Summary, g.Cell(0, 0), g.Old(0, 0))
	}

	// three sources: every further one is compared with the first, and
	// named by its mark; a difference that exists is shown before one
	// that shows nothing
	third := load(t, Files{CDF: demoCDF})
	three := Sources([]*Dataset{first, third, second}, []string{"first", "third", "second"}, []string{"[1]", "[2]", "[3]"})
	detail, views, _ = Compare(three, m.Name)
	var sources3 []string
	for _, v := range views {
		sources3 = append(sources3, v.Source)
	}
	if want := []string{"Changes from [1] to [3]", "Changes from [1] to [2]", "first", "third", "second"}; !reflect.DeepEqual(sources3, want) {
		t.Errorf("views of three sources: %q", sources3)
	}
	if r := findRow(detail.Rows, "third"); r == nil || r.Value != "MAP, 4 x 5, unit hours" {
		t.Errorf("row of the third source: %+v", r)
	}

	second.Undo()
	second.Undo()
	if n := len(FilterCommon(Comparable(Sources(sets, labels, nil)), "", true)); n != 0 {
		t.Errorf("%d differ after undo", n)
	}
}

// An object that cannot be read in either data set is not a difference
// between them.
func TestCompareUnreadable(t *testing.T) {
	files := Files{A2L: demoDir + "ASAP2_Demo_V171_allKeywords.a2l", Data: demoHex}
	first, second := load(t, files), load(t, files)
	sources := Sources([]*Dataset{first, second}, []string{"a", "b"}, nil)
	list := Comparable(sources)
	if n := len(FilterCommon(list, "", true)); len(list) == 0 || n != 0 {
		t.Errorf("%d of %d objects differ between a data set and itself", n, len(list))
	}
	unreadable := ""
	for _, c := range list {
		for _, m := range first.Messages(*first.calibrationObject(c.Name)) {
			if m.Severity == Error {
				unreadable = c.Name
			}
		}
	}
	if unreadable == "" {
		t.Fatal("the data set has no object with an error")
	}
	detail, views, ok := Compare(sources, unreadable)
	if !ok || len(views) != 3 || views[0].Message != "Neither source has values. Choose a source to see what it holds." || views[1].Message == "" {
		t.Errorf("%s: %v, %+v", unreadable, ok, views)
	}
	if r := detail.Rows[len(detail.Rows)-1]; r.Value != "neither source has values" {
		t.Errorf("row of the difference: %+v", r)
	}
	// one of them readable would be a difference
	whole := "text"
	held, none := content{values: []item{{text: whole, isText: true}}}, content{failed: "no values"}
	if x := compare(&held, &none); !x.differs() || x.String() != "not comparable: one source has no values" {
		t.Errorf("one source without values: %q", x.String())
	}
}

// Values are written with the decimal places of their format, unless
// those would show a change as none.
func TestChangeFormat(t *testing.T) {
	old, changed := Source{Short: "old"}, Source{Short: "new"}
	a := content{values: []item{{number: 1.234}, {number: 1.2}, {number: 5}}, dims: []int{3}, decimals: 1}
	b := content{values: []item{{number: 1.239}, {number: 1.7}, {number: 5}}, dims: []int{3}, decimals: 1}
	x := compare(&a, &b)
	v := changeView(&old, &changed, &a, &b, x)
	g := v.Grid(Physical, nil)
	got := []string{g.Old(0, 0), g.Cell(0, 0), g.Old(0, 1), g.Cell(0, 1), g.Old(0, 2), g.Cell(0, 2)}
	if want := []string{"1.234", "1.239", "1.2", "1.7", "", "5.0"}; !reflect.DeepEqual(got, want) {
		t.Errorf("old and new: %q", got)
	}
	if v.Summary != "2 of 3 values differ, largest difference 0.5" || g.Legend != "Index across. Struck through: old, after it: new" {
		t.Errorf("%q, %q", v.Summary, g.Legend)
	}
}

func TestSameNumber(t *testing.T) {
	inf, nan := math.Inf(1), math.NaN()
	for _, c := range []struct {
		a, b float64
		same bool
	}{
		{1, 1, true}, {0, 0, true}, {0.1 + 0.2, 0.3, true}, {1e-20, 1.0000000001e-20, true},
		{1, 1.000001, false}, {0, 1e-300, false}, {-1, 1, false},
		{nan, nan, true}, {nan, 1, false}, {inf, inf, true}, {inf, -inf, false}, {inf, 1e308, false},
	} {
		if got := sameNumber(c.a, c.b); got != c.same {
			t.Errorf("%v and %v: %v", c.a, c.b, got)
		}
	}
	if !reflect.DeepEqual(shape([]int{1, 8, 1}), []int{8}) || shape([]int{1}) != nil {
		t.Error("shape")
	}
}
