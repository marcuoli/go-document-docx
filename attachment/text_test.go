package attachment

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/go-filesystems/cfb"
	"github.com/marcuoli/go-document-docx/document"
	"github.com/marcuoli/go-document-docx/internal/opc"
	"github.com/marcuoli/go-document-docx/report"
)

func TestEmbedTextPreservesDocumentAndPayload(t *testing.T) {
	doc, err := document.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	doc.Paragraph("Original body.")
	var original bytes.Buffer
	if err := doc.Write(t.Context(), &original); err != nil {
		t.Fatal(err)
	}
	input := bytes.Clone(original.Bytes())
	// Cross the CFB regular-sector threshold and preserve the UTF-8 BOM,
	// non-ASCII bytes and both newline conventions.
	text := slices.Concat([]byte("\xef\xbb\xbf"), bytes.Repeat([]byte("café\r\nsecond line\n"), 300))
	first, err := EmbedText(t.Context(), input, "example.txt", text)
	if err != nil {
		t.Fatal(err)
	}
	both, err := EmbedText(t.Context(), first, "another.TXT", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(input, original.Bytes()) {
		t.Fatal("embedding mutated the source document")
	}
	pkg, err := opc.Read(t.Context(), both)
	if err != nil {
		t.Fatal(err)
	}
	before, err := opc.Read(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}
	for part, originalBytes := range before.Parts {
		switch part {
		case documentPart, opc.RelName(documentPart), "[Content_Types].xml":
			continue
		}
		if !bytes.Equal(originalBytes, pkg.Parts[part]) {
			t.Errorf("unrelated package part changed: %s", part)
		}
	}
	content, err := pkg.XML(documentPart)
	if err != nil {
		t.Fatal(err)
	}
	body := opc.Child(content.Root(), opc.Word, "body")
	children := body.ChildElements()
	if children[len(children)-1].Tag != "sectPr" || len(opc.Elements(body, opc.Word, "object")) != 2 {
		t.Fatal("expected two inline attachments before the final section properties")
	}
	if !bytes.Contains(pkg.Parts[documentPart], []byte("Original body.")) {
		t.Fatal("missing existing document text")
	}

	relationships, err := pkg.Relationships(documentPart)
	if err != nil {
		t.Fatal(err)
	}
	objects := opc.Elements(body, "urn:schemas-microsoft-com:office:office", "OLEObject")
	if len(objects) != 2 || objects[0].SelectAttrValue("ShapeID", "") == objects[1].SelectAttrValue("ShapeID", "") {
		t.Fatal("expected two distinct OLE shape IDs")
	}
	for i, want := range []struct {
		name string
		text []byte
	}{{"example.txt", text}, {"another.TXT", nil}} {
		object := objects[i]
		if object.SelectAttrValue("Type", "") != "Embed" || object.SelectAttrValue("ProgID", "") != "Package" {
			t.Fatal("expected Word's embedded Package object")
		}
		id := opc.Attr(object, opc.Office, "id")
		rel := relationships.Root().FindElement("./Relationship[@Id='" + id + "']")
		if rel == nil || rel.SelectAttrValue("Type", "") != opc.Office+"/oleObject" || rel.SelectAttrValue("TargetMode", "") != "" {
			t.Fatal("expected an internal OLE relationship")
		}
		part, err := opc.Resolve(documentPart, rel.SelectAttrValue("Target", ""))
		if err != nil {
			t.Fatal(err)
		}
		verifyNativeText(t, pkg.Parts[part], want.name, want.text)
	}
}

func verifyNativeText(t *testing.T, data []byte, filename string, text []byte) {
	t.Helper()
	file, err := cfb.Open(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if file.Root().CLSID != packageClass {
		t.Fatal("unexpected OLE package class")
	}
	entry := file.Lookup("\x01Ole10Native")
	if entry == nil {
		t.Fatal("missing native data stream")
	}
	native, err := file.ReadAll(entry, maxTextBytes+4096)
	if err != nil {
		t.Fatal(err)
	}
	order := binary.LittleEndian
	if len(native) < 18 || int(order.Uint32(native)) != len(native)-4 || order.Uint16(native[4:]) != 2 {
		t.Fatal("invalid Package framing")
	}
	name, remainder, found := bytes.Cut(native[6:], []byte{0})
	if !found || string(name) != filename {
		t.Fatal("wrong native attachment basename")
	}
	source, remainder, found := bytes.Cut(remainder, []byte{0})
	if !found || string(source) != filename || len(remainder) < 8 {
		t.Fatal("unexpected embedded source path")
	}
	pathEnd := 8 + int(order.Uint32(remainder[4:]))
	if pathEnd+4 > len(remainder) || string(remainder[8:pathEnd]) != filename+"\x00" {
		t.Fatal("unexpected native extraction name or length")
	}
	extracted := remainder[pathEnd:]
	size := int(order.Uint32(extracted))
	if size != len(text) || len(extracted) < 4+size || !bytes.Equal(extracted[4:4+size], text) {
		t.Fatal("native file bytes changed")
	}
}

func TestEmbedTextRejectsUnsafeInput(t *testing.T) {
	for _, invalid := range []string{"", ".txt", "dir/file.txt", "dir\\file.txt", "C:file.txt", "file.txt.exe", "COM1.note.txt", "NUL.txt", "é.txt", " spaced.txt", strings.Repeat("a", 117) + ".txt"} {
		got, err := EmbedText(t.Context(), nil, invalid, nil)
		if err == nil || got != nil || !strings.Contains(err.Error(), "basename") {
			t.Errorf("filename %q passed validation: %v", invalid, err)
		}
	}
	for _, content := range [][]byte{{0}, {0xff}, make([]byte, maxTextBytes+1)} {
		got, err := EmbedText(t.Context(), nil, "test.txt", content)
		if err == nil || got != nil || !strings.Contains(err.Error(), "attachment") {
			t.Errorf("invalid content of %d bytes passed validation: %v", len(content), err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if got, err := EmbedText(ctx, nil, "test.txt", nil); got != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled result: %v, %v", got, err)
	}
}

func TestEmbedTextReservesEquivalentNamesAndOwnsPrefixes(t *testing.T) {
	doc, err := document.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	var serialized bytes.Buffer
	if err := doc.Write(t.Context(), &serialized); err != nil {
		t.Fatal(err)
	}
	original, err := opc.Read(t.Context(), serialized.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	original.Parts["word/embeddings/Text1.BIN"] = []byte("existing OLE bytes")
	original.Parts["word/media/Text-Attachment2.PNG"] = []byte("existing preview bytes")
	// Rebind r below the root and reserve shape index 3 via an escaped ID.
	body := `<pfx:body xmlns:pfx="` + opc.Word + `" xmlns:r="urn:local" xmlns:other="` + vmlDrawing + `">` +
		`<pfx:p><pfx:r><pfx:pict><other:rect id="_x0000_i6500&#51;"/></pfx:pict></pfx:r></pfx:p>`
	b := bytes.Replace(original.Parts[documentPart], []byte("<w:body>"), []byte(body), 1)
	original.Parts[documentPart] = bytes.Replace(b, []byte("</w:body>"), []byte("</pfx:body>"), 1)
	serialized.Reset()
	if err := original.Write(t.Context(), &serialized); err != nil {
		t.Fatal(err)
	}
	output, err := EmbedText(t.Context(), serialized.Bytes(), "test.txt", []byte("text"))
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := opc.Read(t.Context(), output)
	if err != nil {
		t.Fatal(err)
	}
	for _, preserved := range []string{"word/embeddings/Text1.BIN", "word/media/Text-Attachment2.PNG"} {
		if !bytes.Equal(pkg.Parts[preserved], original.Parts[preserved]) {
			t.Errorf("existing part changed: %s", preserved)
		}
	}
	if len(pkg.Parts["word/embeddings/text4.bin"]) == 0 || len(pkg.Parts["word/media/text-attachment4.png"]) == 0 {
		t.Fatal("equivalent part names and decoded shape ID were not reserved")
	}
	xml, err := pkg.XML(documentPart)
	if err != nil {
		t.Fatal(err)
	}
	objects := opc.Elements(xml.Root(), officeObjects, "OLEObject")
	previews := opc.Elements(xml.Root(), vmlDrawing, "imagedata")
	if len(objects) != 1 || len(previews) != 1 || opc.Attr(objects[0], opc.Office, "id") == "" || opc.Attr(previews[0], opc.Office, "id") == "" {
		t.Fatal("embedded object and icon must use the office relationship namespace")
	}
}
