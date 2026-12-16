package model

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/asap2Go/calibrationReader/v2"
	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/cdfx"
	"github.com/asap2Go/calibrationReader/v2/memory"
)

// Kinds of elements that do not come from the description file.
const (
	// KindOverview is the summary of a data set.
	KindOverview = "OVERVIEW"
	// KindMessages is the list of the warnings and errors of a data set.
	KindMessages = "MESSAGES"
	// KindMemory is a contiguous block of the data file.
	KindMemory = "MEMORY_BLOCK"
	// KindCDF is a calibration object of the CDF file.
	KindCDF = "CDF_INSTANCE"
)

// Ref identifies an element of a data set: Kind is the keyword of the
// description file (CHARACTERISTIC, COMPU_METHOD, ...) or one of the kinds
// above.
type Ref struct {
	Kind, Name string
}

// Query says which entries a list shows.
type Query struct {
	// Kinds are the kinds of element wanted; none stands for all of them.
	Kinds []string
	// WithMessages leaves only the elements with a warning or an error.
	WithMessages bool
	// Text is what the user searches: every word of it has to be in the
	// name or the description of an entry, in any case.
	Text string
}

// Hit is an entry in a list over several data sets.
type Hit struct {
	Dataset *Dataset
	Index   int // in Dataset.Entries
}

// Entry returns the entry the hit stands for.
func (h Hit) Entry() *Entry { return &h.Dataset.entries[h.Index] }

// Entry is an element in the list of a data set.
type Entry struct {
	Ref
	Description string
	// Short is the SHORT-NAME of an element of ODX or ARXML files, whose
	// Name is the path of SHORT-NAMEs that leads to it; "" for the other
	// elements. Within is the path of the element around it.
	Short, Within string
	// Severity is that of the worst message about the element.
	Severity  Severity
	lowerName string // the label in lower case
	search    string // name and description in lower case
}

// Label is the name of the element: the SHORT-NAME of an element of ODX or
// ARXML files, otherwise its name. It is what a search compares first.
func (e *Entry) Label() string {
	if e.Short != "" {
		return e.Short
	}
	return e.Name
}

// ListName is the name of the element in a list. An element of ODX or
// ARXML files is written with the SHORT-NAME of the element around it, as in
// EV_Demo_A/ReadTemp: the same name is often used in several layers or
// packages.
func (e *Entry) ListName() string {
	if e.Within == "" {
		return e.Label()
	}
	return e.Within[strings.LastIndex(e.Within, "/")+1:] + "/" + e.Short
}

// KindCount is a kind of element with the number of its elements.
type KindCount struct {
	Kind  string
	Count int
}

// Files names the files of a data set. A data set of calibration data has
// a description file, a data file and a CDF file, each of which may be
// missing, but not all of them. A data set of diagnostic data has ODX files
// (or a PDX archive) and nothing else, one of an AUTOSAR description ARXML
// files and nothing else.
type Files struct {
	A2L  string // description file
	Data string // Intel HEX or Motorola S19
	CDF  string // CDF file with exported values
	// ODX are ODX files and PDX archives that belong together, or a
	// folder with them.
	ODX []string
	// ARXML are ARXML files that belong together, or a folder with them.
	ARXML []string
}

// Paths returns the files of the data set.
func (f *Files) Paths() []string {
	var out []string
	for _, p := range []string{f.A2L, f.Data, f.CDF} {
		if p != "" {
			out = append(out, p)
		}
	}
	return append(append(out, f.ODX...), f.ARXML...)
}

// FileKind is the part a file plays in a data set.
type FileKind int

const (
	DescriptionFile FileKind = iota // A2L
	DataFile                        // Intel HEX or Motorola S19
	CDFFile                         // CDF file with exported values
	ODXFile                         // ODX file or PDX archive
	ARXMLFile                       // ARXML file
)

// fileKinds is the number of kinds of file.
const fileKinds = 5

// odxExtensions are those of the kinds of ODX file and of the PDX archive.
var odxExtensions = map[string]bool{".pdx": true, ".odx": true, ".odx-d": true, ".odx-c": true, ".odx-cs": true,
	".odx-f": true, ".odx-fd": true, ".odx-e": true, ".odx-v": true, ".odx-m": true}

