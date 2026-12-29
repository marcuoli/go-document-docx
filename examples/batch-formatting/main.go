// Command batch-formatting reads a DOCX from stdin and writes a formatted copy to stdout.
package main

import (
	"context"
	"io"
	"log"
	"os"

	"github.com/marcuoli/go-document-docx/formatting"
)

func main() {
	// Read one byte beyond the package limit so the formatter rejects oversized input.
	const maxInput = 64 << 20
	input, err := io.ReadAll(io.LimitReader(os.Stdin, maxInput+1))
	if err != nil {
		log.Fatal(err)
	}
	before := 480
	out, err := formatting.FormatParagraphs(context.Background(), input, map[string]formatting.ParagraphFormat{
		"Heading1": {SpaceBefore: &before}, "Normal": {Alignment: "justify"},
	})
	if err != nil {
		log.Fatal(err)
	}
	if _, err = os.Stdout.Write(out); err != nil {
		log.Fatal(err)
	}
}
