package model

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/asap2Go/calibrationReader/v2/a2l"
)

// image returns a copy of all bytes of the data file as the data set
// holds them.
func image(d *Dataset) []byte {
	var out []byte
	for i := range d.memory.Segments {
		out = append(out, d.memory.Segments[i].Data...)
	}
	return out
}

// shown returns the cell of a value as the value table shows it.
func shown(t *testing.T, d *Dataset, r Ref, index int, mode Mode) string {
	t.Helper()
	views := d.Values(r)
	if len(views) == 0 || !views[0].HasGrid() {
		t.Fatalf("%v has no table", r)
	}
	g := views[0].Grid(mode, nil)
	return g.Cell(index/g.Cols, index%g.Cols)
}

func TestSetValueUndoRedo(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	original := image(d)
	scalar := Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"}
	dependent := Ref{"CHARACTERISTIC", "ASAM.C.DEPENDENT.REF_2.UWORD"}
	before := shown(t, d, dependent, 0, Physical)
	if d.CanUndo() || d.CanRedo() || d.Changes() != 0 || d.Unexported() || d.ChangeSummary() != "No changes" || !d.Editable() {
		t.Fatal("a fresh data set has changes")
	}

	if err := d.SetValue(scalar, 0, " 33 ", Physical); err != nil {
		t.Fatal(err)
	}
	if got := shown(t, d, scalar, 0, Physical); got != "33" {
		t.Errorf("after setting 33: %q", got)
	}
	// the values that are calculated from it follow in the same step
	after := shown(t, d, dependent, 0, Physical)
	if after == before {
		t.Errorf("the dependent value stayed %s", before)
	}
	if !d.CanUndo() || d.CanRedo() || d.Changes() != 1 || !d.Unexported() || d.ChangeSummary() != "1 change, not exported" {
		t.Errorf("after one change: undo %v, redo %v, %d changes", d.CanUndo(), d.CanRedo(), d.Changes())
	}
	changed := image(d)

	c, ok := d.Undo()
	if !ok || c.Ref != scalar || c.Text != "ASAM.C.SCALAR.UBYTE.IDENTICAL: 20 → 33" {
		t.Errorf("undone: %+v", c)
	}
	if !bytes.Equal(image(d), original) {
		t.Error("undo does not restore the data file byte for byte")
	}
	if shown(t, d, scalar, 0, Physical) != "20" || shown(t, d, dependent, 0, Physical) != before || d.Unexported() {
		t.Error("undo left something behind")
	}
	if c, ok := d.Redo(); !ok || c.Ref != scalar || !bytes.Equal(image(d), changed) {
		t.Error("redo does not make the change again")
	}
	if _, ok := d.Redo(); ok {
		t.Error("redo without anything to redo")
	}

	// a new change after an undo drops what was undone
	d.Undo()
	if err := d.SetValue(scalar, 0, "0x21", Decimal); err == nil {
		t.Error("a hexadecimal text was accepted as decimal value")
	}
	if err := d.SetValue(scalar, 0, "34", Decimal); err != nil {
		t.Fatal(err)
	}
	if d.CanRedo() || d.Changes() != 1 || shown(t, d, scalar, 0, Decimal) != "34" {
		t.Errorf("after a new change: redo %v, %d changes, value %s", d.CanRedo(), d.Changes(), shown(t, d, scalar, 0, Decimal))
	}
	// the same value again is no change
	if err := d.SetValue(scalar, 0, "34", Physical); err != nil || d.Changes() != 1 {
		t.Errorf("the same value: %v, %d changes", err, d.Changes())
	}
	d.Undo()
	if _, ok := d.Undo(); ok || !bytes.Equal(image(d), original) {
		t.Error("undo without anything to undo, or the image is not the original")
	}
}