// kindByExtension returns the kind of file a name says.
func kindByExtension(path string) (FileKind, bool) {
	ext := strings.ToLower(filepath.Ext(path))
	switch {
	case ext == ".a2l":
		return DescriptionFile, true
	case ext == ".hex", ext == ".s19":
		return DataFile, true
	case ext == ".cdfx", ext == ".cdf":
		return CDFFile, true
	case odxExtensions[ext]:
		return ODXFile, true
	case ext == ".arxml":
		return ARXMLFile, true
	}
	return 0, false
}

// KindOfFile tells the files of a data set apart by their extension. A
// folder stands for the ODX or ARXML files in it.
func KindOfFile(path string) (FileKind, error) {
	if kind, ok := kindByExtension(path); ok {
		return kind, nil
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		var kind FileKind
		found := false
		filepath.WalkDir(path, func(p string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return nil
			}
			if k, ok := kindByExtension(p); ok && (k == ODXFile || k == ARXMLFile) {
				kind, found = k, true
				return fs.SkipAll
			}
			return nil
		})
		if found {
			return kind, nil
		}
		return 0, fmt.Errorf("%s: a folder without ODX or ARXML files", filepath.Base(path))
	}
	return 0, fmt.Errorf("%s: not an A2L, HEX, S19, CDFX, ODX, PDX or ARXML file", filepath.Base(path))
}

// SortFiles tells the files of a data set apart by their extension.
func SortFiles(paths []string) (Files, error) {
	var f Files
	for _, p := range paths {
		kind, err := KindOfFile(p)
		if err != nil {
			return f, err
		}
		switch kind {
		case ODXFile:
			f.ODX = append(f.ODX, p)
			continue
		case ARXMLFile:
			f.ARXML = append(f.ARXML, p)
			continue
		}
		target := [...]*string{&f.A2L, &f.Data, &f.CDF}[kind]
		if *target != "" {
			return f, fmt.Errorf("%s and %s are files of the same kind; a data set holds one of each", filepath.Base(*target), filepath.Base(p))
		}
		*target = p
	}
	calibration := f.A2L != "" || f.Data != "" || f.CDF != ""
	switch {
	case len(f.Paths()) == 0:
		return f, errors.New("no file given")
	case calibration && len(f.ODX) > 0, calibration && len(f.ARXML) > 0, len(f.ODX) > 0 && len(f.ARXML) > 0:
		return f, errors.New("ODX files, ARXML files and the files of calibration data form data sets of their own")
	}
	return f, nil
}

