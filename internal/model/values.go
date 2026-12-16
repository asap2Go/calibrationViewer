package model

import (
	"fmt"
	"math"
	"strings"

	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/cdfx"
	"github.com/asap2Go/calibrationReader/v2/memory"
)

// Grid is a table of values with a header row and a header column. The
// functions are called for the visible cells only.
type Grid struct {
	Rows, Cols int
	// Legend says what the header row and the header column hold, with
	// the units of the axes when the headers are physical values.
	Legend    string
	ColHeader func(col int) string
	RowHeader func(row int) string
	Cell      func(row, col int) string
	// Old is set for a table that shows changes. It returns what a cell
	// held before, or "" for a cell that did not change; row -1 asks for
	// a cell of the header row, col -1 for one of the header column.
	Old func(row, col int) string
	// TextCol is the column that holds text and is written from the left;
	// all other columns hold numbers. It is -1 without such a column.
	TextCol int
	// Index returns the position of a cell in the values of the element,
	// as Dataset.SetValue takes it. It is nil for a table whose cells
	// cannot be changed.
	Index func(row, col int) int
}

// EditKind says how the values of a view can be changed.
type EditKind int

const (
	// NoEdit: the values cannot be changed.
	NoEdit EditKind = iota
	// EditCells: single values, see Dataset.SetValue.
	EditCells
	// EditText: the text as a whole, see Dataset.SetString.
	EditText
)

// ValueView is the content of an element as one source holds it.
type ValueView struct {
	// Source says where the values come from: the data file or the CDF file.
	Source string
	// Summary describes the values in a line: kind, size, data type, unit.
	Summary string
	// Message is set when there are no values to show, and says why.
	Message string
	// Text is the content of a text object.
	Text string
	// Internal reports whether the internal values are known, so that the
	// modes Decimal, Hex and Binary show something else than Physical.
	Internal bool
	// Dims are the sizes of the value array, X first. The grid shows X and
	// Y; the position along the further dimensions is chosen by the caller.
	Dims []int
	// Edit says how the values can be changed. Only values of the data
	// file can.
	Edit EditKind

	grid  func(mode Mode, plane []int) Grid
	plane func(dim, index int, mode Mode) string
	chart func(plane []int) (Chart, bool)
}

// HasGrid reports whether the view has a table of values.
func (v *ValueView) HasGrid() bool { return v.grid != nil }

// Grid returns the table of values in the given mode. plane holds the
// positions along the third and further dimensions; missing ones are 0.
func (v *ValueView) Grid(mode Mode, plane []int) Grid {
	return v.grid(mode, v.full(plane))
}

// full returns a position for every dimension from the positions along
// the third and further ones.
func (v *ValueView) full(plane []int) []int {
	full := make([]int, len(v.Dims))
	for i := 2; i < len(v.Dims); i++ {
		if i-2 < len(plane) && plane[i-2] >= 0 && plane[i-2] < v.Dims[i] {
			full[i] = plane[i-2]
		}
	}
	return full
}

// PlaneLabel names a position along dimension dim (2 for Z), for choosing
// the plane of a cuboid: the axis point, or the index without axis.
func (v *ValueView) PlaneLabel(dim, index int, mode Mode) string {
	if v.plane == nil {
		return fmt.Sprint(index)
	}
	return v.plane(dim, index, mode)
}

// Values returns the content of an element from every source that holds it:
// the data file first, then the CDF file. It is empty for elements that
// have no values.
func (d *Dataset) Values(r Ref) []ValueView {
	var out []ValueView
	switch {
	case r.Kind == KindMemory && d.memory != nil:
		for i := range d.memory.Segments {
			if s := &d.memory.Segments[i]; blockName(s) == r.Name {
				out = append(out, dumpView(s))
			}
		}
	case r.Kind == KindCDF:
		if in := d.cdfByID[r.Name]; in != nil {
			out = append(out, d.cdfView(in))
		}
	case calibrationKinds[r.Kind] && d.module != nil && d.known[r]:
		if d.memory != nil {
			v, err := d.module.ReadValues(r.Name, d.memory)
			if err != nil {
				out = append(out, ValueView{Source: "Data file", Message: err.Error()})
			} else {
				out = append(out, dataView(&v))
			}
		}
		if in := d.cdfByID[r.Name]; in != nil {
			out = append(out, d.cdfView(in))
		}
	}
	return out
}

