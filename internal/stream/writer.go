// Package stream contains dependency-free output controls.
package stream

import (
	"context"
	"io"
)

// Writer checks cancellation and io.Writer's short-write contract.
type Writer struct {
	Ctx         context.Context
	Destination io.Writer
}

// Write reports short writes and checks cancellation before forwarding data.
func (w Writer) Write(p []byte) (int, error) {
	if err := w.Ctx.Err(); err != nil {
		return 0, err
	}
	n, err := w.Destination.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	return n, err
}