// GroupFiles sorts files into data sets. The ODX files form one data set,
// the ARXML files another one. Of the others, files of different kinds form
// one data set. If there are several files of a kind, those in the same
// folder with the same name form a data set each: ecu1.a2l with ecu1.hex,
// ecu2.a2l with ecu2.hex.
func GroupFiles(paths []string) ([]Files, error) {
	var rest []string
	var odx, arxml Files
	for _, p := range paths {
		kind, err := KindOfFile(p)
		switch {
		case err != nil:
			return nil, err
		case kind == ODXFile:
			odx.ODX = append(odx.ODX, p)
		case kind == ARXMLFile:
			arxml.ARXML = append(arxml.ARXML, p)
		default:
			rest = append(rest, p)
		}
	}
	var out []Files
	if len(rest) > 0 {
		groups, err := groupCalibration(rest)
		if err != nil {
			return nil, err
		}
		out = groups
	}
	for _, f := range []Files{odx, arxml} {
		if len(f.Paths()) > 0 {
			out = append(out, f)
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no file given")
	}
	return out, nil
}

// groupCalibration sorts the files of calibration data into data sets.
func groupCalibration(paths []string) ([]Files, error) {
	if f, err := SortFiles(paths); err == nil {
		return []Files{f}, nil
	} else if len(paths) < 2 {
		return nil, err
	}
	var keys []string
	groups := map[string][]string{}
	for _, p := range paths {
		key := strings.ToLower(strings.TrimSuffix(p, filepath.Ext(p)))
		if _, seen := groups[key]; !seen {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], p)
	}
	var out []Files
	for _, key := range keys {
		f, err := SortFiles(groups[key])
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// Dataset is a loaded description file, data file and CDF file, or any
// subset of the three; or loaded ODX files, or loaded ARXML files. After
// Load it is only read, so it can be used from several goroutines.
type Dataset struct {
	Name  string
	Files Files
	// Warnings are findings the user should see when the data set is
	// opened: those that concern the files or the data set as a whole.
	Warnings []string

	entries []Entry
	kinds   []KindCount
	known   map[Ref]bool
	search  *searchIndex
	byName  map[string][]int32 // entries by their name in lower case

	general      []Message         // about the files and the data set
	dataNotes    []Message         // of them, what the reader of the data file reported
	unresolved   []finding         // references of elements that lead nowhere
	problems     map[Ref][]Message // about single elements
	errorCount   int               // elements with an error
	warningCount int               // elements with warnings only

	cd      calibrationReader.CalibrationData
	module  *a2l.Module   // nil without description file
	memory  *memory.Image // nil without data file
	cdf     *cdfx.File    // nil without CDF file
	cdfByID map[string]*cdfx.Instance
	tree    treeView // the ODX or ARXML files, nil without them
	usedBy  map[a2l.ElementRef][]a2l.ElementRef
	epk     *a2l.EPKCheck // set with description and data file

	done, undone []Change // what the user changed, and what was taken back
	lastChange   int      // number of the newest change
	exported     int      // number of the last change the exported file holds
}

// firstEntries are the two entries every data set starts with.
func firstEntries(name string) []Entry {
	return []Entry{
		{Ref: Ref{KindOverview, name}, Description: "Summary of the data set"},
		{Ref: Ref{KindMessages, name}, Description: "Warnings and errors of the data set"},
	}
}

// prepare makes entries from position from on searchable.
func prepare(entries []Entry, from int, search *searchIndex) {
	for i := from; i < len(entries); i++ {
		e := &entries[i]
		e.lowerName = strings.ToLower(e.Label())
		e.search = strings.ToLower(e.Name) + "\n" + strings.ToLower(e.Description)
		search.add(i, e.search)
	}
}

// assemble completes the list of elements with those of the data file and
// the CDF file, checks the data set and counts what it holds.
func (d *Dataset) assemble() {
	from := len(d.entries)
	if d.memory != nil {
		for i := range d.memory.Segments {
			s := &d.memory.Segments[i]
			d.entries = append(d.entries, Entry{Ref: Ref{KindMemory, blockName(s)},
				Description: Thousands(len(s.Data)) + " bytes"})
		}
	}
	if d.cdf != nil {
		d.cdfByID = make(map[string]*cdfx.Instance, len(d.cdf.Instances))
		for i := range d.cdf.Instances {
			in := &d.cdf.Instances[i]
			if _, twice := d.cdfByID[in.Name]; twice {
				continue
			}
			d.cdfByID[in.Name] = in
			d.entries = append(d.entries, Entry{Ref: Ref{KindCDF, in.Name}, Description: strings.TrimSpace(in.Category + " " + in.LongName)})
		}
	}
	prepare(d.entries, from, d.search)

	d.known = make(map[Ref]bool, len(d.entries))
	d.byName = make(map[string][]int32, len(d.entries))
	counts := map[string]int{}
	for i := range d.entries {
		e := &d.entries[i]
		d.known[e.Ref] = true
		d.byName[e.lowerName] = append(d.byName[e.lowerName], int32(i))
		if e.Short != "" {
			// an element of ODX or ARXML files also by its path
			path := strings.ToLower(e.Name)
			d.byName[path] = append(d.byName[path], int32(i))
		}
		counts[e.Kind]++
	}
	for kind, n := range counts {
		d.kinds = append(d.kinds, KindCount{kind, n})
	}
	sort.Slice(d.kinds, func(i, j int) bool { return d.kinds[i].Kind < d.kinds[j].Kind })

	d.findUnresolved()
	for _, m := range d.general {
		d.Warnings = append(d.Warnings, m.Text)
	}
	d.rate()
}

func blockName(s *memory.Segment) string {
	return fmt.Sprintf("0x%08X - 0x%08X", s.Start, s.End()-1)
}

// Entries returns all elements of the data set: the overview and the
// messages first, then the elements of the description file by kind and
// name, the blocks of the data file and the objects of the CDF file.
func (d *Dataset) Entries() []Entry { return d.entries }

// Kinds returns the kinds of element the data set has, sorted by name.
func (d *Dataset) Kinds() []KindCount { return d.kinds }

// Has reports whether the data set has the element.
func (d *Dataset) Has(r Ref) bool { return d.known[r] }

// HasData reports whether values can be read from a data file.
func (d *Dataset) HasData() bool { return d.memory != nil }

// Filter returns the indices of the entries the query asks for. Entries
// whose name is the search text or starts with it come first.
func (d *Dataset) Filter(q Query) []int {
	exact, prefix, rest := d.ranked(q)
	return append(append(exact, prefix...), rest...)
}

// ranked returns the entries the query asks for in three groups: those
// whose name is the search text, those whose name starts with it, and the
// others. Each group is in the order of the entries.
func (d *Dataset) ranked(q Query) (exact, prefix, rest []int) {
	words := strings.Fields(strings.ToLower(q.Text))
	whole := strings.ToLower(strings.TrimSpace(q.Text))
	wanted := make(map[string]bool, len(q.Kinds))
	for _, kind := range q.Kinds {
		wanted[kind] = true
	}
	take := func(i int) {
		e := &d.entries[i]
		if len(wanted) > 0 && !wanted[e.Kind] {
			return
		}
		if q.WithMessages && (e.Severity == Fine || e.Kind == KindMessages) {
			return
		}
		for _, w := range words {
			if !strings.Contains(e.search, w) {
				return
			}
		}
		switch {
		case whole == "":
			rest = append(rest, i)
		case e.lowerName == whole:
			exact = append(exact, i)
		case strings.HasPrefix(e.lowerName, whole):
			prefix = append(prefix, i)
		default:
			rest = append(rest, i)
		}
	}
	if candidates, narrowed := d.search.candidates(words); narrowed {
		for _, i := range candidates {
			take(int(i))
		}
	} else {
		for i := range d.entries {
			take(i)
		}
	}
	return exact, prefix, rest
}

// FilterAll returns the entries of several data sets that the query asks
// for, as one list. The entries whose name is the search text come first,
// then those whose name starts with it. Within that, the same element of
// different data sets stands together.
func FilterAll(sets []*Dataset, q Query) []Hit {
	var groups [3][]Hit
	for _, d := range sets {
		exact, prefix, rest := d.ranked(q)
		for g, indices := range [][]int{exact, prefix, rest} {
			for _, i := range indices {
				groups[g] = append(groups[g], Hit{d, i})
			}
		}
	}
	var out []Hit
	for _, hits := range groups {
		if len(sets) > 1 {
			// stable: what is equal stays in the order of the data sets
			sort.SliceStable(hits, func(i, j int) bool { return hits[i].Entry().before(hits[j].Entry()) })
		}
		out = append(out, hits...)
	}
	return out
}

// place orders the kinds as a data set lists them: overview and messages,
// the elements of the description file, the blocks of the data file, the
// objects of the CDF file.
func (e *Entry) place() int {
	switch e.Kind {
	case KindOverview, KindMessages:
		return 0
	case KindMemory:
		return 2
	case KindCDF:
		return 3
	}
	return 1
}

// before reports whether e stands before other in a list over several
// data sets.
func (e *Entry) before(other *Entry) bool {
	if a, b := e.place(), other.place(); a != b {
		return a < b
	}
	if e.place() == 0 {
		return false // each data set starts with its own two
	}
	if e.Kind != other.Kind {
		return e.Kind < other.Kind
	}
	return e.Name < other.Name
}

// Lookup finds the elements that a text names, for example a text copied
// from another program: every word of it that is the name of an element,
// in the order of the text. An element of ODX or ARXML files is named by
// its SHORT-NAME or by its path. Capitals only matter when both spellings exist.
// A text that is too long to be a few names finds nothing.
func (d *Dataset) Lookup(text string) []Ref {
	const longest = 4096
	if len(text) > longest {
		return nil
	}
	var out []Ref
	seen := map[Ref]bool{}
	for _, word := range strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(`,;:="'()<>{}|`, r)
	}) {
		found := d.byName[strings.ToLower(word)]
		exact := false
		named := func(e *Entry) bool { return e.Label() == word || e.Name == word }
		for _, i := range found {
			exact = exact || named(&d.entries[i])
		}
		for _, i := range found {
			e := &d.entries[i]
			if e.Kind == KindOverview || e.Kind == KindMessages || (exact && !named(e)) || seen[e.Ref] {
				continue
			}
			seen[e.Ref] = true
			out = append(out, e.Ref)
		}
	}
	return out
}
