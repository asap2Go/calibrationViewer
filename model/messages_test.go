package model

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMessagesOfElements(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	if errors, warnings := d.Affected(); errors != 0 || warnings != 16 || len(d.General()) != 0 || len(d.Warnings) != 0 {
		t.Fatalf("demo: %d with errors, %d with warnings, general %v", errors, warnings, d.General())
	}
	if d.Summary() != "16 elements with warnings" {
		t.Errorf("summary: %q", d.Summary())
	}
	// an axis whose points are outside the limits and in no order
	axis := Ref{"AXIS_PTS", "ASAM_I_AXIS_PTS_UBYTE_8"}
	want := []Message{
		{Warning, "5 of 10 values are outside the limits 4 ... 210"},
		{Warning, "The axis points neither rise nor fall throughout"},
	}
	if got := d.Messages(axis); !reflect.DeepEqual(got, want) {
		t.Errorf("messages of the axis: %q", got)
	}
	// they are the first rows of the element
	det, _ := d.Detail(axis)
	if len(det.Rows) < 3 || det.Rows[0] != (Row{Name: "Warning", Value: want[0].Text, Severity: Warning}) || det.Rows[1].Severity != Warning || det.Rows[2].Severity != Fine {
		t.Errorf("first rows of the axis: %+v", det.Rows[:3])
	}
	// the list knows which elements are affected
	listed := d.Filter(Query{WithMessages: true})
	if len(listed) != 16 {
		t.Fatalf("%d entries with messages", len(listed))
	}
	for _, i := range listed {
		if e := d.Entries()[i]; e.Severity != Warning || len(d.Messages(e.Ref)) == 0 {
			t.Errorf("%v: severity %v, messages %v", e.Ref, e.Severity, d.Messages(e.Ref))
		}
	}
	if got := d.Filter(Query{WithMessages: true, Text: "uword_array"}); len(got) != 3 {
		t.Errorf("search within the affected elements: %d", len(got))
	}
	if e := d.Entries()[d.Filter(ask("ASAM.C.SCALAR.UBYTE.IDENTICAL", "CHARACTERISTIC"))[0]]; e.Severity != Fine {
		t.Errorf("a sound element has severity %v", e.Severity)
	}

	// the overview links to the list of all messages
	over, _ := d.Detail(Ref{KindOverview, d.Name})
	if r := findRow(over.Rows, "Warnings and errors"); r == nil || r.Value != "16 elements with warnings" || r.Link == nil || *r.Link != (Ref{KindMessages, d.Name}) || r.Severity != Warning {
		t.Errorf("overview: %+v", r)
	}
	all, ok := d.Detail(Ref{KindMessages, d.Name})
	if !ok || all.Rows[0] != (Row{Name: "Elements with warnings", Heading: true}) {
		t.Fatalf("messages: %+v", all.Rows[:1])
	}
	links := 0
	for _, r := range all.Rows {
		if r.Link != nil {
			links++
			if !d.Has(*r.Link) {
				t.Errorf("dead link %v", *r.Link)
			}
		}
	}
	if links != 16 {
		t.Errorf("%d links to elements", links)
	}
	if e := d.Entries()[1]; e.Kind != KindMessages || e.Severity != Warning {
		t.Errorf("second entry: %+v", e)
	}
}

func TestMessagesWithoutFindings(t *testing.T) {
	for name, f := range map[string]Files{"description": {A2L: demoA2L}, "data": {Data: demoHex}, "CDF": {CDF: demoCDF}} {
		d := load(t, f)
		det, _ := d.Detail(Ref{KindMessages, d.Name})
		if d.Summary() != "" || len(det.Rows) != 1 || !strings.HasPrefix(det.Rows[0].Value, "No warnings or errors") || d.Entries()[1].Severity != Fine {
			t.Errorf("%s only: %q, %+v", name, d.Summary(), det.Rows)
		}
		over, _ := d.Detail(Ref{KindOverview, d.Name})
		if r := findRow(over.Rows, "Warnings and errors"); r == nil || r.Value != "none" {
			t.Errorf("%s only, overview: %+v", name, r)
		}
		if got := d.Filter(Query{WithMessages: true}); len(got) != 0 {
			t.Errorf("%s only: %d entries with messages", name, len(got))
		}
	}
}

