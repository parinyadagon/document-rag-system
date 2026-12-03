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

func TestChunkBlocksKeepsMarkdownWithinRuneLimit(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{name: "short", text: "# Setup\nRead the guide."},
		{name: "exactly 1500 runes", text: strings.Repeat("ก", 750) + "\n" + strings.Repeat("ข", 749)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block := TextBlock{Text: tt.text, SourcePath: "guide.md", LineStart: 1, LineEnd: 2}
			want := []Chunk{{Text: tt.text, SourcePath: "guide.md", LineStart: 1, LineEnd: 2}}
			assertMarkdownChunks(t, block, want)
		})
	}
}

func TestChunkBlocksSplitsLongMarkdownParagraphAtLineBoundary(t *testing.T) {
	first := strings.Repeat("ก", 1000)
	rest := strings.Repeat("ข", 900) + "\nLast line."
	block := TextBlock{Text: first + "\n" + rest, SourcePath: "guide.md", LineStart: 10, LineEnd: 12}
	want := []Chunk{
		{Text: first, SourcePath: "guide.md", LineStart: 10, LineEnd: 10},
		{Text: rest, SourcePath: "guide.md", LineStart: 11, LineEnd: 12},
	}
	assertMarkdownChunks(t, block, want)
}

func TestChunkBlocksOverlapsLongMarkdownLine(t *testing.T) {
	first := strings.Repeat("ก", 1300)
	overlap := strings.Repeat("ข", 200)
	last := strings.Repeat("ค", 100)
	block := TextBlock{Text: first + overlap + last, SourcePath: "guide.md", LineStart: 1, LineEnd: 1}
	want := []Chunk{
		{Text: first + overlap, SourcePath: "guide.md", LineStart: 1, LineEnd: 1},
		{Text: overlap + last, SourcePath: "guide.md", LineStart: 1, LineEnd: 1},
	}
	assertMarkdownChunks(t, block, want)
}

func TestChunkBlocksKeepsMarkdownCRLFLineReferences(t *testing.T) {
	t.Run("blank line", func(t *testing.T) {
		first := strings.Repeat("a", 400) + "\r\n" + strings.Repeat("b", 400)
		second := strings.Repeat("c", 500) + "\r\n" + strings.Repeat("d", 500)
		block := TextBlock{Text: first + "\r\n\r\n" + second, SourcePath: "guide.md", LineStart: 1, LineEnd: 5}
		want := []Chunk{
			{Text: first, SourcePath: "guide.md", LineStart: 1, LineEnd: 2},
			{Text: second, SourcePath: "guide.md", LineStart: 4, LineEnd: 5},
		}
		assertMarkdownChunks(t, block, want)
	})
	t.Run("line break at the limit", func(t *testing.T) {
		first := strings.Repeat("ก", 1500)
		block := TextBlock{Text: first + "\r\nSecond line.", SourcePath: "guide.md", LineStart: 1, LineEnd: 2}
		want := []Chunk{
			{Text: first, SourcePath: "guide.md", LineStart: 1, LineEnd: 1},
			{Text: "Second line.", SourcePath: "guide.md", LineStart: 2, LineEnd: 2},
		}
		assertMarkdownChunks(t, block, want)
	})
}

func TestChunkBlocksDoesNotCountMarkdownTrailingNewlineAsAnotherLine(t *testing.T) {
	first := strings.Repeat("ก", 1499)
	last := "Last paragraph.\n"
	block := TextBlock{Text: first + "\n\n" + last, SourcePath: "guide.md", LineStart: 1, LineEnd: 3}
	want := []Chunk{
		{Text: first, SourcePath: "guide.md", LineStart: 1, LineEnd: 1},
		{Text: last, SourcePath: "guide.md", LineStart: 3, LineEnd: 3},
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
