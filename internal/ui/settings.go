package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// keyAppearance is the preference for the colours of the program: one of
// appearances.
const keyAppearance = "appearance"

// appearances are the values of the preference, in the order in which the
// settings offer them. The empty one follows the system.
var appearances = []string{"", "light", "dark"}

// applyAppearance sets the theme the application was given, in the colours
// the user chose.
func (b *Browser) applyAppearance() {
	th := b.baseTheme
	switch fyne.CurrentApp().Preferences().String(keyAppearance) {
	case "light":
		th = fixedVariant{th, theme.VariantLight}
	case "dark":
		th = fixedVariant{th, theme.VariantDark}
	}
	fyne.CurrentApp().Settings().SetTheme(th)
}

// settingsForm is the content of the settings dialog. A choice takes
// effect at once and is kept for the next start.
type settingsForm struct {
	appearance *widget.Select
	follow     *widget.Check // nil on a phone, which does not read the clipboard
	versions   []string      // the program and the libraries it was built with
	content    fyne.CanvasObject
}

func (b *Browser) newSettingsForm() *settingsForm {
	prefs := fyne.CurrentApp().Preferences()
	f := &settingsForm{appearance: widget.NewSelect([]string{textLikeSystem, textLight, textDark}, nil)}
	f.appearance.SetSelectedIndex(0)
	for i, value := range appearances {
		if value == prefs.String(keyAppearance) {
			f.appearance.SetSelectedIndex(i)
		}
	}
	f.appearance.OnChanged = func(string) {
		prefs.SetString(keyAppearance, appearances[f.appearance.SelectedIndex()])
		b.applyAppearance()
	}
	rows := []fyne.CanvasObject{container.NewBorder(nil, nil, widget.NewLabel(textAppearance), nil, f.appearance)}
	if !b.touch {
		f.follow = widget.NewCheck(textFollow, nil)
		f.follow.Checked = prefs.Bool(keyFollowClipboard)
		f.follow.OnChanged = func(on bool) {
			prefs.SetBool(keyFollowClipboard, on)
			if on {
				// what is in the clipboard now was not copied for us
				b.lastClipboard = fyne.CurrentApp().Clipboard().Content()
			}
		}
		hint := newMuted(textFollowHint, theme.SizeNameText)
		hint.Wrapping = fyne.TextWrapWord
		rows = append(rows, f.follow, hint)
	}
	// the versions, so that a report of a problem can name them
	f.versions = versions(fyne.CurrentApp().Metadata().Version, model.Libraries())
	rows = append(rows, widget.NewSeparator(), widget.NewLabelWithStyle(textVersions, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
	for _, line := range f.versions {
		rows = append(rows, newMuted(line, theme.SizeNameText))
	}
	f.content = container.NewVBox(rows...)
	return f
}

// versions are the lines that name the version of the program and of the
// libraries it was built with.
func versions(program string, libraries []model.Library) []string {
	if program == "" {
		program = textNoVersion
	}
	lines := []string{fmt.Sprintf(textVersionLine, "calibrationViewer", program)}
	for _, lib := range libraries {
		lines = append(lines, fmt.Sprintf(textVersionLine, lib.Name, lib.Version))
	}
	return lines
}

// showSettings shows the settings.
func (b *Browser) showSettings() {
	b.showSheet(sheetSpec{title: textSettingsTitle, content: b.newSettingsForm().content, width: noteWidth, confirm: textOK, enter: true})
}
