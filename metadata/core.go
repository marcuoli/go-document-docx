// Package metadata sets caller-owned DOCX core properties before publication.
package metadata

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"github.com/beevik/etree"
	"github.com/marcuoli/go-document-docx/internal/opc"
	"github.com/marcuoli/go-document-docx/publication"
)

const (
	coreNamespace  = "http://schemas.openxmlformats.org/package/2006/metadata/core-properties"
	dcNamespace    = "http://purl.org/dc/elements/1.1/"
	termsNamespace = "http://purl.org/dc/terms/"
	xsiNamespace   = "http://www.w3.org/2001/XMLSchema-instance"
	coreRelation   = opc.Relations + "/metadata/core-properties"
	coreMIME       = "application/vnd.openxmlformats-package.core-properties+xml"
	defaultPart    = "docProps/core.xml"
	packageRels    = "_rels/.rels"
	contentTypes   = "[Content_Types].xml"
)

// CoreProperties contains caller-supplied document information. Empty strings
// and zero times leave the corresponding existing values in place. Times are
// stored as UTC with their fractional seconds preserved.
type CoreProperties struct {
	Title          string
	Subject        string
	Creator        string
	LastModifiedBy string
	// Keywords is the literal keyword string, including any caller-supplied separators.
	Keywords    string
	Description string
	Created     time.Time
	Modified    time.Time
}

// WithCoreProperties wraps a fully composed DOCX source. Apply it after any
// processor that may save the DOCX, including a Word field refresh, so that it
// writes the final core properties. Only the core-properties part and any
// missing declarations for it are changed. Other part contents are preserved.
//
// Zero properties forward the source directly. Otherwise Write validates and
// buffers the package within the SDK package limits before sending output.
// Strings must be valid XML text and times must fit the W3CDTF year range.
// Use publication.Save for atomic installation. The source and writer remain
// caller-owned and must be used serially.
func WithCoreProperties(source publication.Source, properties CoreProperties) publication.Source {
	return propertySource{source, properties}
}

type propertySource struct {
	source     publication.Source
	properties CoreProperties
}

func (s propertySource) Write(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.source == nil || w == nil {
		return fmt.Errorf("document source and writer are required")
	}
	updates, err := s.properties.updates()
	if err != nil {
		return err
	}
	if len(updates) == 0 {
		return s.source.Write(ctx, w)
	}
	var input bytes.Buffer
	if err := s.source.Write(ctx, opc.Limited(ctx, &input, opc.MaxCompressed)); err != nil {
		return err
	}
	pkg, err := opc.Read(ctx, input.Bytes())
	if err != nil {
		return err
	}
	if err := apply(ctx, pkg, updates); err != nil {
		return fmt.Errorf("set DOCX core properties: %w", err)
	}
	// Do not expose a partial document if rewriting its ZIP exceeds a limit.
	var output bytes.Buffer
	if err := pkg.Write(ctx, &output); err != nil {
		return err
	}
	return publication.FromBytes(output.Bytes()).Write(ctx, w)
}

type propertyUpdate struct{ prefix, namespace, name, text string }

func (p CoreProperties) updates() ([]propertyUpdate, error) {
	updates := make([]propertyUpdate, 0, 8)
	textSize := 0
	for _, field := range []propertyUpdate{
		{"dc", dcNamespace, "title", p.Title},
		{"dc", dcNamespace, "subject", p.Subject},
		{"dc", dcNamespace, "creator", p.Creator},
		{"cp", coreNamespace, "lastModifiedBy", p.LastModifiedBy},
		{"cp", coreNamespace, "keywords", p.Keywords},
		{"dc", dcNamespace, "description", p.Description},
	} {
		if field.text == "" {
			continue
		}
		if len(field.text) > opc.MaxPart-textSize {
			return nil, fmt.Errorf("core property text exceeds XML part limit")
		}
		textSize += len(field.text)
		if err := opc.Text(field.text); err != nil {
			return nil, fmt.Errorf("core property %s: %w", field.name, err)
		}
		updates = append(updates, field)
	}
	for _, field := range []struct {
		name  string
		value time.Time
	}{{"created", p.Created}, {"modified", p.Modified}} {
		if field.value.IsZero() {
			continue
		}
		value := field.value.UTC()
		if value.Year() < 1 || value.Year() > 9999 {
			return nil, fmt.Errorf("core property %s requires a UTC year in 1..9999", field.name)
		}
		updates = append(updates, propertyUpdate{"dcterms", termsNamespace, field.name, value.Format(time.RFC3339Nano)})
	}
	return updates, nil
}

