// Package formatting applies targeted changes to retained document packages.
package formatting

import (
	"context"
	"fmt"
)

// AlignParagraphs applies direct alignment to paragraphs with selected style IDs
// in the main document, including matching paragraphs in tables or text boxes.
// Alignment is left, center, right or justify. At least one exact style ID is
// required; an empty ID selects paragraphs without an explicit paragraph style.
// Other styles, headers, footers, fields and text remain unchanged. Input is
// copied, unchanged package parts retain their bytes, and a no-op returns an
// exact copy. Errors or cancellation return no partially formatted document.
func AlignParagraphs(ctx context.Context, input []byte, alignment string, styleIDs ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	switch alignment {
	case "left", "center", "right", "justify":

	default:
		return nil, fmt.Errorf("unsupported paragraph alignment")
	}
	if len(styleIDs) == 0 || len(styleIDs) > 256 {
		return nil, fmt.Errorf("paragraph alignment requires 1-256 style IDs")
	}
	styles := make(map[string]ParagraphFormat, len(styleIDs))
	for _, id := range styleIDs {
		styles[id] = ParagraphFormat{Alignment: alignment}
	}
	return FormatParagraphs(ctx, input, styles)
}
