package model

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/asap2Go/calibrationReader/v2"
	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/memory"
)

// Values are changed in the memory image of the data file only: the files
// on disk stay as they are until Export writes a new one. Every change is
// kept as the bytes it replaced, so that taking it back restores the image
// exactly, whatever the conversion of the value is.

// patch is a range of the memory image before and after a change.
type patch struct {
	addr     uint32
	old, new []byte
}

// Change is one step of the user: a value, and the dependent values the
// library recalculated with it.
type Change struct {
	// Ref is the element the user changed.
	Ref Ref
	// Text says what was changed, for the status line.
	Text string

	number  int
	patches []patch
}

// recorder passes writes on to the memory image and notes what they
// replace.
type recorder struct {
	image   *memory.Image
	patches []patch
}

func (r *recorder) ReadBytes(addr, n uint32) ([]byte, error) { return r.image.ReadBytes(addr, n) }

func (r *recorder) WriteBytes(addr uint32, b []byte) error {
	current, err := r.image.ReadBytes(addr, uint32(len(b)))
	if err != nil {
		return err
	}
	old := append([]byte(nil), current...)
	if err := r.image.WriteBytes(addr, b); err != nil {
		return err
	}
	if !bytes.Equal(old, b) {
		r.patches = append(r.patches, patch{addr, old, append([]byte(nil), b...)})
	}
	return nil
}

// rollBack takes back everything that was written through the recorder.
func (r *recorder) rollBack() {
	for i := len(r.patches) - 1; i >= 0; i-- {
		r.image.WriteBytes(r.patches[i].addr, r.patches[i].old)
	}
	r.patches = nil
}

// Editable reports whether the data set has values that can be changed:
// that takes a description file and a data file.
func (d *Dataset) Editable() bool { return d.module != nil && d.memory != nil }

// CanEdit returns nil when values of the element can be changed, and says
// why not otherwise.
func (d *Dataset) CanEdit(r Ref) error {
	switch {
	case !d.Editable():
		return errors.New("Values can be changed when a description file and a data file are open together.")
	case r.Kind != "CHARACTERISTIC" && r.Kind != "AXIS_PTS":
		return fmt.Errorf("The values of a %s cannot be changed.", r.Kind)
	case !d.known[r]:
		return fmt.Errorf("There is no %s %s.", r.Kind, r.Name)
	}
	return nil
}

// plain removes the name of the element from the front of an error of the
// library: the user knows which element is shown.
func (d *Dataset) plain(r Ref, err error) error {
	text := err.Error()
	if about, rest := d.subject(text); about != nil && *about == r {
		text = rest
	}
	return errors.New(text)
}

// parseNumber reads a number as the user types it; a comma is accepted as
// decimal separator.
func parseNumber(text string) (float64, error) {
	text = strings.TrimSpace(text)
	if !strings.Contains(text, ".") {
		text = strings.Replace(text, ",", ".", 1)
	}
	v, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", text)
	}
	return v, nil
}

// SetValue changes one value of a calibration object: index is its
// position in the values (Grid.Index), text what the user typed, read as a
// physical value (or the text of a verbal conversion) in mode Physical and
// as an internal value in mode Decimal. The library checks the value as it
// checks every write: limits, read-only objects, the order of axis points.
// What the object fails already does not stand in the way of a change
// (tolerated). On an error nothing is changed.
func (d *Dataset) SetValue(r Ref, index int, text string, mode Mode) error {
	if err := d.CanEdit(r); err != nil {
		return err
	}
	before, err := d.module.ReadValues(r.Name, d.memory)
	if err != nil {
		return d.plain(r, err)
	}
	if index < 0 || index >= len(before.Phys) {
		return fmt.Errorf("the element has no value %d", index)
	}
	rec := &recorder{image: d.memory}
	verbal := len(before.Text) == len(before.Phys)
	write := func(opt a2l.WriteOptions) (err error) {
		switch {
		case mode == Physical && verbal:
			texts := append([]string(nil), before.Text...)
			texts[index] = strings.TrimSpace(text)
			return d.module.WriteText(r.Name, rec, texts, opt)
		case mode == Physical:
			values := append([]float64(nil), before.Phys...)
			if values[index], err = parseNumber(text); err == nil {
				err = d.module.WritePhys(r.Name, rec, values, opt)
			}
			return err
		case mode == Decimal && len(before.Raw) == len(before.Phys):
			values := append([]float64(nil), before.Raw...)
			if values[index], err = parseNumber(text); err == nil {
				err = d.module.WriteRaw(r.Name, rec, values, opt)
			}
			return err
		}
		return errors.New("values are entered as physical or as decimal values: choose one of these two modes")
	}
	err = write(a2l.WriteOptions{})
	opt, wrongBefore := tolerated(&before, index)
	if err != nil && wrongBefore {
		rec.rollBack()
		err = write(opt)
	}
	var after a2l.CalibrationValues
	if err == nil {
		after, err = d.module.ReadValues(r.Name, d.memory)
	}
	if err == nil && opt.IgnoreLimits && outside(&after, after.Phys[index]) {
		// the library did not check the limits this time
		err = fmt.Errorf("element %d: %v is outside the limits [%v, %v]", index, after.Phys[index], after.LowerLimit, after.UpperLimit)
	}
	if err == nil {
		// a conversion that cannot be inverted exactly must not move the
		// values the user did not touch
		for i := range before.Raw {
			if i != index && i < len(after.Raw) && before.Raw[i] != after.Raw[i] && !(math.IsNaN(before.Raw[i]) && math.IsNaN(after.Raw[i])) {
				err = fmt.Errorf("writing this value would also change value %d, because its conversion cannot be inverted exactly", i)
				break
			}
		}
	}
	if err == nil {
		if err = d.updateDependents(rec, r.Name); err != nil {
			err = fmt.Errorf("the values that depend on this one cannot be updated: %w", err)
		}
	}
	if err != nil {
		rec.rollBack()
		return d.plain(r, err)
	}
	what := r.Name
	if len(before.Phys) > 1 {
		what = fmt.Sprintf("%s [%d]", r.Name, index)
	}
	d.record(r, fmt.Sprintf("%s: %s → %s", what, showValue(&before, index, mode), showValue(&after, index, mode)), rec)
	return nil
}

