// Package paragraph shares the validated formatting pass between standalone
// edits and composition without introducing an archive boundary.
package paragraph

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/beevik/etree"
	"github.com/marcuoli/go-document-docx/internal/opc"
)

// Part owns a package and its admitted main document for one serial operation.
type Part struct {
	Package  *opc.Package
	Document *etree.Document
	Changed  bool
}

// Accept the public named struct without importing its package or changing
// the identity of the existing public type.
type format = struct {
	SpaceBefore *int
	Alignment   string
}

// Open admits the input and applies the supplied styles before any remapping.
// Nil styles skip formatting. The result owns its data and has already validated any changed document XML.
func Open[F ~format](ctx context.Context, input []byte, styles map[string]F) (*Part, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validate(styles); err != nil {
		return nil, err
	}
	pkg, err := opc.Read(ctx, input)
	if err != nil {
		return nil, err
	}
	doc, err := pkg.XML("word/document.xml")
	if err != nil {
		return nil, err
	}
	if styles == nil {
		return &Part{Package: pkg, Document: doc}, nil
	}
	// Namespace declarations added for editing must not leak into a no-op import.
	original := slices.Clone(doc.Root().Attr)
	opc.WordPrefix(doc.Root())
	body := opc.Child(doc.Root(), opc.Word, "body")
	if body == nil {
		return nil, fmt.Errorf("document body is required")
	}
	changed, checkedDefinitions := false, false

	for _, paragraph := range opc.Elements(body, opc.Word, "p") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		id := ""
		pr := opc.Child(paragraph, opc.Word, "pPr")
		if pr != nil {
			if style := opc.Child(pr, opc.Word, "pStyle"); style != nil {
				id = opc.Attr(style, opc.Word, "val")
			}
		}
		raw, ok := styles[id]
		f := format(raw)
		if !ok {
			continue
		}
		if alignment := f.Alignment; alignment != "" {
			if alignment == "justify" {
				alignment = "both"
			}
			pr = opc.Properties(paragraph, "pPr")
			current := opc.Child(pr, opc.Word, "jc")
			if current == nil || opc.Attr(current, opc.Word, "val") != alignment {
				opc.SetAttr(opc.Ordered(pr, "jc", opc.ParagraphOrder), opc.Word, "val", alignment)
				changed = true
			}
		}
		if f.SpaceBefore == nil {
			continue
		}
		value := strconv.Itoa(*f.SpaceBefore)
		if !checkedDefinitions {
			// A direct twip value must not silently lose to inherited line units.
			// Reject these definitions rather than alter shared styles/numbering.
			for _, kind := range []string{"styles", "numbering"} {
				part, err := pkg.DocumentPart(kind, "word/"+kind+".xml")
				if err != nil {
					return nil, err
				}
				if _, ok := pkg.Parts[part]; !ok {
					continue
				}
				definitions, err := pkg.XML(part)
				if err != nil {
					return nil, err
				}
				for _, spacing := range opc.Elements(definitions.Root(), opc.Word, "spacing") {
					if err := ctx.Err(); err != nil {
						return nil, err
					}
					for _, attr := range spacing.Attr {
						if attr.NamespaceURI() == opc.Word && attr.Key == "beforeLines" {
							return nil, fmt.Errorf("line-based before spacing in %s is unsupported", part)
						}
					}
				}
			}
			checkedDefinitions = true
		}
		pr = opc.Properties(paragraph, "pPr")
		current := opc.Child(pr, opc.Word, "spacing")
		if current != nil {
			for _, attr := range current.Attr {
				if attr.NamespaceURI() == opc.Word && attr.Key == "beforeLines" {
					return nil, fmt.Errorf("line-based before spacing on selected paragraph is unsupported")
				}
			}
			auto := opc.Attr(current, opc.Word, "beforeAutospacing")
			if opc.Attr(current, opc.Word, "before") == value && (auto == "0" || auto == "false" || auto == "off") {
				continue
			}
		}
		spacing := opc.Ordered(pr, "spacing", opc.ParagraphOrder)
		opc.SetAttr(spacing, opc.Word, "before", value)
		opc.SetAttr(spacing, opc.Word, "beforeAutospacing", "0")
		changed = true
	}
	// An empty body can finish traversal without a per-paragraph check.
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if changed {
		if err := pkg.SetXMLContext(ctx, "word/document.xml", doc); err != nil {
			return nil, err
		}
	}
	if !changed {
		doc.Root().Attr = original
	}
	return &Part{pkg, doc, changed}, nil
}

func validate[F ~format](styles map[string]F) error {
	if styles != nil && (len(styles) == 0 || len(styles) > 256) {
		return fmt.Errorf("paragraph formatting requires 1-256 styles")
	}
	for id, raw := range styles {
		f := format(raw)
		if f.SpaceBefore != nil && (*f.SpaceBefore < 0 || *f.SpaceBefore > 31680) {
			return fmt.Errorf("paragraph space before must be 0..31680 twips")
		}
		switch f.Alignment {
		case "":
			if f.SpaceBefore == nil {
				return fmt.Errorf("empty paragraph format")
			}
		case "left", "right", "center", "justify":
		default:
			return fmt.Errorf("unsupported paragraph alignment")
		}
		if len(id) > 1024 {
			return fmt.Errorf("paragraph style ID exceeds 1024 bytes")
		}
		if err := opc.Text(id); err != nil {
			return err
		}
	}
	return nil
}
