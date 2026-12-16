package model

import (
	"reflect"
	"runtime/debug"
	"testing"
)

func TestLibraries(t *testing.T) {
	deps := []*debug.Module{
		{Path: "golang.org/x/image", Version: "v0.30.0"},
		{Path: "github.com/asap2Go/odxReader/v2", Version: "v2.1.0"},
		{Path: "fyne.io/fyne/v2", Version: "v2.8.5"},
		nil,
		{Path: "github.com/asap2Go/calibrationReader", Version: "v1.0.0"},
		{Path: "github.com/asap2Go/arxmlReader/v2", Version: "v2.0.0", Replace: &debug.Module{Path: "../arxmlReader", Version: ""}},
		{Path: "github.com/asap2Go/calibrationReaderX", Version: "v9.9.9"},
	}
	want := []Library{
		{"calibrationReader", "v1.0.0"},
		{"odxReader", "v2.1.0"},
		{"arxmlReader", "a local checkout"},
		{"Fyne", "v2.8.5"},
	}
	if got := librariesOf(deps); !reflect.DeepEqual(got, want) {
		t.Errorf("%+v", got)
	}
	for path, same := range map[string]bool{
		"fyne.io/fyne": true, "fyne.io/fyne/v2": true, "fyne.io/fyne/v": false,
		"fyne.io/fyne/vx": false, "fyne.io/fyne/v2/x": false, "fyne.io/fynex": false,
	} {
		if samePath(path, "fyne.io/fyne") != same {
			t.Errorf("%s: %v", path, !same)
		}
	}
	// a test binary is built with the readers, from wherever they came
	if got := Libraries(); len(got) < 3 {
		t.Errorf("built with %+v", got)
	}
}
