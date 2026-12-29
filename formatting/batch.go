package formatting

import (
	"bytes"
	"context"
	"fmt"
	"strconv"

	"github.com/marcuoli/go-document-docx/internal/opc"
)

// ParagraphFormat selects independent direct properties for one paragraph style.
// SpaceBefore specifies 0..31680 twips, or nil to preserve spacing.
// Alignment is left, right, center, justify or empty to preserve alignment.
type ParagraphFormat struct {
	SpaceBefore *int
	Alignment   string
}

// FormatParagraphs applies one or both properties per exact style ID in a single
// traversal of the main document, including table and text box paragraphs.
// Supply 1..256 styles. The empty ID matches paragraphs without an explicit
// style. The spacing conflict rules of SetParagraphSpaceBefore apply only
// when a spacing selector matches. Inputs are borrowed read-only for the call.
// A no-op returns an independent copy. Errors and cancellation return no output.
func FormatParagraphs(ctx context.Context, input []byte, styles map[string]ParagraphFormat) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(styles) == 0 || len(styles) > 256 {
		return nil, fmt.Errorf("paragraph formatting requires 1-256 styles")
	}
	for id, f := range styles {
		if f.SpaceBefore != nil && (*f.SpaceBefore < 0 || *f.SpaceBefore > 31680) {
			return nil, fmt.Errorf("paragraph space before must be 0..31680 twips")
		}
		switch f.Alignment {
		case "":
			if f.SpaceBefore == nil {
				return nil, fmt.Errorf("empty paragraph format")
			}
		case "left", "right", "center", "justify":
		default:
			return nil, fmt.Errorf("unsupported paragraph alignment")
		}
		if len(id) > 1024 {
			return nil, fmt.Errorf("paragraph style ID exceeds 1024 bytes")
		}
		if err := opc.Text(id); err != nil {
			return nil, err
		}
	}
	pkg, err := opc.Read(ctx, input)
	if err != nil {
		return nil, err
	}
	doc, err := pkg.XML("word/document.xml")
	if err != nil {
		return nil, err
	}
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
		f, ok := styles[id]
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
	if !changed {
		return bytes.Clone(input), nil
	}
	if err := pkg.SetXMLContext(ctx, "word/document.xml", doc); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := pkg.Write(ctx, &out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
