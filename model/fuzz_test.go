package model

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// Whatever is typed into the search field, the search through the index
// finds what a scan of all entries finds.
func FuzzFilter(f *testing.F) {
	d := load(f, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	for _, s := range []string{"", "map", "ASAM.C.MAP", "std axis", "ub", "x", "  Curve  with ", "ASAM.C.SCALAR.UBYTE.IDENTICAL", "äöü", "a\tb\nc", "ǅ", "\xff\xfe"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		words := strings.Fields(strings.ToLower(text))
		var want []int
	entries:
		for i := range d.entries {
			for _, w := range words {
				if !strings.Contains(d.entries[i].search, w) {
					continue entries
				}
			}
			want = append(want, i)
		}
		got := d.Filter(Query{Text: text})
		sorted := append([]int(nil), got...)
		sort.Ints(sorted)
		if len(sorted) != len(want) {
			t.Fatalf("search for %q: %d entries, a scan finds %d", text, len(sorted), len(want))
		}
		for i := range want {
			if sorted[i] != want[i] {
				t.Fatalf("search for %q: entry %d instead of %d", text, sorted[i], want[i])
			}
		}
	})
}

// Whatever the clipboard holds, looking it up gives elements of the data
// set, each of them once.
func FuzzLookup(f *testing.F) {
	d := load(f, Files{A2L: demoA2L, Data: demoHex})
	for _, s := range []string{"", "ASAM.C.SCALAR.UBYTE.IDENTICAL", "asam.c.scalar.ubyte.identical, CM.IDENTICAL;\tRL.AXIS.UBYTE", "nothing here", "(ASAM.C.MAP.STD_AXIS.STD_AXIS)", "\xff", strings.Repeat("x ", 3000)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		seen := map[Ref]bool{}
		for _, r := range d.Lookup(text) {
			if !d.known[r] || seen[r] {
				t.Fatalf("looking up %q: %v is unknown or given twice", text, r)
			}
			seen[r] = true
		}
	})
}

