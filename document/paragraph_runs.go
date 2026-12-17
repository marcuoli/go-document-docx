package document

import (
	"fmt"
	"slices"
)

// ParagraphRun is literal text with an optional color for that run only.
type ParagraphRun struct {
	// Text preserves whitespace, tabs and soft breaks as in Document.Paragraph.
	Text string
	// TextColor is six hexadecimal RGB digits without #. Empty inherits the paragraph style.
	TextColor string
}

// ParagraphRuns appends one body paragraph with the given ordered runs. It
// takes a snapshot of the slice. With no runs it appends an empty paragraph.
// Like Paragraph it consumes pending BookmarkNext requests. Write checks text,
// RGB colors and document limits before writing the DOCX.
func (d *Document) ParagraphRuns(runs ...ParagraphRun) {
	d.appendParagraph(block{style: "Normal", runs: slices.Clone(runs)})
}

// ParagraphLayout controls a body paragraph's left indent and additional
// space after it in twips. Zero distances preserve the default formatting.
type ParagraphLayout struct {
	// LeftIndentTwips indents from the body paragraph's left margin.
	LeftIndentTwips int
	// ExtraAfterTwips adds to the default body paragraph after-spacing.
	ExtraAfterTwips int
	// KeepNext keeps the paragraph's lines together and with the next paragraph.
	KeepNext bool
}

// Validate rejects distances outside the supported nonnegative twip range.
// Renderers may also impose bounds based on the available page width.
func (layout ParagraphLayout) Validate() error {
	if layout.LeftIndentTwips < 0 || layout.LeftIndentTwips > 31680 ||
		layout.ExtraAfterTwips < 0 || layout.ExtraAfterTwips > 31680-defaultParagraphAfterTwips {
		return fmt.Errorf("paragraph layout distances exceed the supported twip range")
	}
	return nil
}

// ParagraphRunsWithLayout appends literal runs with paragraph-wide formatting.
// Like ParagraphRuns, it snapshots the runs and attaches pending bookmarks.
// Write validates layout, text and colors before returning any DOCX bytes.
func (d *Document) ParagraphRunsWithLayout(layout ParagraphLayout, runs ...ParagraphRun) {
	style := "Normal"
	if layout.KeepNext {
		style = "Lead"
	}
	d.appendParagraph(block{style: style, runs: slices.Clone(runs), paragraphLayout: layout})
}
