//go:build windows && integration

package word

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/marcuoli/go-document-docx/document"
	"github.com/marcuoli/go-document-docx/internal/opc"
	"github.com/marcuoli/go-document-docx/metadata"
	"github.com/marcuoli/go-document-docx/publication"
	"github.com/marcuoli/go-document-docx/report"
	"github.com/marcuoli/go-document-docx/template"
)

func TestNativeWordPopulatesTOC(t *testing.T) {
	if os.Getenv("DOCX_WORD_INTEGRATION") != "1" {
		t.Skip("explicit desktop Word integration opt-in required")
	}
	d, err := document.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	d.Heading("First synthetic section", 1)
	d.Paragraph("First page.")
	d.HeadingOnNewPage("Second synthetic section", 1)
	d.Paragraph("Second page.")
	var original bytes.Buffer
	if err = d.Write(context.Background(), &original); err != nil {
		t.Fatal(err)
	}
	input, err := zip.NewReader(bytes.NewReader(original.Bytes()), int64(original.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var fixture bytes.Buffer
	output := zip.NewWriter(&fixture)
	for _, f := range input.File {
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		if f.Name == "word/document.xml" {
			marker := []byte("<w:body>")
			toc := []byte("<w:body><w:p><w:r><w:fldChar w:fldCharType=\"begin\"/></w:r><w:r><w:instrText xml:space=\"preserve\"> TOC \\o &quot;1-3&quot; \\h \\z \\u </w:instrText></w:r><w:r><w:fldChar w:fldCharType=\"separate\"/></w:r><w:r><w:t>Unpopulated contents</w:t></w:r><w:r><w:fldChar w:fldCharType=\"end\"/></w:r></w:p>")
			if !bytes.Contains(data, marker) {
				t.Fatal("fixture body missing")
			}
			toc = append(toc, []byte("<w:p><w:r><w:fldChar w:fldCharType=\"begin\"/></w:r><w:r><w:instrText xml:space=\"preserve\"> TOC \\c &quot;Table&quot; </w:instrText></w:r><w:r><w:fldChar w:fldCharType=\"separate\"/></w:r><w:r><w:t>Stale caption entry</w:t></w:r><w:r><w:fldChar w:fldCharType=\"end\"/></w:r></w:p>")...)
			data = bytes.Replace(data, marker, toc, 1)
		}
		w, err := output.Create(f.Name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err = output.Close(); err != nil {
		t.Fatal(err)
	}
	closing, err := document.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	closing.Paragraph("Synthetic closing page.")
	var closingBytes bytes.Buffer
	if err := closing.Write(t.Context(), &closingBytes); err != nil {
		t.Fatal(err)
	}
	composed, err := template.Compose(t.Context(), fixture.Bytes(), closingBytes.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "updated.docx")
	var refreshed bytes.Buffer
	source := WithUpdatedFields(publication.FromBytes(composed), Options{TemporaryDirectory: dir})
	if err := source.Write(t.Context(), &refreshed); err != nil {
		t.Fatal(err)
	}
	created := time.Date(2025, 3, 4, 9, 1, 2, 0, time.UTC)
	props := metadata.CoreProperties{
		Title: "Synthetic review", Subject: "Field updates", Creator: "Example author",
		LastModifiedBy: "Example editor", Keywords: "one; two", Description: "Synthetic report",
		Created: created, Modified: created.Add(time.Hour),
	}
	final := metadata.WithCoreProperties(publication.FromBytes(refreshed.Bytes()), props)
	receipt, err := publication.Save(t.Context(), path, false, final)
	if err != nil || !receipt.Installed {
		t.Fatal(receipt, err)
	}
	if err := checkSavedWordDOCX(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	result, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Close()
	found := false
	for _, f := range result.File {
		if f.Name != "word/document.xml" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if strings.Contains(text, "Unpopulated contents") || strings.Contains(text, "Stale caption entry") {
			t.Fatal("TOC placeholder remains")
		}
		// Each heading must appear both as an entry and in the document body.
		for _, title := range []string{"First synthetic section", "Second synthetic section"} {
			if strings.Count(text, title) < 2 {
				t.Fatalf("TOC entry absent: %s", title)
			}
		}
		if !strings.Contains(text, "PAGEREF") && !strings.Contains(text, "_Toc") {
			t.Fatal("TOC page references absent")
		}
		found = true
	}
	if !found {
		t.Fatal("document part absent")
	}
	assertNativeCoreProperties(t, path, refreshed.Bytes(), props)
}

func assertNativeCoreProperties(t *testing.T, path string, refreshed []byte, props metadata.CoreProperties) {
	t.Helper()
	baseline, err := opc.Read(t.Context(), refreshed)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := opc.Read(t.Context(), data)
	if err != nil {
		t.Fatal(err)
	}
	part := "docProps/core.xml"
	for name, data := range baseline.Parts {
		if name != part && !bytes.Equal(data, pkg.Parts[name]) {
			t.Errorf("final decorator changed Word output part %s", name)
		}
	}
	if !bytes.Contains(pkg.Parts["word/document.xml"], []byte("Synthetic closing page.")) {
		t.Fatal("composed closing page absent from installed Word result")
	}
	core, err := pkg.XML(part)
	if err != nil {
		t.Fatal(err)
	}
	const dc = "http://purl.org/dc/elements/1.1/"
	const cp = "http://schemas.openxmlformats.org/package/2006/metadata/core-properties"
	const dcterms = "http://purl.org/dc/terms/"
	for _, want := range []struct{ namespace, name, text string }{
		{dc, "title", props.Title}, {dc, "subject", props.Subject}, {dc, "creator", props.Creator},
		{cp, "lastModifiedBy", props.LastModifiedBy}, {cp, "keywords", props.Keywords}, {dc, "description", props.Description},
		{dcterms, "created", props.Created.Format(time.RFC3339)}, {dcterms, "modified", props.Modified.Format(time.RFC3339)},
	} {
		element := opc.Child(core.Root(), want.namespace, want.name)
		if element == nil || element.Text() != want.text {
			t.Errorf("installed Word result lacks core %s = %q", want.name, want.text)
		}
	}
}
