package model

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/asap2Go/arxmlReader/v2"
	"github.com/asap2Go/calibrationReader/v2"
	"github.com/asap2Go/calibrationReader/v2/a2l"
	"github.com/asap2Go/calibrationReader/v2/cdfx"
	"github.com/asap2Go/calibrationReader/v2/memory"
	"github.com/asap2Go/odxReader/v2"
)

// Part is one file of a data set that is being read, or has been read, in
// the background. Reading starts with Read, so that a file can be on its
// way while the user is still choosing the others. A part belongs to one
// data set: give it to Combine once. ODX and ARXML files that belong
// together are one part, see ReadAll.
type Part struct {
	Path string
	// Paths are all files of the part: Path alone, or the ODX or ARXML
	// files read together.
	Paths []string
	Kind  FileKind
	done  chan struct{}
	err   error
	// reported is what the library put right or left out while reading.
	reported []Message

	// of a description file
	cd      calibrationReader.CalibrationData
	module  *a2l.Module
	usedBy  map[a2l.ElementRef][]a2l.ElementRef
	entries []Entry // the first entries of the data set, searchable
	search  *searchIndex
	// of a data file
	memory *memory.Image
	// of a CDF file
	cdf *cdfx.File
	// of ODX or ARXML files
	tree treeView
}

// Read starts reading a file as the given part of a data set and returns
// at once.
func Read(kind FileKind, path string) *Part {
	return ReadAll(kind, path)
}

// ReadAll starts reading files as the given part of a data set and returns
// at once. Several files are possible for ODX and ARXML files, which are
// read together because they refer to each other, and a path may be a
// folder with such files.
func ReadAll(kind FileKind, paths ...string) *Part {
	p := &Part{Kind: kind, Paths: paths, done: make(chan struct{})}
	if len(paths) > 0 {
		p.Path = paths[0]
	}
	go func() {
		defer close(p.done)
		switch {
		case len(paths) == 0:
			p.err = errors.New("no file given")
		case len(paths) > 1 && kind != ODXFile && kind != ARXMLFile:
			p.err = fmt.Errorf("%s and %s are files of the same kind; a data set holds one of each", filepath.Base(paths[0]), filepath.Base(paths[1]))
		case kind == DescriptionFile:
			p.readDescription()
		case kind == DataFile:
			if p.memory, p.err = calibrationReader.ReadDataFile(p.Path); p.err == nil {
				p.reported = warnings("Data file", p.memory.Warnings)
			}
		case kind == CDFFile:
			p.cdf, p.err = cdfx.ReadFile(p.Path)
		case kind == ODXFile:
			p.readODX()
		case kind == ARXMLFile:
			p.readARXML()
		}
	}()
	return p
}

// readODX reads ODX files and PDX archives into one database. A folder
// stands for the ODX files and archives in it and in the folders below.
func (p *Part) readODX() {
	var files []string
	for _, path := range p.Paths {
		info, err := os.Stat(path)
		if err != nil {
			p.err = err
			return
		}
		if !info.IsDir() {
			files = append(files, path)
			continue
		}
		filepath.WalkDir(path, func(f string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && odxExtensions[strings.ToLower(filepath.Ext(f))] {
				files = append(files, f)
			}
			return nil
		})
	}
	if len(files) == 0 {
		p.err = errors.New("no ODX file in it")
		return
	}
	db, err := odxReader.ReadFiles(files...)
	if err != nil {
		p.err = err
		return
	}
	p.prepareTree(newODXTree(db), "ODX files")
}

// readARXML reads ARXML files into one database; the library takes a
// folder for the ARXML files in it and in the folders below.
func (p *Part) readARXML() {
	db, err := arxmlReader.ReadFiles(p.Paths...)
	if err != nil {
		p.err = err
		return
	}
	p.prepareTree(newARXMLTree(db), "ARXML files")
}

// prepareTree prepares the list of the elements of ODX or ARXML files.
func (p *Part) prepareTree(t treeView, what string) {
	p.tree = t
	p.reported = warnings(what, t.warnings())
	p.entries = append(firstEntries(nameOf(p.Path)), t.list()...)
	p.search = newSearchIndex()
	prepare(p.entries, 0, p.search)
}

