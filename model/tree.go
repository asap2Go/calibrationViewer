package model

import (
	"fmt"
	"sort"
	"strings"
)

// The ODX files of a diagnostic data set and the ARXML files of an AUTOSAR
// data set are kept by their libraries as trees of XML elements. The viewer
// shows them alike: every element with a SHORT-NAME is an entry, named by
// its path of SHORT-NAMEs (/Package/Signal, /Container/Layer/Service), and
// its detail is what the element holds. Elements inside it that have a
// SHORT-NAME of their own are entries too; the detail shows them in place as
// long as it stays short, and as a link otherwise.

// treeView is a description of XML elements as a data set shows it.
type treeView interface {
	// format names the files: "ODX" or "ARXML".
	format() string
	// list returns the entries of the elements, sorted by kind and path.
	list() []Entry
	// detail returns the description and the rows of an element.
	detail(r Ref) (string, []Row, bool)
	// overview returns rows about the files for the overview.
	overview() []Row
	// warnings returns what the library put right or left out.
	warnings() []string
}

// xmlAttr is an attribute of an element.
type xmlAttr struct{ name, value string }

// access is what the viewer needs of the elements of a library. E is the
// pointer type of its elements; the zero value of E is no element.
type access[E comparable] struct {
	name      func(E) string
	text      func(E) string
	attrs     func(E) []xmlAttr
	children  func(E) []E
	parent    func(E) E
	shortName func(E) string
	plainText func(E) string
	// link reports whether e names another element, and returns that
	// element: the zero value when the link leads nowhere.
	link func(E) (target E, isLink bool)
	// linkText is what a link names, for a link that leads nowhere.
	linkText func(E) string
	// hidden are attributes that are not shown: those of a link that say
	// where its target is, and those about the XML itself.
	hidden map[string]bool
}

// treeFile is a file of the description.
type treeFile[E comparable] struct {
	name string
	root E
	rows []Row // what the overview says about the file
}

// tree shows the elements of a library.
type tree[E comparable] struct {
	label   string
	acc     access[E]
	files   []treeFile[E]
	nodes   map[Ref][]E   // the elements of an entry: an element may be split over files
	paths   map[E]string  // the elements with a SHORT-NAME and their paths
	fileOf  map[E]string  // the roots and the names of their files
	usedBy  map[Ref][]Ref // which entries name an entry
	entries []Entry
	notes   []string
	// more are rows the overview shows after those of the files.
	more []Row
	// extra returns rows that the format adds for an element, for
	// example the services an ODX layer sees with those it inherits.
	extra func(r Ref, e E) []Row
}

// textElements hold text with markup (paragraphs, languages, emphasis):
// they are shown as their plain text.
var textElements = map[string]bool{"DESC": true, "LONG-NAME": true, "INTRODUCTION": true, "LONG-NAME-1": true}

// detailBudget is the number of rows up to which a detail shows the named
// elements inside an element in place.
const detailBudget = 600

