package model

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/asap2Go/calibrationReader/v2/a2l"
)

// The tests use the demo files of the calibrationReader checkout next to
// this repository (see README).
const demoDir = "../../../calibrationReader/testing/"

var (
	demoA2L = demoDir + "ASAP2_Demo_V171.a2l"
	demoHex = demoDir + "ASAP2_Demo_V171.hex"
	demoCDF = demoDir + "ASAP2_Demo_V171.cdfx"
)

// needDemo skips a test when the demo files are not there.
func needDemo(t testing.TB) {
	t.Helper()
	if _, err := os.Stat(demoA2L); err != nil {
		t.Skip("the demo files of calibrationReader are not next to this repository")
	}
}

func load(t testing.TB, f Files) *Dataset {
	t.Helper()
	needDemo(t)
	d, err := Load(f)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// ask is the query for a search text within kinds of element; an empty
// kind is none.
func ask(text string, kinds ...string) Query {
	q := Query{Text: text}
	for _, kind := range kinds {
		if kind != "" {
			q.Kinds = append(q.Kinds, kind)
		}
	}
	return q
}

func kindCount(d *Dataset, kind string) int {
	for _, k := range d.Kinds() {
		if k.Kind == kind {
			return k.Count
		}
	}
	return 0
}

func findRow(rows []Row, name string) *Row {
	for i := range rows {
		if rows[i].Name == name {
			return &rows[i]
		}
	}
	return nil
}

// gridText returns the header row and the first rows of a grid, cells
// separated by blanks.
func gridText(g Grid, rows, cols int) []string {
	line := func(head string, cell func(c int) string) string {
		out := []string{head}
		for c := 0; c < g.Cols && c < cols; c++ {
			out = append(out, cell(c))
		}
		return strings.Join(out, " ")
	}
	out := []string{line("["+g.Legend+"]", g.ColHeader)}
	for r := 0; r < g.Rows && r < rows; r++ {
		r := r
		out = append(out, line(g.RowHeader(r), func(c int) string { return g.Cell(r, c) }))
	}
	return out
}

func TestSortFiles(t *testing.T) {
	f, err := SortFiles([]string{`C:\data\ecu.HEX`, "/data/ecu.a2l", "export.cdfx"})
	if err != nil || !reflect.DeepEqual(f, Files{A2L: "/data/ecu.a2l", Data: `C:\data\ecu.HEX`, CDF: "export.cdfx"}) {
		t.Errorf("%+v, %v", f, err)
	}
	if f, err := SortFiles([]string{"only.s19"}); err != nil || f.Data != "only.s19" {
		t.Errorf("%+v, %v", f, err)
	}
	for _, bad := range [][]string{nil, {"a.hex", "b.s19"}, {"a.a2l", "b.a2l"}, {"notes.txt"}} {
		if _, err := SortFiles(bad); err == nil {
			t.Errorf("%v was accepted", bad)
		}
	}
}

func TestGroupFiles(t *testing.T) {
	// one file of each kind is one data set, whatever the names
	got, err := GroupFiles([]string{"a.a2l", "b.hex", "c.cdfx"})
	if err != nil || !reflect.DeepEqual(got, []Files{{A2L: "a.a2l", Data: "b.hex", CDF: "c.cdfx"}}) {
		t.Errorf("%+v, %v", got, err)
	}
	// several of a kind are paired by folder and name
	got, err = GroupFiles([]string{"x/ecu1.a2l", "x/ECU2.hex", "x/ecu1.s19", "x/ecu2.a2l", "y/ecu1.a2l"})
	want := []Files{{A2L: "x/ecu1.a2l", Data: "x/ecu1.s19"}, {A2L: "x/ecu2.a2l", Data: "x/ECU2.hex"}, {A2L: "y/ecu1.a2l"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, %v", got, err)
	}
	for _, bad := range [][]string{nil, {"notes.txt"}, {"a.hex", "a.s19"}, {"a.a2l", "b.a2l", "c.txt"}} {
		if got, err := GroupFiles(bad); err == nil {
			t.Errorf("%v was accepted: %+v", bad, got)
		}
	}
}

func TestLoadCombinations(t *testing.T) {
	full := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	if full.Name != "ASAP2_Demo_V171" || len(full.Warnings) != 0 || !full.HasData() {
		t.Errorf("full data set: %q %v", full.Name, full.Warnings)
	}
	if kindCount(full, "CHARACTERISTIC") != 107 || kindCount(full, KindMemory) != 3 || kindCount(full, KindCDF) != 86 || kindCount(full, KindOverview) != 1 {
		t.Errorf("kinds of the full data set: %v", full.Kinds())
	}
	if e := full.Entries()[0]; e.Kind != KindOverview {
		t.Errorf("the overview is not the first entry: %v", e)
	}

	a2lOnly := load(t, Files{A2L: demoA2L})
	if a2lOnly.HasData() || kindCount(a2lOnly, "CHARACTERISTIC") != 107 || kindCount(a2lOnly, KindMemory) != 0 {
		t.Errorf("description only: %v", a2lOnly.Kinds())
	}
	if v := a2lOnly.Values(Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"}); len(v) != 0 {
		t.Errorf("values without a data file: %+v", v)
	}

	hexOnly := load(t, Files{Data: demoHex})
	if !reflect.DeepEqual(hexOnly.Kinds(), []KindCount{{KindMemory, 3}, {KindMessages, 1}, {KindOverview, 1}}) {
		t.Errorf("data file only: %v", hexOnly.Kinds())
	}

	cdfOnly := load(t, Files{CDF: demoCDF})
	if !reflect.DeepEqual(cdfOnly.Kinds(), []KindCount{{KindCDF, 86}, {KindMessages, 1}, {KindOverview, 1}}) {
		t.Errorf("CDF file only: %v", cdfOnly.Kinds())
	}

	if _, err := Load(Files{}); err == nil {
		t.Error("a data set without files was loaded")
	}
	if _, err := Load(Files{A2L: demoA2L, Data: demoDir + "missing.hex"}); err == nil || !strings.HasPrefix(err.Error(), "missing.hex: ") {
		t.Errorf("missing data file: %v", err)
	}
	// a file of the wrong kind is refused and nothing is loaded
	if _, err := Load(Files{A2L: demoHex}); err == nil || !strings.HasPrefix(err.Error(), "ASAP2_Demo_V171.hex: ") {
		t.Errorf("data file as description: %v", err)
	}
}

// The second demo description declares an EPK that the data file does not
// hold.
func TestEPKWarning(t *testing.T) {
	d := load(t, Files{A2L: demoDir + "ASAP2_Demo_V171_allKeywords.a2l", Data: demoHex})
	if !strings.Contains(strings.Join(d.Warnings, " | "), `the A2L expects the EPK "EPROM identifier test"`) {
		t.Fatalf("warnings: %q", d.Warnings)
	}
	det, _ := d.Detail(Ref{KindOverview, d.Name})
	if r := findRow(det.Rows, "EPK"); r == nil || r.Value != "DOES NOT MATCH" {
		t.Errorf("overview: %+v", r)
	}
	// the first demo description declares none
	det, _ = load(t, Files{A2L: demoA2L, Data: demoHex}).Detail(Ref{KindOverview, "ASAP2_Demo_V171"})
	if r := findRow(det.Rows, "EPK"); r == nil || !strings.Contains(r.Value, "declares no EPK") {
		t.Errorf("overview without EPK: %+v", r)
	}
}

// The overview shows what the description file says about itself outside
// its module: the versions of the format, the project and its header.
func TestOverviewOfDescriptionFile(t *testing.T) {
	d := load(t, Files{A2L: demoDir + "ASAP2_Demo_V171_allKeywords.a2l"})
	det, _ := d.Detail(Ref{KindOverview, d.Name})
	for name, want := range map[string]string{
		"ASAP2_VERSION": "1.71", "A2ML_VERSION": "1.31", "PROJECT": "ASAP2_Example", "Comment": "ASAP2 Example File",
		"VERSION": "V1.7.1", "PROJECT_NO": "P2016_09_AE_MCD_2MC_BS_V1_7_1_main", "MODULE": "Example",
	} {
		if r := findRow(det.Rows, name); r == nil || r.Value != want {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

// A row is one line. A text of several lines, as an annotation has them,
// gets one row for every line, and texts are shown without the quotation
// marks and escape sequences of the file.
func TestRowsOfTexts(t *testing.T) {
	d := load(t, Files{A2L: demoA2L})
	rows := d.propertyRows(nil, []a2l.Property{{Name: "ANNOTATION_TEXT", Value: "one\r\ntwo\n\nfour\r\n"}, {Name: "FORMAT", Value: "%5.1"}}, 2)
	want := []Row{{Depth: 2, Name: "ANNOTATION_TEXT", Value: "one"}, {Depth: 2, Value: "two"}, {Depth: 2}, {Depth: 2, Value: "four"}, {Depth: 2, Name: "FORMAT", Value: "%5.1"}}
	if !reflect.DeepEqual(rows, want) {
		t.Errorf("rows: %+v", rows)
	}
	det, _ := d.Detail(Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UWORD.IDENTICAL"})
	if r := findRow(det.Rows, "ANNOTATION_TEXT"); r == nil || r.Value != "Test the A2L annotation" {
		t.Errorf("the text of the annotation: %+v", r)
	}
}

func TestFilter(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	names := func(idx []int) []string {
		var out []string
		for _, i := range idx {
			out = append(out, d.Entries()[i].Kind+" "+d.Entries()[i].Name)
		}
		return out
	}
	if n := len(d.Filter(Query{})); n != len(d.Entries()) {
		t.Errorf("no filter: %d of %d", n, len(d.Entries()))
	}
	if n := len(d.Filter(ask("", "COMPU_METHOD"))); n != 19 {
		t.Errorf("by kind: %d", n)
	}
	// every word must occur, in any case, in the name or the description
	got := names(d.Filter(ask("cuboid com_axis", "CHARACTERISTIC")))
	if !reflect.DeepEqual(got, []string{"CHARACTERISTIC ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS"}) {
		t.Errorf("two words: %v", got)
	}
	if got := names(d.Filter(ask("RESCALE AXIS", "CHARACTERISTIC"))); len(got) == 0 {
		t.Error("nothing found by description")
	}
	// the element named like the query comes first, then those starting with it
	got = names(d.Filter(ask("ASAM.C.CURVE.COM_AXIS", "")))
	if len(got) < 5 || got[0] != "CHARACTERISTIC ASAM.C.CURVE.COM_AXIS" || got[1] != "CDF_INSTANCE ASAM.C.CURVE.COM_AXIS" ||
		got[2] != "CHARACTERISTIC ASAM.C.CURVE.COM_AXIS_2" || got[4] != "CHARACTERISTIC ASAM.C.DEPENDENT.CURVE_4" {
		t.Errorf("order: %v", got)
	}
	if got := d.Filter(ask("no such element anywhere", "")); len(got) != 0 {
		t.Errorf("found %v", names(got))
	}
	// several kinds at once, also together with the messages
	if n := len(d.Filter(ask("", "CHARACTERISTIC", "MEASUREMENT"))); n != 107+31 {
		t.Errorf("two kinds: %d", n)
	}
	both := Query{Kinds: []string{"CHARACTERISTIC", "MEASUREMENT"}, WithMessages: true}
	if with, all := len(d.Filter(both)), len(d.Filter(Query{WithMessages: true})); with == 0 || with >= all {
		t.Errorf("two kinds with messages: %d of %d", with, all)
	}
	for _, i := range d.Filter(both) {
		if e := d.Entries()[i]; e.Kind != "CHARACTERISTIC" || e.Severity == Fine {
			t.Errorf("listed with messages: %s %s, %v", e.Kind, e.Name, e.Severity)
		}
	}
}

func TestFilterAll(t *testing.T) {
	whole := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	values := load(t, Files{CDF: demoCDF})
	label := map[*Dataset]string{whole: "whole", values: "values"}
	names := func(hits []Hit) []string {
		var out []string
		for _, h := range hits {
			out = append(out, label[h.Dataset]+" "+h.Entry().Kind+" "+h.Entry().Name)
		}
		return out
	}
	// one data set: the list of that data set
	alone := FilterAll([]*Dataset{whole}, ask("curve", "CHARACTERISTIC"))
	if own := whole.Filter(ask("curve", "CHARACTERISTIC")); len(alone) != len(own) || len(own) == 0 {
		t.Fatalf("one data set: %d hits, %d entries", len(alone), len(own))
	} else {
		for i, h := range alone {
			if h.Dataset != whole || h.Index != own[i] {
				t.Fatalf("hit %d: %+v, entry %d", i, h, own[i])
			}
		}
	}
	// both: nothing is lost, each data set starts with its own two entries
	all := FilterAll([]*Dataset{whole, values}, Query{})
	if len(all) != len(whole.Entries())+len(values.Entries()) {
		t.Errorf("both: %d hits", len(all))
	}
	want := []string{"whole OVERVIEW ASAP2_Demo_V171", "whole MESSAGES ASAP2_Demo_V171", "values OVERVIEW ASAP2_Demo_V171", "values MESSAGES ASAP2_Demo_V171"}
	if got := names(all[:4]); !reflect.DeepEqual(got, want) {
		t.Errorf("the start of both: %q", got)
	}
	// the same object of both data sets stands together, the first data set first
	got := names(FilterAll([]*Dataset{whole, values}, ask("ASAM.C.CURVE.COM_AXIS")))
	want = []string{"whole CHARACTERISTIC ASAM.C.CURVE.COM_AXIS", "whole CDF_INSTANCE ASAM.C.CURVE.COM_AXIS", "values CDF_INSTANCE ASAM.C.CURVE.COM_AXIS",
		"whole CHARACTERISTIC ASAM.C.CURVE.COM_AXIS_2", "whole CDF_INSTANCE ASAM.C.CURVE.COM_AXIS_2", "values CDF_INSTANCE ASAM.C.CURVE.COM_AXIS_2"}
	if len(got) < len(want) || !reflect.DeepEqual(got[:len(want)], want) {
		t.Errorf("order over two data sets: %q", got)
	}
	if hits := FilterAll([]*Dataset{whole, values}, ask("", KindCDF)); len(hits) != 2*86 || hits[0].Entry().Name != hits[1].Entry().Name || hits[0].Dataset != whole || hits[1].Dataset != values {
		t.Errorf("CDF objects of both: %d", len(hits))
	}
	if hits := FilterAll(nil, Query{}); len(hits) != 0 {
		t.Errorf("no data set: %d hits", len(hits))
	}
}

func TestDetail(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	det, ok := d.Detail(Ref{"CHARACTERISTIC", "ASAM.C.MAP.COM_AXIS.FIX_AXIS"})
	if !ok || det.Description != "Map with 1x standard axis and 1x fix axis" {
		t.Fatalf("%v %q", ok, det.Description)
	}
	if r := findRow(det.Rows, "Deposit"); r == nil || r.Link == nil || *r.Link != (Ref{"RECORD_LAYOUT", "RL.FNC.SWORD.ROW_DIR"}) || r.Depth != 0 {
		t.Errorf("Deposit: %+v", r)
	}
	if r := findRow(det.Rows, "AXIS_PTS_REF"); r == nil || r.Depth != 1 || *r.Link != (Ref{"AXIS_PTS", "ASAM.C.AXIS_PTS.UBYTE_8"}) {
		t.Errorf("AXIS_PTS_REF: %+v", r)
	}
	if r := findRow(det.Rows, "Values in the CDF file"); r == nil || *r.Link != (Ref{KindCDF, "ASAM.C.MAP.COM_AXIS.FIX_AXIS"}) {
		t.Errorf("link to the CDF object: %+v", r)
	}
	// every link leads to an element of the data set
	for _, e := range d.Entries() {
		det, _ := d.Detail(e.Ref)
		for _, r := range det.Rows {
			if r.Link != nil && !d.Has(*r.Link) {
				t.Errorf("%v: link to %v, which does not exist", e.Ref, *r.Link)
			}
		}
	}

	// who uses an element
	det, _ = d.Detail(Ref{"AXIS_PTS", "ASAM.C.AXIS_PTS.UBYTE_8"})
	heading := findRow(det.Rows, "Referenced by 9 elements")
	if heading == nil || !heading.Heading {
		t.Fatalf("no heading for the references: %+v", det.Rows)
	}
	last := det.Rows[len(det.Rows)-1]
	if last.Link == nil || last.Depth != 1 || last.Name != last.Link.Kind || last.Value != last.Link.Name {
		t.Errorf("reference row: %+v", last)
	}

	// CDF objects lead back to the description and to their shared axis
	det, _ = d.Detail(Ref{KindCDF, "ASAM.C.MAP.COM_AXIS.FIX_AXIS"})
	if r := findRow(det.Rows, "Described by"); r == nil || *r.Link != (Ref{"CHARACTERISTIC", "ASAM.C.MAP.COM_AXIS.FIX_AXIS"}) {
		t.Errorf("Described by: %+v", r)
	}
	if r := findRow(det.Rows, "Axis points"); r == nil || *r.Link != (Ref{KindCDF, "ASAM.C.AXIS_PTS.UBYTE_8"}) {
		t.Errorf("Axis points: %+v", r)
	}

	det, _ = d.Detail(Ref{KindMemory, "0x00810000 - 0x0082FFFF"})
	if r := findRow(det.Rows, "Size"); r == nil || r.Value != "131,072 bytes" {
		t.Errorf("memory block: %+v", det.Rows)
	}
	if _, ok := d.Detail(Ref{"CHARACTERISTIC", "missing"}); ok {
		t.Error("an element that does not exist was found")
	}
}

func TestValuesFromDataFile(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})

	v := d.Values(Ref{"CHARACTERISTIC", "ASAM.C.MAP.COM_AXIS.FIX_AXIS"})
	if len(v) != 1 || v[0].Source != "Data file" || !v[0].Internal || !reflect.DeepEqual(v[0].Dims, []int{8, 3}) {
		t.Fatalf("map: %+v", v)
	}
	if v[0].Summary != "MAP, 8 x 3, SWORD, unit hours, limits -32268 ... 32267" {
		t.Errorf("summary: %q", v[0].Summary)
	}
	for mode, want := range map[Mode][]string{
		Physical: {`[X [hours] across, Y [hours] down] 0 1 2`, "1 1 2 3", "2 9 10 11"},
		Decimal:  {`[X across, Y down] 0 1 2`, "1 1 2 3", "2 9 10 11"},
		// the axis points are stored as SBYTE, the values as SWORD; the
		// second axis is not stored and has no bits to show
		Hex:    {`[X across, Y down] 0x00 0x01 0x02`, "1 0x0001 0x0002 0x0003", "2 0x0009 0x000A 0x000B"},
		Binary: {`[X across, Y down] 00000000 00000001 00000010`, "1 00000000 00000001 00000000 00000010 00000000 00000011", "2 00000000 00001001 00000000 00001010 00000000 00001011"},
	} {
		if got := gridText(v[0].Grid(mode, nil), 2, 3); !reflect.DeepEqual(got, want) {
			t.Errorf("map in mode %d: %q", mode, got)
		}
	}

	// physical values follow the display format, internal ones do not
	v = d.Values(Ref{"CHARACTERISTIC", "ASAM.C.CURVE.STD_AXIS"})
	if got := gridText(v[0].Grid(Physical, nil), 1, 3); !reflect.DeepEqual(got, []string{"[X [hours] across] -5 -1 2", "Value -3.000 -1.000 6.000"}) {
		t.Errorf("curve: %q", got)
	}
	if got := gridText(v[0].Grid(Hex, nil), 1, 3); !reflect.DeepEqual(got, []string{"[X across] 0xFB 0xFF 0x02", "Value 0xFFFD 0xFFFF 0x0006"}) {
		t.Errorf("curve in hex: %q", got)
	}

	// the planes of a cuboid are chosen by their axis point
	v = d.Values(Ref{"CHARACTERISTIC", "ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS"})
	if got := gridText(v[0].Grid(Physical, []int{1}), 1, 2); !reflect.DeepEqual(got, []string{`[X [hours] across, Y [hours] down] 0 1`, "1 32 31"}) {
		t.Errorf("second plane of the cuboid: %q", got)
	}
	if got := gridText(v[0].Grid(Physical, []int{99}), 1, 2); !reflect.DeepEqual(got, []string{`[X [hours] across, Y [hours] down] 0 1`, "1 8 7"}) {
		t.Errorf("a plane that does not exist: %q", got)
	}
	if a, b := v[0].PlaneLabel(2, 3, Physical), v[0].PlaneLabel(2, 3, Hex); a != "31" || b != "0x1F" {
		t.Errorf("plane labels: %q %q", a, b)
	}

	v = d.Values(Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"})
	if got := gridText(v[0].Grid(Binary, nil), 1, 1); !reflect.DeepEqual(got, []string{"[] Value", " 00010100"}) {
		t.Errorf("scalar: %q", got)
	}
	v = d.Values(Ref{"CHARACTERISTIC", "ASAM.C.ASCII.UBYTE.NUMBER_42"})
	if len(v) != 1 || v[0].Text != "ASAM Test" || v[0].HasGrid() {
		t.Errorf("text: %+v", v)
	}
	v = d.Values(Ref{"AXIS_PTS", "ASAM.C.AXIS_PTS.UBYTE_8"})
	if got := gridText(v[0].Grid(Physical, nil), 1, 3); !reflect.DeepEqual(got, []string{"[Index across] 0 1 2", " 0 1 2"}) {
		t.Errorf("axis points: %q", got)
	}
	// elements without values
	for _, r := range []Ref{{"COMPU_METHOD", "CM.IDENTICAL"}, {"MEASUREMENT", "ASAM.M.SCALAR.UBYTE.IDENTICAL"}, {KindOverview, d.Name}, {"CHARACTERISTIC", "missing"}} {
		if v := d.Values(r); len(v) != 0 {
			t.Errorf("%v has values: %+v", r, v)
		}
	}
}

// An object that the data file does not hold is reported, not skipped.
func TestValuesMissingInDataFile(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoDir + "ASAP2_Demo_V171_code.s19"})
	v := d.Values(Ref{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"})
	if len(v) != 1 || v[0].Message == "" || v[0].HasGrid() {
		t.Errorf("%+v", v)
	}
}

func TestValuesFromCDF(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	// both sources, the data file first
	v := d.Values(Ref{"CHARACTERISTIC", "ASAM.C.CUBOID.COM_AXIS.FIX_AXIS.STD_AXIS"})
	if len(v) != 2 || v[0].Source != "Data file" || v[1].Source != "CDF file" || v[1].Internal {
		t.Fatalf("%+v", v)
	}
	// the shared axis has its points in another object of the CDF file
	if got := gridText(v[1].Grid(Hex, []int{1}), 1, 2); !reflect.DeepEqual(got, []string{`[X [hours] across, Y [hours] down] 0 1`, "1 25 26"}) {
		t.Errorf("cuboid of the CDF file: %q", got)
	}
	if v[1].Summary != "CUBOID, 8 x 3 x 4, unit hours" || v[1].PlaneLabel(2, 3, Physical) != "31" {
		t.Errorf("%q %q", v[1].Summary, v[1].PlaneLabel(2, 3, Physical))
	}
	alone := load(t, Files{CDF: demoCDF})
	v = alone.Values(Ref{KindCDF, "ASAM.C.ASCII.UBYTE.NUMBER_42"})
	if len(v) != 1 || v[0].Text != "ASAM Test" {
		t.Errorf("text: %+v", v)
	}
	v = alone.Values(Ref{KindCDF, "ASAM.C.BLOB.TRANSFORMER_TEST"})
	if len(v) != 1 || v[0].Text != "00000001000000020000000300000232" {
		t.Errorf("BLOB: %+v", v)
	}
}

func TestMemoryDump(t *testing.T) {
	g := dumpGrid(0x1003, []byte("ABC\x00\xffxyz0123456789"))
	want := []string{
		"[Address down, offset across] 00 01 02 03 04 05 06 07 08 09 0A 0B 0C 0D 0E 0F Text",
		"0x00001000    41 42 43 00 FF 78 79 7A 30 31 32 33 34    ABC..xyz01234",
		"0x00001010 35 36 37 38 39            56789           ",
	}
	if got := gridText(g, 9, 17); !reflect.DeepEqual(got, want) {
		t.Errorf("%q", got)
	}
	d := load(t, Files{Data: demoHex})
	v := d.Values(Ref{KindMemory, "0x00810000 - 0x0082FFFF"})
	if len(v) != 1 || v[0].Summary != "131,072 bytes from 0x00810000" {
		t.Fatalf("%+v", v)
	}
	if g := v[0].Grid(Physical, nil); g.Rows != 8192 || g.RowHeader(1) != "0x00810010" || g.Cell(0, 0) != "14" {
		t.Errorf("rows %d, %q, %q", g.Rows, g.RowHeader(1), g.Cell(0, 0))
	}
}

// Units are shown where the values are: below every conversion in the
// rows of an element, and for the axes above the table.
func TestUnits(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	unitAfter := func(r Ref, conversion string) string {
		detail, ok := d.Detail(r)
		if !ok {
			t.Fatalf("no %v", r)
		}
		for i, row := range detail.Rows {
			if row.Name == "Conversion" && row.Value == conversion {
				if next := detail.Rows[i+1]; next.Name == "Unit" && next.Depth == row.Depth {
					return next.Value
				}
				return ""
			}
		}
		t.Fatalf("%v has no conversion %s", r, conversion)
		return ""
	}
	dependent := Ref{"CHARACTERISTIC", "ASAM.C.DEPENDENT.MAP_1"}
	if got := unitAfter(dependent, "CM.IDENTICAL"); got != "hours" {
		t.Errorf("unit of the values and of the first axis: %q", got)
	}
	// a conversion into texts has no unit, and gets no empty row
	if got := unitAfter(dependent, "CM.TAB_VERB.NO_DEFAULT_VALUE"); got != "" {
		t.Errorf("unit of an axis of texts: %q", got)
	}
	// a measurement has no values here, but a unit
	if got := unitAfter(Ref{"MEASUREMENT", "ASAM.M.SCALAR.UBYTE.IDENTICAL"}, "CM.IDENTICAL"); got != "hours" {
		t.Errorf("unit of a measurement: %q", got)
	}

	v := d.Values(dependent)
	if got := v[0].Grid(Physical, nil).Legend; got != "X [hours] across, Y down" {
		t.Errorf("legend of a map with an axis of texts: %q", got)
	}
	for unit, want := range map[string]string{"rpm": "[rpm]", " U/ min ": "[U/ min]", "[Nm]": "[Nm]", "[-]": "[-]", "m[2]": "[m[2]]"} {
		if got := bracketed(unit); got != want {
			t.Errorf("unit %q is written %q", unit, got)
		}
	}
	// internal values are not in the unit
	if got := v[0].Grid(Decimal, nil).Legend; got != "X across, Y down" {
		t.Errorf("legend of internal values: %q", got)
	}
}
