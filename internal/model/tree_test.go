package model

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The test files of odxReader and arxmlReader, next to this repository as
// calibrationReader is.
const (
	odxDir   = "../../../odxReader/testdata"
	arxmlDir = "../../../arxmlReader/testdata"
)

// loadTree loads a data set of ODX or ARXML files; the test stops quietly
// when the files of the library are not next to this repository.
func loadTree(t *testing.T, f Files) *Dataset {
	t.Helper()
	for _, dir := range []string{odxDir, arxmlDir} {
		if _, err := os.Stat(dir); err != nil {
			t.Skip("the test files of odxReader and arxmlReader are not next to this repository")
		}
	}
	return load(t, f)
}

// rowWith returns the first row of a detail with that name and, if value is
// not "", that value.
func rowWith(t *testing.T, rows []Row, name, value string) Row {
	t.Helper()
	for _, r := range rows {
		if r.Name == name && (value == "" || r.Value == value) {
			return r
		}
	}
	t.Fatalf("no row %s %s among %d", name, value, len(rows))
	return Row{}
}

// checkAll shows every element of a data set: each is there, and every
// link of every detail leads to an element of the data set.
func checkAll(t *testing.T, d *Dataset) {
	t.Helper()
	for _, e := range d.Entries() {
		detail, ok := d.Detail(e.Ref)
		if !ok {
			t.Errorf("%v has no detail", e.Ref)
		}
		for _, r := range detail.Rows {
			if r.Link != nil && !d.Has(*r.Link) {
				t.Errorf("%v: the row %s %s leads to %v, which is not there", e.Ref, r.Name, r.Value, *r.Link)
			}
		}
	}
}

func TestODXDataSet(t *testing.T) {
	d := loadTree(t, Files{ODX: []string{odxDir}})
	if d.Name != "testdata" || len(d.Warnings) != 0 || d.HasData() || d.Modules() != nil || len(d.Entries()) != 2+378 {
		t.Errorf("%q, %d entries, warnings %v", d.Name, len(d.Entries()), d.Warnings)
	}
	checkAll(t, d)

	// an element is named by its path, and listed by its SHORT-NAME
	service := Ref{"DIAG-SERVICE", "/BV_Demo/BV_Demo/ReadTemp"}
	var entry *Entry
	for i := range d.Entries() {
		if d.Entries()[i].Ref == service {
			entry = &d.Entries()[i]
		}
	}
	if entry == nil || entry.Label() != "ReadTemp" || entry.Within != "/BV_Demo/BV_Demo" || entry.ListName() != "BV_Demo/ReadTemp" {
		t.Fatalf("the entry of the service: %+v", entry)
	}
	detail, _ := d.Detail(service)
	if part := rowWith(t, detail.Rows, "Part of", ""); part.Link == nil || *part.Link != (Ref{"BASE-VARIANT", "/BV_Demo/BV_Demo"}) {
		t.Errorf("part of: %+v", part)
	}
	rowWith(t, detail.Rows, "File", "BV_Demo.odx-d")
	request := Ref{"REQUEST", "/BV_Demo/BV_Demo/RQ_ReadTemp"}
	if link := rowWith(t, detail.Rows, "REQUEST-REF", ""); link.Link == nil || *link.Link != request || link.Value != request.Name {
		t.Errorf("the link to the request: %+v", link)
	}
	// the request names the service that uses it
	detail, _ = d.Detail(request)
	if used := rowWith(t, detail.Rows, "DIAG-SERVICE", service.Name); used.Link == nil || *used.Link != service || used.Depth != 1 {
		t.Errorf("referenced by: %+v", used)
	}
	// its parameters are shown in place, with what they hold
	param := rowWith(t, detail.Rows, "PARAM", "SID")
	if param.Link == nil || param.Link.Kind != "PARAM" {
		t.Errorf("a parameter: %+v", param)
	}
	if row := rowWith(t, detail.Rows, "CODED-VALUE", ""); row.Depth != param.Depth+1 {
		t.Errorf("what a parameter holds: %+v", row)
	}
	rowWith(t, detail.Rows, "xsi:type", "CODED-CONST")

	// a layer: too much to show in place, so the elements in it are links;
	// and the services it sees, inherited ones included
	detail, _ = d.Detail(Ref{"ECU-VARIANT", "/BV_Demo/EV_Demo_A"})
	heading := -1
	for i, r := range detail.Rows {
		if r.Heading && strings.HasPrefix(r.Name, "Services and jobs of the layer: ") {
			heading = i
		}
	}
	if heading < 0 {
		t.Fatalf("the ECU variant does not list its services:\n%v", detail.Rows)
	}
	var seen []string
	for _, r := range detail.Rows[heading+1:] {
		if r.Heading {
			break
		}
		seen = append(seen, r.Value)
	}
	if !contains(seen, "/BV_Demo/EV_Demo_A/ReadTemp") || !contains(seen, "/PR_Demo/PR_Demo/TesterPresent") || contains(seen, "/BV_Demo/BV_Demo/ReadTemp") {
		t.Errorf("the services the ECU variant sees: %v", seen)
	}
	detail, _ = d.Detail(Ref{"BASE-VARIANT", "/BV_Decode/BV_Decode"})
	for _, r := range detail.Rows {
		if r.Link != nil && r.Link.Kind == "DATA-OBJECT-PROP" && !strings.HasPrefix(r.Name, "DATA-OBJECT-PROP") {
			continue
		}
		if r.Depth > 0 && r.Name == "DIAG-CODED-TYPE" {
			t.Fatalf("a large layer shows what its data objects hold: %+v", r)
		}
	}
	rowWith(t, detail.Rows, "DATA-OBJECT-PROP", "DOP_Speed")

	// looked up by its SHORT-NAME (in all layers) or by its path (once)
	if got := d.Lookup("ReadTemp"); len(got) < 3 || !containsRef(got, service) {
		t.Errorf("looked up by name: %v", got)
	}
	if got := d.Lookup(" " + service.Name + ";"); !reflect.DeepEqual(got, []Ref{service}) {
		t.Errorf("looked up by path: %v", got)
	}
	// searching: the SHORT-NAME counts as the name, the path is searched too
	hits := d.Filter(Query{Text: "readtemp"})
	if len(hits) < 3 || d.Entries()[hits[0]].Label() != "ReadTemp" {
		t.Errorf("search: %d hits, first %v", len(hits), d.Entries()[hits[0]].Ref)
	}
	if hits := d.Filter(Query{Text: "ev_demo_a readvin", Kinds: []string{"DIAG-SERVICE"}}); len(hits) != 1 {
		t.Errorf("search in the path: %d hits", len(hits))
	}

	// the overview names the files and what they are
	detail, _ = d.Detail(Ref{KindOverview, d.Name})
	rowWith(t, detail.Rows, "ODX", odxDir)
	rowWith(t, detail.Rows, "File", "FL_Demo.odx-f")
	rowWith(t, detail.Rows, "Content", "FLASH FL_Demo")
	rowWith(t, detail.Rows, "DIAG-SERVICE", "25")
	if d.Values(service) != nil {
		t.Error("a service has values")
	}
}

