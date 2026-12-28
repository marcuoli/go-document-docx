// Command batch-formatting reads a DOCX from stdin and writes a formatted copy to stdout.
package main

import (
	"context"
	"github.com/marcuoli/go-document-docx/formatting"
	"io"
	"log"
	"os"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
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