func TestSetValueRefused(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	original := image(d)
	scalar := Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"}
	for name, c := range map[string]struct {
		ref   Ref
		index int
		text  string
		mode  Mode
		want  string // part of the message
	}{
		"not a number":       {scalar, 0, "twenty", Physical, "not a number"},
		"empty":              {scalar, 0, "", Physical, "not a number"},
		"outside the limits": {Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.SBYTE.IDENTICAL"}, 0, "-200", Physical, "outside the limits"},
		"too large for type": {scalar, 0, "256", Physical, ""},
		"no such value":      {scalar, 3, "1", Physical, "no value 3"},
		"hexadecimal mode":   {scalar, 0, "0x10", Hex, "physical or as decimal"},
		"unknown text":       {Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE"}, 0, "purple", Physical, ""},
		"a block of memory":  {Ref{KindMemory, d.Entries()[len(d.Entries())-1].Name}, 0, "1", Physical, "cannot be changed"},
		"no such element":    {Ref{"CHARACTERISTIC", "nothing"}, 0, "1", Physical, "There is no"},
		"a measurement":      {Ref{"MEASUREMENT", "ASAM.M.SCALAR.UBYTE.IDENTICAL"}, 0, "1", Physical, "cannot be changed"},
	} {
		err := d.SetValue(c.ref, c.index, c.text, c.mode)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
		if err != nil && strings.HasPrefix(err.Error(), "CHARACTERISTIC ") {
			t.Errorf("%s: the message repeats the element: %v", name, err)
		}
	}
	if d.Changes() != 0 || !bytes.Equal(image(d), original) {
		t.Error("a refused value changed something")
	}
	// without a data file nothing can be changed
	only := load(t, Files{A2L: demoA2L})
	if err := only.SetValue(scalar, 0, "1", Physical); err == nil || only.CanExport() || only.Editable() {
		t.Errorf("description file alone: %v", err)
	}
}

func TestSetValueKinds(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	original := image(d)

	// one cell of a map: the others stay
	m := Ref{"CHARACTERISTIC", "ASAM.C.MAP.STD_AXIS.STD_AXIS"}
	views := d.Values(m)
	g := views[0].Grid(Physical, nil)
	if views[0].Edit != EditCells || g.Index == nil || g.Index(2, 3) != 2*g.Cols+3 {
		t.Fatalf("map: edit %v, index %v", views[0].Edit, g.Index != nil)
	}
	index := g.Index(2, 3)
	var others []string
	for i := 0; i < g.Rows*g.Cols; i++ {
		if i != index {
			others = append(others, shown(t, d, m, i, Decimal))
		}
	}
	if err := d.SetValue(m, index, "-7,0", Physical); err != nil {
		t.Fatal(err)
	}
	var now []string
	for i := 0; i < g.Rows*g.Cols; i++ {
		if i != index {
			now = append(now, shown(t, d, m, i, Decimal))
		}
	}
	if shown(t, d, m, index, Physical) != "-7" || strings.Join(now, " ") != strings.Join(others, " ") {
		t.Errorf("map cell: %s, others %v", shown(t, d, m, index, Physical), now)
	}
	if c := d.done[len(d.done)-1]; !strings.HasPrefix(c.Text, "ASAM.C.MAP.STD_AXIS.STD_AXIS [11]: ") {
		t.Errorf("text of the change: %q", c.Text)
	}

	// a physical value with a conversion
	linear := Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.SWORD.LINEAR_MUL_2"}
	if err := d.SetValue(linear, 0, "10", Physical); err != nil || shown(t, d, linear, 0, Decimal) != "5" {
		t.Errorf("linear conversion: %v, internal %s", err, shown(t, d, linear, 0, Decimal))
	}
	// the text of a verbal conversion. The object lies at the address of
	// the one before, so it shows the value that was just written.
	verbal := Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE"}
	if shown(t, d, verbal, 0, Physical) != "green" {
		t.Fatalf("verbal value: %s", shown(t, d, verbal, 0, Physical))
	}
	if err := d.SetValue(verbal, 0, "red", Physical); err != nil || shown(t, d, verbal, 0, Physical) != "red" || shown(t, d, linear, 0, Decimal) != "2" {
		t.Errorf("verbal value: %v, now %s, the other object %s", err, shown(t, d, verbal, 0, Physical), shown(t, d, linear, 0, Decimal))
	}
	// axis points: a value is accepted, a break of their order is not
	axis := Ref{"AXIS_PTS", "ASAM.C.AXIS_PTS.UBYTE_8"}
	if shown(t, d, axis, 0, Physical) >= shown(t, d, axis, 1, Physical) && len(shown(t, d, axis, 0, Physical)) >= len(shown(t, d, axis, 1, Physical)) {
		t.Fatalf("the axis does not rise: %s, %s", shown(t, d, axis, 0, Physical), shown(t, d, axis, 1, Physical))
	}
	second := shown(t, d, axis, 1, Physical)
	if err := d.SetValue(axis, 0, second, Physical); err != nil || shown(t, d, axis, 0, Physical) != second {
		t.Errorf("axis point: %v", err)
	}
	if err := d.SetValue(axis, 0, "250", Physical); err == nil {
		t.Errorf("an axis point above all others was accepted: %s", shown(t, d, axis, 0, Physical))
	}

	// a text
	ascii := Ref{"CHARACTERISTIC", "ASAM.C.ASCII.UBYTE.NUMBER_42"}
	if v := d.Values(ascii); v[0].Edit != EditText || v[0].Text != "ASAM Test" {
		t.Fatalf("text: %+v", v[0])
	}
	if err := d.SetString(ascii, "changed"); err != nil || d.Values(ascii)[0].Text != "changed" {
		t.Errorf("text: %v, %q", err, d.Values(ascii)[0].Text)
	}
	if err := d.SetString(ascii, strings.Repeat("x", 43)); err == nil {
		t.Error("a text longer than the object was accepted")
	}
	if err := d.SetString(m, "text"); err == nil {
		t.Error("a text for a map was accepted")
	}
	// what cannot be changed says so
	if v := d.Values(Ref{"BLOB", "ASAM.C.BLOB.TRANSFORMER_TEST"}); len(v) == 0 || v[0].Edit != NoEdit {
		t.Errorf("BLOB: %+v", v)
	}

	for d.CanUndo() {
		d.Undo()
	}
	if !bytes.Equal(image(d), original) {
		t.Error("undoing everything does not give the original image")
	}
}

func TestExport(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	source, err := os.ReadFile(demoHex)
	if err != nil {
		t.Fatal(err)
	}
	if !d.CanExport() {
		t.Fatal("no export with a data file")
	}
	if got := d.ExportName(time.Date(2026, 12, 9, 21, 5, 7, 0, time.UTC)); got != "ASAP2_Demo_V171_changed_20261209_210507.hex" {
		t.Errorf("proposed name: %q", got)
	}
	scalar := Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UWORD.IDENTICAL"}
	if err := d.SetValue(scalar, 0, "400", Physical); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "changed.hex")
	records, err := d.Export(out)
	if err != nil || records != 1 {
		t.Fatalf("export: %d records, %v", records, err)
	}
	if d.Unexported() || d.ChangeSummary() != "1 change, exported" {
		t.Errorf("after the export: %q", d.ChangeSummary())
	}
	// the new file holds the change, and nothing else differs
	again, err := Load(Files{A2L: demoA2L, Data: out})
	if err != nil {
		t.Fatal(err)
	}
	if got := shown(t, again, scalar, 0, Physical); got != "400" || !bytes.Equal(image(again), image(d)) {
		t.Errorf("exported file: value %s", got)
	}
	written, _ := os.ReadFile(out)
	differing := 0
	a, b := strings.Split(string(source), "\n"), strings.Split(string(written), "\n")
	for i := range a {
		if i >= len(b) || a[i] != b[i] {
			differing++
		}
	}
	if len(a) != len(b) || differing != 1 {
		t.Errorf("%d of %d lines differ from the original", differing, len(a))
	}

	// a file that exists is never replaced: not the export, not the
	// original, not any other file
	if _, err := d.Export(out); err == nil || !strings.Contains(err.Error(), "never overwritten") {
		t.Errorf("export over the exported file: %v", err)
	}
	other := filepath.Join(dir, "notes.txt")
	os.WriteFile(other, []byte("keep me"), 0o644)
	if _, err := d.Export(other); err == nil {
		t.Error("export over another file")
	}
	if kept, _ := os.ReadFile(other); string(kept) != "keep me" {
		t.Errorf("the other file now holds %q", kept)
	}
	if _, err := d.Export(demoHex); err == nil {
		t.Error("export over the original")
	}
	if now, _ := os.ReadFile(demoHex); !bytes.Equal(now, source) {
		t.Error("the original data file was changed")
	}
	if now, _ := os.ReadFile(out); !bytes.Equal(now, written) {
		t.Error("the exported file was changed by a refused export")
	}
	// a folder that does not exist: nothing is left behind
	if _, err := d.Export(filepath.Join(dir, "missing", "x.hex")); err == nil {
		t.Error("export into a missing folder")
	}

	// a further change is not exported yet; undoing it is
	d.SetValue(scalar, 0, "401", Physical)
	if !d.Unexported() {
		t.Error("a change after the export counts as exported")
	}
	d.Undo()
	if d.Unexported() {
		t.Error("back at the exported state, the data set counts as changed")
	}
	d.Undo()
	if !d.Unexported() {
		t.Error("back at the original, although the exported file differs from it")
	}

	// S-records keep their format
	s := load(t, Files{A2L: demoA2L, Data: demoDir + "ASAP2_Demo_V171.s19"})
	if err := s.SetValue(scalar, 0, "400", Physical); err != nil {
		t.Fatal(err)
	}
	sOut := filepath.Join(dir, s.ExportName(time.Now()))
	if _, err := s.Export(sOut); err != nil || filepath.Ext(sOut) != ".s19" {
		t.Fatalf("S-record export: %v", err)
	}
	if again, err := Load(Files{A2L: demoA2L, Data: sOut}); err != nil || shown(t, again, scalar, 0, Physical) != "400" {
		t.Errorf("exported S-record file: %v", err)
	}
}

// Changing a value checks the data set again.
func TestMessagesAfterChange(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	errors, warnings := d.Affected()
	general := len(d.General())
	if err := d.SetValue(Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UWORD.IDENTICAL"}, 0, "400", Physical); err != nil {
		t.Fatal(err)
	}
	if e, w := d.Affected(); e != errors || w != warnings || len(d.General()) != general || d.Entries()[1].Severity != Warning {
		t.Errorf("after a change: %d errors, %d warnings, %d general", e, w, len(d.General()))
	}
	d.Undo()
	if e, w := d.Affected(); e != errors || w != warnings || len(d.General()) != general {
		t.Errorf("after undo: %d errors, %d warnings, %d general", e, w, len(d.General()))
	}
}

// An object that fails a check as it is can be put right one value at a
// time: the checks hold for the value that is changed, not for the others.
func TestSetValueOfWrongObject(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	original := image(d)
	// 48 240 4 66 0 0 8 192 255 255 with the limits 4 ... 210: five points
	// outside the limits, and neither rising nor falling
	axis := Ref{"AXIS_PTS", "ASAM_I_AXIS_PTS_UBYTE_8"}
	if len(d.Messages(axis)) != 2 {
		t.Fatalf("the axis is expected to have two warnings: %v", d.Messages(axis))
	}
	if err := d.SetValue(axis, 8, "200", Physical); err != nil {
		t.Fatalf("a correction was refused because of the other values: %v", err)
	}
	if got := shown(t, d, axis, 8, Physical); got != "200" || d.Changes() != 1 {
		t.Errorf("after the correction: %q, %d changes", got, d.Changes())
	}
	// the value that is changed is held to the limits, in both modes
	for _, c := range []struct {
		text string
		mode Mode
	}{{"250", Physical}, {"3", Physical}, {"211", Decimal}} {
		if err := d.SetValue(axis, 8, c.text, c.mode); err == nil || !strings.Contains(err.Error(), "outside the limits [4, 210]") {
			t.Errorf("%s: %v", c.text, err)
		}
	}
	if shown(t, d, axis, 8, Physical) != "200" || d.Changes() != 1 {
		t.Error("a refused value changed something")
	}
	// point by point until the axis is right; on the way it stays out of
	// order
	for i, text := range []string{"10", "20", "30", "40", "50", "60", "70", "80", "90", "100"} {
		if err := d.SetValue(axis, i, text, Physical); err != nil {
			t.Fatalf("point %d: %v", i, err)
		}
	}
	if len(d.Messages(axis)) != 0 {
		t.Errorf("the corrected axis still has messages: %v", d.Messages(axis))
	}
	// now it passes every check, and the library holds a change to all of
	// them again
	if err := d.SetValue(axis, 3, "95", Physical); err == nil || !strings.Contains(err.Error(), "not monotonic") {
		t.Errorf("a point out of order on an axis that is in order: %v", err)
	}
	for d.CanUndo() {
		d.Undo()
	}
	if !bytes.Equal(image(d), original) {
		t.Error("undo does not restore the data file byte for byte")
	}
}

// The same goes for values that are calculated from the changed one: a
// change is refused when it puts one of them outside its limits, not when
// one was outside them before.
func TestSetValueWithWrongDependents(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	// ARRAY_1 is X1 and ARRAY_2 is 2 * X1 of the input, both with the
	// limits -1000 ... 1000
	input := Ref{"CHARACTERISTIC", "ASAM.C.ARRAY.SWORD.MATRIX_DIM_3_4.ROW_DIR"}
	double := Ref{"CHARACTERISTIC", "ASAM.C.DEPENDENT.ARRAY_2"}
	if err := d.SetValue(input, 0, "600", Physical); err == nil || !strings.Contains(err.Error(), "depend on this one") {
		t.Fatalf("a value that puts a dependent value outside its limits: %v", err)
	}
	// a data file in which two dependent values are outside their limits
	values, err := d.module.ReadValues(input.Name, d.memory)
	if err != nil {
		t.Fatal(err)
	}
	values.Phys[0], values.Phys[1] = 600, 700
	loose := a2l.WriteOptions{IgnoreLimits: true}
	if err := d.module.WritePhys(input.Name, d.memory, values.Phys, loose); err != nil {
		t.Fatal(err)
	}
	if _, err := d.module.UpdateDependents(d.memory, []string{input.Name}, loose); err != nil {
		t.Fatal(err)
	}
	prepared := image(d)
	dependent := func(index int) float64 {
		v, err := d.module.ReadValues(double.Name, d.memory)
		if err != nil {
			t.Fatal(err)
		}
		return v.Phys[index]
	}
	if dependent(1) != 1400 {
		t.Fatalf("the prepared dependent value: %v", dependent(1))
	}
	// correcting one of them is not refused because of the other
	if err := d.SetValue(input, 0, "100", Physical); err != nil {
		t.Fatalf("a correction was refused because of another dependent value: %v", err)
	}
	if dependent(0) != 200 || dependent(1) != 1400 {
		t.Errorf("dependent values after the correction: %v, %v", dependent(0), dependent(1))
	}
	// a dependent value that was outside may stay outside
	if err := d.SetValue(input, 1, "650", Physical); err != nil || dependent(1) != 1300 {
		t.Errorf("a value whose dependent value stays outside: %v", err)
	}
	// one that was inside may not leave
	changed := image(d)
	if err := d.SetValue(input, 2, "800", Physical); err == nil || !strings.Contains(err.Error(), "outside the limits") {
		t.Errorf("a value that puts another dependent value outside: %v", err)
	}
	if !bytes.Equal(image(d), changed) || d.Changes() != 2 {
		t.Error("a refused value changed something")
	}
	d.Undo()
	d.Undo()
	if !bytes.Equal(image(d), prepared) {
		t.Error("undo does not restore the data file byte for byte")
	}
}
