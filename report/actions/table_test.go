package actions

import (
	"bytes"
	"testing"

	"github.com/marcuoli/go-document-docx/editing"
	"github.com/marcuoli/go-document-docx/internal/opc"
	"github.com/marcuoli/go-document-docx/report"
)

func TestActionsVerifyBeforeMutation(t *testing.T) {
	d, err := editing.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	labels := Labels{"Section", "Action", "Risk", "Impact", "Priority"}
	for _, bad := range []Entry{{Color: "xx"}, {Bookmark: "bad name"}} {
		if _, err := Add(d, []Entry{{Text: "first"}, bad}, labels, editing.TableOptions{}); err == nil || len(d.Native().Tables()) != 0 {
			t.Fatal("partially added table", err)
		}
	}
	p, err := d.Normal("Detail")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Bookmark("Details"); err != nil {
		t.Fatal(err)
	}
	if _, err = Add(d, []Entry{{Section: "One", Text: "Check", Color: "FFEEDD", Bookmark: "Details"}}, labels, editing.TableOptions{}); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err = d.Write(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	pkg, err := opc.Read(t.Context(), b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	body := pkg.Parts["word/document.xml"]
	for _, v := range []string{"FFEEDD", `w:anchor="Details"`, "Check"} {
		if !bytes.Contains(body, []byte(v)) {
			t.Fatal(v)
		}
	}
}
