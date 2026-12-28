package formatting

import (
	"bytes"
	"context"
	"github.com/marcuoli/go-document-docx/internal/opc"
	"reflect"
	"testing"
)

func TestBatchFormatting(t *testing.T) {
	ctx := t.Context()
	input := packageBytes(t, textPackage(t, `<w:p><w:pPr><w:pStyle w:val="Title"/><w:keepNext/></w:pPr></w:p><w:p/><w:p><w:pPr><w:pStyle w:val="Other"/></w:pPr></w:p>`))
	original := bytes.Clone(input)
	before, zero := 720, 0
	styles := map[string]ParagraphFormat{"Title": {SpaceBefore: &before, Alignment: "center"}, "": {SpaceBefore: &zero, Alignment: "justify"}}
	got, err := FormatParagraphs(ctx, input, styles)
	if err != nil {
		t.Fatal(err)
	}
	want := input
	for _, id := range []string{"Title", ""} {
		f := styles[id]
		want, err = SetParagraphSpaceBefore(ctx, want, *f.SpaceBefore, id)
		if err != nil {
			t.Fatal(err)
		}
		want, err = AlignParagraphs(ctx, want, f.Alignment, id)
		if err != nil {
			t.Fatal(err)
		}
	}
	a, err := opc.Read(ctx, got)
	if err != nil {
		t.Fatal(err)
	}
	b, err := opc.Read(ctx, want)
	if err != nil || !reflect.DeepEqual(a.Parts, b.Parts) || !bytes.Equal(input, original) {
		t.Fatal("batch differs from sequential edits", err)
	}
	again, err := FormatParagraphs(ctx, got, styles)
	if err != nil || !bytes.Equal(got, again) || &again[0] == &got[0] {
		t.Fatal("no-op copy", err)
	}
	for _, bad := range []ParagraphFormat{{}, {Alignment: "both"}, {SpaceBefore: new(-1)}} {
		if data, err := FormatParagraphs(ctx, input, map[string]ParagraphFormat{"Title": styles["Title"], "absent": bad}); err == nil || data != nil {
			t.Fatal("accepted invalid style")
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if data, err := FormatParagraphs(cancelled, input, styles); err == nil || data != nil {
		t.Fatal("cancelled edit")
	}
	conflict := packageBytes(t, textPackage(t, `<w:p/><w:p><w:pPr><w:pStyle w:val="Title"/><w:spacing w:beforeLines="1"/></w:pPr></w:p>`))
	if data, err := FormatParagraphs(ctx, conflict, styles); err == nil || data != nil {
		t.Fatal("partial edit")
	}
}
