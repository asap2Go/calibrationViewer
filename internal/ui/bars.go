package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The toolbar is a bar across the window, as applications have it at
// their top: the menu and the navigation on the left, the actions on the
// right, and between them what the program has to say. Its buttons are
// symbols without a frame, all of one size, which a finger hits too. Only
// what is a mode and not a step has a text where there is room for it:
// the switch of the edit mode.

// toolSide is the side of a button of the toolbar: larger with the
// standard theme of a phone than with the compact one of a desktop.
func toolSide() float32 { return theme.IconInlineSize() + 3*theme.InnerPadding() }

// toolLayout gives a button of the toolbar at least a square of toolSide.
type toolLayout struct{}

func (toolLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(size)
}

func (toolLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return objects[0].MinSize().Max(fyne.NewSquareSize(toolSide()))
}

// tool builds a button of a bar. It returns the button and what is put
// into the bar for it.
func tool(text string, icon fyne.Resource, tapped func()) (*widget.Button, fyne.CanvasObject) {
	button := widget.NewButtonWithIcon(text, icon, tapped)
	button.Importance = widget.LowImportance
	return button, container.New(toolLayout{}, button)
}

// buildBars builds the toolbar and, below it, the bar of the edit mode.
func (b *Browser) buildBars() *fyne.Container {
	var menu, back, forward, home, pages, edit fyne.CanvasObject
	b.menu, menu = tool("", theme.MenuIcon(), b.showMenu)
	b.back, back = tool("", theme.NavigateBackIcon(), func() { b.goBack() })
	b.forward, forward = tool("", theme.NavigateNextIcon(), func() { b.goForward() })
	b.home, home = tool("", theme.HomeIcon(), b.goHome)
	b.pages, pages = tool("", theme.SearchIcon(), b.searchTapped)
	b.edit, edit = tool(textEdit, theme.DocumentCreateIcon(), func() { b.setEditing(!b.editing) })
	editBar := b.buildEditBar()
	b.activity = widget.NewActivity()
	b.activity.Hide()
	b.status = widget.NewLabel("")
	b.status.Truncation = fyne.TextTruncateEllipsis
	b.toolbar = container.NewBorder(nil, nil, container.NewHBox(menu, back, forward, home),
		container.NewHBox(b.activity, pages, edit), b.status)
	// a line closes the bar off from what is below it
	return container.New(layout.NewCustomPaddedVBoxLayout(0),
		container.NewStack(newBarFill(), container.NewPadded(b.toolbar)), editBar, widget.NewSeparator())
}

// buildWelcome builds what the window shows while no data set is open:
// what to do, and the button that does it, in the middle of the window.
func (b *Browser) buildWelcome() *fyne.Container {
	const side = 56
	picture := container.NewCenter(container.NewGridWrap(fyne.NewSquareSize(side),
		widget.NewIcon(theme.NewPrimaryThemedResource(theme.FolderOpenIcon()))))
	title := widget.NewLabel(textWelcomeTitle)
	title.Alignment = fyne.TextAlignCenter
	title.TextStyle.Bold = true
	title.SizeName = theme.SizeNameSubHeadingText
	title.Wrapping = fyne.TextWrapWord
	b.welcomeText = widget.NewLabel(textWelcome)
	b.welcomeText.Alignment = fyne.TextAlignCenter
	b.welcomeText.Wrapping = fyne.TextWrapWord
	// the menu has it too; here it is what a first look finds
	b.open = widget.NewButtonWithIcon(textOpen, theme.FolderOpenIcon(), b.showOpenDialog)
	b.open.Importance = widget.HighImportance
	parts := []fyne.CanvasObject{picture, title, b.welcomeText, container.NewCenter(container.New(toolLayout{}, b.open))}
	if !b.touch {
		drop := newMuted(textWelcomeDrop, theme.SizeNameText)
		alignMuted(drop, fyne.TextAlignCenter)
		drop.Wrapping = fyne.TextWrapWord
		parts = append(parts, drop)
	}
	return container.New(welcomeLayout{}, container.NewVBox(parts...))
}

// welcomeLayout places the welcome in the middle of the window, a little
// above it, and no wider than a text is read with ease.
type welcomeLayout struct{}

func (welcomeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	const most, margin, above = 460, 16, 0.4
	box := objects[0]
	width := fyne.Min(most, size.Width-2*margin)
	// the texts take the lines they need at this width, and say so only
	// once they have it
	box.Resize(fyne.NewSize(width, box.MinSize().Height))
	height := box.MinSize().Height
	box.Resize(fyne.NewSize(width, height))
	box.Move(fyne.NewPos((size.Width-width)/2, fyne.Max((size.Height-height)*above, 0)))
}

func (welcomeLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

// headingLayout places what stands above the rows of an element on top of
// each other, like a box, but without a gap, and the kind close above the
// name: the two are read as one.
type headingLayout struct{}

func (headingLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	y := float32(0)
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		height := o.MinSize().Height
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, height))
		y += height
		if i == 0 {
			y -= theme.InnerPadding()
		}
	}
}

func (headingLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	height := float32(0)
	for i, o := range objects {
		if !o.Visible() {
			continue
		}
		height += o.MinSize().Height
		if i == 0 {
			height -= theme.InnerPadding()
		}
	}
	return fyne.NewSize(0, height)
}

// switchRow is a row of switches that scrolls sideways where it is wider
// than its room. The bar that shows how far it is scrolled lies at its
// lower edge; the row leaves that edge free, so that the bar does not
// cross the switches.
func switchRow(row fyne.CanvasObject) *container.Scroll {
	const below = 4
	return container.NewHScroll(container.New(layout.NewCustomPaddedLayout(0, below, 0, 0), row))
}
