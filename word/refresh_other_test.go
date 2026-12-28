//go:build !windows

package word

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"

	"github.com/marcuoli/go-document-docx/publication"
)

func TestUnsupportedHostDoesNotWrite(t *testing.T) {
	var out bytes.Buffer
	err := WithUpdatedFields(publication.FromBytes([]byte("docx")), Options{TemporaryDirectory: t.TempDir()}).Write(context.Background(), &out)
	if !errors.Is(err, ErrUnavailable) || out.Len() != 0 {
		t.Fatal(err, out.Len())
	}
}

func TestPDFUnsupportedHostDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	err := PDF(publication.FromBytes([]byte("docx")), Options{TemporaryDirectory: dir}).Write(t.Context(), &out)
	if !errors.Is(err, ErrUnavailable) || out.Len() != 0 {
		t.Fatal(err, out.Len())
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatal("staging remains", entries, err)
	}
}
