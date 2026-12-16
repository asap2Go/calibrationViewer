package ui

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/lang"
)

// The user interface is English on every system. The texts of the viewer
// are (texts.go); Fyne writes those of its own widgets and dialogs
// (Cancel, Copy, Paste, the file dialog, the days of a calendar) in the
// language of the system where it has a translation, which gave a window
// in two languages. Fyne has no setting for the language, so its
// translations are replaced: every language it knows gets the English
// texts.

// fyneLanguages are the languages Fyne has translations for, as it names
// their files.
var fyneLanguages = []string{"cs", "de", "el", "es", "fr", "ja", "pl", "pt", "pt_BR", "ru", "sv", "ta", "uk", "zh_Hans"}

// fyneEnglish holds the texts of Fyne's widgets and dialogs by their
// keys, in the format of its translation files.
const fyneEnglish = `{
	"(Select one)": "(Select one)",
	"Advanced": "Advanced",
	"Cancel": "Cancel",
	"Confirm": "Confirm",
	"Copy": "Copy",
	"Create Folder": "Create Folder",
	"Cut": "Cut",
	"Enter filename": "Enter filename",
	"Error": "Error",
	"Favourites": "Favourites",
	"File": "File",
	"Folder": "Folder",
	"New Folder": "New Folder",
	"No": "No",
	"OK": "OK",
	"Open": "Open",
	"Paste": "Paste",
	"Quit": "Quit",
	"Redo": "Redo",
	"Save": "Save",
	"Select all": "Select all",
	"Show Hidden Files": "Show Hidden Files",
	"Undo": "Undo",
	"Yes": "Yes",
	"file.name": {"other": "Name"},
	"file.parent": {"other": "Parent"},
	"monday": "Monday",
	"monday.short": "Mon",
	"tuesday": "Tuesday",
	"tuesday.short": "Tue",
	"wednesday": "Wednesday",
	"wednesday.short": "Wed",
	"thursday": "Thursday",
	"thursday.short": "Thu",
	"friday": "Friday",
	"friday.short": "Fri",
	"saturday": "Saturday",
	"saturday.short": "Sat",
	"sunday": "Sunday",
	"sunday.short": "Sun"
}`

var englishOnce sync.Once

// useEnglish makes Fyne write its own texts in English, whatever the
// language of the system is.
func useEnglish() {
	for _, language := range fyneLanguages {
		if err := lang.AddTranslationsForLocale([]byte(fyneEnglish), fyne.Locale(language)); err != nil {
			fyne.LogError("English texts for "+language, err)
		}
	}
}
