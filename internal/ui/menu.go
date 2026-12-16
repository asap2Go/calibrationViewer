package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The menu behind the first button of the toolbar holds what concerns the
// program as a whole and is needed seldom: opening and closing a data set,
// the comparison of the open data sets and the settings. That keeps the toolbar free for what is used all the
// time, which matters on a phone.

// mainMenu returns the menu as it is now: a data set can only be closed
// when one is shown, and a comparison needs two sources of values.
func (b *Browser) mainMenu() *fyne.Menu {
	open := fyne.NewMenuItem(textOpen, b.showOpenDialog)
	open.Icon = theme.FolderOpenIcon()
	closing := fyne.NewMenuItem(textClose, b.closeCurrent)
	closing.Icon = theme.CancelIcon()
	closing.Disabled = b.current == nil
	compare := fyne.NewMenuItem(textCompare, b.toggleCompare)
	compare.Icon = theme.GridIcon()
	compare.Checked = b.comparing
	compare.Disabled = !b.canCompare()
	settings := fyne.NewMenuItem(textSettings, b.showSettings)
	settings.Icon = theme.SettingsIcon()
	return fyne.NewMenu("", open, closing, fyne.NewMenuItemSeparator(), compare, fyne.NewMenuItemSeparator(), settings)
}

// showMenu opens the menu below its button.
func (b *Browser) showMenu() {
	at := fyne.CurrentApp().Driver().AbsolutePositionForObject(b.menu).AddXY(0, b.menu.Size().Height)
	widget.ShowPopUpMenuAtPosition(b.mainMenu(), b.win.Canvas(), at)
}
