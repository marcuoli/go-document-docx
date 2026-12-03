package document_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/marcuoli/go-document-docx/document"
)

func TestCodeBodyStylePreservesHeaderAndPagination(t *testing.T) {
	code := "  SQL <literal>\n\tline two"
	baseline := fixture(t)
	baseline.CodeTable("Source", code)
	baseXML := parts(t, paragraphRunsDOCX(t, baseline))["word/document.xml"]
	styled := fixture(t)
	styled.CodeTableWithBodyStyle("Source", code, document.CodeBodyStyle{Size: 14, LetterSpacingTwips: -9})
	out := parts(t, paragraphRunsDOCX(t, styled))["word/document.xml"]
	before, after := strings.Split(baseXML, "<w:tr>"), strings.Split(out, "<w:tr>")
	if len(before) != 3 || len(after) != 3 || after[1] != before[1] {
		t.Fatal("changing the code body changed its filename header")
	}
	for _, fragment := range []string{
		`<w:pStyle w:val="CodeText"/>`,
		`<w:shd w:val="clear" w:fill="000000"/>`,
		`<w:cantSplit w:val="0"/>`,
		`<w:spacing w:val="-9"/><w:sz w:val="14"/><w:szCs w:val="14"/>`,
	} {
		if !strings.Contains(after[2], fragment) {
			t.Errorf("styled code lost %s", fragment)
		}
	}
	body, _, _ := strings.Cut(after[2], "</w:tr>")
	if codeRunText(t, body) != code {
		t.Fatal("body typography altered the original code")
	}
}

func TestUniformTableHeadersKeepBodyOverridesLocal(t *testing.T) {
	d := fixture(t)
	for _, size := range []int{12, 18} {
		d.AddTable(document.Table{
			Widths: []int{5000}, FontSize: size, Headers: []string{"Data"},
			Rows: [][]document.Cell{{{Text: "Data body"}}},
		})
	}
	d.CodeTableWithBodyStyle("Source", "Example", document.CodeBodyStyle{Size: 14, LetterSpacingTwips: -9})
	d.UseUniformTableHeaders()
	p := parts(t, paragraphRunsDOCX(t, d))
	xml := p["word/document.xml"]
	rows := strings.Split(xml, "<w:tr>")[1:]
	if len(rows) != 6 || strings.Contains(xml, `<w:pStyle w:val="CodeHeader"/>`) {
		t.Fatal("expected three tables using the normal header style")
	}
	for i := 0; i < len(rows); i += 2 {
		header := rows[i]
		if !strings.Contains(header, `<w:pStyle w:val="TableHeader"/>`) || !strings.Contains(header, `<w:tblHeader/>`) ||
			!strings.Contains(header, `<w:shd w:val="clear" w:fill="000000"/>`) ||
			strings.Contains(header, `<w:sz `) || strings.Contains(header, `<w:spacing w:val="-9"/>`) {
			t.Fatalf("table %d did not inherit the standard header", i/2)
		}
	}
	for i, want := range []string{`w:val="12"`, `w:val="18"`, `w:val="14"`} {
		if !strings.Contains(rows[2*i+1], `<w:sz `+want+`/>`) {
			t.Fatalf("table %d lost its per-body size %s", i, want)
		}
	}
	if !strings.Contains(rows[5], `<w:cantSplit w:val="0"/>`) || !strings.Contains(rows[5], "CodeText") ||
		!strings.Contains(p["word/styles.xml"], `w:ascii="Consolas" w:hAnsi="Consolas"`) {
		t.Fatal("shared header changed code font or page splitting")
	}
}

func TestInvalidCodeBodyStyleStopsBeforeWriting(t *testing.T) {
	for _, style := range []document.CodeBodyStyle{{Size: 11}, {Size: 145}, {LetterSpacingTwips: -31681}, {LetterSpacingTwips: 31681}} {
		d := fixture(t)
		d.CodeTableWithBodyStyle("Source", "Example", style)
		var output bytes.Buffer
		if err := d.Write(t.Context(), &output); err == nil || output.Len() != 0 {
			t.Fatalf("invalid code body style %+v did not stop before output", style)
		}
	}
}