func apply(ctx context.Context, pkg *opc.Package, updates []propertyUpdate) error {
	rel, err := pkg.XML(packageRels)
	if err != nil {
		return err
	}
	if rel.Root().Tag != "Relationships" || rel.Root().NamespaceURI() != opc.Relations {
		return fmt.Errorf("invalid package relationship root")
	}
	target := ""
	for _, child := range rel.Root().ChildElements() {
		if child.Tag != "Relationship" || child.NamespaceURI() != opc.Relations || child.SelectAttrValue("Type", "") != coreRelation {
			continue
		}
		mode := child.SelectAttrValue("TargetMode", "")
		if target != "" || (mode != "" && mode != "Internal") {
			return fmt.Errorf("expected one internal core-properties relationship")
		}
		target, err = opc.Resolve("", child.SelectAttrValue("Target", ""))
		if err != nil {
			return err
		}
	}
	hasRelation := target != ""
	if !hasRelation {
		target = defaultPart
	}

	// An OPC part name is compared case-insensitively. Retain the actual part name.
	part := ""
	for name := range pkg.Parts {
		if strings.EqualFold(name, target) {
			if part != "" {
				return fmt.Errorf("ambiguous core-properties part")
			}
			part = name
		}
	}
	var core *etree.Document
	switch {
	case part != "":
		core, err = pkg.XML(part)
		if err != nil {
			return err
		}
		if core.Root().Tag != "coreProperties" || core.Root().NamespaceURI() != coreNamespace {
			return fmt.Errorf("invalid core-properties part")
		}
	case hasRelation:
		return fmt.Errorf("missing core-properties relationship target")
	default:
		part = target
		core = etree.NewDocument()
		core.CreateElement("cp:coreProperties").CreateAttr("xmlns:cp", coreNamespace)
	}

	// Encode literal CR as a character reference so XML line normalization
	// does not silently change a multiline caller property.
	core.WriteSettings.CanonicalText = true
	root := core.Root()
	for _, update := range updates {
		var previous *etree.Element
		for _, child := range root.ChildElements() {
			if child.Tag == update.name && child.NamespaceURI() == update.namespace {
				if previous != nil {
					return fmt.Errorf("duplicate core property %s", update.name)
				}
				previous = child
			}
		}
		element := etree.NewElement(update.prefix + ":" + update.name)
		element.CreateAttr("xmlns:"+update.prefix, update.namespace)
		if update.namespace == termsNamespace {
			element.CreateAttr("xmlns:xsi", xsiNamespace)
			element.CreateAttr("xsi:type", "dcterms:W3CDTF")
		}
		element.SetText(update.text)
		if previous == nil {
			root.AddChild(element)
		} else {
			root.InsertChild(previous, element)
			root.RemoveChild(previous)
		}
	}
	if err := pkg.SetXMLContext(ctx, part, core); err != nil {
		return err
	}
	if err := ensureContentType(ctx, pkg, part); err != nil {
		return err
	}
	if !hasRelation {
		opc.AddRelationship(rel, coreRelation, part, "")
		return pkg.SetXMLContext(ctx, packageRels, rel)
	}
	return nil
}

func ensureContentType(ctx context.Context, pkg *opc.Package, part string) error {
	types, err := pkg.XML(contentTypes)
	if err != nil {
		return err
	}
	root := types.Root()
	if root.Tag != "Types" || root.NamespaceURI() != opc.Types {
		return fmt.Errorf("invalid package content-type root")
	}
	declared := ""
	useDefault := false
	extension := strings.TrimPrefix(path.Ext(part), ".")
	for _, child := range root.ChildElements() {
		if child.NamespaceURI() != opc.Types {
			continue
		}
		switch {
		case child.Tag == "Override" && strings.EqualFold(child.SelectAttrValue("PartName", ""), "/"+part):
			if declared != "" || child.SelectAttrValue("ContentType", "") != coreMIME {
				return fmt.Errorf("unexpected core-properties content type")
			}
			declared = coreMIME
		case child.Tag == "Default" && strings.EqualFold(child.SelectAttrValue("Extension", ""), extension):
			useDefault = child.SelectAttrValue("ContentType", "") == coreMIME
		}
	}
	if declared == coreMIME || useDefault {
		return nil
	}
	override := root.CreateElement("Override")
	override.CreateAttr("xmlns", opc.Types)
	override.CreateAttr("PartName", "/"+part)
	override.CreateAttr("ContentType", coreMIME)
	return pkg.SetXMLContext(ctx, contentTypes, types)
}
