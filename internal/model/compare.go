package model

import (
	"fmt"
	"math"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/cdfx"
)

// KindComparison is the kind of the page that puts the values of one
// calibration object from several sources next to each other. It belongs
// to no data set.
const KindComparison = "COMPARISON"

// Source is one place the values of calibration objects come from: the
// data file or the CDF file of a data set.
type Source struct {
	// Label names the source for the user. Short does the same in a few
	// characters, for places where two sources are named together.
	Label, Short string
	Dataset      *Dataset
	CDF          bool
}

// Sources lists where the data sets hold values, in their order, the data
// file before the CDF file. labels name the data sets, marks do the same
// in a few characters; without marks the labels are used. A data set with
// both files gets a name for each.
func Sources(sets []*Dataset, labels, marks []string) []Source {
	if marks == nil {
		marks = labels
	}
	var out []Source
	for i, d := range sets {
		data, cdf := d.module != nil && d.memory != nil, d.cdf != nil
		if data && cdf {
			out = append(out,
				Source{labels[i] + ", data file", strings.TrimSpace(marks[i] + " data file"), d, false},
				Source{labels[i] + ", CDF file", strings.TrimSpace(marks[i] + " CDF file"), d, true})
		} else if data || cdf {
			out = append(out, Source{labels[i], marks[i], d, cdf})
		}
	}
	return out
}

// names returns the calibration objects the source holds.
func (s Source) names() []string {
	d := s.Dataset
	var out []string
	if s.CDF {
		for name := range d.cdfByID {
			out = append(out, name)
		}
		return out
	}
	for _, name := range d.module.CalibrationObjectNames() {
		if d.calibrationObject(name) != nil {
			out = append(out, name)
		}
	}
	return out
}

// describe returns the description the source has for an object.
func (s Source) describe(name string) string {
	d := s.Dataset
	if s.CDF {
		if in := d.cdfByID[name]; in != nil {
			return in.LongName
		}
		return ""
	}
	if ref := d.calibrationObject(name); ref != nil {
		for _, i := range d.byName[strings.ToLower(name)] {
			if d.entries[i].Ref == *ref {
				return d.entries[i].Description
			}
		}
	}
	return ""
}

// item is one value or one axis point: a number or a text.
type item struct {
	number float64
	text   string
	isText bool
}

// format writes the item, a number with the given decimal places (-1 for
// as many as it has).
func (a item) format(decimals int) string {
	if a.isText {
		return a.text
	}
	return formatPhysical(a.number, decimals)
}

func (a item) equals(b item) bool {
	if a.isText || b.isText {
		return a.isText == b.isText && a.text == b.text
	}
	return sameNumber(a.number, b.number)
}

// sameNumber reports whether two physical values are the same. A data file
// gives the result of a conversion and a CDF file a decimal text, so the
// last bits may differ without any difference in the files.
func sameNumber(a, b float64) bool {
	const tolerance = 1e-9
	switch {
	case a == b, math.IsNaN(a) && math.IsNaN(b):
		return true
	case math.IsInf(a, 0) || math.IsInf(b, 0):
		return false
	}
	return math.Abs(a-b) <= tolerance*math.Max(math.Abs(a), math.Abs(b))
}

// content is what one source holds for an object, in a form that does not
// depend on the kind of source.
type content struct {
	// view shows the values as the source has them.
	view func() ValueView
	// failed says why there are no values.
	failed string
	dims   []int
	values []item
	axes   [][]item
	// decimals and axisDecimals are the decimal places of the display
	// formats, -1 without one.
	decimals     int
	axisDecimals []int
}

// content reads an object from the source. The second result is false
// when the source does not have the object.
func (s Source) content(name string) (content, bool) {
	d := s.Dataset
	if s.CDF {
		in := d.cdfByID[name]
		if in == nil {
			return content{}, false
		}
		return d.cdfContent(in), true
	}
	if d.module == nil || d.memory == nil || d.calibrationObject(name) == nil {
		return content{}, false
	}
	v, err := d.module.ReadValues(name, d.memory)
	if err != nil {
		message := err.Error()
		return content{failed: message, view: func() ValueView { return ValueView{Message: message} }}, true
	}
	return dataContent(&v), true
}

