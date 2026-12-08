package main

import (
	"context"
	"fmt"
	"os"

	"github.com/marcuoli/go-document-docx/document"
	"github.com/marcuoli/go-document-docx/metadata"
	"github.com/marcuoli/go-document-docx/publication"
	"github.com/marcuoli/go-document-docx/report"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: core-properties output.docx")
		os.Exit(2)
	}
	doc, err := document.New(report.Defaults())
	if err == nil {
		doc.Heading("Example report", 1)
		doc.Paragraph("The document properties identify the author and the last editor.")
		source := metadata.WithCoreProperties(doc, metadata.CoreProperties{
			Title: "Example report", Creator: "Example author", LastModifiedBy: "Example editor",
		})
		_, err = publication.Save(context.Background(), os.Args[1], false, source)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