// Done is closed when the file has been read or has failed.
func (p *Part) Done() <-chan struct{} { return p.done }

// Err waits for the file and returns why it could not be read, or nil.
func (p *Part) Err() error {
	<-p.done
	return p.err
}

// Summary waits for the file and says in a few words what it holds.
func (p *Part) Summary() string {
	<-p.done
	switch {
	case p.err != nil:
		return p.err.Error()
	case p.Kind == DescriptionFile, p.Kind == ODXFile, p.Kind == ARXMLFile:
		return countOf(len(p.entries)-len(firstEntries("")), "element")
	case p.Kind == DataFile:
		return fmt.Sprintf("%s bytes in %s", Thousands(p.memory.Size()), countOf(len(p.memory.Segments), "block"))
	}
	return countOf(len(p.cdf.Instances), "object")
}

// readDescription parses a description file and prepares its first module.
func (p *Part) readDescription() {
	if p.cd, p.err = calibrationReader.ReadDescription(p.Path); p.err != nil {
		return
	}
	p.prepareModule()
}

// prepareModule prepares what the module chosen by ModuleIndex holds and
// what does not depend on the other files: the list of its elements, who
// refers to whom, and the search index. A data set shows one module.
func (p *Part) prepareModule() {
	p.reported = warnings("Description file", p.cd.Warnings())
	if p.module, p.err = p.cd.Module(); p.err != nil {
		return
	}
	if n := len(p.cd.A2l.Project.Modules); n > 1 {
		p.reported = append(p.reported, Message{Warning, fmt.Sprintf(
			"Description file: it holds %d modules. Shown is module %d, %s; the choice of the module is below the title.",
			n, int(p.cd.ModuleIndex)+1, p.module.Name)})
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		p.usedBy = p.module.References()
	}()
	p.entries = firstEntries(nameOf(p.Path))
	for _, e := range p.module.Elements() {
		p.entries = append(p.entries, Entry{Ref: Ref{e.Kind, e.Name}, Description: e.Description})
	}
	p.search = newSearchIndex()
	prepare(p.entries, 0, p.search)
	wg.Wait()
}

func nameOf(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

// warnings turns the warnings of the library about a file into messages
// that start with the name of the file. A file can have very many: the
// first ones are shown and the others counted.
func warnings(file string, texts []string) []Message {
	const most = 50
	var out []Message
	for i, text := range texts {
		if i == most {
			out = append(out, Message{Warning, fmt.Sprintf("%s: %s like these", file, countOf(len(texts)-most, "more message"))})
			break
		}
		out = append(out, Message{Warning, file + ": " + text})
	}
	return out
}

// Combine makes a data set of files that were started with Read: at most
// one description file, one data file and one CDF file; or ODX files; or
// ARXML files. It waits for them. If one of them could not be read there is
// no data set, and the error names the file.
func Combine(parts ...*Part) (*Dataset, error) {
	var byKind [fileKinds]*Part
	for _, p := range parts {
		if p == nil {
			continue
		}
		if err := p.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(p.Path), err)
		}
		if other := byKind[p.Kind]; other != nil {
			return nil, fmt.Errorf("%s and %s are files of the same kind; a data set holds one of each", filepath.Base(other.Path), filepath.Base(p.Path))
		}
		byKind[p.Kind] = p
	}
	d := &Dataset{}
	for _, p := range byKind {
		if p != nil && d.Name == "" {
			d.Name = nameOf(p.Path)
		}
	}
	if d.Name == "" {
		return nil, errors.New("no file given")
	}
	tree := byKind[ODXFile]
	if tree == nil {
		tree = byKind[ARXMLFile]
	}
	if tree != nil {
		for _, p := range byKind {
			if p != nil && p != tree {
				return nil, errors.New("ODX files, ARXML files and the files of calibration data form data sets of their own")
			}
		}
		if tree.Kind == ODXFile {
			d.Files.ODX = tree.Paths
		} else {
			d.Files.ARXML = tree.Paths
		}
		d.tree, d.entries, d.search = tree.tree, tree.entries, tree.search
		d.general = append(d.general, tree.reported...)
		d.assemble()
		return d, nil
	}
	if p := byKind[DescriptionFile]; p != nil {
		d.Files.A2L = p.Path
		d.cd, d.module, d.usedBy = p.cd, p.module, p.usedBy
		d.entries, d.search = p.entries, p.search
		d.general = append(d.general, p.reported...)
	} else {
		d.entries, d.search = firstEntries(d.Name), newSearchIndex()
		prepare(d.entries, 0, d.search)
	}
	if p := byKind[DataFile]; p != nil {
		d.Files.Data = p.Path
		d.memory = p.memory
		d.dataNotes = p.reported
		d.general = append(d.general, p.reported...)
	}
	if p := byKind[CDFFile]; p != nil {
		d.Files.CDF = p.Path
		d.cdf = p.cdf
	}
	if d.module != nil && d.memory != nil {
		d.cd.Memory = d.memory
		epk := d.module.CheckEPK(d.memory)
		d.epk = &epk
		if epk.Declared && !epk.Match {
			found := fmt.Sprintf("holds %q", epk.Found)
			if epk.Found == "" {
				found = "holds no text"
			}
			d.general = append(d.general, Message{Warning, fmt.Sprintf(
				"The data file does not belong to the description file: the A2L expects the EPK %q, the data file %s at that address.",
				epk.Expected, found)})
		}
	}
	d.assemble()
	return d, nil
}

