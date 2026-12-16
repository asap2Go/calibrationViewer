package model

import (
	"errors"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/asap2Go/calibrationReader/v2/a2l"
)

// Severity says how serious a message is. The zero value means that there
// is nothing to report.
type Severity int

const (
	// Fine: no message.
	Fine Severity = iota
	// Warning: the element can be used, but something about it is unusual.
	Warning
	// Error: something could not be read.
	Error
)

func (s Severity) String() string {
	return [...]string{"", "Warning", "Error"}[s]
}

// Message is a warning or an error that was found while the files were read
// or while the elements were checked.
type Message struct {
	Severity Severity
	Text     string
}

// Messages returns the warnings and errors of an element.
func (d *Dataset) Messages(r Ref) []Message { return d.problems[r] }

// General returns the warnings and errors that concern a file or the data
// set as a whole.
func (d *Dataset) General() []Message { return d.general }

// Affected returns the number of elements with an error and the number of
// elements with warnings only.
func (d *Dataset) Affected() (errors, warnings int) { return d.errorCount, d.warningCount }

// Summary describes the warnings and errors of the data set in one line, or
// returns "" when there are none.
func (d *Dataset) Summary() string {
	var parts []string
	if n := len(d.general); n > 0 {
		parts = append(parts, countOf(n, "message")+" about the files")
	}
	if d.errorCount > 0 {
		parts = append(parts, countOf(d.errorCount, "element")+" with errors")
	}
	if d.warningCount > 0 {
		parts = append(parts, countOf(d.warningCount, "element")+" with warnings")
	}
	return strings.Join(parts, ", ")
}

// finding is something wrong with one element.
type finding struct {
	ref  Ref
	text string
}

// findUnresolved notes what the description file refers to but does not
// define. That does not change while the data set is open.
func (d *Dataset) findUnresolved() {
	if d.module == nil {
		return
	}
	for _, err := range d.module.UnresolvedReferences() {
		if ref, text := d.subject(err.Error()); ref == nil {
			d.general = append(d.general, Message{Error, "Description file: " + text})
		} else {
			d.unresolved = append(d.unresolved, finding{*ref, text})
		}
	}
}

// check looks at every element and notes what is wrong with it. With a
// data file the values of every calibration object are read; without one
// only the references of the description file are reported.
func (d *Dataset) check() {
	d.problems = map[Ref][]Message{}
	if d.module != nil && d.memory != nil {
		d.checkValues()
	}
	for _, f := range d.unresolved {
		// with a data file, reading the values has reported it already
		if d.memory == nil || d.problems[f.ref] == nil {
			d.problems[f.ref] = append(d.problems[f.ref], Message{Error, f.text})
		}
	}
}

// rate checks the data set and gives every entry the severity of its
// messages. It runs when the data set is loaded and after every change of
// a value.
func (d *Dataset) rate() {
	d.check()
	d.errorCount, d.warningCount = 0, 0
	for i := range d.entries {
		e := &d.entries[i]
		e.Severity = Fine
		for _, m := range d.problems[e.Ref] {
			if m.Severity > e.Severity {
				e.Severity = m.Severity
			}
		}
		switch e.Severity {
		case Error:
			d.errorCount++
		case Warning:
			d.warningCount++
		}
	}
	// the entry of the messages shows the worst of them
	worst := Fine
	switch {
	case d.errorCount > 0:
		worst = Error
	case d.warningCount > 0 || len(d.general) > 0:
		worst = Warning
	}
	for _, m := range d.general {
		if m.Severity > worst {
			worst = m.Severity
		}
	}
	d.entries[1].Severity = worst
}

// checkValues reads the values of all calibration objects, on all
// processors: about 15 ms for 26,000 objects.
func (d *Dataset) checkValues() {
	names := d.module.CalibrationObjectNames()
	jobs := make(chan string, 256)
	var wg sync.WaitGroup
	var mu sync.Mutex
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for name := range jobs {
				ref := d.calibrationObject(name)
				if ref == nil {
					continue
				}
				if found := d.checkObject(*ref); len(found) > 0 {
					mu.Lock()
					d.problems[*ref] = found
					mu.Unlock()
				}
			}
		}()
	}
	for _, name := range names {
		jobs <- name
	}
	close(jobs)
	wg.Wait()
}

// calibrationObject returns the element with values of that name.
func (d *Dataset) calibrationObject(name string) *Ref {
	for _, kind := range []string{"CHARACTERISTIC", "AXIS_PTS", "BLOB"} {
		if r := (Ref{kind, name}); d.known[r] {
			return &r
		}
	}
	return nil
}

