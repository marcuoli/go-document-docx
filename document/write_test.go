package document_test

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"strings"
	"testing"

	"github.com/marcuoli/go-document-docx/document"
)

func TestCellTextColorsPreserveLiteralTextAndOwnedInputs(t *testing.T) {
	d := fixture(t)
	table := document.Table{Headers: []string{"Item", "Result"}, Widths: []int{4000, 5746}, Rows: [][]document.Cell{
		{{Text: "literal <value> & exact 9007199254740993"}, {Text: "✓", TextColor: "2E7D32"}},
		{{Text: "unavailable"}, {Text: "N/A", Tone: document.Unavailable, TextColor: "b3261e"}},
	}}
	d.AddTable(table)
	table.Rows[0][1].TextColor = "0000FF"
	var out bytes.Buffer
	if err := d.Write(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	main := parts(t, out.Bytes())["word/document.xml"]
	for _, expected := range []string{`<w:rPr><w:color w:val="2E7D32"/></w:rPr>`, `<w:color w:val="b3261e"/>`, "✓", "9007199254740993", "&lt;value&gt; &amp;", `w:fill="EDEBE8"`} {
		if !strings.Contains(main, expected) {
			t.Fatalf("missing %q", expected)
		}
	}
	if strings.Contains(main, "0000FF") {
		t.Fatal("caller mutation changed the owned cell color")
	}
	// Header colors are intentional preset styling. Uncolored body cells must
	// still inherit their text color instead of borrowing a neighboring result.
	var parsed struct {
		Cells []struct {
			Text string `xml:"p>r>t"`
			XML  string `xml:",innerxml"`
		} `xml:"body>tbl>tr>tc"`
	}
	if err := xml.Unmarshal([]byte(main), &parsed); err != nil {
		t.Fatal(err)
	}
	neutral := 0
	for _, cell := range parsed.Cells {
		if cell.Text == "literal <value> & exact 9007199254740993" || cell.Text == "unavailable" {
			neutral++
			if strings.Contains(cell.XML, "<w:color") {
				t.Fatal("result color leaked into an inherited body cell", cell.Text)
			}
		}
	}
	if neutral != 2 {
		t.Fatal("neutral body cells disappeared", neutral)
	}
}

func TestInvalidCellTextColorWritesNothing(t *testing.T) {
	for _, color := range []string{"#FF0000", "FFF", "GG0000", " FF0000", "FF0000 ", "FF000000", `FF0000"/><w:r>`} {
		t.Run(color, func(t *testing.T) {
			d := fixture(t)
			d.AddTable(document.Table{Headers: []string{"Result"}, Widths: []int{9746}, Rows: [][]document.Cell{{{Text: "value", TextColor: color}}}})
			var out bytes.Buffer
			if err := d.Write(context.Background(), &out); err == nil || out.Len() != 0 {
				t.Fatalf("invalid color was published: %v (%d bytes)", err, out.Len())
			}
		})
	}
}

func TestCellBoldColorUsesOrderedPropertiesAndLiteralText(t *testing.T) {
	d := fixture(t)
	table := document.Table{Headers: []string{"Item", "Value"}, Widths: []int{4000, 5746}, Rows: [][]document.Cell{{{Text: "review"}, {Text: "<Manual Entry>", TextColor: "B3261E", Bold: true}}, {{Text: "emphasis"}, {Text: "literal", Bold: true}}}}
	d.AddTable(table)
	table.Rows[0][1].Bold = false
	var out bytes.Buffer
	if err := d.Write(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	main := parts(t, out.Bytes())["word/document.xml"]
	if !strings.Contains(main, `<w:rPr><w:b/><w:color w:val="B3261E"/></w:rPr>`) || !strings.Contains(main, `&lt;Manual Entry&gt;`) || strings.Count(main, `<w:b/>`) != 2 {
		t.Fatal("bold/color property order, literal text or owned emphasis lost", main)
	}
}

func TestParagraphWithNextUsesBodyStyleAndPaginationHints(t *testing.T) {
	d := fixture(t)
	d.ParagraphWithNext("Brief purpose before the data")
	d.AddTable(document.Table{Headers: []string{"Value"}, Widths: []int{9746}, Rows: [][]document.Cell{{{Text: "literal"}}}})
	var out bytes.Buffer
	if err := d.Write(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	p := parts(t, out.Bytes())
	if !strings.Contains(p["word/document.xml"], `<w:pStyle w:val="Lead"/>`) || !strings.Contains(p["word/styles.xml"], `<w:pPr><w:keepNext/><w:keepLines/></w:pPr>`) {
		t.Fatal("purpose paragraph lacks pagination hints")
	}
}

func TestTableHeaderFontSize(t *testing.T) {
	for _, tc := range []struct {
		name       string
		uniform    bool
		size       int
		headers    []string
		headerRows [][]document.Cell
		runsPerRow []int
	}{
		{
			name: "plain header uses 6 points", size: 12,
			headers: []string{"Label", "Value"}, runsPerRow: []int{2},
		},
		{
			name: "uniform formatted headers use 6 points", uniform: true, size: 12,
			headerRows: [][]document.Cell{
				{{ColSpan: 2, Bold: true, Alignment: "center", ScreenTip: "Header detail", Runs: []document.CellRun{
					{Text: "Group"}, {Text: " label", TextColor: "2E7D32", Italic: true},
				}}},
				{{Text: "Label", Bold: true}, {Text: "Value", Bold: true}},
			},
			runsPerRow: []int{2, 2},
		},
		{
			name: "upper bound uses 72 points", size: 144,
			headers: []string{"Label", "Value"}, runsPerRow: []int{2},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			render := func(size int) map[string]string {
				d := fixture(t)
				d.AddTable(document.Table{
					FontSize: 18, HeaderFontSize: size,
					Headers: tc.headers, HeaderRows: tc.headerRows,
					Widths: []int{2600, 2400}, Rows: [][]document.Cell{{{Text: "Selected body", ColSpan: 2}}},
				})
				d.AddTable(document.Table{Headers: []string{"Other header"}, Widths: []int{5000},
					Rows: [][]document.Cell{{{Text: "Other body"}}}})
				d.CodeTableWithBodyStyle("Code header", "Code body",
					document.CodeBodyStyle{Size: 14, LetterSpacingTwips: -9})
				if tc.uniform {
					d.UseUniformTableHeaders()
				}
				return parts(t, paragraphRunsDOCX(t, d))
			}
			before, after := render(0), render(tc.size)
			oldRows := strings.Split(before["word/document.xml"], "<w:tr>")
			newRows := strings.Split(after["word/document.xml"], "<w:tr>")
			if len(oldRows) != 1+len(tc.runsPerRow)+5 || len(newRows) != len(oldRows) {
				t.Fatal("expected selected, ordinary and code tables")
			}
			if !strings.Contains(oldRows[1+len(tc.runsPerRow)], `<w:sz w:val="18"/>`) {
				t.Fatal("expected the body to use the original table size")
			}
			sizeMarkup := func(size int) string {
				return fmt.Sprintf(`<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, size, size)
			}
			for i, count := range tc.runsPerRow {
				oldRow, newRow := oldRows[i+1], newRows[i+1]
				wantOldCount := count
				if tc.uniform {
					wantOldCount = 0
				}
				if strings.Count(oldRow, sizeMarkup(18)) != wantOldCount ||
					(tc.uniform && strings.Contains(oldRow, "<w:sz ")) {
					t.Fatalf("header row %d changed zero-value precedence", i+1)
				}
				if strings.Count(newRow, sizeMarkup(tc.size)) != count ||
					strings.Count(newRow, "<w:sz ") != count ||
					!strings.Contains(newRow, "<w:tblHeader/>") {
					t.Fatalf("header row %d has the wrong run sizes or no longer repeats", i+1)
				}
				if strings.ReplaceAll(newRow, sizeMarkup(tc.size), "") != strings.ReplaceAll(oldRow, sizeMarkup(18), "") {
					t.Fatalf("header row %d changed formatting beyond its run sizes", i+1)
				}
			}
			if oldRows[0] != newRows[0] ||
				strings.Join(oldRows[1+len(tc.runsPerRow):], "<w:tr>") != strings.Join(newRows[1+len(tc.runsPerRow):], "<w:tr>") ||
				before["word/styles.xml"] != after["word/styles.xml"] {
				t.Fatal("header override changed other rows, code tables or document styles")
			}
		})
	}
}

func TestInvalidTableHeaderFontSizeStopsBeforeWriting(t *testing.T) {
	for _, size := range []int{-1, 11, 145} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			t.Parallel()
			d := fixture(t)
			d.AddTable(document.Table{Headers: []string{"Label"}, Widths: []int{5000}, HeaderFontSize: size})
			var output bytes.Buffer
			err := d.Write(t.Context(), &output)
			if err == nil || !strings.Contains(err.Error(), "table header font size") || output.Len() != 0 {
				t.Fatalf("Write with header size %d emitted %d bytes, error = %v", size, output.Len(), err)
			}
		})
	}
}
