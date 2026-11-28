package template

import (
	"fmt"
	"path"
	"strings"

	"github.com/beevik/etree"
	"github.com/marcuoli/go-document-docx/internal/opc"
)

var sectionStartOrder = []string{
	"headerReference", "footerReference", "footnotePr", "endnotePr", "type", "pgSz",
	"pgMar", "paperSrc", "pgBorders", "lnNumType", "pgNumType", "cols", "formProt",
	"vAlign", "noEndnote", "titlePg", "textDirection", "bidi", "rtlGutter",
	"docGrid", "printerSettings", "sectPrChange",
}

// separateClosingSection retains the old section properties on the main body
// and uses its geometry for a new section with explicit empty running bands.
// Missing references would link to the preceding section in Word.
func separateClosingSection(pkg *opc.Package, body, previous *etree.Element, relations *etree.Document, prefix string) error {
	if previous == nil {
		return fmt.Errorf("closing section requires main section properties")
	}
	position := previous.Index()
	children := body.ChildElements()
	last := previous.Copy()
	body.InsertChildAt(position+1, last)
	for _, child := range last.ChildElements() {
		if child.NamespaceURI() == opc.Word {
			switch child.Tag {
			case "headerReference", "footerReference", "sectPrChange":
				last.RemoveChild(child)
			case "pgNumType":
				for _, attr := range child.Attr {
					if attr.NamespaceURI() == opc.Word && attr.Key == "start" {
						child.RemoveAttr(attr.FullKey())
						break
					}
				}
			}
		}
	}
	opc.SetAttr(opc.Ordered(last, "type", sectionStartOrder), opc.Word, "val", "nextPage")
	for i, band := range []struct{ kind, root string }{{"header", "hdr"}, {"footer", "ftr"}} {
		part := path.Join("word", strings.ToLower(strings.TrimSuffix(prefix, "_")), "blank-"+band.kind+".xml")
		if _, exists := pkg.Parts[part]; exists {
			return fmt.Errorf("closing section owns an existing %s part", band.kind)
		}
		xml := opc.NewXML(band.root)
		xml.Root().CreateElement("w:p")
		if err := pkg.SetXML(part, xml); err != nil {
			return err
		}
		if err := pkg.ContentType(part, "application/vnd.openxmlformats-officedocument.wordprocessingml."+band.kind+"+xml"); err != nil {
			return err
		}
		relation := opc.AddRelation(relations, band.kind, opc.Relative("word/document.xml", part), "")
		for j, kind := range []string{"default", "first", "even"} {
			ref := etree.NewElement("w:" + band.kind + "Reference")
			ref.CreateAttr("xmlns:w", opc.Word)
			last.InsertChildAt(i*3+j, ref)
			opc.SetAttr(ref, opc.Word, "type", kind)
			opc.SetAttr(ref, opc.Office, "id", relation)
		}
	}

	// Materialize the section's existing bindings before moving it under a
	// paragraph, where an inherited prefix may have a different meaning.
	inheritNamespaceBindings(previous, previous)
	body.RemoveChild(previous)
	if len(children) > 1 {
		p := children[len(children)-2]
		if p.Tag == "p" && p.NamespaceURI() == opc.Word {
			properties := opc.Properties(p, "pPr")
			if opc.Child(properties, opc.Word, "sectPr") == nil {
				// Section properties precede any retained tracked-property record.
				if change := opc.Child(properties, opc.Word, "pPrChange"); change != nil {
					properties.InsertChildAt(change.Index(), previous)
				} else {
					properties.AddChild(previous)
				}
				return nil
			}
		}
	}
	boundary := etree.NewElement("w:p")
	boundary.CreateAttr("xmlns:w", opc.Word)
	properties := opc.Properties(boundary, "pPr")
	spacing := opc.Ordered(properties, "spacing", opc.ParagraphOrder)
	opc.SetAttr(spacing, opc.Word, "before", "0")
	opc.SetAttr(spacing, opc.Word, "after", "0")
	opc.SetAttr(spacing, opc.Word, "line", "1")
	opc.SetAttr(spacing, opc.Word, "lineRule", "exact")
	properties.AddChild(previous)
	body.InsertChildAt(position, boundary)
	return nil
}
