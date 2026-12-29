package formatting

import (
	"bytes"
	"context"

	"github.com/marcuoli/go-document-docx/internal/paragraph"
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
	if styles == nil {
		styles = map[string]ParagraphFormat{}
	}
	part, err := paragraph.Open(ctx, input, styles)
	if err != nil {
		return nil, err
	}
	if !part.Changed {
		return bytes.Clone(input), nil
	}
	var out bytes.Buffer
	if err := part.Package.Write(ctx, &out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