func dataContent(v *a2l.CalibrationValues) content {
	c := content{view: func() ValueView { return dataView(v) }, decimals: -1}
	n := 1
	for _, d := range v.Dims {
		n *= d
	}
	switch {
	case v.Kind == "ASCII":
		c.values = []item{{text: v.String, isText: true}}
	case v.Kind == "BLOB":
		c.dims = []int{len(v.Bytes)}
		for _, b := range v.Bytes {
			c.values = append(c.values, item{number: float64(b)})
		}
	case n == 0 || len(v.Phys) < n:
		c.failed = "The object has no values."
	default:
		c.dims = v.Dims
		c.values = items(n, v.Phys, v.Text)
		c.decimals = v.Decimals()
		for i := range v.Axes {
			ax := &v.Axes[i]
			c.axes = append(c.axes, items(max(len(ax.Phys), len(ax.Text)), ax.Phys, ax.Text))
			c.axisDecimals = append(c.axisDecimals, Decimals(ax.Format))
		}
	}
	return c
}

// items makes n values of the numbers, or of the texts where there are
// some.
func items(n int, numbers []float64, texts []string) []item {
	out := make([]item, n)
	for i := range out {
		switch {
		case i < len(texts):
			out[i] = item{text: texts[i], isText: true}
		case i < len(numbers):
			out[i] = item{number: numbers[i]}
		}
	}
	return out
}

func (d *Dataset) cdfContent(in *cdfx.Instance) content {
	c := content{view: func() ValueView { return d.cdfView(in) }, decimals: -1}
	view := c.view()
	switch {
	case view.Message != "":
		c.failed = view.Message
	case len(in.Values) == 0: // coded, as for a BLOB: shown as a text, compared value by value
		c.dims = []int{len(in.Coded)}
		c.values = cdfItems(in.Coded)
	case !view.HasGrid():
		c.values = cdfItems(in.Values)
	default:
		c.dims = view.Dims
		c.values = cdfItems(in.Values)
		for _, points := range d.cdfAxes(in) {
			c.axes = append(c.axes, cdfItems(points))
			c.axisDecimals = append(c.axisDecimals, -1)
		}
	}
	return c
}

func cdfItems(values []cdfx.Value) []item {
	out := make([]item, len(values))
	for i, v := range values {
		out[i] = item{number: v.Number, text: v.Text, isText: v.IsText}
	}
	return out
}

// shape returns the sizes that are not 1: a scalar and an array of one
// value are the same thing.
func shape(dims []int) []int {
	var out []int
	for _, d := range dims {
		if d != 1 {
			out = append(out, d)
		}
	}
	return out
}

// difference is the result of comparing what two sources hold.
type difference struct {
	// unlike says why the values cannot be compared one by one.
	unlike string
	// neither is set when no source has values: nothing differs then, the
	// object is as unreadable in one as in the other.
	neither bool
	// of total values, differing ones differ.
	differing, total int
	// largest is the largest difference between two numbers.
	largest float64
	// axes holds for every axis how many of its points differ.
	axes []int
}

// differs reports whether the two sources hold anything different.
func (x difference) differs() bool {
	if x.unlike != "" || x.differing > 0 {
		return true
	}
	for _, n := range x.axes {
		if n > 0 {
			return true
		}
	}
	return false
}

// String says in a line what differs.
func (x difference) String() string {
	switch {
	case x.unlike != "":
		return x.unlike
	case x.neither:
		return "neither source has values"
	}
	var parts []string
	switch {
	case x.total == 1 && x.differing == 0:
		parts = append(parts, "equal")
	case x.total == 1:
		parts = append(parts, "different")
	case x.differing == 0:
		parts = append(parts, fmt.Sprintf("all %s values are equal", Thousands(x.total)))
	default:
		parts = append(parts, fmt.Sprintf("%s of %s values differ", Thousands(x.differing), Thousands(x.total)))
	}
	if x.largest != 0 {
		parts = append(parts, "largest difference "+formatPhysical(x.largest, -1))
	}
	for dim, n := range x.axes {
		if n > 0 {
			parts = append(parts, fmt.Sprintf("%s of the %s axis differ", countOf(n, "point"), axisLetter(dim)))
		}
	}
	return strings.Join(parts, ", ")
}

