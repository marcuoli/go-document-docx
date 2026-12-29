package template

import (
	"context"
	"fmt"
	"io"

	"github.com/marcuoli/go-document-docx/formatting"
	"github.com/marcuoli/go-document-docx/internal/paragraph"
)

// FormattedPart describes a DOCX and optional direct paragraph edits.
// Data and Styles (including spacing pointers) are borrowed read-only during
// ComposeParts. Nil Styles skips formatting. Otherwise FormatParagraphs rules
// apply before composition renames styles, including the 1..256 selector limit.
type FormattedPart struct {
	Data   []byte
	Styles map[string]formatting.ParagraphFormat
}

// ImportPart selects a document and the layout at its preceding page boundary.
type ImportPart struct {
	Part    FormattedPart
	Options ComposeOptions
}

// ComposeParts appends 1..32 imports in order with ComposeWithOptions restrictions.
// It keeps the main tree private to the call and processes one import at a time.
// Input buffers may be shared between calls if callers do not modify them.
// The result is an owned DOCX. Any error or cancellation returns no bytes.
// No files are installed. Use a separate publication step for atomic replacement.
func ComposeParts(ctx context.Context, main FormattedPart, imports ...ImportPart) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(imports) < 1 || len(imports) > 32 {
		return nil, fmt.Errorf("composition requires 1..32 imports")
	}
	dest, err := openPart(ctx, main)
	if err != nil {
		return nil, fmt.Errorf("main document: %w", err)
	}
	for i, step := range imports {
		if err := importPart(ctx, dest, step); err != nil {
			return nil, fmt.Errorf("import %d: %w", i+1, err)
		}
		if i+1 < len(imports) {
			// A later trim cannot make an over-budget intermediate document valid.
			if err := dest.Package.Write(ctx, io.Discard); err != nil {
				return nil, fmt.Errorf("boundary %d: %w", i+1, err)
			}
		}
	}
	return writeComposition(ctx, dest.Package)
}

func openPart(ctx context.Context, input FormattedPart) (*paragraph.Part, error) {
	part, err := paragraph.Open(ctx, input.Data, input.Styles)
	if err != nil {
		return nil, err
	}
	if part.Changed {
		// Keep the exact compressed limit of standalone formatting without
		// retaining a ZIP or inflating and parsing the edited tree again.
		if err := part.Package.Write(ctx, io.Discard); err != nil {
			return nil, err
		}
	}
	return part, nil
}

func importPart(ctx context.Context, dest *paragraph.Part, step ImportPart) error {
	source, err := openPart(ctx, step.Part)
	if err != nil {
		return err
	}
	return appendPart(ctx, dest.Package, source.Package, dest.Document, source.Document, step.Options)
}
