package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// compactTheme is the standard theme with less space around texts, so that
// lists and tables show more rows.
type compactTheme struct {
	fyne.Theme
}

func (t compactTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 3
	case theme.SizeNameInnerPadding:
		return 5
	case theme.SizeNameText:
		return 13
	}
	return t.Theme.Size(name)
}

// fixedVariant is a theme in its light or its dark colours, whatever the
// system asks for.
type fixedVariant struct {
	fyne.Theme
	variant fyne.ThemeVariant
}

func (t fixedVariant) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.Theme.Color(name, t.variant)
}

// Theme returns the theme of the application: the compact one where a
// mouse is used, the standard one on phones and tablets, where rows must be
// high enough for a finger.
func Theme() fyne.Theme {
	if fyne.CurrentDevice().IsMobile() {
		return theme.DefaultTheme()
	}
	return compactTheme{theme.DefaultTheme()}
}

// The texts of a dialog are larger than those of the window: a dialog is
// read, not scanned, it has room, and what it says must not be missed.
// These are the names of their sizes; sized is the theme that knows them.
const (
	sizeNoteText  fyne.ThemeSizeName = "noteText"
	sizeNoteTitle fyne.ThemeSizeName = "noteTitle"
)

// sized adds the sizes of the texts of a dialog to a theme.
type sized struct {
	fyne.Theme
}

func (t sized) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case sizeNoteText:
		return t.Theme.Size(theme.SizeNameText) + 2
	case sizeNoteTitle:
		return t.Theme.Size(theme.SizeNameText) + 6
	}
	return t.Theme.Size(name)
}

// mix returns the colour between two theme colours: share of the first,
// the rest of the second.
func mix(first, second fyne.ThemeColorName, share float32) color.Color {
	a, b := color.NRGBAModel.Convert(theme.Color(first)).(color.NRGBA), color.NRGBAModel.Convert(theme.Color(second)).(color.NRGBA)
	part := func(x, y uint8) uint8 { return uint8(float32(x)*share + float32(y)*(1-share) + 0.5) }
	return color.NRGBA{R: part(a.R, b.R), G: part(a.G, b.G), B: part(a.B, b.B), A: 0xff}
}
