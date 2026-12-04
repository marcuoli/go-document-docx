package document

// CodeBodyStyle controls the body of a literal code table. The zero value
// inherits the document's code font size and normal character spacing.
type CodeBodyStyle struct {
	// Size sets the body run size in half-points. Zero inherits Options.TableSize.
	// Accepted explicit values are 12 through 144.
	Size int
	// LetterSpacingTwips adds character spacing in signed twips. Zero uses
	// inherited spacing. Accepted values are -31680 through 31680.
	LetterSpacingTwips int
}

// CodeTable appends a full-width literal code block with a repeated bold header
// and one body cell. By default the header uses black text on white, and
// both rows use Consolas at Options.TableSize half-points. The body uses white
// text on black with left alignment and natural wrapping. UseUniformTableHeaders
// selects the document's ordinary header typography and colors.
// UseLightCodeTableHeaders retains the light code header colors in that mode.
// Fonts are referenced, not
// embedded; glyph coverage and pagination depend on the reader.
// The body row may split across pages;
// no fixed height, truncation or execution is applied.
//
// Header and code are caller-owned literal strings; empty strings are allowed.
// Spaces, tabs, blank lines and Unicode are retained; CRLF and CR become visual
// line breaks like LF. Write validates UTF-8/XML characters and the document's
// existing aggregate limits (64 MiB text, 128 MiB expanded document XML) before
// sending bytes to its writer. Construction and serialization are in memory;
// callers own source retrieval, completeness, budgets and publication. Like
// other Document methods, CodeTable requires serial use.
func (d *Document) CodeTable(header, code string) {
	d.CodeTableWithBodyStyle(header, code, CodeBodyStyle{})
}

// CodeTableWithBodyStyle appends the same literal code table as CodeTable,
// with optional size and character spacing for the body runs. The header and
// split-row behavior follow the ordinary code-table policy. Write validates the
// style before sending bytes. The builder requires serial use.
func (d *Document) CodeTableWithBodyStyle(header, code string, style CodeBodyStyle) {
	d.blocks = append(d.blocks, block{
		table: &Table{
			Headers: []string{header},
			Widths:  []int{d.options.PageWidth - 2*d.options.Margin},
			Rows:    [][]Cell{{{Text: code}}},
		},
		codeTable: true, codeBodyStyle: style,
	})
}

func (d *Document) hasCodeTables() bool {
	for _, b := range d.blocks {
		if b.codeTable {
			return true
		}
	}
	return false
}