// axisText writes point i of an axis of a value read from the data file.
func axisText(ax *a2l.AxisValues, i int, mode Mode) string {
	switch {
	case mode != Physical && i < len(ax.Raw):
		return FormatInternal(ax.Raw[i], ax.DataType, mode)
	case i < len(ax.Text):
		return ax.Text[i]
	case i < len(ax.Phys):
		return formatPhysical(ax.Phys[i], Decimals(ax.Format))
	}
	return fmt.Sprint(i)
}

// dataView shows values read from the data file.
func dataView(v *a2l.CalibrationValues) ValueView {
	out := ValueView{Source: "Data file"}
	summary := []string{v.Kind}
	switch v.Kind {
	case "ASCII":
		out.Text = v.String
		out.Summary = fmt.Sprintf("ASCII, %s", countOf(len([]rune(v.String)), "character"))
		out.Edit = EditText
		return out
	case "BLOB":
		out.Summary = fmt.Sprintf("BLOB, %s bytes", Thousands(len(v.Bytes)))
		out.Dims = []int{len(v.Bytes)}
		out.grid = func(Mode, []int) Grid { return dumpGrid(0, v.Bytes) }
		return out
	}
	n := 1
	for _, d := range v.Dims {
		n *= d
	}
	if n == 0 || len(v.Phys) < n {
		out.Message = "The object has no values."
		return out
	}
	out.Dims = v.Dims
	out.Internal = len(v.Raw) >= n
	out.Edit = EditCells
	if n > 1 {
		summary = append(summary, sizeText(v.Dims))
	}
	if v.DataType != "" {
		summary = append(summary, v.DataType)
	}
	if unit := strings.TrimSpace(v.Unit); unit != "" {
		summary = append(summary, "unit "+unit)
	}
	if v.LimitsSet {
		summary = append(summary, fmt.Sprintf("limits %s ... %s", formatPhysical(v.LowerLimit, -1), formatPhysical(v.UpperLimit, -1)))
	}
	out.Summary = strings.Join(summary, ", ")
	decimals := v.Decimals()
	cell := func(i int, mode Mode) string {
		switch {
		case mode != Physical && out.Internal:
			return FormatInternal(v.Raw[i], v.DataType, mode)
		case i < len(v.Text):
			return v.Text[i]
		}
		return formatPhysical(v.Phys[i], decimals)
	}
	axis := func(dim, i int, mode Mode) string {
		if dim < len(v.Axes) {
			return axisText(&v.Axes[dim], i, mode)
		}
		return fmt.Sprint(i)
	}
	// the unit of an axis belongs to its physical values; texts have none
	units := make([]string, len(v.Axes))
	for i := range v.Axes {
		if len(v.Axes[i].Text) == 0 {
			units[i] = v.Axes[i].Unit
		}
	}
	out.plane = axis
	out.grid = func(mode Mode, plane []int) Grid {
		shown := units
		if mode != Physical {
			shown = nil
		}
		g, index := arrayGrid(v.Dims, plane, len(v.Axes) > 0, shown,
			func(dim, i int) string { return axis(dim, i, mode) },
			func(i int) string { return cell(i, mode) })
		g.Index = index
		return g
	}
	if len(v.Text) == 0 {
		out.chart = chartData{dims: v.Dims, hasAxes: len(v.Axes) > 0, units: units, unit: v.Unit,
			value: func(i int) float64 { return v.Phys[i] },
			points: func(dim int) []float64 {
				if dim < len(v.Axes) && len(v.Axes[dim].Text) == 0 {
					return v.Axes[dim].Phys
				}
				return nil
			},
			label: func(dim, i int) string { return axis(dim, i, Physical) },
			text:  func(i int) string { return cell(i, Physical) },
		}.chart
	}
	return out
}

