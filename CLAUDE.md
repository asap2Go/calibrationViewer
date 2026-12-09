# calibrationViewer

Desktop viewer for ECU calibration data (module
`github.com/asap2Go/calibrationViewer`). It uses the library
`github.com/asap2Go/calibrationReader` to read A2L files with their HEX or S19
data file and shows the result with the Fyne toolkit.

## State
A skeleton: the window opens with a placeholder (`ui/placeholder.go`). Whether
`go run .` works on the owner's machine has not been confirmed yet; check it
first, because Fyne needs a C compiler.

## Commands
```
go build ./...
go test ./...      the ui tests use Fyne's test driver and need no display
go run .           first build takes several minutes
```

## Decisions made so far
- A repository of its own, so that programs using only the library do not
  pull in a GUI toolkit.
- Fyne, because the same code runs on Windows, Linux and macOS. The version
  is the one in `go.mod` (2.8.4). The skeleton was written against 2.5.4 and
  has not been built against the newer version yet.
- `go.mod` names a published commit of calibrationReader. A local `go.work`
  (ignored by Git) makes builds use the checkout in `../calibrationReader`
  instead, so library changes are visible at once. When the library gets a
  new tag, require that tag.
- User interface texts in English, kept in one place so that German can be
  added later.
- The library is silent by default. To see its warnings call
  `calibrationReader.SetLogger` (only in the newer library, not in the commit
  named in `go.mod`).

## Scope of the first version (assumed, not yet confirmed by the owner)
1. Open an A2L file and a HEX or S19 file; show EPK check and parse errors.
2. List of calibration objects with search and a filter by kind.
3. Detail view: name, description, kind, unit, limits; the values as a table
   with the axis points as headers; texts for verbal conversions.
4. Chart: a curve as a line chart, a map as a coloured surface.
Changing values and saving a new data file come after that.

## Structure to keep
- `main.go` only creates the application and the window.
- `ui/` builds the widgets and never creates the application, so that every
  view can be built in a test with `test.NewApp()`.
- Keep the data preparation (list entries, filtering, table cells, number
  formatting, chart data) in plain Go code without Fyne imports and test it
  directly; the widgets only display it.
- Parsing takes up to a second for large files: run it in a goroutine and
  keep the window responsive. Since Fyne 2.6 widgets may only be changed from
  a goroutine inside `fyne.Do(func() { ... })`.
- Lists and tables can have 10,000 entries: use `widget.List` and
  `widget.Table`, which only create the visible cells.

## Looking at the user interface
You cannot see the window. Render a view in a test and look at the image:
```go
a := test.NewApp()
w := a.NewWindow("t")
w.SetContent(view)
w.Resize(fyne.NewSize(1100, 700))
img := w.Canvas().Capture() // write it as PNG and open the file
```

## Library API the viewer needs
```go
cd, err := calibrationReader.ReadCalibration(a2lPath, dataPath)
m, _ := cd.Module()
names := m.CalibrationObjectNames()      // CHARACTERISTIC, AXIS_PTS and BLOB names
c := m.Characteristics[name]             // c.Type, c.Address, ...
v, err := cd.ReadValues(name)            // a2l.CalibrationValues
// v.Kind, v.Dims (X first), v.Raw, v.Phys (X varies fastest), v.Text,
// v.String, v.Axes[i].Phys / .Unit / .Attribute, v.Unit, v.Format,
// v.Decimals(), v.LowerLimit, v.UpperLimit
epk, _ := cd.CheckEPK()
```
Writing later, all on the memory image `cd.Memory`:
`m.WritePhys(name, cd.Memory, values, a2l.WriteOptions{})`, `m.WriteAxisPhys`,
`m.WriteText`, `m.WriteString`, `m.UpdateDependents`, then
`cd.SaveData(originalPath, outPath)`. The README of the library has examples.

## Open points
- No remote repository and no licence file yet; both are the owner's call.
- The blank imports in `ui/placeholder.go` only exist so that `go mod tidy`
  fetched the packages; remove them when the real views use the packages.
