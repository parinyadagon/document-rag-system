package rag

import (
	"slices"
	"strings"
	"testing"
)

func TestChunkBlocksKeepsPDFPageReferences(t *testing.T) {
	const path = "guide.pdf"
	blocks := []TextBlock{
		{Text: "คู่มือติดตั้ง", SourcePath: path, Page: 1},
		{Text: "\n ", SourcePath: path, Page: 2},
		{Text: "Default timeout is 30 seconds.", SourcePath: path, Page: 3},
	}

	want := []Chunk{
		{Text: "คู่มือติดตั้ง", SourcePath: path, Page: 1},
		{Text: "Default timeout is 30 seconds.", SourcePath: path, Page: 3},
	}

	if got := ChunkBlocks(blocks); !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestChunkBlocksSplitsLongPDFParagraph(t *testing.T) {
	const path = "guide.pdf"
	blocks := []TextBlock{
		{Text: strings.Repeat("ก", 1501), SourcePath: path, Page: 3},
	}

	want := []Chunk{
		{Text: strings.Repeat("ก", 1500), SourcePath: path, Page: 3},
		{Text: "ก", SourcePath: path, Page: 3},
	}

	got := ChunkBlocks(blocks)
	if len(got) != len(want) {
		t.Fatalf("got %d chunks, want %d", len(got), len(want))
	}
	if !slices.Equal(got, want) {
		t.Errorf("expected original Thai text and page 3 on both chunks")
	}
}

func TestChunkBlocksPrefersPDFParagraphBoundary(t *testing.T) {
	const path = "guide.pdf"
	first := strings.Repeat("ก", 900)
	second := strings.Repeat("ข", 700)
	blocks := []TextBlock{
		{Text: first + "\n\n" + second, SourcePath: path, Page: 3},
	}

	want := []Chunk{
		{Text: first, SourcePath: path, Page: 3},
		{Text: second, SourcePath: path, Page: 3},
	}

	if got := ChunkBlocks(blocks); !slices.Equal(got, want) {
		t.Fatal("expected both paragraphs intact in separate chunks on page 3")
	}
}

func TestChunkBlocksUsesLastPDFParagraphBoundary(t *testing.T) {
	const path = "guide.pdf"
	first := strings.Repeat("a", 400)
	second := strings.Repeat("b", 500)
	third := strings.Repeat("c", 900)

	blocks := []TextBlock{
		{Text: first + "\n\n" + second + "\n\n" + third, SourcePath: path, Page: 3},
	}
	want := []Chunk{
		{Text: first + "\n\n" + second, SourcePath: path, Page: 3},
		{Text: third, SourcePath: path, Page: 3},
	}

	if got := ChunkBlocks(blocks); !slices.Equal(got, want) {
		t.Fatalf("got %d chunks, want 2 chunks split after the second paragraph", len(got))
	}

}
