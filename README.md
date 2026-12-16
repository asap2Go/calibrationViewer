[![Codacy Badge](https://app.codacy.com/project/badge/Grade/bf513581949740ecaa293bbd464309d4)](https://app.codacy.com/gh/asap2Go/calibrationViewer/dashboard?utm_source=gh&utm_medium=referral&utm_content=&utm_campaign=Badge_grade)
[![Codacy Badge](https://app.codacy.com/project/badge/Coverage/bf513581949740ecaa293bbd464309d4)](https://app.codacy.com/gh/asap2Go/calibrationViewer/dashboard?utm_source=gh&utm_medium=referral&utm_content=&utm_campaign=Badge_coverage)
[![CodeQL](https://github.com/asap2Go/calibrationViewer/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/asap2Go/calibrationViewer/actions/workflows/github-code-scanning/codeql) [![Test](https://github.com/asap2Go/calibrationViewer/actions/workflows/test.yml/badge.svg)](https://github.com/asap2Go/calibrationViewer/actions/workflows/test.yml) [![Release](https://github.com/asap2Go/calibrationViewer/actions/workflows/release.yml/badge.svg)](https://github.com/asap2Go/calibrationViewer/actions/workflows/release.yml)

# calibrationViewer

A viewer for ECU calibration data, for the desktop and for phones and
tablets. It opens ASAP2 description files (A2L), data files (Intel HEX or
Motorola S19) and CDF files (CDFX), lets you search everything they contain
and shows the calibration objects with their values. Values can be changed
and written into a new data file. It also opens diagnostic data (ODX files
or a PDX archive) and AUTOSAR descriptions (ARXML) and lets you search and
browse their elements.

The reading is done by the libraries
[calibrationReader](https://github.com/asap2Go/calibrationReader),
[odxReader](https://github.com/asap2Go/odxReader) and
[arxmlReader](https://github.com/asap2Go/arxmlReader); the user interface is
built with [Fyne](https://fyne.io), so the same code runs on Windows, Linux,
macOS, Android and iOS.

![A map with its properties, its values as a table and as a chart, next to the list of elements](docs/pictures/desktop.png)

On a phone the window shows one thing at a time: the search, an element
with its values, a message.

<p>
  <img src="docs/pictures/phone-search.png" width="32%" alt="The search on a phone: the search field, the filters and entries of two lines">
  <img src="docs/pictures/phone-element.png" width="32%" alt="A curve on a phone: its properties and its chart">
  <img src="docs/pictures/phone-message.png" width="32%" alt="A message on a phone: what was found when the files were opened">
</p>

| Changing values | Comparing data sets |
|---|---|
| ![The edit mode in the light colours: a changed value of a map, with undo, redo and export](docs/pictures/edit.png) | ![Two data sets compared: the changed value with the old one struck through, and both states in the chart](docs/pictures/compare.png) |
| **Diagnostic data** | **An AUTOSAR description** |
| ![A diagnostic service of ODX files: its layer, file, attributes and the request and response it refers to as links](docs/pictures/diagnostic.png) | ![A PDU of ARXML files: its timing and the signals mapped into it, with links to them](docs/pictures/autosar.png) |

The pictures show the demo files of calibrationReader and the test files of
odxReader and arxmlReader.

## What it does
- **Data sets.** A data set is a description file, a data file and a CDF
  file, or any part of the three: the A2L alone, the HEX alone, an A2L with
  its HEX, a CDFX next to them. Several data sets can be open at the same
  time. The list then holds the elements of all of them, each marked with
  the number of its data set (`[1]`, `[2]`), and a row of switches above
  the list chooses which data sets it draws on.
- **Diagnostic data and AUTOSAR descriptions.** ODX files (`.odx-d`,
  `.odx-c`, `.odx-cs`, `.odx-f` and the others) or a PDX archive form a data
  set of their own, and so do ARXML files; a folder stands for all such
  files in it and below it. They are never mixed with the files of
  calibration data or with each other. Every element of these files that
  has a SHORT-NAME is listed, named by its path through the named elements
  that hold it (`/BV_Demo/BV_Demo/ReadTemp`): in the list it shows the last
  part of that path with its own name (`BV_Demo/ReadTemp`), its kind and
  the whole path below. An element shows the element it belongs to, its
  file and everything the file says inside it: attributes, texts, and the
  elements it holds, indented. A reference is a link to the element it
  names; one that leads nowhere is marked as a warning. Named elements
  inside are shown in place, or, when an element holds more than fits on a
  page, as links. Every element lists the elements that refer to it, and a
  diagnostic layer lists the services and jobs it has, inherited ones
  included. What the libraries had to say about the files, references
  that lead nowhere for example, is shown once when the data set is opened
  and stays behind the line above the list. These data sets have no
  values: comparing, charts and changing values are for calibration data
  only, and diagnostic messages and bus frames are not decoded.
- **Several modules.** A description file can hold more than one MODULE.
  A data set shows one of them, the first one after opening, and says so
  when it is opened. A choice below the title of the shown element
  switches to another module: list, search, values and messages are then
  those of that module. The data file is the same for all of them, so
  changed values stay.
- **Do the files belong together?** When a description file and a data file
  are opened together, the EPK the A2L declares is compared with the data
  file. A mismatch is shown when the data set is opened. The overview of
  the data set also says how much of every memory segment the data file
  holds, and what the description file says about itself: the version of
  the format, the project, its header and the module.
- **Everything the file says.** An element shows every parameter and
  keyword the description file gives it, with the names of other elements
  as links. What a file does not give an element is not listed.
- **Warnings and errors.** When a data set is opened, everything is checked
  once: what the parsers of the files had to say, references of the
  description file that lead nowhere, and for every calibration object
  whether its values can be read, lie within its limits and whether axis
  points rise or fall throughout. An element with a finding carries a
  warning or error symbol behind its name, in the list and above its
  properties, and says what is wrong in its first rows. A line above the
  list sums the findings up and leads to the element `MESSAGES`, which lists
  them all with links; the switch with the warning sign next to the search
  field narrows the list to the affected elements. Findings about the files
  as a whole are also shown once when the data set is opened.
- **Everything is searchable.** The list holds every object of the module
  (characteristics, measurements, axis points, conversion methods and tables,
  record layouts, functions, groups, units, typedefs, instances, frames,
  memory segments, interface data ...), the blocks of the data file and the
  objects of the CDF file. Type words: an element is listed when its name
  or description contains all of them. An index over all names and
  descriptions is built while the file is read, so the search does not
  have to go through every element. The cross at the end of the field
  and Escape empty it, and a search that finds nothing offers *Show
  everything*.
- **Filters.** Below the search field stands a row of switches, one for
  every kind of element with the number of its elements: *Characteristic*,
  *Measurement*, *Axis points*, *System constant* and so on. Any number of
  them can be on at once, *All* switches them off again. Search text,
  kinds, data sets and the switch for warnings and errors all work
  together: the measurements and characteristics of two of three data sets
  whose name contains `temp`, for example.
- **Comparing.** *Compare data sets* in the menu lists the calibration
  objects that at least two sources hold. A source is the data file or the
  CDF file of a data set, so two data sets can be compared, and also the
  data file of a data set with its own CDF file. Every object says whether
  its values are equal or different, and *Only different* leaves those
  that differ. Choosing an object shows what changed from the first
  source to the other, in the table of the object: a cell that changed
  holds the old value struck through in red and the new value in blue
  behind it, all other cells their value as usual. Axis points and texts
  that changed are written the same way. Above the table stand the number
  of differing values and the largest difference. The values of every
  source alone are one choice away. Objects whose sizes differ cannot be
  compared value by value and say so. The first source is the data set
  that was opened first.
- **From the clipboard.** On a desktop the settings offer to follow the
  clipboard: whenever the window comes to the front, the element whose
  name is in the clipboard is shown; if the text names several, the
  first. That is off until you switch it on. The viewer never reads the
  clipboard while it is in the background, compares the text only with
  the names of the open data set and neither stores nor sends it. On a
  phone the clipboard is not read at all.
- **English.** The user interface is English on every system. Only what
  the system itself shows keeps its language: the file dialog and the
  keyboard of a phone.
- **Links.** A property that names another element is a link to it, and
  every element lists the elements that refer to it. The arrows of the
  toolbar lead back and forward as in a browser, and the house leads home:
  to the overview of the data set with the whole list, whatever was
  searched, filtered or compared.
- **Values.** With a data file, characteristics, axis points and BLOBs are
  shown with their values: a table with the axis points as headers, the
  planes of cuboids one at a time, texts as text. The values can be shown as
  physical values, as the decimal internal values of the ECU, and as the
  stored bits in hexadecimal or binary. Values of a CDF file are shown next
  to them. Blocks of the data file are shown byte by byte.
- **Charts.** A curve is drawn as a line over its axis, a map as a
  surface over both axes, coloured by height; a cuboid shows the plane
  that is chosen. In a wide window the chart stands beside the table, in
  a narrow one the button *Chart* puts it in the table's place. Pointing
  at a value, or tapping it, writes its axis points and the value above
  the chart; dragging turns a surface. In a comparison the chart shows
  both states: the old one in red, as the struck through values, the new
  one in blue.
- **Units.** The unit of a conversion stands below every conversion an
  element names, so a measurement or an axis shows its unit without
  following the link. Above a value table stand the unit of the values and,
  for physical values, the units of the axes (`X [rpm] across, Y [bar]
  down`).
- **Changing values.** Nothing can be changed until you switch *Edit
  values* on (the pencil of the toolbar). A coloured bar below the toolbar
  then shows that the mode is on and holds *Undo*, *Redo* and *Export*,
  and a chosen cell of the value table (or the text of a text
  object) gets a line for its new value: a physical value, the text of a
  verbal conversion, or the internal value in the mode *Decimal*. The
  library checks every value as it does for all writes (limits, read-only
  objects, the order of axis points) and recalculates dependent
  characteristics; a refused value is explained and changes nothing. The
  checks hold for the value you change: an object in which other values
  are outside the limits already, or an axis that is out of order already,
  can be corrected one value at a time.
  *Undo* and *Redo* take every step back and make it again, exactly to the
  byte. Changes live in memory: the opened files are never touched.
- **Export.** *Export...* writes the data file with all changes as a new
  file: a copy of the original in which only the records with changed
  bytes differ, read back and compared before it is reported as written.
  The proposed name carries date and time. A file that exists is never
  overwritten, whatever it is: the export refuses and asks for another
  name. Closing a data set or the program with changes that are in no file
  asks first.
- **Any window size.** In a wide window the list stands next to the element.
  In a narrow one, as on a phone, one of the two is shown at a time: the
  magnifier of the toolbar leads to the search, a page of its own with the
  way back and the search field in its first row, the filters below it and
  entries of two lines, the name above its kind and description. Picking
  an element shows it. Back, and the back key of Android, then lead to
  the search again, as it was left, and from there to what was shown
  before the search. On a phone held sideways the values stand next to
  the properties instead of below them.
- **Messages and questions.** What the program has to say stands in the
  middle of the window, with a symbol for its kind and in a larger text.
  Enter confirms a message, Escape and the back key of Android leave any
  dialog without doing anything, and a question whose answer loses
  changes is only answered by its buttons.
- **Menu and settings.** The button with the three lines at the start of
  the toolbar opens the menu: open a data set, close the one that is shown,
  compare, settings. The settings choose light or dark colours (or what
  the system uses) and, on a desktop, whether the clipboard is followed.
  They also name the version of the program and the versions of the
  readers and of Fyne it was built with, for a report of a problem.

Not changeable yet: the axis
points stored inside a curve or map (those of a common axis are changed at
their AXIS_PTS object), values typed as hexadecimal or binary, BLOBs.
Checksums the ECU keeps over its data are not updated by an export.

## Using it
```
go run .                              start with an empty window
go run . ecu.a2l ecu.hex              open a data set at start
go run . a.a2l a.hex b.a2l b.hex      open two; files are paired by name
go run . ecu.pdx system/              diagnostic data and the ARXML files of a folder: two data sets
```
In the window, *Open data set...* (in the menu, and in the empty window)
asks for the files; leave empty what you
do not have. Its last two fields take diagnostic data and an AUTOSAR
description, each a data set of its own: a file, or on a desktop a folder
chosen with *Folder...*. A file is read as soon as it is chosen, while you choose the
others, and its field says what it holds (`17,212 elements`) or why it
cannot be read. Files can also be dropped onto the window.

On a phone or tablet the files are picked with the file dialog of the
system. A file picked there belongs to another application, so the viewer
works on a copy in its own storage and removes the copy when the data set is
closed. An export goes the same way back: the new file is handed to the
save dialog of the system, which proposes the new name and asks where to
keep it. That dialog is the system's: if you pick an existing file in it
and confirm its question, the system replaces that file; the viewer cannot
see or prevent this, it only never proposes an existing name.

| Keys | |
|---|---|
| Ctrl+O | open a data set |
| Ctrl+F | go to the search field |
| Alt+Left, Alt+Right | back, forward |
| Alt+Home | home: the overview and the whole list |
| Enter | confirm a message |
| Escape | leave a dialog; in the search field: empty it |
| Ctrl+Z, Ctrl+Y | undo, redo (in the edit mode, outside a text field) |

How values are written:

| Mode | Shows |
|---|---|
| Physical | converted values with the decimal places of the display format; texts for verbal conversions |
| Decimal | the internal values of the ECU; the same numbers as the physical ones where the conversion changes nothing |
| Hex, Binary | the internal values as they are stored, in the width of their data type: two's complement for signed integers, the IEEE 754 pattern for floating point numbers |

Axis points that are not stored (FIX_AXIS) have no bits and stay decimal.
A CDF file holds physical values only.

A chart always shows physical values. Axis points stand where their
values put them, so unevenly spaced points are unevenly spaced in the
chart; an axis of texts, one that does not ascend and an array without
axes are spaced evenly. Values of texts (verbal conversions) and single
values have no chart.

## Build
You need Go 1.27.5 or newer and, as for every Fyne program, a C compiler
(see the [Fyne prerequisites](https://docs.fyne.io/started/)). The first
build takes several minutes.

`go.mod` names published versions of calibrationReader, odxReader and
arxmlReader, so the build needs nothing else. To build against changes of a
library that are not published yet, see below.

## Packages
`tools/package.sh` builds the package of one system with the
[fyne packager](https://docs.fyne.io/started/packaging/) and puts it into
`dist/`:
```
go install fyne.io/tools/cmd/fyne@v1.7.5
tools/package.sh windows      (in Git Bash)
tools/in-linux.sh             (the Linux package on another system; needs Docker)
```

| Target | Result | Built where |
|---|---|---|
| `windows` | one `.exe` with icon and version; it needs nothing next to it, the script checks that it only uses libraries that are part of Windows | on Windows |
| `linux` | `.tar.xz` with the program, icon and desktop entry; it uses the OpenGL and X11 or Wayland libraries of the system | on Linux, or in a container with `tools/in-linux.sh` |
| `macos` | the zipped `.app`, for the processor of the machine or the one named by `GOARCH`; not signed | on a Mac |
| `android` | `.apk` for 64-bit ARM devices, signed with the debug key of the packager: it installs by hand, a store does not accept it | anywhere with the Android NDK |
| `ios-check` | no package: it compiles the program for an iPhone and for the simulator, to show that it still builds. A package for iOS, also one for the simulator, needs the certificate of an Apple developer account, which the packager looks up before it builds anything | on a Mac |

Name, application id and version come from `FyneApp.toml`. The icon is drawn
in `Icon.svg`; after changing it, `go run ./tools/icon` renders `Icon.png`,
which the packager uses.

Tried so far: `windows` (the exe starts alone in an empty folder) and
`android` (in an emulator: picking files, loading, browsing, back key,
warning symbols, changing a value, undo, redo and
an export) and `linux` (built in a container on Windows; the packaged
program was started there with the demo files and showed the data set; it
needs glibc 2.34 or later). `macos` needs a Mac and is built by the
release workflow for Macs with Apple processors; for an Intel Mac it is
built by hand with `GOARCH=amd64`. Neither was started yet.

## Tests and releases on GitHub
- `.github/workflows/test.yml` runs for every pushed commit and every pull
  request, on Linux and Windows: formatting, `go vet`, build and all tests
  with the race detector against the newest state of the libraries, all
  tests once more against the library versions `go.mod` names (on Linux), and a check
  of the licences of what the program is built from. A skipped test fails the run, so a commit is only green
  when every test really ran. macOS is left out of the tests, because its
  runners were too often not to be had. They are used for one thing only:
  the release workflow builds the packages for macOS there.
- `.github/workflows/release.yml` runs for every push to `main` and for
  every pushed tag like `v1.1.0`: the same tests first, then
  `tools/package.sh` for every target. A tag gets a GitHub release with
  the packages. A push to `main` replaces the packages of the pre-release
  `latest`, which so always holds the newest state of `main`. The package
  for macOS is built after the others are published and added to the
  release when it is done, because runners for macOS are often not to be
  had for a while. When GitHub cancels that job because no runner came,
  `release-macos-retry.yml` starts it once more. Started by hand in the Actions tab it builds the
  packages without publishing anything.
- For `main` the coverage of the tests is measured and shown in the summary
  of the run (`codacy-coverage.yml`), and the code is scanned by DevSkim
  and Codacy, next to the CodeQL scan that GitHub runs by itself. The two
  Codacy workflows send their results once the repository has the secret
  `CODACY_PROJECT_TOKEN`.

The test, release and coverage workflows check out calibrationReader,
odxReader and arxmlReader next to this repository and build against these
checkouts; which branch or version of each is named in
`.github/actions/setup/action.yml`.

## Versions
From 1.0.0 on the version follows [semantic versioning](https://semver.org)
for what users see: a new feature raises the minor number, a fix the patch
number, and a change that takes away something users rely on (a file kind,
a command line form, a way to open or export) the major number. The
version stands in `FyneApp.toml` and is given to a release as its tag
(`v1.0.0`). The packages under `internal/` are no API: other modules
cannot import them.

## Working on the libraries at the same time
`go.mod` names published versions of the three libraries. To build against
local checkouts instead, put the repositories next to each other and create
a workspace file in this directory. It is ignored by Git:
```
go work init . ../calibrationReader ../odxReader ../arxmlReader
```

## Tests
```
go test ./...
```
The tests read the demo files in `../calibrationReader/testing` and the test
files in `../odxReader/testdata` and `../arxmlReader/testdata`, and are
skipped without these checkouts. The tests of the window run on Fyne's test
driver and need no display. To look at what they render:
```
SCREENSHOT_DIR=/some/folder go test ./internal/ui
```
The pictures of this README are made the same way, in twice the
resolution. After a change of the window, make them again:
```
README_PICTURES=$PWD/docs/pictures go test ./internal/ui -run TestReadmePictures
```
The fuzz targets of the model (search filters, looking up names, setting
values, data sets of ODX and ARXML files of any content) run one after the other with `tools/fuzz.sh` or `tools/fuzz.ps1`,
each for one minute or for the time given (`tools/fuzz.sh 10s`). With
`-keep` (`-Keep`) the inputs a run collects are written to `testdata/fuzz`
of the package instead of the build cache of Go, to be committed now and
then.

## Layout
```
main.go        creates the application and the window
internal/model data sets, search, detail rows, value tables, chart data, number formats,
               the element trees of ODX and ARXML files; no GUI code
internal/ui    the widgets; they only display what model prepares
tools/         package.sh (packages), in-linux.sh (runs it, or the tests, in
               a Linux container), icon (renders Icon.svg to Icon.png)
docs/pictures/ the pictures of this README
FyneApp.toml   name, application id, version and icon for the packager
.github/       test and release workflows
```
