package nativecontent

import (
	"context"
	"errors"
	"testing"

	docx "github.com/mmonterroca/docxgo/v2"
	"github.com/mmonterroca/docxgo/v2/domain"
)

func TestWalkBodyCellsAndCancellation(t *testing.T) {
	d := docx.NewDocument()
	if _, err := d.AddParagraph(); err != nil {
		t.Fatal(err)
	}
	table, err := d.AddTable(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	row, err := table.Row(0)
	if err != nil {
		t.Fatal(err)
	}
	cell, err := row.Cell(0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cell.AddParagraph(); err != nil {
		t.Fatal(err)
	}
	visits := 0
	if err := Walk(t.Context(), d, func(domain.Paragraph) error { visits++; return nil }); err != nil || visits != 1+len(cell.Paragraphs()) {
		t.Fatal(visits, err)
	}
	sentinel := errors.New("stop")
	if err := Walk(t.Context(), d, func(domain.Paragraph) error { return sentinel }); !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	visits = 0
	if err := Walk(ctx, d, func(domain.Paragraph) error { visits++; cancel(); return nil }); !errors.Is(err, context.Canceled) || visits != 1 {
		t.Fatal(visits, err)
	}
}
