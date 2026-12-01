//go:build windows

package word

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	ole "github.com/go-ole/go-ole"

	"github.com/marcuoli/go-document-docx/document"
	"github.com/marcuoli/go-document-docx/internal/opc"
	"github.com/marcuoli/go-document-docx/report"
)

func TestFinishWordDocumentRequiresVerifiedSave(t *testing.T) {
	doc, err := document.New(report.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	doc.Heading("Synthetic section", 1)
	var saved bytes.Buffer
	if err := doc.Write(t.Context(), &saved); err != nil {
		t.Fatal(err)
	}
	pkg, err := opc.Read(t.Context(), saved.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	pkg.Parts["word/document.xml"] = []byte("<not-a-document/>")
	var invalidBody bytes.Buffer
	if err := pkg.Write(t.Context(), &invalidBody); err != nil {
		t.Fatal(err)
	}

	closeErr := fmt.Errorf("Word Close: %w", ole.NewError(rpcEDisconnected))
	other := errors.New("another Word failure")
	for _, tc := range []struct {
		name                   string
		input                  []byte
		operationErr, closeErr error
		wantValidation         bool
		wantErr                error
		cancel                 bool
	}{
		{name: "saved", input: saved.Bytes(), closeErr: closeErr, wantValidation: true},
		{name: "missing", closeErr: closeErr, wantValidation: true, wantErr: closeErr},
		{name: "truncated", input: saved.Bytes()[:saved.Len()-24], closeErr: closeErr, wantValidation: true, wantErr: closeErr},
		{name: "invalid-document-part", input: invalidBody.Bytes(), closeErr: closeErr, wantValidation: true, wantErr: closeErr},
		{name: "save-or-teardown-failed", input: saved.Bytes(), operationErr: other, closeErr: closeErr, wantErr: other},
		{name: "unrelated-close-error", input: saved.Bytes(), closeErr: other, wantErr: other},
		{name: "multiple-close-errors", input: saved.Bytes(), closeErr: errors.Join(closeErr, other), wantErr: other},
		{name: "cancelled", input: saved.Bytes(), closeErr: closeErr, wantValidation: true, wantErr: context.Canceled, cancel: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "saved.docx")
			if tc.input != nil {
				if err := os.WriteFile(path, tc.input, 0600); err != nil {
					t.Fatal(err)
				}
			}
			ctx := t.Context()
			if tc.cancel {
				cancelled, cancel := context.WithCancel(ctx)
				cancel()
				ctx = cancelled
			}
			called := false
			err := finishWordDocument(tc.operationErr, tc.closeErr, func() error {
				called = true
				return checkSavedWordDOCX(ctx, path)
			})
			if called != tc.wantValidation || !errors.Is(err, tc.wantErr) {
				t.Fatalf("result = %v, validator called = %t. Want %v, %t",
					err, called, tc.wantErr, tc.wantValidation)
			}
			if tc.operationErr != nil && !errors.Is(err, tc.closeErr) {
				t.Fatalf("the Close failure was suppressed: %v", err)
			}
		})
	}
}
