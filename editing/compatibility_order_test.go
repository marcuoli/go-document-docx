package editing

import (
	"github.com/marcuoli/go-document-docx/internal/opc"
	"slices"
	"testing"
)

func TestCompatibilityBeforeSettingsSuccessors(t *testing.T) {
	for _, later := range []string{"", "docVars", "listSeparator"} {
		p := &opc.Package{Parts: map[string][]byte{"[Content_Types].xml": []byte(`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`)}}
		settings := opc.NewXML("settings")
		settings.Root().CreateElement("w:zoom")
		if later != "" {
			settings.Root().CreateElement("w:" + later)
		}
		if err := p.SetXML("word/settings.xml", settings); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if err := compatibility(p); err != nil {
				t.Fatal(err)
			}
		}
		got, err := p.XML("word/settings.xml")
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"updateFields", "zoom", "compat"}
		if later != "" {
			want = append(want, later)
		}
		var tags []string
		for _, child := range got.Root().ChildElements() {
			tags = append(tags, child.Tag)
		}
		if !slices.Equal(tags, want) {
			t.Fatalf("unexpected settings order: %s", p.Parts["word/settings.xml"])
		}
	}
}
