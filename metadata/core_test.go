package metadata

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/marcuoli/go-document-docx/document"
	"github.com/marcuoli/go-document-docx/internal/opc"
	"github.com/marcuoli/go-document-docx/publication"
	"github.com/marcuoli/go-document-docx/report"
	"github.com/marcuoli/go-document-docx/template"
)

func TestCorePropertiesAfterComposition(t *testing.T) {
	main := syntheticDOCX(t, "Main body")
	closing := syntheticDOCX(t, "Closing body")
	withProperties := writeSource(t, WithCoreProperties(publication.FromBytes(main), CoreProperties{Title: "Template title"}))
	initial := readPackage(t, main)
	prepared := readPackage(t, withProperties)
	for name, data := range initial.Parts {
		if name != packageRels && name != contentTypes && !bytes.Equal(data, prepared.Parts[name]) {
			t.Errorf("creating core properties changed part %s", name)
		}
	}
	rel, err := prepared.XML(packageRels)
	if err != nil {
		t.Fatal(err)
	}
	var coreCount int
	for _, entry := range opc.Elements(rel.Root(), opc.Relations, "Relationship") {
		if entry.SelectAttrValue("Type", "") == coreRelation && entry.SelectAttrValue("Target", "") == defaultPart {
			coreCount++
		}
	}
	if coreCount != 1 {
		t.Fatal("new core-properties part has no unique package relationship")
	}
	types, err := prepared.XML(contentTypes)
	if err != nil {
		t.Fatal(err)
	}
	var coreTypes int
	for _, entry := range opc.Elements(types.Root(), opc.Types, "Override") {
		if entry.SelectAttrValue("PartName", "") == "/"+defaultPart && entry.SelectAttrValue("ContentType", "") == coreMIME {
			coreTypes++
		}
	}
	if coreTypes != 1 {
		t.Fatal("new core-properties part has no unique content-type declaration")
	}

	composed, err := template.Compose(t.Context(), withProperties, closing)
	if err != nil {
		t.Fatal(err)
	}
	before := readPackage(t, composed)
	if !bytes.Equal(before.Parts[defaultPart], prepared.Parts[defaultPart]) {
		t.Fatal("composition altered the main document's core properties")
	}
	p := CoreProperties{
		Title: "  Report & review  ", Subject: "Synthetic examples", Creator: "First writer",
		LastModifiedBy: "Second writer", Keywords: "one; two, three",
		Description: "First line\r\nSecond <line> with café",
		Created:     time.Date(2025, 3, 4, 9, 1, 2, 123456700, time.FixedZone("example", -3*3600)),
		Modified:    time.Date(2025, 5, 6, 7, 8, 9, 321000000, time.UTC),
	}
	final := readPackage(t, writeSource(t, WithCoreProperties(publication.FromBytes(composed), p)))
	for _, want := range []struct{ namespace, name, text string }{
		{dcNamespace, "title", p.Title}, {dcNamespace, "subject", p.Subject}, {dcNamespace, "creator", p.Creator},
		{coreNamespace, "lastModifiedBy", p.LastModifiedBy}, {coreNamespace, "keywords", p.Keywords},
		{dcNamespace, "description", p.Description}, {termsNamespace, "created", "2025-03-04T12:01:02.1234567Z"},
		{termsNamespace, "modified", "2025-05-06T07:08:09.321Z"},
	} {
		assertProperty(t, final, defaultPart, want.namespace, want.name, want.text)
	}
	assertOtherParts(t, before, final, defaultPart)
}

func TestCorePropertiesReuseExistingPartAndPrefixes(t *testing.T) {
	pkg := readPackage(t, syntheticDOCX(t, "Existing document"))
	part := "properties/Document.XML"
	pkg.Parts[part] = []byte(`<props:coreProperties xmlns:props="` + coreNamespace + `" xmlns:d="` + dcNamespace + `" xmlns:cp="urn:unrelated"><d:title>Retained title</d:title><props:revision>9</props:revision><cp:lastModifiedBy>Unrelated field</cp:lastModifiedBy></props:coreProperties>`)
	rel, err := pkg.XML(packageRels)
	if err != nil {
		t.Fatal(err)
	}
	opc.AddRelationship(rel, coreRelation, "/properties/document.xml", "")
	if err := pkg.SetXML(packageRels, rel); err != nil {
		t.Fatal(err)
	}
	if err := pkg.ContentType(part, coreMIME); err != nil {
		t.Fatal(err)
	}
	var before bytes.Buffer
	if err := pkg.Write(t.Context(), &before); err != nil {
		t.Fatal(err)
	}
	after := readPackage(t, writeSource(t, WithCoreProperties(publication.FromBytes(before.Bytes()), CoreProperties{LastModifiedBy: "New editor"})))
	assertProperty(t, after, part, dcNamespace, "title", "Retained title")
	assertProperty(t, after, part, coreNamespace, "revision", "9")
	assertProperty(t, after, part, "urn:unrelated", "lastModifiedBy", "Unrelated field")
	assertProperty(t, after, part, coreNamespace, "lastModifiedBy", "New editor")
	assertOtherParts(t, pkg, after, part)
}

func TestCorePropertiesValidationAndZeroValue(t *testing.T) {
	input := []byte("unchanged source bytes")
	if got := writeSource(t, WithCoreProperties(publication.FromBytes(input), CoreProperties{})); !bytes.Equal(got, input) {
		t.Fatal("zero properties did not forward the source")
	}
	for _, props := range []CoreProperties{
		{Title: "invalid\x00"},
		{Modified: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)},
	} {
		var out bytes.Buffer
		source := WithCoreProperties(untouchedSource{t}, props)
		if err := source.Write(t.Context(), &out); err == nil || out.Len() != 0 {
			t.Fatalf("invalid properties wrote output, err=%v", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out bytes.Buffer
	if err := WithCoreProperties(publication.FromBytes(input), CoreProperties{Title: "Valid"}).Write(ctx, &out); !errors.Is(err, context.Canceled) || out.Len() != 0 {
		t.Fatalf("canceled write generated output, err=%v", err)
	}
}

type untouchedSource struct{ t *testing.T }

func (s untouchedSource) Write(context.Context, io.Writer) error {
	s.t.Error("invalid properties were not rejected before source generation")
	return errors.New("unexpected source write")
}

func syntheticDOCX(t *testing.T, body string) []byte {
	t.Helper()
	d, err := document.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	d.Paragraph(body)
	return writeSource(t, d)
}

func writeSource(t *testing.T, source publication.Source) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := source.Write(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func readPackage(t *testing.T, data []byte) *opc.Package {
	t.Helper()
	pkg, err := opc.Read(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

func assertProperty(t *testing.T, pkg *opc.Package, part, namespace, name, want string) {
	t.Helper()
	doc, err := pkg.XML(part)
	if err != nil {
		t.Fatal(err)
	}
	e := opc.Child(doc.Root(), namespace, name)
	if e == nil || e.Text() != want {
		t.Fatalf("property %s is missing or differs from %q", name, want)
	}
	if namespace == termsNamespace && opc.Attr(e, xsiNamespace, "type") != "dcterms:W3CDTF" {
		t.Errorf("property %s does not declare W3CDTF", name)
	}
}

func assertOtherParts(t *testing.T, before, after *opc.Package, changed string) {
	t.Helper()
	if len(before.Parts) != len(after.Parts) {
		t.Fatal("changing existing core properties added or lost parts")
	}
	for name, data := range before.Parts {
		if name != changed && !bytes.Equal(data, after.Parts[name]) {
			t.Errorf("unrelated part changed: %s", name)
		}
	}
}
