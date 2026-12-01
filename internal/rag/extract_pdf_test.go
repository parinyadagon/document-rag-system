package rag

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadPDFReturnTextPerPage(t *testing.T) {
	blocks, err := ReadPDF(context.Background(), "testdata/two-pages.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if len(blocks) != 2 {
		t.Fatalf("got %d pages, want 2", len(blocks))
	}

	wantText := []string{"กติกาแฮนด์บอลในฟุตบอล", "บทลงโทษและผู้รักษาประตู"}
	for i, want := range wantText {
		if blocks[i].Page != i+1 || !strings.Contains(blocks[i].Text, want) {
			t.Errorf("want page %d containing %q, got %+v", i+1, want, blocks[i])
		}
	}
}

func TestReadPDFPreservesBlankPage(t *testing.T) {
	blocks, err := ReadPDF(context.Background(), "testdata/blank-middle-page.pdf")
	if err != nil {
		t.Fatalf("ReadPDF failed: %v", err)
	}
	if len(blocks) != 3 {
		t.Fatalf("got %d blocks, want 3", len(blocks))
	}

	first := blocks[0]
	const wantIncident = "ลูกโหม่งโดนแขนในเขตโทษ"
	if first.Page != 1 || !strings.Contains(first.Text, wantIncident) {
		t.Errorf("got page %d with text %q, want page 1 containing %q",
			first.Page, first.Text, wantIncident)
	}

	middle := blocks[1]
	if middle.Page != 2 || middle.Text != "" {
		t.Errorf("got page %d with text %q, want page 2 with empty text",
			middle.Page, middle.Text)
	}

	last := blocks[2]
	const wantText = "Manchester City ไม่ได้จุดโทษ"
	if last.Page != 3 || !strings.Contains(last.Text, wantText) {
		t.Errorf("got page %d with text %q, want page 3 containing %q",
			last.Page, last.Text, wantText)
	}
}

func TestReadPDFCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "corrupt.pdf")
	if err := os.WriteFile(path, []byte("%PDF-1.4\nbroken file\n"), 0600); err != nil {
		t.Fatal(err)
	}

	blocks, err := ReadPDF(context.Background(), path)
	if err == nil {
		t.Fatal("expected ReadPDF to return an error for a corrupt PDF")
	}
	if !strings.Contains(err.Error(), filepath.Base(path)) {
		t.Errorf("error %q does not contain the filename %q", err, filepath.Base(path))
	}
	if blocks != nil {
		t.Errorf("got %v blocks, want nil", blocks)
	}
}

func TestReadPDFNoExtractableText(t *testing.T) {
	blocks, err := ReadPDF(context.Background(), "testdata/image-only.pdf")
	if err == nil {
		t.Fatal("expected an error for an image-only PDF")
	}
	if !strings.Contains(err.Error(), "image-only.pdf") ||
		!strings.Contains(err.Error(), "contains no extractable text") {
		t.Errorf("unexpected error: %v", err)
	}
	if blocks != nil {
		t.Errorf("got %v blocks, want nil", blocks)
	}
}

func TestReadPDFPreservesBlankEdgePages(t *testing.T) {
	blocks, err := ReadPDF(context.Background(), "testdata/blank-edge-pages.pdf")
	if err != nil {
		t.Fatal(err)
	}

	wantText := []string{"", "Install guide", ""}
	if len(blocks) != len(wantText) {
		t.Fatalf("got %d pages, want %d", len(blocks), len(wantText))
	}

	for i, want := range wantText {
		block := blocks[i]
		if block.Page != i+1 || block.Text != want {
			t.Errorf("got page %d with %q, want page %d with text %q",
				block.Page, block.Text, i+1, want)
		}
	}
}

func TestReadPDFThaiText(t *testing.T) {
	const fixture = "testdata/thai setup.pdf"

	blocks, err := ReadPDF(context.Background(), fixture)
	if err != nil {
		t.Fatal(err)
	}

	wantText := []string{"คู่มือติดตั้ง", "ระบบจะรอ 30 วินาที"}
	if len(blocks) != len(wantText) {
		t.Fatalf("got %d pages, want %d", len(blocks), len(wantText))
	}

	for i, want := range wantText {
		block := blocks[i]
		if block.Page != i+1 || block.Text != want {
			t.Errorf("got page %d with text %q, want page %d with text %q",
				block.Page, block.Text, i+1, want)
		}
		if block.SourcePath != fixture {
			t.Errorf("got source path %q, want %q", block.SourcePath, fixture)
		}
	}
}

func TestReadPDFCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	blocks, err := ReadPDF(ctx, "testdata/two-pages.pdf")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if blocks != nil {
		t.Errorf("got %v blocks, want nil", blocks)
	}
}

func TestReadPDFMissingFile(t *testing.T) {
	const name = "missing.pdf"
	path := filepath.Join(t.TempDir(), name)

	blocks, err := ReadPDF(context.Background(), path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}
	if !strings.Contains(err.Error(), name) {
		t.Errorf("error %q does not contain filename %q", err, name)
	}
	if blocks != nil {
		t.Errorf("got %v blocks, want nil", blocks)
	}
}

func TestReadPDFPagesCanceledDuringExtraction(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var pagesRead []int
	blocks, err := readPDFPages(ctx, "three-pages.pdf", 3, func(page int) (string, error) {
		pagesRead = append(pagesRead, page)
		if page == 2 {
			cancel()
		}
		return "page text", nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if blocks != nil {
		t.Errorf("got %v blocks, want nil", blocks)
	}
	if len(pagesRead) != 2 || pagesRead[0] != 1 || pagesRead[1] != 2 {
		t.Errorf("read pages %v, want [1 2]", pagesRead)
	}
}

func TestReadPDFPagesRejectsPartialExtraction(t *testing.T) {
	pageErr := errors.New("invalid page contents")
	blocks, err := readPDFPages(context.Background(), "two-pages.pdf", 2, func(page int) (string, error) {
		if page == 2 {
			return "", pageErr
		}
		return "page text", nil
	})
	if !errors.Is(err, pageErr) || !strings.Contains(err.Error(), "page 2") {
		t.Errorf("expected page 2 error wrapping %v, got %v", pageErr, err)
	}
	if blocks != nil {
		t.Errorf("got %v blocks, want nil", blocks)
	}
}