// A data file that does not hold the calibration data: nothing can be read.
func TestMessagesAboutValues(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoDir + "ASAP2_Demo_V171_code.s19"})
	if errors, _ := d.Affected(); errors != 111 {
		t.Errorf("%d elements with errors: %s", errors, d.Summary())
	}
	got := d.Messages(Ref{"AXIS_PTS", "ASAM.C.AXIS_PTS.UBYTE_8"})
	if len(got) != 1 || got[0] != (Message{Error, "The values cannot be read: address 0x810340 not contained in data file"}) {
		t.Errorf("axis without data: %q", got)
	}
	if e := d.Entries()[1]; e.Severity != Error {
		t.Errorf("entry of the messages: %+v", e)
	}
	all, _ := d.Detail(Ref{KindMessages, d.Name})
	if all.Rows[0].Name != "Elements with errors" {
		t.Errorf("messages start with %+v", all.Rows[0])
	}
}

// The second demo description refers to things it does not define, and the
// parser has something to say about it.
func TestMessagesOfTheDescription(t *testing.T) {
	d := load(t, Files{A2L: demoDir + "ASAP2_Demo_V171_allKeywords.a2l"})
	general := ""
	for _, m := range d.General() {
		general += m.Severity.String() + ": " + m.Text + "\n"
	}
	for _, want := range []string{
		"Warning: Description file: INSTANCE MyInstance: defined more than once, the last definition is used",
		"Error: Description file: VAR_CHARACTERISTIC PUMKF: no CHARACTERISTIC or AXIS_PTS of this name",
	} {
		if !strings.Contains(general, want) {
			t.Errorf("%q is missing in:\n%s", want, general)
		}
	}
	if !reflect.DeepEqual(d.Warnings, texts(d.General())) {
		t.Errorf("warnings %q differ from the general messages", d.Warnings)
	}
	want := []Message{{Error, `RECORD_LAYOUT "DAMOS_FW" not found`}, {Error, `COMPU_METHOD "FACTOR01" not found`}}
	if got := d.Messages(Ref{"CHARACTERISTIC", "KI"}); !reflect.DeepEqual(got, want) {
		t.Errorf("messages of KI: %q", got)
	}
	if errors, warnings := d.Affected(); errors != 8 || warnings != 0 {
		t.Errorf("%d with errors, %d with warnings", errors, warnings)
	}
	all, _ := d.Detail(Ref{KindMessages, d.Name})
	if all.Rows[0] != (Row{Name: "Files and data set", Heading: true}) {
		t.Errorf("messages start with %+v", all.Rows[0])
	}
}

func texts(messages []Message) []string {
	var out []string
	for _, m := range messages {
		out = append(out, m.Text)
	}
	return out
}

func TestLookup(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex})
	got := d.Lookup("please check ASAM.C.SCALAR.UBYTE.IDENTICAL, then \"asam.c.curve.std_axis\";\nnothing else")
	want := []Ref{{"CHARACTERISTIC", "ASAM.C.SCALAR.UBYTE.IDENTICAL"}, {"CHARACTERISTIC", "ASAM.C.CURVE.STD_AXIS"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("names in a text: %v", got)
	}
	if got := d.Lookup("ASAM.C.SCALAR.UBYTE.IDENTICAL ASAM.C.SCALAR.UBYTE.IDENTICAL"); len(got) != 1 {
		t.Errorf("a name twice: %v", got)
	}
	// the name of the data set is not an element to jump to
	if got := d.Lookup(d.Name); len(got) != 0 {
		t.Errorf("name of the data set: %v", got)
	}
	if got := d.Lookup(strings.Repeat("ASAM.C.SCALAR.UBYTE.IDENTICAL ", 200)); got != nil {
		t.Errorf("a long text: %d elements", len(got))
	}
	if got := d.Lookup(""); len(got) != 0 {
		t.Errorf("empty text: %v", got)
	}
}

