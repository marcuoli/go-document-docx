//go:build windows

package word

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strconv"
)

func checkCompletedWordPDF(path string) (returnedErr error) {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("verify Word PDF after Close: %w", err)
	}
	defer func() { returnedErr = errors.Join(returnedErr, f.Close()) }()
	invalid := errors.New("verify Word PDF after Close: incomplete PDF")
	var header [5]byte
	if _, err := f.ReadAt(header[:], 0); err != nil || string(header[:]) != "%PDF-" {
		return invalid
	}
	info, err := f.Stat()
	if err != nil {
		return err
	}
	// Word writes a classic cross-reference table. Check its location and
	// terminal trailer using bounded reads, without loading the PDF into RAM.
	var buffer [1024]byte
	size := info.Size()
	start := max(0, size-int64(len(buffer)))
	tail := buffer[:size-start]
	if _, err := f.ReadAt(tail, start); err != nil {
		return invalid
	}
	marker := bytes.LastIndex(tail, []byte("startxref"))
	if marker < 0 {
		return invalid
	}
	fields := bytes.Fields(tail[marker:])
	if len(fields) != 3 || string(fields[0]) != "startxref" || string(fields[2]) != "%%EOF" {
		return invalid
	}
	offset, err := strconv.ParseInt(string(fields[1]), 10, 64)
	if err != nil || offset < int64(len(header)) || offset >= start+int64(marker) {
		return invalid
	}
	var xref [5]byte
	if _, err := f.ReadAt(xref[:], offset); err != nil || string(xref[:4]) != "xref" ||
		!bytes.ContainsRune([]byte("\r\n\t "), rune(xref[4])) {
		return invalid
	}
	return nil
}
