package model

import (
	"fmt"

	"github.com/asap2Go/arxmlReader/v2"
	"github.com/asap2Go/odxReader/v2"
)

// Diagnostic data (ODX) and AUTOSAR descriptions (ARXML) as trees of
// elements, see tree.go.

// newODXTree shows the files of an ODX database.
func newODXTree(db *odxReader.Database) *tree[*odxReader.Element] {
	acc := access[*odxReader.Element]{
		name: func(e *odxReader.Element) string { return e.Name },
		text: func(e *odxReader.Element) string { return e.Text },
		attrs: func(e *odxReader.Element) []xmlAttr {
			out := make([]xmlAttr, len(e.Attrs))
			for i, a := range e.Attrs {
				out[i] = xmlAttr{a.Name, a.Value}
			}
			return out
		},
		children:  func(e *odxReader.Element) []*odxReader.Element { return e.Children },
		parent:    (*odxReader.Element).Parent,
		shortName: (*odxReader.Element).ShortName,
		plainText: (*odxReader.Element).PlainText,
		link: func(e *odxReader.Element) (*odxReader.Element, bool) {
			if !odxReader.IsRef(e) {
				return nil, false
			}
			return db.Target(e), true
		},
		linkText: func(e *odxReader.Element) string { return e.Attr("ID-REF") },
		// where the target of a link is; the schema the file names
		hidden: map[string]bool{"ID-REF": true, "DOCREF": true, "DOCTYPE": true, "REVISION": true,
			"xsi:noNamespaceSchemaLocation": true, "xsi:schemaLocation": true},
	}
	var files []treeFile[*odxReader.Element]
	for _, f := range db.Files {
		rows := []Row{{Name: "Content", Value: f.Category.Name + " " + f.ShortName()}}
		if f.Version != "" {
			rows = append(rows, Row{Name: "Version of ODX", Value: f.Version})
		}
		files = append(files, treeFile[*odxReader.Element]{name: f.Name, root: f.Root, rows: rows})
	}
	t := newTree("ODX", acc, files, warningTexts(db.Warnings(), db.SkippedWarnings()))
	for _, other := range db.Other {
		t.more = append(t.more, Row{Depth: 1, Name: "Not read", Value: other})
	}
	layers := map[*odxReader.Element]*odxReader.Layer{}
	for _, l := range db.Layers() {
		layers[l.Element] = l
	}
	// A layer inherits services from its parents, which its elements do
	// not show: the library knows which ones it sees.
	t.extra = func(_ Ref, e *odxReader.Element) []Row {
		l := layers[e]
		if l == nil {
			return nil
		}
		comms := l.DiagComms()
		if len(comms) == 0 {
			return nil
		}
		rows := []Row{{Name: fmt.Sprintf("Services and jobs of the layer: %s, inherited ones included", Thousands(len(comms))), Heading: true}}
		for _, c := range comms {
			if r, ok := t.refOf(c.Element); ok {
				r := r
				rows = append(rows, Row{Depth: 1, Name: r.Kind, Value: r.Name, Link: &r})
			}
		}
		return rows
	}
	return t
}

// newARXMLTree shows the files of an ARXML database.
func newARXMLTree(db *arxmlReader.Database) *tree[*arxmlReader.Element] {
	acc := access[*arxmlReader.Element]{
		name: func(e *arxmlReader.Element) string { return e.Name },
		text: func(e *arxmlReader.Element) string { return e.Text },
		attrs: func(e *arxmlReader.Element) []xmlAttr {
			out := make([]xmlAttr, len(e.Attrs))
			for i, a := range e.Attrs {
				out[i] = xmlAttr{a.Name, a.Value}
			}
			return out
		},
		children:  func(e *arxmlReader.Element) []*arxmlReader.Element { return e.Children },
		parent:    (*arxmlReader.Element).Parent,
		shortName: (*arxmlReader.Element).ShortName,
		plainText: (*arxmlReader.Element).PlainText,
		link: func(e *arxmlReader.Element) (*arxmlReader.Element, bool) {
			if !arxmlReader.IsRef(e) {
				return nil, false
			}
			return db.Target(e), true
		},
		linkText: func(e *arxmlReader.Element) string { return e.Text },
		// the kind of the target of a reference; the schema the file names
		hidden: map[string]bool{"DEST": true, "BASE": true, "xsi:schemaLocation": true},
	}
	var files []treeFile[*arxmlReader.Element]
	for _, f := range db.Files {
		var rows []Row
		if f.Schema != "" {
			rows = append(rows, Row{Name: "Schema", Value: f.Schema})
		}
		files = append(files, treeFile[*arxmlReader.Element]{name: f.Name, root: f.Root, rows: rows})
	}
	return newTree("ARXML", acc, files, warningTexts(db.Warnings(), db.SkippedWarnings()))
}

// warningTexts are the warnings of a library as the lines of the messages
// of a data set, with a last line for those the library did not keep.
func warningTexts[W fmt.Stringer](warnings []W, skipped int) []string {
	texts := make([]string, 0, len(warnings)+1)
	for _, w := range warnings {
		texts = append(texts, w.String())
	}
	if skipped > 0 {
		texts = append(texts, fmt.Sprintf("%s more warnings that are not listed", Thousands(skipped)))
	}
	return texts
}
