/*
Package attachment embeds plain text as a self-contained Word attachment.
Creating an attachment does not require Microsoft Word.
*/
package attachment

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/beevik/etree"
	"github.com/marcuoli/go-document-docx/internal/opc"
)

const (
	documentPart  = "word/document.xml"
	officeObjects = "urn:schemas-microsoft-com:office:office"
	vmlDrawing    = "urn:schemas-microsoft-com:vml"
	maxTextBytes  = 8 << 20
)

// EmbedText adds an embedded TXT icon and filename at the end of the main body,
// before its final section properties. Use the returned DOCX as the new document.
// It accepts an ASCII basename ending in .txt and up to 8 MiB of UTF-8 without
// NUL bytes. Empty files, a UTF-8 BOM and either newline convention are allowed.
// Text bytes are preserved exactly and no source path enters the package.
//
// Input is never modified. The existing DOCX package size limits apply. Deleted
// sidecars are not needed to activate the icon in a compatible desktop Word
// reader. This operation does not create or refresh any report indexes.
func EmbedText(ctx context.Context, docx []byte, filename string, text []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validTextFilename(filename) {
		return nil, fmt.Errorf("attachment needs a safe ASCII .txt basename of at most 120 bytes")
	}
	if len(text) > maxTextBytes {
		return nil, fmt.Errorf("text attachment exceeds 8 MiB")
	}
	if !utf8.Valid(text) || bytes.IndexByte(text, 0) >= 0 {
		return nil, fmt.Errorf("attachment must be UTF-8 text without NUL bytes")
	}

	pkg, err := opc.Read(ctx, docx)
	if err != nil {
		return nil, err
	}
	doc, err := pkg.XML(documentPart)
	if err != nil {
		return nil, err
	}
	body := opc.Child(doc.Root(), opc.Word, "body")
	if body == nil {
		return nil, fmt.Errorf("document body is required")
	}
	relationships, err := pkg.Relationships(documentPart)
	if err != nil {
		return nil, err
	}
	payload, err := textPackage(filename, text)
	if err != nil {
		return nil, err
	}
	preview, err := textIcon()
	if err != nil {
		return nil, err
	}

	olePart, imagePart, shapeID, objectID := attachmentNames(pkg, doc.Root())
	pkg.Parts[olePart] = payload
	pkg.Parts[imagePart] = preview
	if err := pkg.ContentType(olePart, "application/vnd.openxmlformats-officedocument.oleObject"); err != nil {
		return nil, err
	}
	if err := pkg.ContentType(imagePart, "image/png"); err != nil {
		return nil, err
	}
	objectRel := opc.AddRelation(relationships, "oleObject", strings.TrimPrefix(olePart, "word/"), "")
	imageRel := opc.AddRelation(relationships, "image", strings.TrimPrefix(imagePart, "word/"), "")
	if err := pkg.SetXML(opc.RelName(documentPart), relationships); err != nil {
		return nil, err
	}
	p := attachmentParagraph(filename, shapeID, objectID, objectRel, imageRel)
	if section := opc.Child(body, opc.Word, "sectPr"); section != nil {
		body.InsertChild(section, p)
	} else {
		body.AddChild(p)
	}
	if err := pkg.SetXML(documentPart, doc); err != nil {
		return nil, err
	}
	var output bytes.Buffer
	if err := pkg.Write(ctx, &output); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func validTextFilename(filename string) bool {
	if len(filename) > 120 || !strings.EqualFold(path.Ext(filename), ".txt") {
		return false
	}
	stem := filename[:len(filename)-4]
	if stem == "" || strings.Trim(stem, " .") != stem {
		return false
	}
	for _, r := range stem {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == ' ' || r == '.' || r == '_' || r == '-') {
			return false
		}
	}
	device, _, _ := strings.Cut(strings.ToUpper(stem), ".")
	switch strings.TrimRight(device, " ") {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return false
	}
	return true
}

func attachmentNames(pkg *opc.Package, root *etree.Element) (olePart, imagePart, shapeID, objectID string) {
	occupied := make(map[string]bool, len(pkg.Parts))
	for name := range pkg.Parts {
		// OPC part-name comparison is ASCII case-insensitive.
		occupied[strings.ToLower(name)] = true
	}
	var reserve func(*etree.Element)
	reserve = func(element *etree.Element) {
		switch element.NamespaceURI() {
		case vmlDrawing:
			occupied[strings.ToLower(element.SelectAttrValue("id", ""))] = true
		case officeObjects:
			if element.Tag == "OLEObject" {
				occupied[strings.ToLower(element.SelectAttrValue("ShapeID", ""))] = true
				occupied[strings.ToLower(element.SelectAttrValue("ObjectID", ""))] = true
			}
		}
		for _, child := range element.ChildElements() {
			reserve(child)
		}
	}
	reserve(root)

	// Stay outside Word's common low VML IDs and avoid equivalent prior names.
	for id := 1; ; id++ {
		olePart = fmt.Sprintf("word/embeddings/text%d.bin", id)
		imagePart = fmt.Sprintf("word/media/text-attachment%d.png", id)
		shapeID = fmt.Sprintf("_x0000_i%d", 65000+id)
		objectID = fmt.Sprintf("_%d", 1400000000+id)
		if !occupied[olePart] && !occupied[imagePart] && !occupied[shapeID] && !occupied[objectID] {
			return olePart, imagePart, shapeID, objectID
		}
	}
}

func attachmentParagraph(filename, shapeID, objectID, objectRel, imageRel string) *etree.Element {
	p := etree.NewElement("w:p")
	// Valid templates can locally rebind these prefixes in the body.
	opc.WordPrefix(p)
	object := p.CreateElement("w:r").CreateElement("w:object")
	object.CreateAttr("xmlns:v", vmlDrawing)
	object.CreateAttr("xmlns:o", officeObjects)
	object.CreateAttr("w:dxaOrig", "480")
	object.CreateAttr("w:dyaOrig", "480")
	shape := object.CreateElement("v:rect")
	shape.CreateAttr("id", shapeID)
	shape.CreateAttr("style", "width:24pt;height:24pt")
	shape.CreateAttr("stroked", "f")
	shape.CreateAttr("o:ole", "")
	shape.CreateElement("v:imagedata").CreateAttr("r:id", imageRel)
	ref := object.CreateElement("o:OLEObject")
	ref.CreateAttr("Type", "Embed")
	ref.CreateAttr("ProgID", "Package")
	ref.CreateAttr("ShapeID", shapeID)
	ref.CreateAttr("DrawAspect", "Icon")
	ref.CreateAttr("ObjectID", objectID)
	ref.CreateAttr("r:id", objectRel)

	label := p.CreateElement("w:r").CreateElement("w:t")
	label.CreateAttr("xml:space", "preserve")
	label.SetText(" " + filename)
	return p
}

func textIcon() ([]byte, error) {
	// Draw a plain paper icon so the DOCX carries no artwork from the host.
	icon := image.NewRGBA(image.Rect(0, 0, 32, 32))
	ink := image.NewUniform(color.RGBA{R: 33, G: 52, B: 70, A: 255})
	draw.Draw(icon, image.Rect(5, 1, 27, 31), ink, image.Point{}, draw.Src)
	draw.Draw(icon, image.Rect(7, 3, 25, 29), image.White, image.Point{}, draw.Src)
	for _, y := range []int{10, 15, 20} {
		draw.Draw(icon, image.Rect(10, y, 22, y+2), ink, image.Point{}, draw.Src)
	}
	var output bytes.Buffer
	err := png.Encode(&output, icon)
	return output.Bytes(), err
}