// newTree walks the files once: it finds the named elements and their
// paths, and who refers to whom.
func newTree[E comparable](label string, acc access[E], files []treeFile[E], notes []string) *tree[E] {
	t := &tree[E]{label: label, acc: acc, files: files, notes: notes,
		nodes: map[Ref][]E{}, paths: map[E]string{}, fileOf: map[E]string{}, usedBy: map[Ref][]Ref{}}
	type use struct {
		owner Ref
		link  E
	}
	var links []use
	var walk func(e E, within string, owner Ref)
	walk = func(e E, within string, owner Ref) {
		if short := acc.shortName(e); short != "" {
			path := within + "/" + short
			t.paths[e] = path
			r := Ref{acc.name(e), path}
			if _, seen := t.nodes[r]; !seen {
				t.entries = append(t.entries, Entry{Ref: r, Description: t.longName(e), Short: short, Within: within})
			}
			t.nodes[r] = append(t.nodes[r], e)
			within, owner = path, r
		} else if _, isLink := acc.link(e); isLink && owner.Name != "" {
			links = append(links, use{owner, e})
			return
		}
		for _, c := range acc.children(e) {
			walk(c, within, owner)
		}
	}
	for _, f := range files {
		t.fileOf[f.root] = f.name
		walk(f.root, "", Ref{})
	}
	seen := map[[2]Ref]bool{}
	for _, u := range links {
		target, _ := acc.link(u.link)
		if r, ok := t.refOf(target); ok && r != u.owner && !seen[[2]Ref{r, u.owner}] {
			seen[[2]Ref{r, u.owner}] = true
			t.usedBy[r] = append(t.usedBy[r], u.owner)
		}
	}
	sort.SliceStable(t.entries, func(i, j int) bool {
		a, b := &t.entries[i], &t.entries[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Name < b.Name
	})
	return t
}

func (t *tree[E]) format() string     { return t.label }
func (t *tree[E]) list() []Entry      { return t.entries }
func (t *tree[E]) warnings() []string { return t.notes }

// longName is the LONG-NAME of an element, in the first language it is
// written in.
func (t *tree[E]) longName(e E) string {
	for _, c := range t.acc.children(e) {
		if t.acc.name(c) != "LONG-NAME" {
			continue
		}
		if kids := t.acc.children(c); len(kids) > 0 {
			return t.acc.plainText(kids[0])
		}
		return t.acc.plainText(c)
	}
	return ""
}

// refOf returns the entry an element belongs to: its own, or that of the
// nearest element around it with a SHORT-NAME.
func (t *tree[E]) refOf(e E) (Ref, bool) {
	var zero E
	for x := e; x != zero; x = t.acc.parent(x) {
		if path, ok := t.paths[x]; ok {
			return Ref{t.acc.name(x), path}, true
		}
	}
	return Ref{}, false
}

// file returns the name of the file an element is in.
func (t *tree[E]) file(e E) string {
	var zero E
	for x := e; x != zero; x = t.acc.parent(x) {
		if name, ok := t.fileOf[x]; ok {
			return name
		}
	}
	return ""
}

func (t *tree[E]) detail(r Ref) (string, []Row, bool) {
	parts := t.nodes[r]
	if len(parts) == 0 {
		return "", nil, false
	}
	var rows []Row
	var zero E
	if parent := t.acc.parent(parts[0]); parent != zero {
		if p, ok := t.refOf(parent); ok {
			rows = append(rows, Row{Name: "Part of", Value: p.Name, Link: &p})
		}
	}
	files := map[string]bool{}
	for _, e := range parts {
		files[t.file(e)] = true
	}
	if len(files) == 1 {
		rows = append(rows, Row{Name: "File", Value: t.file(parts[0])})
	}
	content := func(limit int) []Row {
		var out []Row
		for _, e := range parts {
			if len(files) > 1 {
				out = append(out, Row{Name: "In " + t.file(e), Heading: true})
				out = t.rowsOf(out, e, 1, limit)
			} else {
				out = t.rowsOf(out, e, 0, limit)
			}
		}
		return out
	}
	inner := content(detailBudget)
	if len(inner) > detailBudget {
		inner = content(0)
	}
	rows = append(rows, inner...)
	if t.extra != nil {
		rows = append(rows, t.extra(r, parts[0])...)
	}
	if users := t.usedBy[r]; len(users) > 0 {
		rows = append(rows, Row{Name: fmt.Sprintf("Referenced by %s", countOf(len(users), "element")), Heading: true})
		for _, u := range users {
			u := u
			rows = append(rows, Row{Depth: 1, Name: u.Kind, Value: u.Name, Link: &u})
		}
	}
	return t.longName(parts[0]), rows, true
}

// rowsOf adds the rows of what an element holds: its attributes, then its
// child elements in the order of the file. A child with a SHORT-NAME is a
// link to its entry. With a limit it is followed by what it holds, and the
// rows stop soon after there are more than limit of them: the caller then
// asks again without. Without a limit the child is the link alone.
func (t *tree[E]) rowsOf(rows []Row, e E, depth int, limit int) []Row {
	acc := t.acc
	for _, a := range t.shownAttrs(e) {
		rows = append(rows, Row{Depth: depth, Name: a.name, Value: a.value})
	}
	for _, c := range acc.children(e) {
		if limit > 0 && len(rows) > limit {
			return rows
		}
		name := acc.name(c)
		if name == "SHORT-NAME" {
			continue // the name of the entry, or of the link row above
		}
		if target, isLink := acc.link(c); isLink {
			rows = append(rows, t.linkRow(c, target, depth))
			continue
		}
		if short := acc.shortName(c); short != "" {
			r := Ref{name, t.paths[c]}
			rows = append(rows, Row{Depth: depth, Name: name, Value: short, Link: &r})
			if limit > 0 {
				rows = t.rowsOf(rows, c, depth+1, limit)
			}
			continue
		}
		if textElements[name] {
			rows = textRows(rows, depth, name, acc.plainText(c))
			continue
		}
		kids, attrs := acc.children(c), t.shownAttrs(c)
		switch {
		case len(kids) == 0 && len(attrs) == 0:
			rows = textRows(rows, depth, name, acc.text(c))
		case len(kids) == 0 && len(attrs) == 1 && acc.text(c) == "":
			// one attribute and nothing else, like DOP-SNREF SHORT-NAME="x"
			rows = append(rows, Row{Depth: depth, Name: name, Value: attrs[0].value})
		default:
			rows = textRows(rows, depth, name, acc.text(c))
			rows = t.rowsOf(rows, c, depth+1, limit)
		}
	}
	return rows
}

// shownAttrs returns the attributes of an element that are shown.
func (t *tree[E]) shownAttrs(e E) []xmlAttr {
	var out []xmlAttr
	for _, a := range t.acc.attrs(e) {
		if !t.acc.hidden[a.name] && !strings.HasPrefix(a.name, "xmlns") {
			out = append(out, a)
		}
	}
	return out
}

// linkRow is the row of a link: the entry it leads to, or what it names
// when it leads nowhere.
func (t *tree[E]) linkRow(link, target E, depth int) Row {
	name := t.acc.name(link)
	if r, ok := t.refOf(target); ok {
		value := r.Name
		if t.paths[target] == "" {
			// an element inside the entry, without a name of its own
			value += " › " + t.acc.name(target)
		}
		return Row{Depth: depth, Name: name, Value: value, Link: &r}
	}
	return Row{Depth: depth, Name: name, Value: t.acc.linkText(link) + " (leads nowhere)", Severity: Warning}
}

// textRows adds a text as rows: one for each of its lines.
func textRows(rows []Row, depth int, name, text string) []Row {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(text, "\r", ""), "\n"), "\n")
	rows = append(rows, Row{Depth: depth, Name: name, Value: strings.TrimSpace(lines[0])})
	for _, line := range lines[1:] {
		rows = append(rows, Row{Depth: depth, Value: strings.TrimSpace(line)})
	}
	return rows
}

func (t *tree[E]) overview() []Row {
	var rows []Row
	for _, f := range t.files {
		rows = append(rows, Row{Depth: 1, Name: "File", Value: f.name})
		for _, r := range f.rows {
			r.Depth += 2
			rows = append(rows, r)
		}
	}
	return append(rows, t.more...)
}
