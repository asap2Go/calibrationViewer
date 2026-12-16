package ui

import (
	"fmt"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// Above the list sit the filters that decide what it shows: the search
// text, a row of switches for the kinds of element, and, with several
// data sets open, a row of switches for the data sets. All of them work
// together. A switch is a button that stands out while it is on, so that
// what can be filtered is seen without opening anything.

// kindOrder puts the kinds first that a user looks for most; the others
// follow by name.
var kindOrder = []string{"CHARACTERISTIC", "MEASUREMENT", "AXIS_PTS", "SYSTEM_CONSTANT", model.KindCDF, "INSTANCE", "BLOB", "FUNCTION", "GROUP",
	// ODX
	"DIAG-SERVICE", "SINGLE-ECU-JOB", "DATA-OBJECT-PROP", "DTC", "ECU-VARIANT", "BASE-VARIANT",
	// ARXML
	"I-SIGNAL", "I-SIGNAL-I-PDU", "SYSTEM-SIGNAL", "DIAGNOSTIC-DATA-IDENTIFIER", "DIAGNOSTIC-TROUBLE-CODE-UDS"}

// kindLabel writes a kind of element for a switch: the keyword in small
// letters, as a word.
func kindLabel(kind string) string {
	if name, ok := kindNames[kind]; ok {
		return name
	}
	words := strings.ToLower(strings.ReplaceAll(kind, "_", " "))
	return strings.ToUpper(words[:1]) + words[1:]
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func sameSets(a, b []*model.Dataset) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// included returns the open data sets the list draws on.
func (b *Browser) included() []*model.Dataset {
	var out []*model.Dataset
	for _, d := range b.datasets {
		if !b.excluded[d] {
			out = append(out, d)
		}
	}
	return out
}

// setLabel names an open data set. With several open each has a number,
// which the entries of the list carry too: names are often the same.
func (b *Browser) setLabel(d *model.Dataset) string {
	if len(b.datasets) < 2 {
		return d.Name
	}
	return b.setMark(d) + " " + d.Name
}

// setMark is the number of a data set as the list shows it.
func (b *Browser) setMark(d *model.Dataset) string {
	for i := range b.datasets {
		if b.datasets[i] == d {
			return fmt.Sprintf("[%d]", i+1)
		}
	}
	return ""
}

// query returns what the filters ask for.
func (b *Browser) query() model.Query {
	q := model.Query{WithMessages: b.onlyMessages, Text: b.search.Text}
	for kind := range b.chosenKinds {
		q.Kinds = append(q.Kinds, kind)
	}
	sort.Strings(q.Kinds)
	return q
}

// buildFilters makes the switches anew: for the kinds the included data
// sets have, with their numbers, and for the open data sets.
func (b *Browser) buildFilters() {
	sets := b.included()
	counts := map[string]int{}
	total, affected := 0, 0
	for _, d := range sets {
		for _, k := range d.Kinds() {
			counts[k.Kind] += k.Count
		}
		total += len(d.Entries())
		errors, warnings := d.Affected()
		affected += errors + warnings
	}
	for kind := range b.chosenKinds {
		if counts[kind] == 0 {
			delete(b.chosenKinds, kind)
		}
	}
	// each data set has one overview and one list of messages: nothing to filter
	delete(counts, model.KindOverview)
	delete(counts, model.KindMessages)
	var kinds []string
	for _, kind := range kindOrder {
		if counts[kind] > 0 {
			kinds = append(kinds, kind)
		}
	}
	first := len(kinds)
	for kind := range counts {
		if !contains(kindOrder, kind) {
			kinds = append(kinds, kind)
		}
	}
	sort.Strings(kinds[first:])

	// The switches stay the same objects as long as they stand for the
	// same kinds and data sets: only their texts and their state change.
	// New ones are made when a data set comes or goes.
	if !sameStrings(kinds, b.shownKinds) || b.kindChips == nil {
		b.shownKinds = kinds
		b.kindChips = map[string]*chip{"": newChip(nil, func() {
			b.chosenKinds = map[string]bool{}
			b.filtersChanged()
		})}
		b.kindBar.Objects = []fyne.CanvasObject{b.kindChips[""]}
		for _, kind := range kinds {
			kind := kind
			b.kindChips[kind] = newChip(nil, func() {
				if b.chosenKinds[kind] {
					delete(b.chosenKinds, kind)
				} else {
					b.chosenKinds[kind] = true
				}
				b.filtersChanged()
			})
			b.kindBar.Add(b.kindChips[kind])
		}
	}
	b.kindChips[""].Set(fmt.Sprintf("%s (%s)", textAllKinds, model.Thousands(total)), len(b.chosenKinds) == 0)
	for _, kind := range kinds {
		b.kindChips[kind].Set(fmt.Sprintf("%s (%s)", kindLabel(kind), model.Thousands(counts[kind])), b.chosenKinds[kind])
	}
	if !sameSets(b.datasets, b.shownSets) {
		b.shownSets = append([]*model.Dataset(nil), b.datasets...)
		b.setChips = nil
		b.setBar.Objects = nil
		for _, d := range b.datasets {
			d := d
			c := newChip(nil, func() { b.toggleSet(d) })
			b.setChips = append(b.setChips, c)
			b.setBar.Add(c)
		}
	}
	for i, d := range b.datasets {
		b.setChips[i].Set(shortened(b.setLabel(d)), !b.excluded[d])
	}
	setVisible(b.setRow, len(b.datasets) > 1)

	b.withMessages.Set(model.Thousands(affected), b.onlyMessages)
	if affected == 0 && !b.onlyMessages || b.comparing {
		b.withMessages.Disable()
	} else {
		b.withMessages.Enable()
	}
	b.kindBar.Refresh() // the switches have other widths now
	b.setBar.Refresh()

	setVisible(b.kindRow, !b.comparing)
	setVisible(b.compareBar, b.comparing)
	if b.comparing {
		b.showCompareBar()
	}
	b.listTop.Refresh()
}

// shortened cuts a long name of a data set for its switch, so that
// several switches are seen at once. The whole name is in the overview
// and above every element.
func shortened(label string) string {
	const most = 28
	if r := []rune(label); len(r) > most {
		return string(r[:most-1]) + "…"
	}
	return label
}

func contains(list []string, s string) bool {
	for _, e := range list {
		if e == s {
			return true
		}
	}
	return false
}

// filtersChanged shows the switches as they are now and fills the list
// accordingly.
func (b *Browser) filtersChanged() {
	b.buildFilters()
	b.applyFilter()
}

// toggleSet takes a data set out of the list or back into it. One data
// set always stays.
func (b *Browser) toggleSet(d *model.Dataset) {
	if !b.excluded[d] && len(b.included()) == 1 {
		return
	}
	if b.excluded[d] {
		delete(b.excluded, d)
	} else {
		b.excluded[d] = true
	}
	if b.comparing {
		b.common = model.Comparable(b.sources())
	}
	b.filtersChanged()
}

// applyFilter fills the list with what the filters ask for and shows it
// from the top.
func (b *Browser) applyFilter() {
	if b.current == nil {
		return
	}
	b.fillList()
	b.list.ScrollToTop()
	b.syncList()
}

// fillList fills the list with what the filters ask for: elements of the
// included data sets, or, in the comparison, the objects that several
// sources hold.
func (b *Browser) fillList() {
	if b.comparing {
		b.shownCommon = model.FilterCommon(b.common, b.search.Text, b.onlyDifferent)
		b.count.SetText(fmt.Sprintf(textCompareCount, model.Thousands(len(b.shownCommon)), model.Thousands(len(b.common))))
	} else {
		sets := b.included()
		total := 0
		for _, d := range sets {
			total += len(d.Entries())
		}
		b.hits = model.FilterAll(sets, b.query())
		b.count.SetText(fmt.Sprintf(textCount, model.Thousands(len(b.hits)), model.Thousands(total)))
	}
	setVisible(b.noHits, b.listLength() == 0)
	b.list.Refresh()
}

// resetFilters takes back what keeps entries out of the list: the search
// text, the kinds and the switches for messages and differences. The
// choice of data sets and the comparison stay.
func (b *Browser) resetFilters() {
	b.chosenKinds = map[string]bool{}
	b.onlyMessages, b.onlyDifferent = false, false
	b.search.Text = "" // without OnChanged: the list is filled once, below
	b.search.Refresh()
	b.syncClear()
	b.filtersChanged()
}

// listLength, listRow and listSelected are the list: the hits of the
// filters, or the objects of the comparison.
func (b *Browser) listLength() int {
	if b.comparing {
		return len(b.shownCommon)
	}
	return len(b.hits)
}

// listRow fills an entry of the list: its name, the symbol of its
// messages, and what it is. The latter is written twice, for the two
// forms of an entry (see entryLayout): alone for the right end of the
// line, and with the description for a line of its own.
func (b *Browser) listRow(id widget.ListItemID, o fyne.CanvasObject) {
	if id < 0 || id >= b.listLength() {
		return
	}
	row := o.(*fyne.Container)
	name, mark := row.Objects[0].(*widget.Label), row.Objects[1].(*widget.Icon)
	kind, second := row.Objects[2].(*widget.RichText), row.Objects[3].(*widget.RichText)
	if b.comparing {
		c := &b.common[b.shownCommon[id]]
		name.SetText(displayName(c.Name))
		setMark(mark, model.Fine)
		state := textEqual
		if c.Differs {
			state = textDifferent
		}
		setMuted(kind, state)
		setMuted(second, state)
	} else {
		h := b.hits[id]
		e := h.Entry()
		text := displayName(e.ListName())
		if len(b.datasets) > 1 {
			text = b.setMark(h.Dataset) + " " + text
		}
		name.SetText(text)
		setMark(mark, e.Severity)
		what := kindLabel(e.Kind)
		setMuted(kind, what)
		if e.Within != "" {
			what += "  ·  in " + e.Within
		}
		if e.Description != "" {
			what += "  ·  " + e.Description
		}
		setMuted(second, what)
	}
	row.Layout.Layout(row.Objects, row.Size()) // the parts have new widths
}

func (b *Browser) listSelected(id widget.ListItemID) {
	if b.syncing || id < 0 || id >= b.listLength() {
		return
	}
	alone := b.compact && b.onList // the list is all that is shown
	if b.comparing {
		b.navigate(b.current, model.Ref{Kind: model.KindComparison, Name: b.common[b.shownCommon[id]].Name})
	} else {
		h := b.hits[id]
		b.navigate(h.Dataset, h.Entry().Ref)
	}
	if b.at >= 0 && b.at < len(b.history) {
		b.history[b.at].fromList = alone // back leads to the list again
	}
	b.showDetail()
}

// syncList selects the shown element in the list if the list has it. Not
// while the compact arrangement shows the list alone: a list does not
// report a tap on the entry that is selected, and there the user taps an
// entry to see it, also the one that was shown last.
func (b *Browser) syncList() {
	b.syncing = true
	defer func() { b.syncing = false }()
	b.list.UnselectAll()
	if b.current == nil || b.compact && b.onList {
		return
	}
	if b.comparing {
		for row, i := range b.shownCommon {
			if b.detail.Kind == model.KindComparison && b.common[i].Name == b.detail.Name {
				b.list.Select(row)
				return
			}
		}
		return
	}
	for row, h := range b.hits {
		if h.Dataset == b.current && h.Entry().Ref == b.detail.Ref {
			b.list.Select(row)
			return
		}
	}
}