// Whatever is typed as a new value: a refused value changes nothing, and
// an accepted one is taken back exactly.
func FuzzSetValue(f *testing.F) {
	d := load(f, Files{A2L: demoA2L, Data: demoHex})
	original := image(d)
	objects := []Ref{
		{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"},
		{"CHARACTERISTIC", "ASAM.C.SCALAR.SWORD.TAB_VERB_NO_DEFAULT_VALUE"},
		{"CHARACTERISTIC", "ASAM.C.SCALAR.FLOAT32_IEEE.IDENTICAL"},
		{"CHARACTERISTIC", "ASAM.C.SCALAR.SWORD.RAT_FUNC_DIV_10"},
		{"CHARACTERISTIC", "ASAM.C.MAP.STD_AXIS.STD_AXIS"},
		{"CHARACTERISTIC", "ASAM.C.ARRAY.SWORD.MATRIX_DIM_3_4.ROW_DIR"},
		{"CHARACTERISTIC", "ASAM.C.ASCII.UBYTE.NUMBER_42"},
		{"AXIS_PTS", "ASAM.C.AXIS_PTS.UBYTE_8"},
		{"AXIS_PTS", "ASAM_I_AXIS_PTS_UBYTE_8"}, // points outside the limits and out of order
	}
	for _, s := range []string{"33", "-200", "1e3", "0x10", "3,5", " 7 ", "NaN", "Inf", "", "red", "1e400", "200.4999"} {
		f.Add(uint8(0), uint8(0), s, false)
		f.Add(uint8(8), uint8(8), s, false)
		f.Add(uint8(4), uint8(6), s, true)
	}
	f.Fuzz(func(t *testing.T, object, index uint8, text string, decimal bool) {
		r := objects[int(object)%len(objects)]
		mode := Physical
		if decimal {
			mode = Decimal
		}
		changes := d.Changes()
		if err := d.SetValue(r, int(index), text, mode); err != nil {
			if d.Changes() != changes || !bytes.Equal(image(d), original) {
				t.Fatalf("%v [%d] = %q was refused (%v) and changed something", r, index, text, err)
			}
			return
		}
		if d.Changes() > changes {
			d.Undo()
		}
		if !bytes.Equal(image(d), original) {
			t.Fatalf("%v [%d] = %q: undo does not restore the data file", r, index, text)
		}
	})
}

// Whatever ODX or ARXML files hold, they become a data set or are refused
// with an error, and every element of the data set can be shown, with
// links that lead to elements of it.
func FuzzTreeFiles(f *testing.F) {
	for _, dir := range []string{odxDir, arxmlDir} {
		files, _ := filepath.Glob(filepath.Join(dir, "*.*"))
		for _, name := range files {
			// an input found interesting is minimised by running it once
			// for nearly every byte: a large one would take minutes
			if data, err := os.ReadFile(name); err == nil && len(data) < 2<<10 {
				f.Add(dir == arxmlDir, data)
			}
		}
	}
	f.Add(true, []byte(`<AUTOSAR><AR-PACKAGES><AR-PACKAGE><SHORT-NAME>A</SHORT-NAME><ELEMENTS>`+
		`<I-SIGNAL><SHORT-NAME>S</SHORT-NAME><SYSTEM-SIGNAL-REF DEST="SYSTEM-SIGNAL">/A/S</SYSTEM-SIGNAL-REF></I-SIGNAL>`+
		`<I-SIGNAL><SHORT-NAME>S</SHORT-NAME></I-SIGNAL></ELEMENTS></AR-PACKAGE></AR-PACKAGES></AUTOSAR>`))
	f.Add(true, []byte(`<?xml version="1.0"?><AUTOSAR xmlns="http://autosar.org/schema/r4.0"><AR-PACKAGES>`+
		`<AR-PACKAGE><SHORT-NAME>P</SHORT-NAME><LONG-NAME><L-4 L="EN">Pdus</L-4></LONG-NAME><ELEMENTS>`+
		`<I-SIGNAL-I-PDU><SHORT-NAME>Pdu</SHORT-NAME><LENGTH>8</LENGTH><I-SIGNAL-TO-PDU-MAPPINGS>`+
		`<I-SIGNAL-TO-I-PDU-MAPPING><SHORT-NAME>M</SHORT-NAME><I-SIGNAL-REF DEST="I-SIGNAL">/P/Sig</I-SIGNAL-REF>`+
		`<START-POSITION>0</START-POSITION></I-SIGNAL-TO-I-PDU-MAPPING>`+
		`<I-SIGNAL-TO-I-PDU-MAPPING><SHORT-NAME>Lost</SHORT-NAME><I-SIGNAL-REF DEST="I-SIGNAL">/P/Missing</I-SIGNAL-REF>`+
		`</I-SIGNAL-TO-I-PDU-MAPPING></I-SIGNAL-TO-PDU-MAPPINGS></I-SIGNAL-I-PDU>`+
		`<I-SIGNAL><SHORT-NAME>Sig</SHORT-NAME><DESC><L-2 L="EN">A signal</L-2></DESC><LENGTH>4</LENGTH>`+
		`<SYSTEM-SIGNAL-REF DEST="SYSTEM-SIGNAL">Sys</SYSTEM-SIGNAL-REF></I-SIGNAL>`+
		`<SYSTEM-SIGNAL><SHORT-NAME>Sys</SHORT-NAME></SYSTEM-SIGNAL></ELEMENTS></AR-PACKAGE></AR-PACKAGES></AUTOSAR>`))
	f.Add(false, []byte(`<ODX VERSION="2.2.0"><DIAG-LAYER-CONTAINER ID="C"><SHORT-NAME>C</SHORT-NAME>`+
		`<BASE-VARIANTS><BASE-VARIANT ID="B"><SHORT-NAME>B</SHORT-NAME><PARENT-REFS><PARENT-REF ID-REF="B"/></PARENT-REFS>`+
		`</BASE-VARIANT></BASE-VARIANTS></DIAG-LAYER-CONTAINER></ODX>`))
	f.Add(false, []byte(`<?xml version="1.0"?><ODX VERSION="2.2.0"><DIAG-LAYER-CONTAINER ID="C"><SHORT-NAME>C</SHORT-NAME>`+
		`<BASE-VARIANTS><BASE-VARIANT ID="B"><SHORT-NAME>B</SHORT-NAME><LONG-NAME>Base</LONG-NAME><DIAG-COMMS>`+
		`<DIAG-SERVICE ID="S" SEMANTIC="CURRENTDATA"><SHORT-NAME>Read</SHORT-NAME><REQUEST-REF ID-REF="R"/>`+
		`<POS-RESPONSE-REFS><POS-RESPONSE-REF ID-REF="Gone"/></POS-RESPONSE-REFS></DIAG-SERVICE></DIAG-COMMS>`+
		`<REQUESTS><REQUEST ID="R"><SHORT-NAME>RQ</SHORT-NAME><PARAMS><PARAM xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance" `+
		`xsi:type="CODED-CONST" SEMANTIC="SERVICE-ID"><SHORT-NAME>SID</SHORT-NAME><BYTE-POSITION>0</BYTE-POSITION>`+
		`<CODED-VALUE>34</CODED-VALUE></PARAM></PARAMS></REQUEST></REQUESTS>`+
		`</BASE-VARIANT></BASE-VARIANTS></DIAG-LAYER-CONTAINER></ODX>`))
	f.Fuzz(func(t *testing.T, arxml bool, data []byte) {
		kind, name := ODXFile, "fuzz.odx-d"
		if arxml {
			kind, name = ARXMLFile, "fuzz.arxml"
		}
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		d, err := Combine(ReadAll(kind, path))
		if err != nil {
			return
		}
		checkAll(t, d)
	})
}
