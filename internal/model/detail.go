package model

import (
	"fmt"
	"strings"

	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/cdfx"
)

// Row is a line of the detail view: a name and a value. A row whose value
// names another element carries a link to it. A heading starts a group of
// rows and has no value. A row that is a warning or an error says so in
// Severity.
type Row struct {
	Depth    int // indentation
	Name     string
	Value    string
	Link     *Ref
	Heading  bool
	Severity Severity
}

// Detail is everything the data set knows about an element.
type Detail struct {
	Ref
	Description string
	Rows        []Row
}

// calibrationKinds are the kinds of element whose values a data file holds.
var calibrationKinds = map[string]bool{"CHARACTERISTIC": true, "AXIS_PTS": true, "BLOB": true}

// Detail returns the rows of an element. The second result is false when
// the data set has no such element.
func (d *Dataset) Detail(r Ref) (Detail, bool) {
	out := Detail{Ref: r}
	if !d.known[r] {
		return out, false
	}
	switch r.Kind {
	case KindOverview:
		out.Description = "Summary of the data set"
		out.Rows = d.overview()
	case KindMessages:
		out.Description = "Warnings and errors of the data set"
		out.Rows = d.messageRows()
	case KindMemory:
		for i := range d.memory.Segments {
			if s := &d.memory.Segments[i]; blockName(s) == r.Name {
				out.Description = "Contiguous block of the data file"
				out.Rows = []Row{
					{Name: "First address", Value: fmt.Sprintf("0x%08X", s.Start)},
					{Name: "Last address", Value: fmt.Sprintf("0x%08X", s.End()-1)},
					{Name: "Size", Value: Thousands(len(s.Data)) + " bytes"},
				}
			}
		}
	case KindCDF:
		in := d.cdfByID[r.Name]
		out.Description = in.LongName
		out.Rows = d.cdfRows(in)
	default:
		if d.tree != nil {
			out.Description, out.Rows, _ = d.tree.detail(r)
			break
		}
		e, _ := d.module.Element(r.Kind, r.Name)
		out.Description = e.Description
		for _, m := range d.problems[r] {
			out.Rows = append(out.Rows, Row{Name: m.Severity.String(), Value: m.Text, Severity: m.Severity})
		}
		out.Rows = d.propertyRows(out.Rows, e.Properties, 0)
		if _, ok := d.cdfByID[r.Name]; ok && (calibrationKinds[r.Kind] || r.Kind == "INSTANCE") {
			out.Rows = append(out.Rows, Row{Name: "Values in the CDF file", Value: r.Name, Link: &Ref{KindCDF, r.Name}})
		}
		if users := d.usedBy[a2l.ElementRef{Kind: r.Kind, Name: r.Name}]; len(users) > 0 {
			out.Rows = append(out.Rows, Row{Name: fmt.Sprintf("Referenced by %s", countOf(len(users), "element")), Heading: true})
			for _, u := range users {
				out.Rows = append(out.Rows, Row{Depth: 1, Name: u.Kind, Value: u.Name, Link: &Ref{u.Kind, u.Name}})
			}
		}
	}
	return out, true
}

func countOf(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return Thousands(n) + " " + noun + "s"
}

// propertyRows turns the properties of an element into rows. The unit
// belongs to the conversion and not to the element that uses it, so it is
// shown below every conversion: nobody should have to follow the link to
// learn in what a value is measured.
func (d *Dataset) propertyRows(rows []Row, props []a2l.Property, depth int) []Row {
	for _, p := range props {
		// a row is one line: a text of several lines gets a row for each
		lines := strings.Split(strings.TrimRight(strings.ReplaceAll(p.Value, "\r", ""), "\n"), "\n")
		row := Row{Depth: depth, Name: p.Name, Value: lines[0]}
		if p.Ref != nil {
			row.Link = &Ref{p.Ref.Kind, p.Ref.Name}
		}
		rows = append(rows, row)
		for _, line := range lines[1:] {
			rows = append(rows, Row{Depth: depth, Value: line})
		}
		if p.Ref != nil && p.Ref.Kind == "COMPU_METHOD" {
			if unit := d.unit(p.Ref.Name); unit != "" {
				rows = append(rows, Row{Depth: depth, Name: "Unit", Value: unit})
			}
		}
		rows = d.propertyRows(rows, p.Children, depth+1)
	}
	return rows
}

// unit returns the unit of a conversion, or nothing.
func (d *Dataset) unit(conversion string) string {
	e, ok := d.module.Element("COMPU_METHOD", conversion)
	if !ok {
		return ""
	}
	for _, p := range e.Properties {
		if p.Name == "Unit" {
			return strings.TrimSpace(p.Value)
		}
	}
	return ""
}

// describedBy returns the element of the description file a CDF object
// belongs to.
func (d *Dataset) describedBy(name string) *Ref {
	for _, kind := range []string{"CHARACTERISTIC", "AXIS_PTS", "BLOB", "INSTANCE"} {
		if r := (Ref{kind, name}); d.known[r] {
			return &r
		}
	}
	return nil
}

