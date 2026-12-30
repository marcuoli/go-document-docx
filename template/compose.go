package template

import (
	"bytes"
	"context"
	"fmt"
	"path"

	"strconv"
	"strings"

	"github.com/beevik/etree"
	"github.com/marcuoli/go-document-docx/internal/navigation"
	"github.com/marcuoli/go-document-docx/internal/opc"
)

// Compose appends a caller-supplied closing-page body on a new page, retaining
// the main document's page geometry, headers, footers, theme and core properties.
// It isolates imported style IDs, names and aliases, and remaps numbering,
// bookmarks and transitive image/link relationships. Style run-property order is
// normalized in the output without changing property values or source bytes.
// Closing documents with section breaks, notes/comments, altChunks, tracked changes
// or reference fields are rejected explicitly; this is not an arbitrary-file merger.
// Neither input is changed and no external relationship is fetched.
func Compose(ctx context.Context, main, closing []byte) ([]byte, error) {
	return ComposeWithOptions(ctx, main, closing, ComposeOptions{})
}

// ComposeOptions controls opt-in layout adjustments at an imported-page boundary.
type ComposeOptions struct {
	// TrimTrailingSpacing removes trailing main-body paragraphs containing only
	// formatting properties. Text, runs, bookmarks, drawings and explicit page or
	// section properties remain. Existing Compose calls retain all spacing.
	TrimTrailingSpacing bool
	// OmitClosingRunningBands puts the imported body in a new section with
	// blank headers and footers. The main body and its running bands remain.
	OmitClosingRunningBands bool
}

// ComposeWithOptions has Compose's ownership and import restrictions, with
// explicit optional trimming of formatting-only tail paragraphs before the new page.
// It does not change either input or inspect inherited paragraph-style pagination.
func ComposeWithOptions(ctx context.Context, main, closing []byte, options ComposeOptions) ([]byte, error) {

	dest, err := opc.Read(ctx, main)
	if err != nil {
		return nil, err
	}
	source, err := opc.Read(ctx, closing)
	if err != nil {
		return nil, err
	}
	master, err := dest.XML("word/document.xml")
	if err != nil {
		return nil, err
	}
	extra, err := source.XML("word/document.xml")
	if err != nil {
		return nil, err
	}
	if err := appendPart(ctx, dest, source, master, extra, options); err != nil {
		return nil, err
	}
	return writeComposition(ctx, dest)
}