// arrayGrid lays out an array with X varying fastest: X along the columns,
// Y along the rows, at the position plane of the further dimensions.
// units are the units of the axes, as far as they are known and apply.
// The second result gives the position of a cell in the array.
func arrayGrid(dims, plane []int, hasAxes bool, units []string, axis func(dim, i int) string, cell func(i int) string) (Grid, func(row, col int) int) {
	g := Grid{TextCol: -1}
	var offset int
	g.Rows, g.Cols, offset = planeOf(dims, plane)
	single := g.Rows*g.Cols == 1 && !hasAxes
	named := func(dim int) string { return axisName(dim, units) }
	switch {
	case len(dims) > 1 && hasAxes:
		g.Legend = named(0) + " across, " + named(1) + " down"
	case hasAxes:
		g.Legend = named(0) + " across"
	case len(dims) > 1:
		g.Legend = "Index X across, index Y down"
	case !single:
		g.Legend = "Index across"
	}
	g.ColHeader = func(c int) string {
		if single {
			return "Value"
		}
		return axis(0, c)
	}
	g.RowHeader = func(r int) string {
		if len(dims) > 1 {
			return axis(1, r)
		}
		if hasAxes {
			return "Value"
		}
		return ""
	}
	index := func(r, c int) int { return offset + r*g.Cols + c }
	g.Cell = func(r, c int) string { return cell(index(r, c)) }
	return g, index
}

// planeOf returns the size of a plane of an array, X along the columns
// and Y along the rows, and where the plane begins in the array.
func planeOf(dims, plane []int) (rows, cols, offset int) {
	rows, cols = 1, 1
	if len(dims) > 0 {
		cols = dims[0]
	}
	if len(dims) > 1 {
		rows = dims[1]
	}
	stride := rows * cols
	for i := 2; i < len(dims); i++ {
		offset += plane[i] * stride
		stride *= dims[i]
	}
	return rows, cols, offset
}

// axisName names an axis by its letter, with its unit when it has one.
func axisName(dim int, units []string) string {
	if dim < len(units) && strings.TrimSpace(units[dim]) != "" {
		return axisLetter(dim) + " " + bracketed(units[dim])
	}
	return axisLetter(dim)
}

// bracketed writes a unit in square brackets. Many description files
// write their units that way already ("[Nm]"); those are left as they are.
func bracketed(unit string) string {
	unit = strings.TrimSpace(unit)
	if strings.HasPrefix(unit, "[") && strings.HasSuffix(unit, "]") {
		return unit
	}
	return "[" + unit + "]"
}

// cdfView shows the values of a CDF object.
func (d *Dataset) cdfView(in *cdfx.Instance) ValueView {
	out := ValueView{Source: "CDF file"}
	summary := []string{in.Category}
	if len(in.Values) == 0 {
		if len(in.Coded) == 0 {
			out.Message = "The CDF file holds no values for this object."
			return out
		}
		out.Summary = in.Category + ", coded values"
		words := make([]string, len(in.Coded))
		for i, c := range in.Coded {
			words[i] = c.String()
		}
		out.Text = strings.Join(words, " ")
		return out
	}
	if len(in.Values) == 1 && in.Values[0].IsText && len(in.Axes) == 0 {
		out.Summary = in.Category
		out.Text = in.Values[0].Text
		return out
	}
	n := 1
	for _, s := range in.Dims {
		n *= s
	}
	dims := in.Dims
	if n != len(in.Values) {
		dims = []int{len(in.Values)} // irregular groups: shown as a list
	}
	out.Dims = dims
	if len(in.Values) > 1 {
		summary = append(summary, sizeText(dims))
	}
	if unit := strings.TrimSpace(in.Unit); unit != "" {
		summary = append(summary, "unit "+unit)
	}
	out.Summary = strings.Join(summary, ", ")
	text := func(v cdfx.Value) string {
		if v.IsText {
			return v.Text
		}
		return formatPhysical(v.Number, -1)
	}
	axes := d.cdfAxes(in)
	units := make([]string, len(in.Axes))
	for i, ax := range in.Axes {
		units[i] = ax.Unit
	}
	axis := func(dim, i int) string {
		if dim < len(axes) && i < len(axes[dim]) {
			return text(axes[dim][i])
		}
		return fmt.Sprint(i)
	}
	out.plane = func(dim, i int, _ Mode) string { return axis(dim, i) }
	out.grid = func(_ Mode, plane []int) Grid {
		g, _ := arrayGrid(dims, plane, len(axes) > 0, units, axis, func(i int) string { return text(in.Values[i]) })
		return g
	}
	out.chart = chartData{dims: dims, hasAxes: len(axes) > 0, units: units, unit: in.Unit,
		value:  func(i int) float64 { return cdfNumber(in.Values[i]) },
		points: func(dim int) []float64 { return cdfNumbers(axes, dim) },
		label:  axis,
		text:   func(i int) string { return text(in.Values[i]) },
	}.chart
	return out
}

