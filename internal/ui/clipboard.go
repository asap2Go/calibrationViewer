package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
)

// The clipboard is read at one moment only: on a desktop, when the window
// comes to the front and the user has switched that on in the settings.
// It is off until then. Never while the program is in the background
// (phones do not allow that, and it would be spying anywhere), and not
// on a phone at all. The text is compared with the names of the open
// data set and goes nowhere else.

// keyFollowClipboard is the preference that switches it on.
const keyFollowClipboard = "followClipboard"

// cameToFront is called when the window gets the attention of the user.
func (b *Browser) cameToFront() {
	if b.touch || b.current == nil || !fyne.CurrentApp().Preferences().Bool(keyFollowClipboard) {
		return
	}
	if text := fyne.CurrentApp().Clipboard().Content(); text != b.lastClipboard {
		b.lastClipboard = text
		b.lookUp(text)
	}
}

// lookUp shows the first element of the current data set that the text
// names. A text that names none changes nothing: the user did not ask.
func (b *Browser) lookUp(text string) {
	found := b.current.Lookup(text)
	if len(found) == 0 {
		return
	}
	b.navigate(b.current, found[0])
	b.showDetail()
	// a name can stand for several elements, of the description and of the CDF file
	names := map[string]bool{}
	for _, ref := range found {
		names[ref.Name] = true
	}
	switch more := len(names) - 1; more {
	case 0:
		b.status.SetText(fmt.Sprintf(textFromClipboard, found[0].Name))
	case 1:
		b.status.SetText(fmt.Sprintf(textClipboardMore, found[0].Name, textOneMoreName))
	default:
		b.status.SetText(fmt.Sprintf(textClipboardMore, found[0].Name, fmt.Sprintf(textMoreNames, more)))
	}
}
