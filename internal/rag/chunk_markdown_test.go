package rag

import (
	"strings"
	"testing"
)

func TestChunkBlocksSplitsMarkdownAtParagraphBoundary(t *testing.T) {
	first := strings.Repeat("ก", 450) + "\n" + strings.Repeat("ข", 450)
	second := strings.Repeat("c", 350) + "\n" + strings.Repeat("d", 350)
	block := TextBlock{
		Text: first + "\n\n" + second, SourcePath: "guide.md", LineStart: 1, LineEnd: 5,
	}
	want := []Chunk{
		{Text: first, SourcePath: "guide.md", LineStart: 1, LineEnd: 2},
		{Text: second, SourcePath: "guide.md", LineStart: 4, LineEnd: 5},
	}
	assertMarkdownChunks(t, block, want)
}

func assertMarkdownChunks(t *testing.T, block TextBlock, want []Chunk) {
	t.Helper()
	got := ChunkBlocks([]TextBlock{block})
	if len(got) != len(want) {
		t.Fatalf("got %d chunks, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("chunk %d: got %q lines %d-%d page %d, want %q lines %d-%d page %d, text matches: %t",
				i+1, got[i].SourcePath, got[i].LineStart, got[i].LineEnd, got[i].Page,
				want[i].SourcePath, want[i].LineStart, want[i].LineEnd, want[i].Page, got[i].Text == want[i].Text)
		}
	}
}
