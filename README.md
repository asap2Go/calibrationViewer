# calibrationViewer

A desktop viewer for ECU calibration data. It opens an ASAP2 description file
(A2L) with its data file (Intel HEX or Motorola S19) and shows the calibration
objects with their values, axes and units.

The reading is done by the [calibrationReader](https://github.com/asap2Go/calibrationReader)
library; the user interface is built with [Fyne](https://fyne.io), so the same
code runs on Windows, Linux and macOS.

## Status
The project is at its start: the toolkit is set up and the window opens.

## Build and run
You need Go 1.21 or newer and, as for every Fyne program, a C compiler
(see the [Fyne prerequisites](https://docs.fyne.io/started/)).
```
go run .
```

## Working on the library at the same time
`go.mod` names a published version of calibrationReader. To build against a
local checkout instead, put both repositories next to each other and create a
workspace file in this directory. It is ignored by Git:
```
go work init . ../calibrationReader
```

## Layout
```
main.go   creates the application and the window
ui/       the widgets; tested without a display through Fyne's test driver
```
