package ui

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"fyne.io/fyne/v2/lang"
)

// englishTexts returns the texts of fyneEnglish by their keys.
func englishTexts(t *testing.T) map[string]string {
	t.Helper()
	var raw map[string]any
	if err := json.Unmarshal([]byte(fyneEnglish), &raw); err != nil {
		t.Fatal(err)
	}
	texts := map[string]string{}
	for key, value := range raw {
		switch v := value.(type) {
		case string:
			texts[key] = v
		case map[string]any:
			texts[key], _ = v["other"].(string)
		}
	}
	return texts
}

// Fyne writes its own texts in English on a system that is set to German.
// The variables name the language on Linux and the BSDs; Windows, macOS
// and the phones ask the system, there the test only shows that English
// stays English.
func TestFyneTextsAreEnglish(t *testing.T) {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(name, "de_DE.UTF-8")
	}
	t.Setenv("LANGUAGE", "de")
	newBrowser(t)
	useEnglish() // Fyne looks the language of the system up again
	for key, want := range englishTexts(t) {
		if got := lang.X(key, key); got != want || want == "" {
			t.Errorf("%q is written %q, want %q", key, got, want)
		}
	}
}

// The English texts cover every text and every language of the Fyne
// version in use: a new text or language would show in the language of
// the system again.
func TestFyneTextsAreComplete(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}", "fyne.io/fyne/v2").Output()
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(strings.TrimSpace(string(out)), "lang", "translations", "base.*.json"))
	if err != nil || len(files) < 2 {
		t.Fatalf("the translations of Fyne: %d files, %v", len(files), err)
	}
	english := englishTexts(t)
	var languages []string
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var texts map[string]any
		if err := json.Unmarshal(data, &texts); err != nil {
			t.Fatal(err)
		}
		for key := range texts {
			if _, known := english[key]; !known {
				t.Errorf("%s has the text %q, which fyneEnglish lacks", filepath.Base(file), key)
			}
		}
		if language := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(file), "base."), ".json"); language != "en" {
			languages = append(languages, language)
		}
	}
	sort.Strings(languages)
	want := append([]string(nil), fyneLanguages...)
	sort.Strings(want)
	if !reflect.DeepEqual(languages, want) {
		t.Errorf("Fyne has translations for %q, fyneLanguages names %q", languages, want)
	}
}
