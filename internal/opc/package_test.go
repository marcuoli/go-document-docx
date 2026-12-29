package opc

import (
	"archive/zip"
	"bytes"
	"math"
	"strings"
	"testing"
)

func TestReadRejectsDuplicateAndTraversal(t *testing.T) {
	build := func(t *testing.T, extra string) []byte {
		t.Helper()
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		names := []string{"[Content_Types].xml", "_rels/.rels", "word/document.xml"}
		if extra != "" {
			names = append(names, extra)
		}
		for _, name := range names {
			f, err := z.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.Write([]byte("<x/>")); err != nil {
				t.Fatal(err)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	if _, err := Read(t.Context(), build(t, "")); err != nil {
		t.Fatal("positive control rejected", err)
	}
	for _, tc := range []struct{ name, extra, want string }{
		{"dot", ".", "invalid package part name"}, {"parent", "..", "invalid package part name"}, {"case", "WORD/Document.xml", "duplicate package part"},
		{"traversal", "../escape", "invalid package part name"},
		{"duplicate", "word/document.xml", "duplicate package part"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Read(t.Context(), build(t, tc.extra)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatal("wrong admission result", err)
			}
		})
	}
}
func TestRejectEscapingTargetsAndIDWrap(t *testing.T) {
	for _, target := range []string{"../..", "../../", "//external"} {
		if _, err := Resolve("word/document.xml", target); err == nil {
			t.Errorf("accepted %q", target)
		}
	}
	n := math.MaxInt - 1
	if NextID(&n) != nil || n != math.MaxInt || NextID(&n) == nil || n != math.MaxInt {
		t.Fatal(n)
	}
	p := Package{Parts: map[string][]byte{"word/FONT": nil, "word/font": nil}}
	var b bytes.Buffer
	if !p.HasPart("Word/Font") || p.Write(t.Context(), &b) == nil || b.Len() != 0 {
		t.Fatal("aliased output")
	}
}
func TestNamespaceHelpersAndEntityRejection(t *testing.T) {
	p := &Package{Parts: map[string][]byte{"x": []byte("<x:p xmlns:x=\"" + Word + "\"><x:r x:val=\"literal\"/></x:p>")}}
	d, err := p.XML("x")
	if err != nil {
		t.Fatal(err)
	}
	r := Child(d.Root(), Word, "r")
	if r == nil || Attr(r, Word, "val") != "literal" {
		t.Fatal("namespace alias lost")
	}
	p.Parts["x"] = []byte("<!DOCTYPE x [<!ENTITY a 'bad'>]><x/>")
	if _, err := p.XML("x"); err == nil {
		t.Fatal("DTD accepted")
	}
}