// cdfNumber returns a value of a CDF file as a number, NaN for a text.
func cdfNumber(v cdfx.Value) float64 {
	if v.IsText {
		return math.NaN()
	}
	return v.Number
}

// cdfNumbers returns the points of an axis of a CDF object as numbers,
// nil when the axis does not exist or holds a text.
func cdfNumbers(axes [][]cdfx.Value, dim int) []float64 {
	if dim >= len(axes) {
		return nil
	}
	out := make([]float64, len(axes[dim]))
	for i, v := range axes[dim] {
		if v.IsText {
			return nil
		}
		out[i] = v.Number
	}
	return out
}

// cdfAxes returns the points of the axes of a CDF object. A shared axis
// has its points in the object it names.
func (d *Dataset) cdfAxes(in *cdfx.Instance) [][]cdfx.Value {
	axes := make([][]cdfx.Value, len(in.Axes))
	for i, ax := range in.Axes {
		axes[i] = ax.Values
		if ref := d.cdfByID[ax.Ref]; len(axes[i]) == 0 && ref != nil {
			axes[i] = ref.Values
		}
	}
	return axes
}

// dumpView shows a block of the data file byte by byte.
func dumpView(s *memory.Segment) ValueView {
	return ValueView{
		Source:  "Data file",
		Summary: fmt.Sprintf("%s bytes from 0x%08X", Thousands(len(s.Data)), s.Start),
		Dims:    []int{len(s.Data)},
		grid:    func(Mode, []int) Grid { return dumpGrid(s.Start, s.Data) },
	}
}

const dumpWidth = 16

// dumpGrid lays out bytes in rows of 16 with their address in front and
// their printable characters behind.
func dumpGrid(start uint32, data []byte) Grid {
	first := int(start % dumpWidth) // the rows begin at multiples of 16
	base := uint64(start) - uint64(first)
	g := Grid{Rows: (first + len(data) + dumpWidth - 1) / dumpWidth, Cols: dumpWidth + 1, TextCol: dumpWidth,
		Legend: "Address down, offset across"}
	g.ColHeader = func(c int) string {
		if c == dumpWidth {
			return "Text"
		}
		return fmt.Sprintf("%02X", c)
	}
	g.RowHeader = func(r int) string { return fmt.Sprintf("0x%08X", base+uint64(r)*dumpWidth) }
	g.Cell = func(r, c int) string {
		if c < dumpWidth {
			if i := r*dumpWidth + c - first; i >= 0 && i < len(data) {
				return fmt.Sprintf("%02X", data[i])
			}
			return ""
		}
		var b strings.Builder
		for k := 0; k < dumpWidth; k++ {
			i := r*dumpWidth + k - first
			switch {
			case i < 0 || i >= len(data):
				b.WriteByte(' ')
			case data[i] >= 0x20 && data[i] < 0x7F:
				b.WriteByte(data[i])
			default:
				b.WriteByte('.')
			}
		}
		return b.String()
	}
	return g
}
