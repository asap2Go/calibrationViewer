package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// A muted text explains what stands next to it: the kind of a list entry,
// a hint below a field, a number of results. It has the colour the theme
// gives to placeholders. A label cannot have it: the low importance of a
// label is the colour of what is switched off, which is too faint to read.

// newMuted returns a muted text of one style.
func newMuted(text string, size fyne.ThemeSizeName) *widget.RichText {
	return widget.NewRichText(&widget.TextSegment{Text: text, Style: widget.RichTextStyle{
		ColorName: theme.ColorNamePlaceHolder, Inline: true, SizeName: size}})
}

// mutedText returns what a muted text says.
func mutedText(t *widget.RichText) string { return t.Segments[0].(*widget.TextSegment).Text }

// setMuted changes what a muted text says.
func setMuted(t *widget.RichText, text string) {
	if segment := t.Segments[0].(*widget.TextSegment); segment.Text != text {
		segment.Text = text
		t.Refresh()
	}
}

// alignMuted puts a muted text at the left, in the middle or at the right
// of its room.
func alignMuted(t *widget.RichText, alignment fyne.TextAlign) {
	t.Segments[0].(*widget.TextSegment).Style.Alignment = alignment
}
