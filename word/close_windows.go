//go:build windows

package word

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	ole "github.com/go-ole/go-ole"
	"github.com/marcuoli/go-document-docx/internal/opc"
)

const rpcEDisconnected = 0x80010108

func finishWordDocument(operationErr, closeErr error, checkSavedOutput func() error) error {
	if operationErr != nil || checkSavedOutput == nil || !onlyCloseDisconnect(closeErr) {
		return errors.Join(operationErr, closeErr)
	}
	// Word can disconnect its document proxy after completing Save or export.
	// Preserve the original Close error whenever the output cannot be verified.
	if err := checkSavedOutput(); err != nil {
		return errors.Join(closeErr, err)
	}
	return nil
}

func checkSavedWordDOCX(ctx context.Context, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("verify saved Word DOCX: %w", err)
	}
	data, readErr := io.ReadAll(io.LimitReader(f, opc.MaxCompressed+1))
	if err := errors.Join(readErr, f.Close()); err != nil {
		return fmt.Errorf("verify saved Word DOCX: %w", err)
	}
	p, err := opc.Read(ctx, data)
	if err != nil {
		return fmt.Errorf("verify saved Word DOCX: %w", err)
	}
	parts := []struct{ name, namespace, root string }{
		{"[Content_Types].xml", opc.Types, "Types"},
		{"_rels/.rels", opc.Relations, "Relationships"},
		{"word/document.xml", opc.Word, "document"},
	}
	for _, part := range parts {
		doc, err := p.XML(part.name)
		if err != nil {
			return fmt.Errorf("verify saved Word DOCX: %w", err)
		}
		root := doc.Root()
		if root.Tag != part.root || root.NamespaceURI() != part.namespace ||
			part.namespace == opc.Word && opc.Child(root, opc.Word, "body") == nil {
			return fmt.Errorf("verify saved Word DOCX: invalid %s root or body", part.name)
		}
	}
	return ctx.Err()
}

// A joined VARIANT cleanup error must survive even if Close disconnected.
func onlyCloseDisconnect(err error) bool {
	for err != nil {
		switch current := err.(type) {
		case *ole.OleError:
			// HRESULT is 32 bits even when Windows sign-extends the result.
			if uint32(current.Code()) != rpcEDisconnected {
				return false
			}
			// go-ole attaches EXCEPINFO to every failed IDispatch call,
			// even when it carries no separate Word error code.
			info, hasExceptionInfo := current.SubError().(ole.EXCEPINFO)
			return current.SubError() == nil || hasExceptionInfo && info.WCode() == 0 && info.SCODE() == 0
		case interface{ Unwrap() []error }:
			children := current.Unwrap()
			if len(children) != 1 {
				return false
			}
			err = children[0]
		default:
			err = errors.Unwrap(err)
		}
	}
	return false
}
