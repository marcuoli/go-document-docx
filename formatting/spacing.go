package formatting

import (
	"context"
	"fmt"
)

// SetParagraphSpaceBefore sets direct space before selected main-document
// paragraphs, including matching paragraphs in tables or text boxes. Twips are
// 1/1440 inch; 0..31680 is accepted. Select 1..256 exact style IDs; an empty ID
// selects paragraphs without an explicit style, as with AlignParagraphs.
//
// Automatic-before spacing is explicitly disabled. Line-based beforeLines in a
// selected paragraph or anywhere in package style/numbering definitions is
// rejected conservatively, without resolving conditional/inherited styles.
// Other spacing attributes, text, fields, fonts, pagination and nonselected
// paragraphs/parts are preserved. Readers control adjacent spacing and page-top
// suppression: this sets a paragraph property, not a fixed number of blank lines.
//
// Input is owned by the caller and never mutated. No match or an already applied
// override returns an exact independent copy. The existing OPC size limits apply;
// errors or cancellation return nil without a partially formatted document.
func SetParagraphSpaceBefore(ctx context.Context, input []byte, twips int, styleIDs ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if twips < 0 || twips > 31680 {
		return nil, fmt.Errorf("paragraph space before must be 0..31680 twips")
	}
	if len(styleIDs) == 0 || len(styleIDs) > 256 {
		return nil, fmt.Errorf("paragraph spacing requires 1-256 style IDs")
	}
	styles := make(map[string]ParagraphFormat, len(styleIDs))
	for _, id := range styleIDs {
		styles[id] = ParagraphFormat{SpaceBefore: &twips}
	}
	return FormatParagraphs(ctx, input, styles)
}