// outside reports whether a physical value breaks the limits of its
// object, with the tolerance the library has when it writes.
func outside(v *a2l.CalibrationValues, x float64) bool {
	if !v.LimitsSet {
		return false
	}
	lo, hi := math.Min(v.LowerLimit, v.UpperLimit), math.Max(v.LowerLimit, v.UpperLimit)
	tolerance := 1e-9 * math.Max(1, math.Max(math.Abs(lo), math.Abs(hi)))
	return x < lo-tolerance || x > hi+tolerance
}

// tolerated returns the checks a change of value index is not held to,
// because the object fails them as it is: the limits when another value
// breaks them, the order of axis points that are out of order. The
// library checks all values of an object at every write, so without this
// an object with two wrong values could never be put right: each
// correction would be refused because of the other value.
func tolerated(v *a2l.CalibrationValues, index int) (opt a2l.WriteOptions, any bool) {
	for i, x := range v.Phys {
		if i != index && outside(v, x) {
			opt.IgnoreLimits = true
			break
		}
	}
	opt.IgnoreMonotony = v.Kind == "AXIS_PTS" && !monotonic(v.Raw)
	return opt, opt.IgnoreLimits || opt.IgnoreMonotony
}

// updateDependents calculates the characteristics that depend on a changed
// object again and writes them through rec. A dependent value outside its
// limits refuses the change, unless that value was outside them before.
func (d *Dataset) updateDependents(rec *recorder, name string) error {
	update := func(opt a2l.WriteOptions) (*recorder, []string, error) {
		written := &recorder{image: d.memory}
		names, err := d.module.UpdateDependents(written, []string{name}, opt)
		return written, names, err
	}
	written, _, strict := update(a2l.WriteOptions{})
	if strict != nil {
		written.rollBack()
		// which values are outside their limits with the change, and
		// which were without it
		var names []string
		var err error
		if written, names, err = update(a2l.WriteOptions{IgnoreLimits: true}); err != nil {
			written.rollBack()
			return strict
		}
		with := d.outsideLimits(names)
		written.rollBack()
		without := d.outsideLimits(names)
		for i := range names {
			for k, is := range with[i] {
				if is && (k >= len(without[i]) || !without[i][k]) {
					return strict
				}
			}
		}
		if written, _, err = update(a2l.WriteOptions{IgnoreLimits: true}); err != nil {
			written.rollBack()
			return err
		}
	}
	rec.patches = append(rec.patches, written.patches...)
	return nil
}

// outsideLimits says for every value of the named objects whether it is
// outside the limits of its object.
func (d *Dataset) outsideLimits(names []string) [][]bool {
	out := make([][]bool, len(names))
	for i, n := range names {
		v, err := d.module.ReadValues(n, d.memory)
		if err != nil {
			continue
		}
		for _, x := range v.Phys {
			out[i] = append(out[i], outside(&v, x))
		}
	}
	return out
}

// showValue writes value index as the value table does.
func showValue(v *a2l.CalibrationValues, index int, mode Mode) string {
	switch {
	case mode != Physical && index < len(v.Raw):
		return FormatInternal(v.Raw[index], v.DataType, mode)
	case index < len(v.Text):
		return v.Text[index]
	}
	return formatPhysical(v.Phys[index], v.Decimals())
}

