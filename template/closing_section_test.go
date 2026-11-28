package template

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/marcuoli/go-document-docx/internal/opc"
)

func TestComposeClosingSectionOmitsOnlyItsRunningBands(t *testing.T) {
	main := examplePage(t, "First page", color.RGBA{R: 255, A: 255})
	closing := examplePage(t, "Closing page", color.RGBA{B: 255, A: 255})
	original, err := opc.Read(t.Context(), main)
	if err != nil {
		t.Fatal(err)
	}
	originalXML, err := original.XML("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	originalSection := opc.Elements(originalXML.Root(), opc.Word, "sectPr")[0]
	out, err := ComposeWithOptions(t.Context(), main, closing, ComposeOptions{OmitClosingRunningBands: true})
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := opc.Read(t.Context(), out)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := pkg.XML("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	sections := opc.Elements(doc.Root(), opc.Word, "sectPr")
	if len(sections) != 2 || sections[0].Parent().Tag != "pPr" || sections[1].Parent().Tag != "body" ||
		opc.Attr(opc.Child(sections[1], opc.Word, "type"), opc.Word, "val") != "nextPage" {
		t.Fatal("expected a dedicated final section on a new page")
	}
	for _, kind := range []string{"header", "footer"} {
		originalRef := opc.Child(originalSection, opc.Word, kind+"Reference")
		oldRef := opc.Child(sections[0], opc.Word, kind+"Reference")
		if originalRef == nil || oldRef == nil || opc.Attr(originalRef, opc.Office, "id") != opc.Attr(oldRef, opc.Office, "id") {
			t.Fatalf("%s relationship in the main section changed", kind)
		}
		refs := opc.Elements(sections[1], opc.Word, kind+"Reference")
		if len(refs) != 3 {
			t.Fatalf("expected a blank %s for default, first and even pages", kind)
		}
		newID := opc.Attr(refs[0], opc.Office, "id")
		rels, err := pkg.Relationships("word/document.xml")
		if err != nil {
			t.Fatal(err)
		}
		var target string
		for _, rel := range rels.Root().ChildElements() {
			if rel.SelectAttrValue("Id", "") == newID {
				target = rel.SelectAttrValue("Target", "")
			}
		}
		blank := pkg.Parts["word/"+target]
		if newID == opc.Attr(oldRef, opc.Office, "id") || !bytes.Contains(blank, []byte("<w:p")) ||
			bytes.Contains(blank, []byte("<w:r")) || bytes.Contains(blank, []byte("<w:drawing")) {
			t.Fatalf("closing %s does not reference an explicit empty part", kind)
		}
		for i, typ := range []string{"default", "first", "even"} {
			if opc.Attr(refs[i], opc.Word, "type") != typ || opc.Attr(refs[i], opc.Office, "id") != newID {
				t.Fatalf("invalid %s %s reference", typ, kind)
			}
		}
	}
	if len(opc.Elements(doc.Root(), opc.Word, "pageBreakBefore")) != 0 {
		t.Fatal("a body page break would duplicate the final section break")
	}
}

func TestComposeClosingSectionKeepsLocalAliasesAndPropertyOrder(t *testing.T) {
	main := examplePage(t, "Previous content", color.RGBA{R: 255, A: 255})
	closing := examplePage(t, "Closing page", color.RGBA{B: 255, A: 255})
	pkg, err := opc.Read(t.Context(), main)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := pkg.XML("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	body := opc.Child(doc.Root(), opc.Word, "body")
	section := opc.Child(body, opc.Word, "sectPr")
	section.RemoveChild(opc.Child(section, opc.Word, "pgSz"))
	paragraph := body.ChildElements()[len(body.ChildElements())-2]
	paragraph.CreateAttr("xmlns:r", "urn:shadowed-relationship-prefix")
	props := opc.Properties(paragraph, "pPr")
	change := props.CreateElement("w:pPrChange")
	change.CreateAttr("w:id", "1")
	change.CreateAttr("w:author", "Fixture")
	change.CreateElement("w:pPr")
	if err := pkg.SetXML("word/document.xml", doc); err != nil {
		t.Fatal(err)
	}
	var modified bytes.Buffer
	if err := pkg.Write(t.Context(), &modified); err != nil {
		t.Fatal(err)
	}
	out, err := ComposeWithOptions(t.Context(), modified.Bytes(), closing, ComposeOptions{OmitClosingRunningBands: true})
	if err != nil {
		t.Fatal(err)
	}
	pkg, err = opc.Read(t.Context(), out)
	if err != nil {
		t.Fatal(err)
	}
	doc, err = pkg.XML("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	sections := opc.Elements(doc.Root(), opc.Word, "sectPr")
	if len(sections) != 2 {
		t.Fatalf("expected two sections, got %d", len(sections))
	}
	prev, last := sections[0], sections[1]
	header := opc.Child(prev, opc.Word, "headerReference")
	if header == nil || opc.Attr(header, opc.Office, "id") == "" {
		t.Fatal("moving section lost its original relationship namespace")
	}
	if change := opc.Child(prev.Parent(), opc.Word, "pPrChange"); change == nil || prev.Index() >= change.Index() {
		t.Fatal("moving section corrupted the paragraph property order")
	}
	if typ, margins := opc.Child(last, opc.Word, "type"), opc.Child(last, opc.Word, "pgMar"); typ == nil || margins == nil || typ.Index() >= margins.Index() {
		t.Fatal("section type must precede margins, including when page size is absent")
	}
}