func appendPart(ctx context.Context, dest, source *opc.Package, master, extra *etree.Document, options ComposeOptions) error {
	body := opc.Child(master.Root(), opc.Word, "body")
	other := opc.Child(extra.Root(), opc.Word, "body")
	if body == nil || other == nil {
		return fmt.Errorf("missing document body")
	}
	for _, tag := range []string{"footnoteReference", "endnoteReference", "commentReference", "commentRangeStart", "commentRangeEnd", "altChunk", "ins", "del", "moveFrom", "moveTo"} {
		if len(opc.Elements(other, opc.Word, tag)) > 0 {
			return fmt.Errorf("unsupported closing-page construct %s", tag)
		}
	}
	sections := opc.Elements(other, opc.Word, "sectPr")
	for _, s := range sections {
		if s.Parent() != other {
			return fmt.Errorf("closing-page section breaks are unsupported")
		}
	}
	if err := checkComplexFields(other); err != nil {
		return err
	}
	for _, e := range opc.Elements(other, opc.Word, "instrText") {
		if referenceField(e.Text()) {
			return fmt.Errorf("closing-page reference fields are unsupported")
		}
	}
	for _, e := range opc.Elements(other, opc.Word, "fldSimple") {
		if referenceField(opc.Attr(e, opc.Word, "instr")) {
			return fmt.Errorf("closing-page reference fields are unsupported")
		}
	}
	stylesPart, err := dest.DocumentPart("styles", "word/styles.xml")
	if err != nil {
		return err
	}
	prefix := ""
	for i := 1; ; i++ {
		candidate := fmt.Sprintf("Closing%d_", i)
		used := bytes.Contains(dest.Parts[stylesPart], []byte(candidate))
		for name := range dest.Parts {
			if strings.HasPrefix(strings.ToLower(name), fmt.Sprintf("word/closing%d/", i)) {
				used = true
			}
		}
		if !used {
			prefix = candidate
			break
		}
	}
	merger := &composer{ctx: ctx, source: source, dest: dest, prefix: prefix, imported: map[string]string{}, styleIDs: map[string]string{}, numIDs: map[string]string{}, abstractIDs: map[string]string{}}
	if err := merger.shared(); err != nil {
		return err
	}
	relations, err := dest.Relationships("word/document.xml")
	if err != nil {
		return err
	}
	srcRels, err := source.Relationships("word/document.xml")
	if err != nil {
		return err
	}
	ids, err := merger.relationships("word/document.xml", "word/document.xml", srcRels, relations, true)
	if err != nil {
		return err
	}
	names := map[string]bool{}
	maxID := 0
	for _, e := range opc.Elements(master.Root(), opc.Word, "bookmarkStart") {
		key := navigation.BookmarkKey(opc.Attr(e, opc.Word, "name"))
		if names[key] {
			return fmt.Errorf("duplicate main bookmark name")
		}
		names[key] = true
	}
	for _, tag := range []string{"bookmarkStart", "bookmarkEnd"} {
		for _, e := range opc.Elements(master.Root(), opc.Word, tag) {
			n, err := strconv.Atoi(opc.Attr(e, opc.Word, "id"))
			if err != nil {
				return err
			}
			maxID = max(maxID, n)
		}
	}
	bookmarkIDs, bookmarkNames := map[string]string{}, map[string]string{}
	fallbackID := maxID
	for _, e := range opc.Elements(other, opc.Word, "bookmarkStart") {
		oldID, oldName := opc.Attr(e, opc.Word, "id"), opc.Attr(e, opc.Word, "name")
		if oldID == "" || oldName == "" || bookmarkIDs[oldID] != "" || bookmarkNames[navigation.BookmarkKey(oldName)] != "" {
			return fmt.Errorf("invalid closing bookmark")
		}
		if err := opc.NextID(&maxID); err != nil {
			return err
		}
		bookmarkIDs[oldID] = strconv.Itoa(maxID)
		name := oldName
		tipBookmark := navigation.IsCellScreenTipBookmark(name)
		tipMarker := navigation.IsCellScreenTipMarker(name)
		if names[navigation.BookmarkKey(name)] && !tipBookmark && !tipMarker {
			name = prefix + oldName
		}
		// Caller names may already occupy both the prefixed spelling and
		// generated fallbacks. Advance one shared counter so occupied intervals
		// are examined only once across all imports, without changing targets.
		fallbackID = max(fallbackID, maxID)
		for len(name) > 40 || names[navigation.BookmarkKey(name)] {
			if err := ctx.Err(); err != nil {
				return err
			}
			switch {
			case tipBookmark:
				name = navigation.CellScreenTipBookmark(fallbackID)
			case tipMarker:
				name = navigation.CellScreenTipMarker(fallbackID)
			default:
				name = fmt.Sprintf("%sbookmark_%d", prefix, fallbackID)
			}
			if err := opc.NextID(&fallbackID); err != nil {
				return err
			}
		}
		names[navigation.BookmarkKey(name)] = true
		bookmarkNames[navigation.BookmarkKey(oldName)] = name
	}
	drawingID := 0
	for _, e := range all(master.Root()) {
		if e.Tag == "docPr" {
			if i, err := strconv.Atoi(e.SelectAttrValue("id", "0")); err == nil {
				drawingID = max(drawingID, i)
			}
		}
	}
	content := []*etree.Element{}
	for _, child := range other.ChildElements() {
		if child.NamespaceURI() == opc.Word && child.Tag == "sectPr" {
			continue
		}
		cloned := inherited(child, extra.Root())
		merger.rewrite(cloned)
		for _, e := range all(cloned) {
			for i, a := range e.Attr {
				if a.NamespaceURI() == opc.Office && (a.Key == "id" || a.Key == "embed" || a.Key == "link") {
					target, ok := ids[a.Value]
					if !ok {
						return fmt.Errorf("unmapped closing relationship")
					}
					e.Attr[i].Value = target
				}
			}
			if e.NamespaceURI() == opc.Word {
				if e.Tag == "bookmarkStart" || e.Tag == "bookmarkEnd" {
					old := opc.Attr(e, opc.Word, "id")
					replacement, ok := bookmarkIDs[old]
					if !ok {
						return fmt.Errorf("unpaired closing bookmark")
					}
					setAttr(e, opc.Word, "id", replacement)
				}
				if e.Tag == "bookmarkStart" {
					setAttr(e, opc.Word, "name", bookmarkNames[navigation.BookmarkKey(opc.Attr(e, opc.Word, "name"))])
				}
				if e.Tag == "hyperlink" {
					if name := opc.Attr(e, opc.Word, "anchor"); name != "" {
						if replacement := bookmarkNames[navigation.BookmarkKey(name)]; replacement != "" {
							setAttr(e, opc.Word, "anchor", replacement)
						}
					}
				}
				if e.Tag == "p" {
					pr := opc.Child(e, opc.Word, "pPr")
					if pr == nil {
						pr = etree.NewElement("w:pPr")
						pr.CreateAttr("xmlns:w", opc.Word)
						e.InsertChildAt(0, pr)
					}
					if opc.Child(pr, opc.Word, "pStyle") == nil && merger.defaultStyle != "" {
						style := etree.NewElement("w:pStyle")
						style.CreateAttr("xmlns:w", opc.Word)
						style.CreateAttr("w:val", merger.defaultStyle)
						pr.InsertChildAt(0, style)
					}
				}
			}
			if e.Tag == "docPr" || e.Tag == "cNvPr" {
				if err := opc.NextID(&drawingID); err != nil {
					return err
				}
				e.CreateAttr("id", strconv.Itoa(drawingID))
			}
		}
		content = append(content, cloned)
	}
	if options.TrimTrailingSpacing {
		if err := trimTrailingSpacing(ctx, body); err != nil {
			return err
		}
	}
	// A body-level sectPr must remain last. The page break and imported body precede it.
	position := len(body.Child)
	if section := opc.Child(body, opc.Word, "sectPr"); section != nil {
		position = section.Index()
	}
	if options.OmitClosingRunningBands {
		if err := separateClosingSection(dest, body, opc.Child(body, opc.Word, "sectPr"), relations, prefix); err != nil {
			return err
		}
		position = opc.Child(body, opc.Word, "sectPr").Index()
	} else {
		// Keep pagination on the imported paragraph. A standalone break run may
		// itself wrap past a page-filling table and then create an empty page.
		var page *etree.Element
		if len(content) > 0 && content[0].NamespaceURI() == opc.Word && content[0].Tag == "p" {
			page = content[0]
		} else {
			// Table-first bodies need a minimal boundary paragraph; it starts on
			// the next page rather than consuming room on the preceding page.
			page = etree.NewElement("w:p")
			page.CreateAttr("xmlns:w", opc.Word)
			props := opc.Properties(page, "pPr")
			spacing := opc.Ordered(props, "spacing", opc.ParagraphOrder)
			spacing.CreateAttr("w:before", "0")
			spacing.CreateAttr("w:after", "0")
			spacing.CreateAttr("w:line", "1")
			spacing.CreateAttr("w:lineRule", "exact")
			body.InsertChildAt(position, page)
			position++
		}
		opc.SetAttr(opc.Ordered(opc.Properties(page, "pPr"), "pageBreakBefore", opc.ParagraphOrder), opc.Word, "val", "1")
	}
	for _, child := range content {
		body.InsertChildAt(position, child)
		position++
	}
	if err := dest.SetXMLContext(ctx, "word/document.xml", master); err != nil {
		return err
	}
	if err := dest.SetXMLContext(ctx, opc.RelName("word/document.xml"), relations); err != nil {
		return err
	}
	return nil
}

