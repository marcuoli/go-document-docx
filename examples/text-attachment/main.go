package main

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/marcuoli/go-document-docx/attachment"
	"github.com/marcuoli/go-document-docx/document"
	"github.com/marcuoli/go-document-docx/publication"
	"github.com/marcuoli/go-document-docx/report"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: text-attachment output.docx")
		os.Exit(2)
	}
	if err := writeExample(context.Background(), os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func writeExample(ctx context.Context, path string) error {
	doc, err := document.New(report.Defaults())
	if err != nil {
		return err
	}
	doc.Title("Text attachment example")
	doc.Paragraph("Double-click the file icon in desktop Word to open the embedded text.")
	var input bytes.Buffer
	if err := doc.Write(ctx, &input); err != nil {
		return err
	}
	data, err := attachment.EmbedText(ctx, input.Bytes(), "example.txt", []byte("Embedded text example.\r\nSecond line with café.\r\n"))
	if err != nil {
		return err
	}
	_, err = publication.Save(ctx, path, false, publication.FromBytes(data))
	return err
}