func containsRef(list []Ref, r Ref) bool {
	for _, x := range list {
		if x == r {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// A PDX archive is a ZIP file of ODX files: read as the files themselves.
func TestPDXArchive(t *testing.T) {
	folder := loadTree(t, Files{ODX: []string{odxDir}})
	archive := filepath.Join(t.TempDir(), "demo.pdx")
	out, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(out)
	names, _ := filepath.Glob(filepath.Join(odxDir, "*.odx-*"))
	for _, name := range names {
		w, _ := zw.Create(filepath.Base(name))
		in, _ := os.Open(name)
		io.Copy(w, in)
		in.Close()
	}
	zw.Close()
	out.Close()
	d := load(t, Files{ODX: []string{archive}})
	if d.Name != "demo" || len(d.Entries()) != len(folder.Entries()) {
		t.Errorf("%q: %d entries, the folder %d", d.Name, len(d.Entries()), len(folder.Entries()))
	}
	// files named one by one are the same
	d = load(t, Files{ODX: names})
	if len(d.Entries()) != len(folder.Entries()) || !reflect.DeepEqual(d.Files.ODX, names) {
		t.Errorf("%d entries, files %v", len(d.Entries()), d.Files.ODX)
	}
	if part := ReadAll(ODXFile, names...); part.Summary() != "378 elements" {
		t.Errorf("summary: %q", part.Summary())
	}
}

func TestARXMLDataSet(t *testing.T) {
	d := loadTree(t, Files{ARXML: []string{arxmlDir}})
	if d.Name != "testdata" || len(d.Warnings) != 3 || len(d.Entries()) != 2+256 {
		t.Errorf("%q, %d entries, warnings %v", d.Name, len(d.Entries()), d.Warnings)
	}
	checkAll(t, d)
	for _, w := range d.Warnings {
		if !strings.HasPrefix(w, "ARXML files: Demo_") || !strings.Contains(w, "which is in none of the files") {
			t.Errorf("warning: %q", w)
		}
	}
	// the element of the messages holds them too
	messages, ok := d.Detail(Ref{KindMessages, d.Name})
	found := false
	for _, r := range messages.Rows {
		found = found || strings.Contains(r.Name+" "+r.Value, "Missing_I")
	}
	if !ok || !found {
		t.Errorf("messages: %+v", messages.Rows)
	}

	// a reference that leads nowhere is shown as what it names
	detail, ok := d.Detail(Ref{"R-PORT-PROTOTYPE", "/Demo/Components/EngineControl/Lost"})
	if !ok {
		t.Fatal("the port is not there")
	}
	if row := rowWith(t, detail.Rows, "REQUIRED-INTERFACE-TREF", ""); row.Link != nil || row.Severity != Warning || row.Value != "/Demo/Interfaces/Missing_I (leads nowhere)" {
		t.Errorf("a reference that leads nowhere: %+v", row)
	}

	// what a PDU holds, with its mappings in place
	pdu := Ref{"I-SIGNAL-I-PDU", "/Demo/Pdus/EngineAux"}
	detail, _ = d.Detail(pdu)
	mapping := rowWith(t, detail.Rows, "I-SIGNAL-TO-I-PDU-MAPPING", "Load_Mapping")
	if row := rowWith(t, detail.Rows, "I-SIGNAL-REF", "/Demo/Signals/Load"); row.Depth != mapping.Depth+1 || row.Link == nil || *row.Link != (Ref{"I-SIGNAL", "/Demo/Signals/Load"}) {
		t.Errorf("the signal of a mapping: %+v", row)
	}
	rowWith(t, detail.Rows, "START-POSITION", "40")
	rowWith(t, detail.Rows, "PDU-TO-FRAME-MAPPING", "/Demo/Frames/AuxFrame/EngineAux_Mapping")

	// a package that is in several files shows what each of them holds
	detail, _ = d.Detail(Ref{"AR-PACKAGE", "/Demo"})
	var files []string
	for _, r := range detail.Rows {
		if r.Heading && strings.HasPrefix(r.Name, "In ") {
			files = append(files, r.Name)
		}
	}
	if len(files) != 4 || files[0] != "In Demo_Components.arxml" {
		t.Errorf("the parts of the package: %v", files)
	}
	for _, r := range detail.Rows {
		if r.Name == "File" || r.Name == "Part of" {
			t.Errorf("a package in several files has the row %+v", r)
		}
	}
	// the description is the LONG-NAME, in the first language
	for _, e := range d.Entries() {
		if strings.Contains(e.Description, "  ") {
			t.Errorf("%v: description %q", e.Ref, e.Description)
		}
	}
}

// A package with many elements shows them as links: what they hold would
// make the detail too long.
func TestLargeElementsAreLinks(t *testing.T) {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<AUTOSAR xmlns="http://autosar.org/schema/r4.0"><AR-PACKAGES><AR-PACKAGE><SHORT-NAME>Signals</SHORT-NAME><ELEMENTS>`)
	for i := 0; i < 150; i++ {
		fmt.Fprintf(&b, `<SYSTEM-SIGNAL><SHORT-NAME>S%03d</SHORT-NAME><LONG-NAME><L-4 L="EN">Signal %d</L-4><L-4 L="DE">Signal %d</L-4></LONG-NAME><DYNAMIC-LENGTH>false</DYNAMIC-LENGTH><PHYSICAL-PROPS><SW-DATA-DEF-PROPS-VARIANTS><SW-DATA-DEF-PROPS-CONDITIONAL><UNIT-REF DEST="UNIT">/Units/rpm</UNIT-REF></SW-DATA-DEF-PROPS-CONDITIONAL></SW-DATA-DEF-PROPS-VARIANTS></PHYSICAL-PROPS></SYSTEM-SIGNAL>`, i, i, i)
	}
	b.WriteString(`</ELEMENTS></AR-PACKAGE><AR-PACKAGE><SHORT-NAME>Units</SHORT-NAME><ELEMENTS><UNIT><SHORT-NAME>rpm</SHORT-NAME></UNIT></ELEMENTS></AR-PACKAGE></AR-PACKAGES></AUTOSAR>`)
	path := filepath.Join(t.TempDir(), "large.arxml")
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	d := load(t, Files{ARXML: []string{path}})
	detail, _ := d.Detail(Ref{"AR-PACKAGE", "/Signals"})
	// the file, the element ELEMENTS, and a row for each signal
	if n := len(detail.Rows); n != 2+150 {
		t.Errorf("%d rows: %v", n, detail.Rows[:5])
	}
	if r := detail.Rows[2]; r.Name != "SYSTEM-SIGNAL" || r.Value != "S000" || r.Link == nil || r.Depth != 1 {
		t.Errorf("a signal: %+v", r)
	}
	// a signal has what it holds, and the description in one language
	detail, _ = d.Detail(Ref{"SYSTEM-SIGNAL", "/Signals/S007"})
	if detail.Description != "Signal 7" {
		t.Errorf("description %q", detail.Description)
	}
	rowWith(t, detail.Rows, "LONG-NAME", "Signal 7 Signal 7")
	rowWith(t, detail.Rows, "UNIT-REF", "/Units/rpm")
	detail, _ = d.Detail(Ref{"UNIT", "/Units/rpm"})
	if r := rowWith(t, detail.Rows, "Referenced by 150 elements", ""); !r.Heading {
		t.Errorf("the users of the unit: %+v", r)
	}
	checkAll(t, d)
}

func TestFilesOfDiagnosticAndAUTOSARData(t *testing.T) {
	dir := t.TempDir()
	arxml, odx, empty := filepath.Join(dir, "arxml"), filepath.Join(dir, "odx"), filepath.Join(dir, "empty")
	for _, f := range []string{filepath.Join(arxml, "sub", "a.ARXML"), filepath.Join(odx, "b.odx-d"), filepath.Join(empty, "notes.txt")} {
		os.MkdirAll(filepath.Dir(f), 0o700)
		os.WriteFile(f, nil, 0o600)
	}
	for path, want := range map[string]FileKind{"x.PDX": ODXFile, "x.odx-cs": ODXFile, "x.odx-f": ODXFile, "x.arxml": ARXMLFile, arxml: ARXMLFile, odx: ODXFile} {
		if kind, err := KindOfFile(path); err != nil || kind != want {
			t.Errorf("%s: %v, %v", path, kind, err)
		}
	}
	if _, err := KindOfFile(empty); err == nil || !strings.Contains(err.Error(), "a folder without ODX or ARXML files") {
		t.Errorf("a folder without such files: %v", err)
	}

	// each kind of description is a data set of its own
	got, err := GroupFiles([]string{"e.a2l", "x.pdx", "e.hex", "y.odx-d", "z.arxml", arxml})
	want := []Files{{A2L: "e.a2l", Data: "e.hex"}, {ODX: []string{"x.pdx", "y.odx-d"}}, {ARXML: []string{"z.arxml", arxml}}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, %v", got, err)
	}
	if got, err := GroupFiles([]string{"y.odx-d"}); err != nil || !reflect.DeepEqual(got, []Files{{ODX: []string{"y.odx-d"}}}) {
		t.Errorf("%+v, %v", got, err)
	}
	for _, bad := range [][]string{{"e.a2l", "x.pdx"}, {"x.pdx", "z.arxml"}, {"z.arxml", "e.hex"}} {
		if f, err := SortFiles(bad); err == nil {
			t.Errorf("%v as one data set: %+v", bad, f)
		}
	}
	if f, err := SortFiles([]string{"x.pdx", "y.odx-c"}); err != nil || len(f.ODX) != 2 || len(f.Paths()) != 2 {
		t.Errorf("%+v, %v", f, err)
	}

	// files that cannot be read
	for name, part := range map[string]*Part{
		"no file":                  ReadAll(ODXFile),
		"two description files":    ReadAll(DescriptionFile, demoA2L, demoA2L),
		"a folder without ODX":     ReadAll(ODXFile, empty),
		"a file that is not there": ReadAll(ODXFile, filepath.Join(dir, "missing.pdx")),
		"an empty ODX file":        ReadAll(ODXFile, odx),
		"an empty ARXML file":      ReadAll(ARXMLFile, arxml),
	} {
		if part.Err() == nil {
			t.Errorf("%s: read", name)
		}
	}
	// ODX files do not join the files of calibration data
	if _, err := Combine(Read(DescriptionFile, demoA2L), ReadAll(ODXFile, odxDir)); err == nil || !strings.Contains(err.Error(), "data sets of their own") {
		t.Errorf("A2L and ODX in one data set: %v", err)
	}
}