// compare compares what two sources hold for the same object, b against a.
func compare(a, b *content) difference {
	var x difference
	switch {
	case a.failed != "" && b.failed != "":
		x.neither = true
	case a.failed != "" || b.failed != "":
		x.unlike = "not comparable: one source has no values"
	case fmt.Sprint(shape(a.dims)) != fmt.Sprint(shape(b.dims)) || len(a.values) != len(b.values):
		size := func(dims []int) string {
			if len(dims) == 0 {
				return "1"
			}
			return sizeText(dims)
		}
		x.unlike = fmt.Sprintf("not comparable: the sizes differ, %s and %s", size(a.dims), size(b.dims))
	default:
		x.total = len(a.values)
		for i := range a.values {
			if a.values[i].equals(b.values[i]) {
				continue
			}
			x.differing++
			if !a.values[i].isText && !b.values[i].isText {
				if d := math.Abs(b.values[i].number - a.values[i].number); d > x.largest {
					x.largest = d
				}
			}
		}
		for dim := 0; dim < len(a.axes) && dim < len(b.axes); dim++ {
			x.axes = append(x.axes, unequal(a.axes[dim], b.axes[dim]))
		}
	}
	return x
}

// unequal counts the positions at which two lists differ; what one of
// them has more counts as well.
func unequal(a, b []item) int {
	n := len(a) - len(b)
	if n < 0 {
		a, b, n = b, a, -n
	}
	for i := range b {
		if !a[i].equals(b[i]) {
			n++
		}
	}
	return n
}

// Common is a calibration object that at least two sources hold.
type Common struct {
	Name, Description string
	// Differs says that not all those sources hold the same for it.
	Differs bool
	search  string // name and description in lower case
}