// Modules returns the names of the modules of the description file, nil
// without one. A data set shows one of them, see Module and SelectModule.
func (d *Dataset) Modules() []string {
	if d.module == nil {
		return nil
	}
	names := make([]string, len(d.cd.A2l.Project.Modules))
	for i := range names {
		names[i] = d.cd.A2l.Project.Modules[i].Name
	}
	return names
}

// Module returns the index of the module the data set shows.
func (d *Dataset) Module() int { return int(d.cd.ModuleIndex) }

// SelectModule makes the data set show another module of its description
// file: its elements, their values and the messages about them. The files
// are not read again. The data file is the same for all modules, so the
// changes the user made stay, and can still be taken back.
func (d *Dataset) SelectModule(index int) error {
	if index < 0 || index >= len(d.Modules()) || index > 255 { // the library counts modules in a byte
		return fmt.Errorf("the description file has no module %d", index+1)
	}
	if index == d.Module() {
		return nil
	}
	read := make(chan struct{})
	close(read)
	description := &Part{Path: d.Files.A2L, Kind: DescriptionFile, done: read, cd: d.cd}
	description.cd.ModuleIndex = uint8(index)
	description.prepareModule()
	parts := []*Part{description}
	if d.memory != nil {
		parts = append(parts, &Part{Path: d.Files.Data, Kind: DataFile, done: read, memory: d.memory, reported: d.dataNotes})
	}
	if d.cdf != nil {
		parts = append(parts, &Part{Path: d.Files.CDF, Kind: CDFFile, done: read, cdf: d.cdf})
	}
	fresh, err := Combine(parts...)
	if err != nil {
		return err
	}
	fresh.done, fresh.undone, fresh.lastChange, fresh.exported = d.done, d.undone, d.lastChange, d.exported
	*d = *fresh
	return nil
}

// Load reads the files of a data set and waits for them. If one of them
// cannot be read nothing is loaded, and the error names the file.
func Load(f Files) (*Dataset, error) {
	return Combine(f.Read()...)
}

// Read starts reading the files of a data set, see ReadAll.
func (f *Files) Read() []*Part {
	var parts []*Part
	for kind, path := range []string{f.A2L, f.Data, f.CDF} {
		if path != "" {
			parts = append(parts, Read(FileKind(kind), path))
		}
	}
	if len(f.ODX) > 0 {
		parts = append(parts, ReadAll(ODXFile, f.ODX...))
	}
	if len(f.ARXML) > 0 {
		parts = append(parts, ReadAll(ARXMLFile, f.ARXML...))
	}
	return parts
}
