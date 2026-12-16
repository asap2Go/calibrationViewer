package model

import (
	"runtime/debug"
	"strings"
)

// Library is a library the program was built with, and its version.
type Library struct {
	Name    string
	Version string
}

// libraries are the modules whose versions the program shows, by module
// path without the suffix of a major version, in the order shown.
var libraries = []struct{ path, name string }{
	{"github.com/asap2Go/calibrationReader", "calibrationReader"},
	{"github.com/asap2Go/odxReader", "odxReader"},
	{"github.com/asap2Go/arxmlReader", "arxmlReader"},
	{"fyne.io/fyne", "Fyne"},
}

// Libraries returns the versions of the readers and of Fyne that the
// program was built with, as Go recorded them in the program. The versions
// of the readers are the versions of their API: a program built with a
// version 2 of a reader can rely on everything that version promises.
func Libraries() []Library {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}
	return librariesOf(info.Deps)
}

// librariesOf picks the libraries out of the modules of a build. A module
// that was taken from a folder on the computer (a Go workspace, a replace
// directive) has no version of its own and is shown as such.
func librariesOf(deps []*debug.Module) []Library {
	var found []Library
	for _, lib := range libraries {
		for _, m := range deps {
			if m == nil || !samePath(m.Path, lib.path) {
				continue
			}
			version := m.Version
			if m.Replace != nil {
				version = m.Replace.Version
			}
			if version == "" || version == "(devel)" {
				version = "a local checkout"
			}
			found = append(found, Library{Name: lib.name, Version: version})
			break
		}
	}
	return found
}

// samePath tells whether a module path is the given one, with or without
// the suffix of a major version (/v2, /v3, ...).
func samePath(path, base string) bool {
	if path == base {
		return true
	}
	rest, ok := strings.CutPrefix(path, base+"/v")
	if !ok || rest == "" {
		return false
	}
	for _, c := range rest {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