// Comparable returns the calibration objects that at least two of the
// sources hold, sorted by name, and whether their values differ. It reads
// every one of them from every source, on all processors.
func Comparable(sources []Source) []Common {
	holders := map[string]int{}
	var names []string
	for _, s := range sources {
		for _, name := range s.names() {
			if holders[name]++; holders[name] == 2 {
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	out := make([]Common, len(names))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				out[i] = common(sources, names[i])
			}
		}()
	}
	for i := range names {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return out
}

func common(sources []Source, name string) Common {
	c := Common{Name: name}
	var first *content
	for _, s := range sources {
		held, ok := s.content(name)
		if !ok {
			continue
		}
		if c.Description == "" {
			c.Description = s.describe(name)
		}
		if first == nil {
			first = &held
		} else if !c.Differs {
			c.Differs = compare(first, &held).differs()
		}
	}
	c.search = strings.ToLower(c.Name + "\n" + c.Description)
	return c
}

// FilterCommon returns the indices of the objects that contain every word
// of the text in their name or description, in any case. With different
// set, only those whose values differ are returned.
func FilterCommon(list []Common, text string, different bool) []int {
	words := strings.Fields(strings.ToLower(text))
	var out []int
entries:
	for i := range list {
		if different && !list[i].Differs {
			continue
		}
		for _, w := range words {
			if !strings.Contains(list[i].search, w) {
				continue entries
			}
		}
		out = append(out, i)
	}
	return out
}

// Compare returns the page that compares a calibration object between the
// sources that hold it: what every source holds, how the others differ
// from the first of them, and the views of the values. The views start
// with the changes, one for every source after the first, those that
// show a change before those that show none; then come the values of
// every source. The last result is false when fewer than two sources hold
// the object.
func Compare(sources []Source, name string) (Detail, []ValueView, bool) {
	detail := Detail{Ref: Ref{KindComparison, name}}
	type held struct {
		Source
		content
	}
	var all []held
	for _, s := range sources {
		if c, ok := s.content(name); ok {
			all = append(all, held{s, c})
			if detail.Description == "" {
				detail.Description = s.describe(name)
			}
		}
	}
	if len(all) < 2 {
		return detail, nil, false
	}
	var changes, same, own []ValueView
	detail.Rows = append(detail.Rows, Row{Name: "Sources", Heading: true})
	for i := range all {
		view := all[i].view()
		view.Source, view.Edit = all[i].Label, NoEdit
		own = append(own, view)
		text := view.Summary
		if view.Message != "" {
			text = view.Message
		}
		detail.Rows = append(detail.Rows, Row{Depth: 1, Name: all[i].Label, Value: text})
	}
	reference := &all[0]
	detail.Rows = append(detail.Rows, Row{Name: "Compared with " + reference.Label, Heading: true})
	for i := range all[1:] {
		other := &all[1+i]
		x := compare(&reference.content, &other.content)
		detail.Rows = append(detail.Rows, Row{Depth: 1, Name: other.Label, Value: x.String()})
		view := changeView(&reference.Source, &other.Source, &reference.content, &other.content, x)
		if x.differs() {
			changes = append(changes, view)
		} else {
			same = append(same, view)
		}
	}
	return detail, append(append(changes, same...), own...), true
}

// changeView shows what changed from a to b, value by value: where the
// two differ the table has the value of b, and the value of a as what the
// cell held before (Grid.Old). The same goes for the points of the axes.
func changeView(sourceA, sourceB *Source, a, b *content, x difference) ValueView {
	out := ValueView{Source: fmt.Sprintf("Changes from %s to %s", sourceA.Short, sourceB.Short)}
	text := x.String()
	text = strings.ToUpper(text[:1]) + text[1:]
	if x.unlike != "" || x.neither {
		out.Message = text + ". Choose a source to see what it holds."
		return out
	}
	out.Summary = text
	out.Dims = a.dims
	// both sides of a place in the table: equal ones with the decimal
	// places of their format, different ones in full if those places
	// would hide the difference
	pair := func(p, q item, decimals int) (was, is string) {
		was, is = p.format(decimals), q.format(decimals)
		if p.equals(q) {
			return "", is
		}
		if was == is {
			was, is = p.format(-1), q.format(-1)
		}
		return was, is
	}
	axis := func(dim, i int) (was, is string) {
		switch {
		case dim >= len(a.axes) || i >= len(a.axes[dim]):
			return "", fmt.Sprint(i)
		case dim < len(b.axes) && i < len(b.axes[dim]):
			return pair(a.axes[dim][i], b.axes[dim][i], a.axisDecimals[dim])
		}
		return "", a.axes[dim][i].format(a.axisDecimals[dim])
	}
	out.plane = func(dim, i int, _ Mode) string {
		was, is := axis(dim, i)
		if was != "" {
			return was + " -> " + is
		}
		return is
	}
	out.grid = func(_ Mode, plane []int) Grid {
		g, index := arrayGrid(a.dims, plane, len(a.axes) > 0, nil,
			func(dim, i int) string { _, is := axis(dim, i); return is },
			func(i int) string { _, is := pair(a.values[i], b.values[i], a.decimals); return is })
		if g.Legend != "" {
			g.Legend += ". "
		}
		g.Legend += fmt.Sprintf("Struck through: %s, after it: %s", sourceA.Short, sourceB.Short)
		g.Old = func(row, col int) string {
			was := ""
			switch {
			case row < 0 && col < 0:
			case row < 0:
				if len(a.axes) > 0 {
					was, _ = axis(0, col)
				}
			case col < 0:
				if len(a.dims) > 1 {
					was, _ = axis(1, row)
				}
			default:
				was, _ = pair(a.values[index(row, col)], b.values[index(row, col)], a.decimals)
			}
			return was
		}
		return g
	}
	state := func(c *content) chartData {
		return chartData{dims: c.dims, hasAxes: len(c.axes) > 0,
			value:  func(i int) float64 { return c.values[i].value() },
			points: func(dim int) []float64 { return numbers(c.axes, dim) },
			label:  func(dim, i int) string { return out.plane(dim, i, Physical) },
			text: func(i int) string {
				was, is := pair(a.values[i], b.values[i], a.decimals)
				if was != "" {
					return was + " -> " + is
				}
				return is
			},
		}
	}
	out.chart = func(plane []int) (Chart, bool) {
		is, ok := state(b).chart(plane)
		if !ok {
			return Chart{}, false
		}
		was, _ := state(a).chart(plane)
		return is.withOld(was, sourceB.Short, sourceA.Short), true
	}
	return out
}

// value returns the item as a number, NaN for a text.
func (a item) value() float64 {
	if a.isText {
		return math.NaN()
	}
	return a.number
}

// numbers returns the points of an axis as numbers, nil when the axis
// does not exist or holds a text.
func numbers(axes [][]item, dim int) []float64 {
	if dim >= len(axes) {
		return nil
	}
	out := make([]float64, len(axes[dim]))
	for i, p := range axes[dim] {
		if p.isText {
			return nil
		}
		out[i] = p.number
	}
	return out
}
