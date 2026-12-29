package template

import (
	"bytes"
	"context"
	"errors"
	"image/color"
	"strings"
	"testing"

	"github.com/marcuoli/go-document-docx/formatting"
	"github.com/marcuoli/go-document-docx/internal/opc"
)

func sequentialParts(ctx context.Context, main FormattedPart, imports ...ImportPart) ([]byte, error) {
	format := func(p FormattedPart) ([]byte, error) {
		if p.Styles == nil {
			return p.Data, nil
		}
		return formatting.FormatParagraphs(ctx, p.Data, p.Styles)
	}
	output, err := format(main)
	if err != nil {
		return nil, err
	}
	for _, part := range imports {
		input, err := format(part.Part)
		if err != nil {
			return nil, err
		}
		output, err = ComposeWithOptions(ctx, output, input, part.Options)
		if err != nil {
			return nil, err
		}
	}
	return output, nil
}

func TestComposePartsParity(t *testing.T) {
	ctx := t.Context()
	first := examplePage(t, "Opening", color.RGBA{R: 255, A: 255})
	last := examplePage(t, "Last", color.RGBA{B: 255, A: 255})
	pkg := textPackage(t, "")
	pkg.Parts["word/document.xml"] = []byte(`<w:document xmlns:w="` + opc.Word + `"><w:body xmlns:a="` + opc.Word + `"><a:p><a:r><a:t>Middle</a:t></a:r></a:p><a:p/><w:sectPr/></w:body></w:document>`)
	middle := packageBytes(t, pkg)
	before := 480
	styles := map[string]formatting.ParagraphFormat{"": {Alignment: "justify", SpaceBefore: &before}, "Normal": {Alignment: "justify"}}
	main := FormattedPart{first, styles}
	steps := []ImportPart{{FormattedPart{middle, styles}, ComposeOptions{TrimTrailingSpacing: true}}, {FormattedPart{last, map[string]formatting.ParagraphFormat{"Absent": {Alignment: "left"}}}, ComposeOptions{TrimTrailingSpacing: true, OmitClosingRunningBands: true}}}
	originals := [][]byte{bytes.Clone(first), bytes.Clone(middle), bytes.Clone(last)}
	want, err := sequentialParts(ctx, main, steps...)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ComposeParts(ctx, main, steps...)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("output differs from sequential composition")
	}
	if !bytes.Equal(originals[0], first) || !bytes.Equal(originals[1], middle) || !bytes.Equal(originals[2], last) || before != 480 {
		t.Fatal("input mutation")
	}
	out, err := opc.Read(ctx, got)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := out.XML("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range opc.Elements(doc.Root(), opc.Word, "p") {
		if paragraphText(p) == "Middle" {
			pr := opc.Child(p, opc.Word, "pPr")
			if pr == nil {
				t.Fatal("missing properties")
			}
			spacing, alignment := opc.Child(pr, opc.Word, "spacing"), opc.Child(pr, opc.Word, "jc")
			if spacing == nil || alignment == nil || opc.Attr(spacing, opc.Word, "before") != "480" || opc.Attr(alignment, opc.Word, "val") != "both" {
				t.Fatal("lost formatting")
			}
			return
		}
	}
	t.Fatal("missing middle paragraph")
}

func TestComposePartsRejectsInvalidInput(t *testing.T) {
	main := FormattedPart{Data: packageBytes(t, blankPackage(t, "Main"))}
	good := ImportPart{Part: main}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if out, err := ComposeParts(ctx, main, good); out != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation", err)
	}
	invalid := func(xml string) ImportPart {
		return ImportPart{Part: FormattedPart{Data: packageBytes(t, textPackage(t, xml))}}
	}
	for name, steps := range map[string][]ImportPart{
		"empty":               nil,
		"too many":            make([]ImportPart, 33),
		"bad ZIP":             {good, {}},
		"empty styles":        {good, {Part: FormattedPart{main.Data, map[string]formatting.ParagraphFormat{}}}},
		"unsupported content": {good, invalid("<w:p><w:ins/></w:p>")},
		"unbound prefix":      {good, invalid("<bad:p/>")},
	} {
		if out, err := ComposeParts(t.Context(), main, steps...); err == nil || out != nil {
			t.Fatal(name, "partial composition", err)
		}
	}
}

func TestComposePartsRelocatedSpacing(t *testing.T) {
	pkg := textPackage(t, "<w:p/>")
	rel := opc.RelName("word/document.xml")
	old := pkg.Parts[rel]
	pkg.Parts[rel] = bytes.ReplaceAll(old, []byte("styles.xml"), []byte("custom/styles2.xml"))
	if bytes.Equal(old, pkg.Parts[rel]) {
		t.Fatal("missing fixture relationship")
	}
	delete(pkg.Parts, "word/styles.xml")
	pkg.Parts["word/custom/styles2.xml"] = []byte(`<w:styles xmlns:w="` + opc.Word + `"><w:spacing w:beforeLines="1"/></w:styles>`)
	before := 100
	bad := FormattedPart{packageBytes(t, pkg), map[string]formatting.ParagraphFormat{"": {SpaceBefore: &before}}}
	out, err := ComposeParts(t.Context(), FormattedPart{Data: packageBytes(t, blankPackage(t, "First"))}, ImportPart{Part: bad})
	if out != nil || err == nil || !strings.Contains(err.Error(), "custom/styles2.xml") {
		t.Fatal("relocated definition not checked", err)
	}
}

func BenchmarkComposeParts(b *testing.B) {
	makePart := func(count int) FormattedPart {
		p := textPackage(b, strings.Repeat("<w:p><w:r><w:t>Paragraph text</w:t></w:r></w:p>", count))
		return FormattedPart{packageBytes(b, p), map[string]formatting.ParagraphFormat{"": {Alignment: "justify"}}}
	}
	main := makePart(1)
	steps := []ImportPart{{Part: makePart(1000), Options: ComposeOptions{TrimTrailingSpacing: true}}, {Part: makePart(1), Options: ComposeOptions{OmitClosingRunningBands: true, TrimTrailingSpacing: true}}}
	for _, tc := range []struct {
		name string
		run  func(context.Context, FormattedPart, ...ImportPart) ([]byte, error)
	}{{"sequential", sequentialParts}, {"pipeline", ComposeParts}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := tc.run(b.Context(), main, steps...); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
