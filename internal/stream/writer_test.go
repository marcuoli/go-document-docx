package stream

import (
	"context"
	"errors"
	"io"
	"testing"
)

type incomplete struct{}

func (incomplete) Write([]byte) (int, error) { return 0, nil }
func TestWriter(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	w := Writer{ctx, incomplete{}}
	if _, err := w.Write([]byte("a")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
	cancel()
	if _, err := w.Write(nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
