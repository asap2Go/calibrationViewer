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