// SetString changes the text of an ASCII object.
func (d *Dataset) SetString(r Ref, text string) error {
	if err := d.CanEdit(r); err != nil {
		return err
	}
	before, err := d.module.ReadValues(r.Name, d.memory)
	if err != nil {
		return d.plain(r, err)
	}
	if before.Kind != "ASCII" {
		return errors.New("the element is not a text")
	}
	rec := &recorder{image: d.memory}
	if err := d.module.WriteString(r.Name, rec, text, a2l.WriteOptions{}); err != nil {
		rec.rollBack()
		return d.plain(r, err)
	}
	d.record(r, fmt.Sprintf("%s: %q → %q", r.Name, before.String, text), rec)
	return nil
}

// record keeps what was written as a step that can be taken back. A write
// that changed no byte is no step.
func (d *Dataset) record(r Ref, text string, rec *recorder) {
	if len(rec.patches) == 0 {
		return
	}
	d.lastChange++
	d.done = append(d.done, Change{Ref: r, Text: text, number: d.lastChange, patches: rec.patches})
	d.undone = nil
	d.rate()
}

// CanUndo reports whether there is a change to take back.
func (d *Dataset) CanUndo() bool { return len(d.done) > 0 }

// CanRedo reports whether a change that was taken back can be made again.
func (d *Dataset) CanRedo() bool { return len(d.undone) > 0 }

// Undo takes the last change back and returns it.
func (d *Dataset) Undo() (Change, bool) {
	if len(d.done) == 0 {
		return Change{}, false
	}
	c := d.done[len(d.done)-1]
	d.done = d.done[:len(d.done)-1]
	for i := len(c.patches) - 1; i >= 0; i-- {
		d.memory.WriteBytes(c.patches[i].addr, c.patches[i].old)
	}
	d.undone = append(d.undone, c)
	d.rate()
	return c, true
}

// Redo makes the change again that was taken back last, and returns it.
func (d *Dataset) Redo() (Change, bool) {
	if len(d.undone) == 0 {
		return Change{}, false
	}
	c := d.undone[len(d.undone)-1]
	d.undone = d.undone[:len(d.undone)-1]
	for _, p := range c.patches {
		d.memory.WriteBytes(p.addr, p.new)
	}
	d.done = append(d.done, c)
	d.rate()
	return c, true
}

// LastChange returns the newest change that is in effect.
func (d *Dataset) LastChange() (Change, bool) {
	if len(d.done) == 0 {
		return Change{}, false
	}
	return d.done[len(d.done)-1], true
}

// Changes returns the number of changes that are in effect.
func (d *Dataset) Changes() int { return len(d.done) }

// state is the number of the newest change in effect, 0 for the data file
// as it was read.
func (d *Dataset) state() int {
	if len(d.done) == 0 {
		return 0
	}
	return d.done[len(d.done)-1].number
}

// Unexported reports whether the values differ from the data file that
// was read and from the file that was exported last.
func (d *Dataset) Unexported() bool { return d.state() != d.exported }

// ChangeSummary says in a few words how many changes are in effect and
// whether a file holds them.
func (d *Dataset) ChangeSummary() string {
	switch {
	case d.Unexported() && len(d.done) == 0:
		return "No changes, but the exported file has some"
	case d.Unexported():
		return countOf(len(d.done), "change") + ", not exported"
	case len(d.done) == 0:
		return "No changes"
	}
	return countOf(len(d.done), "change") + ", exported"
}

// CanExport reports whether the data set has a data file to write a copy
// of.
func (d *Dataset) CanExport() bool { return d.memory != nil && d.Files.Data != "" }

// ExportName proposes a name for the exported file that tells it from the
// original: the name of the data file with date and time.
func (d *Dataset) ExportName(now time.Time) string {
	ext := filepath.Ext(d.Files.Data)
	base := strings.TrimSuffix(filepath.Base(d.Files.Data), ext)
	return base + "_changed_" + now.Format("20060102_150405") + ext
}

// Export writes the data file with all changes as a new file, see
// WriteCopy, and notes that the changes are in a file now.
func (d *Dataset) Export(path string) (int, error) {
	records, err := d.WriteCopy(path)
	if err == nil {
		d.MarkExported()
	}
	return records, err
}

// MarkExported notes that the user has a file with the values as they are
// now.
func (d *Dataset) MarkExported() { d.exported = d.state() }

// WriteCopy writes the data file with all changes as a new file and
// returns the number of records that differ from the original. The
// original is copied record by record, so everything the changes do not
// touch stays byte for byte as it was. A file that exists is never
// replaced: WriteCopy refuses, whatever the file is.
func (d *Dataset) WriteCopy(path string) (int, error) {
	if !d.CanExport() {
		return 0, errors.New("the data set has no data file")
	}
	// creating the file fails when it exists; that settles it in one step
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, os.ErrExist) {
		return 0, fmt.Errorf("%s exists already. Files are never overwritten: choose another name.", path)
	}
	if err != nil {
		return 0, err
	}
	f.Close()
	cd := calibrationReader.CalibrationData{Memory: d.memory}
	records, err := cd.SaveData(d.Files.Data, path)
	if err != nil {
		os.Remove(path)
		return 0, err
	}
	return records, nil
}
