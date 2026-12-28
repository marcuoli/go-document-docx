package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/marcuoli/go-document-docx/document"
	"github.com/marcuoli/go-document-docx/internal/opc"
)

func TestDefaultsAndFinding(t *testing.T) {
	o := Defaults()
	o.TableStyle.HeaderFill = "BAD"
	d, err := document.New(Defaults())
	if err != nil {
		t.Fatal(err)
	}
	title := ScopedTitle("Review", " / ", Component{"Empty", ""}, Component{"Unit", "A"})
	if title != "Review / Unit A" || ScopedTitle("Title", " | ") != "Title" {
		t.Fatal(title)
	}
	AddFinding(d, Finding{Title: title, Status: "Open", Observation: "Check", Evidence: "E1"}, Labels{"Status", "Observed", "Advice", "Evidence"})
	var b bytes.Buffer
	if err = d.Write(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	p, err := opc.Read(t.Context(), b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	body := string(p.Parts["word/document.xml"])
	for _, want := range []string{title, "Status: Open", "Observed: Check", "Evidence: E1"} {
		if !strings.Contains(body, want) {
			t.Fatal(want)
		}
	}
	if strings.Contains(body, "Advice:") {
		t.Fatal("empty label emitted")
	}
}