// The index must not change what a search finds, only how fast.
func TestFilterWithIndex(t *testing.T) {
	d := load(t, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF})
	plain := func(kind, query string) []int {
		words := strings.Fields(strings.ToLower(query))
		var out []int
	entries:
		for i, e := range d.Entries() {
			if kind != "" && e.Kind != kind {
				continue
			}
			text := strings.ToLower(e.Name + "\n" + e.Description)
			for _, w := range words {
				if !strings.Contains(text, w) {
					continue entries
				}
			}
			out = append(out, i)
		}
		return out
	}
	sorted := func(v []int) []int {
		out := append([]int(nil), v...)
		for i := range out {
			for j := i + 1; j < len(out); j++ {
				if out[j] < out[i] {
					out[i], out[j] = out[j], out[i]
				}
			}
		}
		return out
	}
	for _, kind := range []string{"", "CHARACTERISTIC", KindCDF, KindMemory} {
		for _, query := range []string{"", "a", "ax", "axis", "AXIS std", "curve com_axis", "ubyte identical scalar", "0x0081", "bytes", "summary", "warnings and errors", "zzzz", "std_axis xq", "é", "ASAM.C.SCALAR.UBYTE.IDENTICAL"} {
			got, want := sorted(d.Filter(ask(query, kind))), plain(kind, query)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("kind %q, query %q: %d entries with the index, %d without", kind, query, len(got), len(want))
			}
		}
	}
}

func TestReadAndCombine(t *testing.T) {
	needDemo(t)
	description, data, values := Read(DescriptionFile, demoA2L), Read(DataFile, demoHex), Read(CDFFile, demoCDF)
	for _, p := range []*Part{description, data, values} {
		<-p.Done()
	}
	if got := []string{description.Summary(), data.Summary(), values.Summary()}; !reflect.DeepEqual(got, []string{"250 elements", "137,324 bytes in 3 blocks", "86 objects"}) {
		t.Errorf("summaries: %q", got)
	}
	d, err := Combine(description, nil, data, values)
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "ASAP2_Demo_V171" || !reflect.DeepEqual(d.Files, Files{A2L: demoA2L, Data: demoHex, CDF: demoCDF}) || !d.HasData() || len(d.Entries()) != 2+250+3+86 {
		t.Errorf("combined: %q, %+v, %d entries", d.Name, d.Files, len(d.Entries()))
	}

	// a file that cannot be read as what it is given as
	wrong := Read(DescriptionFile, demoHex)
	if wrong.Err() == nil || wrong.Summary() != wrong.Err().Error() {
		t.Errorf("data file as description: %v, %q", wrong.Err(), wrong.Summary())
	}
	if _, err := Combine(wrong, Read(DataFile, demoHex)); err == nil || !strings.HasPrefix(err.Error(), "ASAP2_Demo_V171.hex: ") {
		t.Errorf("combined with a file that failed: %v", err)
	}
	if _, err := Combine(Read(DataFile, demoHex), Read(DataFile, demoDir+"ASAP2_Demo_V171.s19")); err == nil || !strings.Contains(err.Error(), "files of the same kind") {
		t.Errorf("two data files: %v", err)
	}
	if _, err := Combine(); err == nil {
		t.Error("a data set of nothing")
	}
}

// A data file with lines that are no records is read without them, and
// the data set says which lines were left out.
func TestMessagesOfADamagedDataFile(t *testing.T) {
	text, err := os.ReadFile(demoHex)
	if err != nil {
		t.Skip(err)
	}
	// git checks the file out with the line ends of the system
	lines := strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")
	lines = append(lines[:2], append([]string{"cut here"}, lines[2:]...)...)
	path := filepath.Join(t.TempDir(), "damaged.hex")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\r\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	d := load(t, Files{A2L: demoA2L, Data: path})
	want := []Message{{Warning, "Data file: line 3 skipped: not a record"}}
	if got := d.General(); !reflect.DeepEqual(got, want) {
		t.Errorf("general messages %+v, want %+v", got, want)
	}
}

// Of very many warnings about a file the first ones are shown.
func TestWarningsOfAFileAreLimited(t *testing.T) {
	texts := make([]string, 60)
	for i := range texts {
		texts[i] = fmt.Sprintf("line %d skipped: not a record", i+1)
	}
	got := warnings("Data file", texts)
	if len(got) != 51 || got[0].Text != "Data file: line 1 skipped: not a record" ||
		got[50] != (Message{Warning, "Data file: 10 more messages like these"}) {
		t.Errorf("%d messages, first %+v, last %+v", len(got), got[0], got[len(got)-1])
	}
	if got := warnings("Data file", nil); got != nil {
		t.Errorf("messages without warnings: %+v", got)
	}
}
