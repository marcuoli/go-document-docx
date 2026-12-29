// Command compose-parts formats a body and appends it and a closing page to a cover.
package main

import (
	"context"
	"io"
	"log"
	"os"

	"github.com/marcuoli/go-document-docx/formatting"
	"github.com/marcuoli/go-document-docx/template"
)

func read(name string) []byte {
	f, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, (64<<20)+1))
	if err != nil {
		log.Fatal(err)
	}
	return data
}

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: compose-parts cover.docx body.docx closing.docx > result.docx")
	}
	body := template.FormattedPart{Data: read(os.Args[2]), Styles: map[string]formatting.ParagraphFormat{"Normal": {Alignment: "justify"}}}
	out, err := template.ComposeParts(context.Background(), template.FormattedPart{Data: read(os.Args[1])},
		template.ImportPart{Part: body, Options: template.ComposeOptions{TrimTrailingSpacing: true}},
		template.ImportPart{Part: template.FormattedPart{Data: read(os.Args[3])}, Options: template.ComposeOptions{OmitClosingRunningBands: true}})
	if err != nil {
		log.Fatal(err)
	}
	if _, err = os.Stdout.Write(out); err != nil {
		log.Fatal(err)
	}
}
