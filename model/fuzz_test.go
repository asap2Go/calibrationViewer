package model

import (
	"bytes"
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