func (d *Dataset) checkObject(r Ref) []Message {
	v, err := d.module.ReadValues(r.Name, d.memory)
	if err != nil {
		// the element shows the message: it need not name the element
		text := err.Error()
		var about *a2l.ObjectError
		if errors.As(err, &about) && about.Kind == r.Kind && about.Name == r.Name && about.Err != nil {
			text = about.Err.Error()
		}
		return []Message{{Error, "The values cannot be read: " + text}}
	}
	var out []Message
	if v.LimitsSet && v.Text == nil && v.RescalePairs == nil {
		tolerance := 1e-6 * math.Max(1, math.Max(math.Abs(v.LowerLimit), math.Abs(v.UpperLimit)))
		outside, invalid := 0, 0
		for _, x := range v.Phys {
			switch {
			case math.IsNaN(x):
				invalid++
			case x < v.LowerLimit-tolerance || x > v.UpperLimit+tolerance:
				outside++
			}
		}
		if outside > 0 {
			out = append(out, Message{Warning, fmt.Sprintf("%s outside the limits %s ... %s",
				share(outside, len(v.Phys)), number(v.LowerLimit), number(v.UpperLimit))})
		}
		if invalid > 0 {
			out = append(out, Message{Warning, share(invalid, len(v.Phys)) + " not a number"})
		}
	}
	if v.Kind == "AXIS_PTS" && v.RescalePairs == nil && v.Text == nil && !monotonic(v.Phys) {
		out = append(out, Message{Warning, "The axis points neither rise nor fall throughout"})
	}
	for i := range v.Axes {
		// the points of a common axis are reported at the axis itself
		if ax := &v.Axes[i]; ax.Attribute == "STD_AXIS" && ax.Text == nil && !monotonic(ax.Phys) {
			out = append(out, Message{Warning, fmt.Sprintf("The points of axis %s neither rise nor fall throughout", axisLetter(i))})
		}
	}
	return out
}

// share writes "3 of 16 values are" or "The value is".
func share(n, of int) string {
	if of == 1 {
		return "The value is"
	}
	verb := "are"
	if n == 1 {
		verb = "is"
	}
	return fmt.Sprintf("%s of %s values %s", Thousands(n), Thousands(of), verb)
}

func number(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func monotonic(v []float64) bool {
	rising, falling := true, true
	for i := 1; i < len(v); i++ {
		if v[i] < v[i-1] {
			rising = false
		}
		if v[i] > v[i-1] {
			falling = false
		}
	}
	return rising || falling
}

// subject splits a message of the library that starts with the element it
// is about ("CHARACTERISTIC name: ..." or "CHARACTERISTIC name axis 1: ...")
// into that element and the rest. Without such a start, or when the data
// set has no such element, it returns nil and the whole text.
func (d *Dataset) subject(text string) (*Ref, string) {
	words := strings.SplitN(text, " ", 3)
	if len(words) < 3 {
		return nil, text
	}
	name, rest := words[1], words[2]
	if strings.HasSuffix(name, ":") {
		name = strings.TrimSuffix(name, ":")
	} else if !strings.HasPrefix(rest, "axis ") {
		return nil, text
	}
	r := Ref{words[0], name}
	if !d.known[r] {
		return nil, text
	}
	return &r, rest
}

// messageRows lists the warnings and errors of the whole data set, with a
// link to every element that has one.
func (d *Dataset) messageRows() []Row {
	var rows []Row
	if len(d.general) > 0 {
		rows = append(rows, Row{Name: "Files and data set", Heading: true})
		for _, m := range d.general {
			rows = append(rows, Row{Depth: 1, Name: m.Severity.String(), Value: m.Text, Severity: m.Severity})
		}
	}
	if d.errorCount+d.warningCount == 0 {
		if len(rows) == 0 {
			rows = append(rows, Row{Name: "Result", Value: d.checked()})
		}
		return rows
	}
	for _, level := range []Severity{Error, Warning} {
		title := "Elements with errors"
		if level == Warning {
			title = "Elements with warnings"
		}
		first := true
		for i := range d.entries {
			e := &d.entries[i]
			if e.Severity != level || e.Kind == KindMessages {
				continue
			}
			if first {
				rows = append(rows, Row{Name: title, Heading: true})
				first = false
			}
			rows = append(rows, Row{Depth: 1, Name: e.Kind, Value: e.Name, Link: &Ref{e.Kind, e.Name}})
			for _, m := range d.problems[e.Ref] {
				rows = append(rows, Row{Depth: 2, Name: m.Severity.String(), Value: m.Text, Severity: m.Severity})
			}
		}
	}
	return rows
}

// checked says what was looked at, for a data set without findings.
func (d *Dataset) checked() string {
	switch {
	case d.module != nil && d.memory != nil:
		return fmt.Sprintf("No warnings or errors: the values of all %s could be read and are within their limits.",
			countOf(len(d.module.CalibrationObjectNames()), "calibration object"))
	case d.module != nil:
		return "No warnings or errors: the description file defines everything its calibration objects refer to. Values are checked when a data file is loaded with it."
	}
	return "No warnings or errors while reading the files."
}