func (d *Dataset) cdfRows(in *cdfx.Instance) []Row {
	rows := []Row{{Name: "Category", Value: in.Category}}
	add := func(name, value string, link *Ref) {
		if value != "" {
			rows = append(rows, Row{Name: name, Value: value, Link: link})
		}
	}
	if r := d.describedBy(in.Name); r != nil {
		add("Described by", r.Kind+" "+r.Name, r)
	}
	var feature *Ref
	if r := (Ref{"FUNCTION", in.Feature}); d.known[r] {
		feature = &r
	}
	add("Function", in.Feature, feature)
	add("Unit", in.Unit, nil)
	if len(in.Values) > 0 {
		add("Size", sizeText(in.Dims), nil)
	}
	if in.Variants > 1 {
		add("Variants", fmt.Sprintf("%d, the values of the first one are shown", in.Variants), nil)
	}
	for i, ax := range in.Axes {
		rows = append(rows, Row{Name: "Axis " + axisLetter(i), Value: ax.Category})
		var link *Ref
		if r := (Ref{KindCDF, ax.Ref}); d.known[r] {
			link = &r
		}
		if ax.Ref != "" {
			rows = append(rows, Row{Depth: 1, Name: "Axis points", Value: ax.Ref, Link: link})
		}
		if ax.Unit != "" {
			rows = append(rows, Row{Depth: 1, Name: "Unit", Value: ax.Unit})
		}
	}
	return rows
}

func axisLetter(i int) string {
	return [...]string{"X", "Y", "Z", "4", "5"}[i%5]
}

// sizeText writes the size of an array: 8 x 3.
func sizeText(dims []int) string {
	parts := make([]string, len(dims))
	for i, n := range dims {
		parts[i] = fmt.Sprint(n)
	}
	return strings.Join(parts, " x ")
}

// overview summarizes the data set: its files, whether they belong
// together, and what they contain.
func (d *Dataset) overview() []Row {
	rows := []Row{{Name: "Files", Heading: true}}
	file := func(name, path string) {
		if path == "" {
			path = "not loaded"
		}
		rows = append(rows, Row{Depth: 1, Name: name, Value: path})
	}
	switch {
	case len(d.Files.ODX) > 0:
		for _, path := range d.Files.ODX {
			file("ODX", path)
		}
	case len(d.Files.ARXML) > 0:
		for _, path := range d.Files.ARXML {
			file("ARXML", path)
		}
	default:
		file("Description file", d.Files.A2L)
		file("Data file", d.Files.Data)
		file("CDF file", d.Files.CDF)
	}

	summary := d.Summary()
	if summary == "" {
		summary = "none"
	}
	rows = append(rows, Row{Name: "Warnings and errors", Value: summary, Link: &Ref{KindMessages, d.Name}, Severity: d.entries[1].Severity})

	if d.tree != nil {
		rows = append(rows, Row{Name: d.tree.format() + " files", Heading: true})
		rows = append(rows, d.tree.overview()...)
	}
	if d.module != nil {
		// the versions of the format, the project with its header, the module
		rows = append(rows, Row{Name: "Description file", Heading: true})
		rows = d.propertyRows(rows, d.cd.A2l.Properties(), 1)
	}
	if d.memory != nil {
		rows = append(rows, Row{Name: "Data file", Heading: true},
			Row{Depth: 1, Name: "Content", Value: fmt.Sprintf("%s bytes in %s", Thousands(d.memory.Size()), countOf(len(d.memory.Segments), "block"))})
	}
	if d.epk != nil {
		rows = append(rows, Row{Name: "Do description and data file belong together?", Heading: true})
		switch {
		case !d.epk.Declared:
			rows = append(rows, Row{Depth: 1, Name: "EPK", Value: "The description file declares no EPK, so this cannot be checked."})
		case d.epk.Match:
			rows = append(rows, Row{Depth: 1, Name: "EPK", Value: "matches: " + d.epk.Expected})
		default:
			rows = append(rows,
				Row{Depth: 1, Name: "EPK", Value: "DOES NOT MATCH"},
				Row{Depth: 1, Name: "Expected by the A2L", Value: d.epk.Expected},
				Row{Depth: 1, Name: "Found in the data file", Value: d.epk.Found})
		}
		for _, s := range d.module.SegmentCoverage(d.memory) {
			rows = append(rows,
				Row{Depth: 1, Name: "Segment", Value: s.Name, Link: &Ref{"MEMORY_SEGMENT", s.Name}},
				Row{Depth: 2, Name: "In the data file", Value: fmt.Sprintf("%s of %s bytes", Thousands(int(s.Covered)), Thousands(int(s.Size)))})
		}
	}
	if d.cdf != nil {
		rows = append(rows, Row{Name: "CDF file", Heading: true})
		for _, r := range [][2]string{{"Name", d.cdf.Name}, {"Exported from", strings.TrimSpace(d.cdf.A2L + "  " + d.cdf.DataFile)}} {
			if r[1] != "" {
				rows = append(rows, Row{Depth: 1, Name: r[0], Value: r[1]})
			}
		}
	}
	rows = append(rows, Row{Name: "Elements", Heading: true})
	for _, k := range d.kinds {
		if k.Kind != KindOverview && k.Kind != KindMessages {
			rows = append(rows, Row{Depth: 1, Name: k.Kind, Value: Thousands(k.Count)})
		}
	}
	return rows
}
