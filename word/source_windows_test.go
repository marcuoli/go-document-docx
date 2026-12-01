//go:build windows

package word

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/marcuoli/go-document-docx/publication"
)

func TestUpdatedSourceRetriesStageCleanup(t *testing.T) {
	dir := t.TempDir()
	done := make(chan error, 1)
	var stage string
	source := updatedSource{
		source:  publication.FromBytes([]byte("staged")),
		options: Options{TemporaryDirectory: dir},
		refresh: func(_ context.Context, path string) error {
			stage = path
			if err := os.WriteFile(path, []byte("refreshed"), 0600); err != nil {
				return err
			}
			name, err := syscall.UTF16PtrFromString(path)
			if err != nil {
				return err
			}
			// Like Word, allow readers but withhold FILE_SHARE_DELETE.
			handle, err := syscall.CreateFile(name, syscall.GENERIC_READ, syscall.FILE_SHARE_READ,
				nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
			if err != nil {
				return err
			}
			time.AfterFunc(125*time.Millisecond, func() { done <- syscall.CloseHandle(handle) })
			return nil
		},
	}
	destination := filepath.Join(dir, "final.docx")
	receipt, err := publication.Save(t.Context(), destination, false, source)
	select {
	case closeErr := <-done:
		if closeErr != nil {
			t.Fatal(closeErr)
		}
	case <-time.After(time.Second):
		t.Fatal("sharing fixture never released its handle", err)
	}
	if err != nil || !receipt.Installed {
		t.Fatalf("validated output should survive delayed stage release: installed=%t, error=%v", receipt.Installed, err)
	}
	data, err := os.ReadFile(destination)
	if err != nil || string(data) != "refreshed" {
		t.Fatalf("publication = %q, %v", data, err)
	}
	if _, err := os.Stat(stage); !os.IsNotExist(err) {
		t.Fatalf("temporary file remains: %v", err)
	}
}
