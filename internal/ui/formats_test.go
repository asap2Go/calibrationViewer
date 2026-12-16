package ui

import (
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/asap2Go/calibrationViewer/internal/model"
)

// The test files of odxReader and arxmlReader, next to this repository as
// calibrationReader is.
const (
	odxDir   = "../../../odxReader/testdata"
	arxmlDir = "../../../arxmlReader/testdata"
)

// Diagnostic data and an AUTOSAR description are opened from the dialog
// as data sets of their own, listed by the SHORT-NAMEs of their elements,
// and their links are followed like those of an A2L.
func TestDiagnosticAndAUTOSARData(t *testing.T) {
	b, w := newBrowser(t)
	for _, dir := range []string{odxDir, arxmlDir, demo.A2L} {
		if _, err := os.Stat(dir); err != nil {
			t.Skip("the test files of the libraries are not next to this repository")
		}
	}
	form := b.newOpenForm()
	description, odx, arxml := form.fields[0], form.fields[3], form.fields[4]
	// a folder is the files in it
	odx.entry.SetText(odxDir)
	arxml.entry.SetText(arxmlDir)
	if odx.status.Text != "378 elements" || odx.status.Importance != widget.SuccessImportance || arxml.status.Text != "256 elements" {
		t.Fatalf("ODX %q, ARXML %q", odx.status.Text, arxml.status.Text)
	}
	// on a desktop a folder can be picked
	for _, f := range []*fileField{odx, arxml} {
		buttons := f.row.(*fyne.Container).Objects[1].(*fyne.Container).Objects[1].(*fyne.Container)
		if len(buttons.Objects) != 2 || buttons.Objects[1].(*widget.Button).Text != textFolder {
			t.Errorf("the buttons of a field: %d", len(buttons.Objects))
		}
	}
	description.entry.SetText(demo.A2L)
	form.closed(true)
	// the three references of the ARXML files that lead nowhere
	if note := w.Canvas().Overlays().Top(); note == nil {
		t.Error("the warnings of the ARXML files are not shown")
	} else {
		note.Hide()
	}
	capture(t, w, "formats_overview")
	if len(b.datasets) != 3 {
		t.Fatalf("%d data sets", len(b.datasets))
	}
	var diagnostic *model.Dataset
	for _, d := range b.datasets {
		if len(d.Files.ODX) == 1 {
			diagnostic = d
		}
	}
	if diagnostic == nil || len(b.datasets[0].Files.ARXML)+len(b.datasets[1].Files.ARXML)+len(b.datasets[2].Files.ARXML) != 1 {
		t.Fatalf("the files of the data sets: %+v %+v %+v", b.datasets[0].Files, b.datasets[1].Files, b.datasets[2].Files)
	}

	// the list: the SHORT-NAME, and where the element is
	b.search.SetText("ReadTemp")
	test.Tap(b.kindChips["DIAG-SERVICE"])
	if b.kindChips["DIAG-SERVICE"].Text != "Diag-service (25)" {
		t.Errorf("the switch: %q", b.kindChips["DIAG-SERVICE"].Text)
	}
	if len(b.hits) < 3 {
		t.Fatalf("%d hits", len(b.hits))
	}
	row := b.list.CreateItem().(*fyne.Container)
	b.list.UpdateItem(0, row)
	name, second := row.Objects[0].(*widget.Label).Text, mutedText(row.Objects[3].(*widget.RichText))
	if !strings.HasPrefix(name, "[1] ") || !strings.HasSuffix(name, "/ReadTemp") || !strings.HasPrefix(second, "Diag-service  ·  in /") {
		t.Errorf("list row: %q %q", name, second)
	}

	// the detail: the path is the title, a link leads to the request
	service := model.Ref{Kind: "DIAG-SERVICE", Name: "/BV_Demo/BV_Demo/ReadTemp"}
	b.navigate(diagnostic, service)
	capture(t, w, "formats_service")
	if b.title.Text != service.Name || mutedText(b.kind) != "DIAG-SERVICE" {
		t.Errorf("title %q", b.title.Text)
	}
	if len(b.detailArea.Objects) != 1 || b.detailArea.Objects[0] != b.properties {
		t.Error("a service is shown with a value panel")
	}
	_, value, link := renderRow(b, rowNamed(t, b, "REQUEST-REF"))
	if link.Text != "/BV_Demo/BV_Demo/RQ_ReadTemp" || !link.Visible() || value.Visible() {
		t.Fatalf("link row: %q", link.Text)
	}
	test.Tap(link)
	if b.detail.Ref != (model.Ref{Kind: "REQUEST", Name: "/BV_Demo/BV_Demo/RQ_ReadTemp"}) {
		t.Errorf("after following the link: %v", b.detail.Ref)
	}
	test.Tap(b.back)
	if b.detail.Ref != service {
		t.Errorf("after going back: %v", b.detail.Ref)
	}
	// the compact arrangement shows the same
	w.Resize(fyne.NewSize(400, 700))
	capture(t, w, "formats_phone")

	// files of all kinds at once: each kind of description on its own
	before := len(b.datasets)
	b.OpenPaths([]string{demo.A2L, odxDir, demo.Data})
	if len(b.datasets) != before+2 {
		t.Errorf("%d data sets after opening three paths", len(b.datasets)-before)
	}
}
