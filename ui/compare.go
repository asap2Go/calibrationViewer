package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/model"
)

// The comparison is a mode of the list: instead of elements it shows the
// calibration objects that at least two sources hold, where a source is
// the data file or the CDF file of an included data set. Choosing one
// shows how the sources differ. The page of a comparison is a step of the
// history like every element.

// buildCompareBar builds the row that the comparison shows above the list
// in place of the kinds.
func (b *Browser) buildCompareBar() fyne.CanvasObject {
	title := widget.NewLabel(textComparing)
	title.TextStyle.Bold = true
	b.different = widget.NewButton("", func() {
		b.onlyDifferent = !b.onlyDifferent
		b.filtersChanged()
	})
	b.endCompare = widget.NewButtonWithIcon(textEndCompare, theme.CancelIcon(), b.stopCompare)
	b.compareBar = container.NewHScroll(container.NewHBox(title, b.different, b.endCompare))
	b.compareBar.Hide()
	return b.compareBar
}

// sources returns where the included data sets hold values.
func (b *Browser) sources() []model.Source {
	sets := b.included()
	labels, marks := make([]string, len(sets)), make([]string, len(sets))
	for i, d := range sets {
		labels[i] = b.setLabel(d)
		if len(b.datasets) > 1 {
			marks[i] = b.setMark(d)
		}
	}
	return model.Sources(sets, labels, marks)
}

// canCompare reports whether the open data sets have two sources.
func (b *Browser) canCompare() bool {
	return len(model.Sources(b.datasets, make([]string, len(b.datasets)), nil)) > 1
}

// toggleCompare is the entry of the menu.
func (b *Browser) toggleCompare() {
	if b.comparing {
		b.stopCompare()
	} else {
		b.startCompare()
	}
}

// startCompare offers the objects that can be compared. If the shown
// element is one of them, its comparison is shown at once.
func (b *Browser) startCompare() {
	if b.current == nil {
		return
	}
	common := model.Comparable(b.sources())
	if len(common) == 0 {
		b.showNote(textCompareTitle, textNothingCommon)
		return
	}
	b.comparing, b.common, b.onlyDifferent = true, common, false
	b.filtersChanged()
	for i := range common {
		if common[i].Name == b.detail.Name && len(b.current.Values(b.detail.Ref)) > 0 {
			b.navigate(b.current, model.Ref{Kind: model.KindComparison, Name: common[i].Name})
		}
	}
	if b.compact && !b.onList {
		b.togglePage()
	}
}

// stopCompare gives the list back to the elements. A comparison that is
// shown stays.
func (b *Browser) stopCompare() {
	b.comparing, b.common, b.shownCommon = false, nil, nil
	b.filtersChanged()
}

// showCompareBar writes the switch for the differences with their number.
func (b *Browser) showCompareBar() {
	different := len(model.FilterCommon(b.common, "", true))
	b.different.SetText(fmt.Sprintf(textOnlyDifferent, model.Thousands(different)))
	b.different.Importance = widget.MediumImportance
	if b.onlyDifferent {
		b.different.Importance = widget.HighImportance
	}
	b.different.Refresh()
}

// detailOf returns what the detail view shows for a place: the rows and
// the values of an element, or a comparison.
func (b *Browser) detailOf(p place) (model.Detail, []model.ValueView, bool) {
	if p.ref.Kind != model.KindComparison {
		detail, ok := p.dataset.Detail(p.ref)
		if !ok {
			return detail, nil, false
		}
		return detail, p.dataset.Values(p.ref), true
	}
	detail, views, ok := model.Compare(b.sources(), p.ref.Name)
	if !ok {
		// the data sets it was made of were closed or switched off since
		detail.Description = textNotComparable
	}
	return detail, views, true
}