func writeComposition(ctx context.Context, dest *opc.Package) ([]byte, error) {
	var output bytes.Buffer
	if err := dest.Write(ctx, &output); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

type composer struct {
	ctx                           context.Context
	source, dest                  *opc.Package
	prefix                        string
	imported                      map[string]string
	styleIDs, numIDs, abstractIDs map[string]string
	defaultStyle                  string
}

func referenceField(text string) bool {
	fields := strings.Fields(strings.ToUpper(strings.TrimSpace(text)))
	if len(fields) == 0 {
		return false
	}
	switch fields[0] {
	case "REF", "PAGEREF", "NOTEREF", "STYLEREF", "TOC":
		return true
	}
	return false
}

// Materialize the nearest namespace declarations from every ancestor, including
// body/container-local aliases. Copying only document-root declarations can
// leave imported elements or attributes with unbound or rebound prefixes.
func inherited(e, root *etree.Element) *etree.Element {
	out := e.Copy()
	inheritNamespaceBindings(out, e)
	return out
}

func inheritNamespaceBindings(out, e *etree.Element) {
	for ancestor := e; ancestor != nil; ancestor = ancestor.Parent() {
		for _, a := range ancestor.Attr {
			if a.Space == "xmlns" || a.Space == "" && a.Key == "xmlns" {
				key := a.Key
				if a.Space != "" {
					key = a.Space + ":" + a.Key
				}
				if out.SelectAttr(key) == nil {
					out.CreateAttr(key, a.Value)
				}
			}
		}
	}
}
func all(root *etree.Element) []*etree.Element {
	out := []*etree.Element{}
	var walk func(*etree.Element)
	walk = func(e *etree.Element) {
		out = append(out, e)
		for _, c := range e.ChildElements() {
			walk(c)
		}
	}
	walk(root)
	return out
}
func setAttr(e *etree.Element, namespace, key, value string) {
	opc.SetAttr(e, namespace, key, value)
}
func (c *composer) rewrite(root *etree.Element) {
	for _, e := range all(root) {
		if e.NamespaceURI() != opc.Word {
			continue
		}
		val := opc.Attr(e, opc.Word, "val")
		switch e.Tag {
		case "pStyle", "rStyle", "tblStyle", "basedOn", "next", "link", "styleLink", "numStyleLink":
			if replacement := c.styleIDs[val]; replacement != "" {
				setAttr(e, opc.Word, "val", replacement)
			}
		case "numId":
			if replacement := c.numIDs[val]; replacement != "" {
				setAttr(e, opc.Word, "val", replacement)
			}
		case "abstractNumId":
			if replacement := c.abstractIDs[val]; replacement != "" {
				setAttr(e, opc.Word, "val", replacement)
			}
		}
	}
}
func relative(part, target string) string { return opc.Relative(part, target) }
func (c *composer) relationships(oldPart, newPart string, source, dest *etree.Document, body bool) (map[string]string, error) {
	ids := map[string]string{}
	for _, r := range source.Root().ChildElements() {
		kind := r.SelectAttrValue("Type", "")
		suffix := kind[strings.LastIndex(kind, "/")+1:]
		if body {
			switch suffix {
			// Note references are rejected above. Copying their unused parts would
			// create multiple singleton note relationships in the combined package.
			case "styles", "numbering", "fontTable", "settings", "theme", "webSettings", "header", "footer", "footnotes", "endnotes":
				continue
			}
		}
		target, mode := r.SelectAttrValue("Target", ""), r.SelectAttrValue("TargetMode", "")
		if mode != "External" {
			resolved, err := opc.Resolve(oldPart, target)
			if err != nil {
				return nil, err
			}
			imported, err := c.part(resolved)
			if err != nil {
				return nil, err
			}
			target = relative(newPart, imported)
		}
		id := opc.AddRelation(dest, suffix, target, mode)
		dest.Root().ChildElements()[len(dest.Root().ChildElements())-1].CreateAttr("Type", kind)
		ids[r.SelectAttrValue("Id", "")] = id
	}
	return ids, nil
}
func (c *composer) part(name string) (string, error) {
	if err := c.ctx.Err(); err != nil {
		return "", err
	}
	if existing := c.imported[name]; existing != "" {
		return existing, nil
	}
	data, ok := c.source.Parts[name]
	if !ok {
		return "", fmt.Errorf("closing relationship target is missing")
	}
	folder := strings.ToLower(strings.TrimSuffix(c.prefix, "_"))
	newName := "word/" + folder + "/" + name
	c.imported[name] = newName
	c.dest.Parts[newName] = bytes.Clone(data)
	kind, err := contentType(c.source, name)
	if err != nil {
		return "", err
	}
	if err := c.dest.ContentType(newName, kind); err != nil {
		return "", err
	}
	if _, has := c.source.Parts[opc.RelName(name)]; has {
		rel, err := c.source.Relationships(name)
		if err != nil {
			return "", err
		}
		rewritten := opc.RelationshipDocument()
		for _, r := range rel.Root().ChildElements() {
			target, mode := r.SelectAttrValue("Target", ""), r.SelectAttrValue("TargetMode", "")
			if mode != "External" {
				resolved, err := opc.Resolve(name, target)
				if err != nil {
					return "", err
				}
				imported, err := c.part(resolved)
				if err != nil {
					return "", err
				}
				target = relative(newName, imported)
			}
			cloned := inherited(r, rel.Root())
			cloned.CreateAttr("Target", target)
			rewritten.Root().AddChild(cloned)
		}
		if err := c.dest.SetXML(opc.RelName(newName), rewritten); err != nil {
			return "", err
		}
	}
	return newName, nil
}
func contentType(p *opc.Package, name string) (string, error) {
	d, err := p.XML("[Content_Types].xml")
	if err != nil {
		return "", err
	}
	for _, e := range d.Root().ChildElements() {
		if e.Tag == "Override" && e.SelectAttrValue("PartName", "") == "/"+name {
			return e.SelectAttrValue("ContentType", ""), nil
		}
	}
	extension := strings.TrimPrefix(path.Ext(name), ".")
	for _, e := range d.Root().ChildElements() {
		if e.Tag == "Default" && e.SelectAttrValue("Extension", "") == extension {
			return e.SelectAttrValue("ContentType", ""), nil
		}
	}
	return "", fmt.Errorf("closing part has no content type")
}

// Field instructions may be fragmented across runs; inspect complete instructions
// before bookmark remapping. A partial "RE"/"F scope" must not evade rejection.
func checkComplexFields(root *etree.Element) error {
	type field struct {
		instruction strings.Builder
		code        bool
	}
	stack := []*field{}
	for _, element := range all(root) {
		if element.NamespaceURI() != opc.Word {
			continue
		}
		if element.Tag == "fldChar" {
			switch opc.Attr(element, opc.Word, "fldCharType") {
			case "begin":
				stack = append(stack, &field{code: true})
			case "separate":
				if len(stack) > 0 {
					current := stack[len(stack)-1]
					if referenceField(current.instruction.String()) {
						return fmt.Errorf("closing-page reference fields are unsupported")
					}
					current.code = false
				}
			case "end":
				if len(stack) == 0 {
					return fmt.Errorf("unbalanced closing field")
				}
				current := stack[len(stack)-1]
				if referenceField(current.instruction.String()) {
					return fmt.Errorf("closing-page reference fields are unsupported")
				}
				stack = stack[:len(stack)-1]
			}
		}
		if element.Tag == "instrText" && len(stack) > 0 && stack[len(stack)-1].code {
			stack[len(stack)-1].instruction.WriteString(element.Text())
		}
	}
	if len(stack) != 0 {
		return fmt.Errorf("unbalanced closing field")
	}
	return nil
}

func trimTrailingSpacing(ctx context.Context, body *etree.Element) error {
	end := len(body.Child)
	i := end - 1
	// The final section and its following XML whitespace remain at the end.
	for i >= 0 {
		if whitespace, ok := body.Child[i].(*etree.CharData); ok && strings.TrimSpace(whitespace.Data) == "" {
			i--
			continue
		}
		break
	}
	if i >= 0 {
		if section, ok := body.Child[i].(*etree.Element); ok && section.NamespaceURI() == opc.Word && section.Tag == "sectPr" {
			end = i
			i--
		} else {
			i = len(body.Child) - 1
		}
	}
	start := end
	removed := false
	for ; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return err
		}
		if whitespace, ok := body.Child[i].(*etree.CharData); ok && strings.TrimSpace(whitespace.Data) == "" {
			start = i
			continue
		}
		p, ok := body.Child[i].(*etree.Element)
		if !ok || !spacingParagraph(p) {
			break
		}
		start = i
		removed = true
	}
	if !removed {
		return ctx.Err()
	}
	suffix := append([]etree.Token(nil), body.Child[end:]...)
	// Pop from the end and restore the small suffix once. Repeated removal in
	// front of retained whitespace/section tokens would shift them quadratically.
	for len(body.Child) > start {
		if err := ctx.Err(); err != nil {
			return err
		}
		body.RemoveChildAt(len(body.Child) - 1)
	}
	for _, token := range suffix {
		if err := ctx.Err(); err != nil {
			return err
		}
		body.AddChild(token)
	}
	return ctx.Err()
}

func spacingParagraph(p *etree.Element) bool {
	if p.NamespaceURI() != opc.Word || p.Tag != "p" {
		return false
	}
	for _, child := range p.Child {
		switch value := child.(type) {
		case *etree.CharData:
			if strings.TrimSpace(value.Data) != "" {
				return false
			}
		case *etree.Element:
			if value.NamespaceURI() != opc.Word || value.Tag != "pPr" {
				return false
			}
			for _, token := range value.Child {
				if whitespace, ok := token.(*etree.CharData); ok && strings.TrimSpace(whitespace.Data) == "" {
					continue
				}
				property, ok := token.(*etree.Element)
				if !ok || property.NamespaceURI() != opc.Word || len(property.Child) > 0 {
					return false
				}
				// Paragraph-mark rPr can contain revisions and extension content. Only
				// known leaf spacing/style properties are disposable at this boundary.
				switch property.Tag {
				case "pStyle", "jc", "spacing", "ind":
				default:
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}
