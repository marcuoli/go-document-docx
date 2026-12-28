package editing_test

import (
	"bytes"
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/marcuoli/go-document-docx/editing"
	"github.com/marcuoli/go-document-docx/internal/opc"
	"github.com/marcuoli/go-document-docx/report"
	"github.com/marcuoli/go-document-docx/tabledata"
	"github.com/mmonterroca/docxgo/v2/domain"
)

func TestRetainedStyleCannotBeRedefined(t *testing.T) {
	d, err := editing.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = d.ParagraphStyle("CustomOnly", "Retained", "Normal", "Arial", 20); err != nil {
		t.Fatal(err)
	}
	if _, err = d.Paragraph("Initial", editing.ParagraphOptions{Style: "CustomOnly"}); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err = d.Write(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	next, err := editing.Open(t.Context(), b.Bytes(), report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = next.ParagraphStyle("CustomOnly", "Replaced", "Normal", "Arial", 18); err == nil {
		t.Fatal("retained style overwritten")
	}
}
func TestNativeParagraphIndexKeepsInterleavedBookmarks(t *testing.T) {
	d, err := editing.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Native().AddParagraph(); err != nil {
		t.Fatal(err)
	}
	p, err := d.Normal("Target")
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Bookmark("Target"); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := d.Write(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	pkg, err := opc.Read(t.Context(), b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	doc, err := pkg.XML("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	marks := opc.Elements(doc.Root(), opc.Word, "bookmarkStart")
	if len(marks) != 1 {
		t.Fatal(len(marks))
	}
	text := opc.Elements(marks[0].Parent(), opc.Word, "t")
	if len(text) != 1 || text[0].Text() != "Target" {
		t.Fatal("wrong paragraph")
	}
}
func TestExplicitOverridesGutterAndCellGeometry(t *testing.T) {
	base, baseErr := editing.New(report.Defaults())
	if baseErr != nil {
		t.Fatal(baseErr)
	}
	if _, err := base.Paragraph("Existing prose", editing.ParagraphOptions{}); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := base.Write(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	pkg, pkgErr := opc.Read(context.Background(), b.Bytes())
	if pkgErr != nil {
		t.Fatal(pkgErr)
	}
	styles, stylesErr := pkg.XML("word/styles.xml")
	if stylesErr != nil {
		t.Fatal(stylesErr)
	}
	for _, style := range opc.Elements(styles.Root(), opc.Word, "style") {
		if opc.Attr(style, opc.Word, "styleId") == "Normal" {
			pr := opc.Properties(style, "pPr")
			opc.Ordered(pr, "jc", opc.ParagraphOrder).CreateAttr("w:val", "both")
			r := opc.Ordered(style, "rPr", opc.StyleOrder)
			opc.Ensure(r, "color").CreateAttr("w:val", "CC0000")
			opc.Ensure(r, "b").CreateAttr("w:val", "1")
		}
	}
	if err := pkg.SetXML("word/styles.xml", styles); err != nil {
		t.Fatal(err)
	}
	xml, xmlErr := pkg.XML("word/document.xml")
	if xmlErr != nil {
		t.Fatal(xmlErr)
	}
	for _, m := range opc.Elements(xml.Root(), opc.Word, "pgMar") {
		m.CreateAttr("w:gutter", "900")
	}
	if err := pkg.SetXML("word/document.xml", xml); err != nil {
		t.Fatal(err)
	}
	b.Reset()
	if err := pkg.Write(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	editor, err := editing.Open(context.Background(), b.Bytes(), report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	left := domain.AlignmentLeft
	zero := 0
	_, err = editor.Paragraph("Explicit overrides", editing.ParagraphOptions{Alignment: &left, Before: &zero, Text: editing.TextStyle{Color: "000000", Bold: new(false)}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = editor.Table(tabledata.Data{Headers: []string{"Key", "Value"}, Rows: [][]string{{"Exact", "9007199254740993"}}}, editing.TableOptions{Columns: []editing.Column{{Alignment: &left, SingleLine: true}, {}}})
	if err != nil {
		t.Fatal(err)
	}
	b.Reset()
	if err := editor.Write(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	output, outputErr := opc.Read(context.Background(), b.Bytes())
	if outputErr != nil {
		t.Fatal(outputErr)
	}
	document, err := output.XML("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	p := opc.Elements(document.Root(), opc.Word, "p")[1]
	pr := opc.Child(p, opc.Word, "pPr")
	if opc.Attr(opc.Child(pr, opc.Word, "jc"), opc.Word, "val") != "left" {
		t.Fatal("explicit left ignored")
	}
	rpr := opc.Elements(p, opc.Word, "rPr")[0]
	if opc.Attr(opc.Child(rpr, opc.Word, "color"), opc.Word, "val") != "000000" || opc.Attr(opc.Child(rpr, opc.Word, "b"), opc.Word, "val") != "0" {
		t.Fatal("explicit black/false ignored")
	}
	for _, m := range opc.Elements(document.Root(), opc.Word, "pgMar") {
		if opc.Attr(m, opc.Word, "gutter") != "900" {
			t.Fatal("gutter lost")
		}
	}
	for _, cp := range opc.Elements(document.Root(), opc.Word, "tcPr") {
		if flag := opc.Child(cp, opc.Word, "noWrap"); flag != nil {
			if opc.Attr(flag, opc.Word, "val") != "1" || opc.Attr(opc.Child(cp, opc.Word, "tcFitText"), opc.Word, "val") != "0" {
				t.Fatal("single-line flag mismatch")
			}
		}
	}
	table := opc.Elements(document.Root(), opc.Word, "tbl")[0]
	grid := opc.Child(table, opc.Word, "tblGrid")
	total := 0
	for _, col := range grid.ChildElements() {
		n, err := strconv.Atoi(opc.Attr(col, opc.Word, "w"))
		if err != nil {
			t.Fatal(err)
		}
		total += n
	}
	if total != report.Defaults().PageWidth-2*report.Defaults().Margin-900 {
		t.Fatal("gutter absent from budget", total)
	}
	for _, row := range opc.Elements(table, opc.Word, "tr") {
		sum := 0
		for _, cell := range row.ChildElements() {
			if cell.Tag != "tc" {
				continue
			}
			width := opc.Child(opc.Child(cell, opc.Word, "tcPr"), opc.Word, "tcW")
			n, _ := strconv.Atoi(opc.Attr(width, opc.Word, "w"))
			sum += n
		}
		if sum != total {
			t.Fatal("row/grid geometry mismatch")
		}
	}
}
func TestHiddenInvalidFullCellTextRejected(t *testing.T) {
	for _, value := range []string{"AAAAA\x01BBBBB", string([]byte{'A', 'A', 0xff, 'B', 'B'})} {
		d, dErr := editing.New(report.Defaults())
		if dErr != nil {
			t.Fatal(dErr)
		}
		if _, err := d.Table(tabledata.Data{Headers: []string{"Value"}, Rows: [][]string{{value}}}, editing.TableOptions{Columns: []editing.Column{{Ellipsis: 4}}}); err == nil {
			t.Fatal("invalid full tooltip accepted")
		}
	}
}
func TestNewStyleAndCRLFBreaks(t *testing.T) {
	d, dErr := editing.New(report.Defaults())
	if dErr != nil {
		t.Fatal(dErr)
	}
	if _, err := d.ParagraphStyle("Small", "Small body", "Normal", "Arial", 16); err != nil {
		t.Fatal(err)
	}
	_, err := d.Paragraph("First\r\nSecond", editing.ParagraphOptions{Style: "Small"})
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := d.Write(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	p, pErr := opc.Read(context.Background(), b.Bytes())
	if pErr != nil {
		t.Fatal(pErr)
	}
	xml, xmlErr := p.XML("word/document.xml")
	if xmlErr != nil {
		t.Fatal(xmlErr)
	}
	if len(opc.Elements(xml.Root(), opc.Word, "br")) != 1 {
		t.Fatal("CRLF expanded twice")
	}
	if !strings.Contains(string(p.Parts["word/styles.xml"]), "Small") {
		t.Fatal("custom style not saved")
	}
}

func TestDerivedStylePreservesExplicitBackendDefaults(t *testing.T) {
	d, dErr := editing.New(report.Defaults())
	if dErr != nil {
		t.Fatal(dErr)
	}
	if _, err := d.ParagraphStyle("StandardSize", "Standard size", "Normal", "Calibri", 24); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Paragraph("Styled text", editing.ParagraphOptions{Style: "StandardSize"}); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := d.Write(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	p, pErr := opc.Read(context.Background(), b.Bytes())
	if pErr != nil {
		t.Fatal(pErr)
	}
	styles, err := p.XML("word/styles.xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, style := range opc.Elements(styles.Root(), opc.Word, "style") {
		if opc.Attr(style, opc.Word, "styleId") == "StandardSize" {
			pr := opc.Child(style, opc.Word, "rPr")
			if opc.Attr(opc.Child(pr, opc.Word, "rFonts"), opc.Word, "ascii") != "Calibri" || opc.Attr(opc.Child(pr, opc.Word, "sz"), opc.Word, "val") != "24" {
				t.Fatal("explicit style defaults lost")
			}
			return
		}
	}
	t.Fatal("style absent")
}

func TestExplicitCellAlignmentAppliesToEveryParagraph(t *testing.T) {
	d, dErr := editing.New(report.Defaults())
	if dErr != nil {
		t.Fatal(dErr)
	}
	table, err := d.Table(tabledata.Data{Headers: []string{"Value"}, Rows: [][]string{{"First"}}}, editing.TableOptions{})
	if err != nil {
		t.Fatal(err)
	}
	row, _ := table.Native().Row(1)
	cell, _ := row.Cell(0)
	second, err := cell.AddParagraph()
	if err != nil {
		t.Fatal(err)
	}
	run, err := second.AddRun()
	if err != nil {
		t.Fatal(err)
	}
	if err := run.SetText("Second"); err != nil {
		t.Fatal(err)
	}
	for _, p := range cell.Paragraphs() {
		if err := p.SetAlignment(domain.AlignmentCenter); err != nil {
			t.Fatal(err)
		}
	}
	left := domain.AlignmentLeft
	if err := table.Align(1, 0, &left, nil); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := d.Write(context.Background(), &b); err != nil {
		t.Fatal(err)
	}
	output, outputErr := opc.Read(context.Background(), b.Bytes())
	if outputErr != nil {
		t.Fatal(outputErr)
	}
	xml, xmlErr := output.XML("word/document.xml")
	if xmlErr != nil {
		t.Fatal(xmlErr)
	}
	cells := opc.Elements(xml.Root(), opc.Word, "tc")
	paragraphs := opc.Elements(cells[1], opc.Word, "p")
	if len(paragraphs) != 2 {
		t.Fatal("paragraph count changed")
	}
	for _, p := range paragraphs {
		pr := opc.Child(p, opc.Word, "pPr")
		if pr == nil || opc.Child(pr, opc.Word, "jc") == nil || opc.Attr(opc.Child(pr, opc.Word, "jc"), opc.Word, "val") != "left" {
			t.Fatal("explicit left absent")
		}
	}
}

func TestIndependentListKeepsNumberingCleanupIdentifierLast(t *testing.T) {
	base, err := editing.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := base.List("Existing", true, 0); err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := base.Write(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	pkg, err := opc.Read(t.Context(), b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	number, err := pkg.XML("word/numbering.xml")
	if err != nil {
		t.Fatal(err)
	}
	number.Root().CreateElement("w:numIdMacAtCleanup").CreateAttr("w:val", "2")
	if err := pkg.SetXML("word/numbering.xml", number); err != nil {
		t.Fatal(err)
	}
	b.Reset()
	if err := pkg.Write(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	d, err := editing.Open(t.Context(), b.Bytes(), report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.NewList(true).Item("Restart", 0); err != nil {
		t.Fatal(err)
	}
	b.Reset()
	if err := d.Write(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	output, err := opc.Read(t.Context(), b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	result, err := output.XML("word/numbering.xml")
	if err != nil {
		t.Fatal(err)
	}
	children := result.Root().ChildElements()
	if len(children) == 0 || children[len(children)-1].Tag != "numIdMacAtCleanup" {
		t.Fatal("numbering cleanup identifier is no longer terminal")
	}
}
