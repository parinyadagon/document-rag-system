package rag

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPrepareMarkdownFile(t *testing.T) {
	root := t.TempDir()
	const path = "guides/guide.md"
	relativePath := filepath.FromSlash(path)
	first := strings.Repeat("ก", 900)
	second := strings.Repeat("ข", 700)
	data := []byte(first + "\n\n" + second)

	file := filepath.Join(root, relativePath)
	if err := os.Mkdir(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}

	got, err := PrepareMarkdownFile(root, relativePath, "index-a")
	if err != nil {
		t.Fatal(err)
	}
	wantHash := fmt.Sprintf("%x", sha256.Sum256(data))
	if got.RelativePath != path || got.ContentHash != wantHash || got.Revision == "" {
		t.Fatalf("got path %q, hash %q, revision %q", got.RelativePath, got.ContentHash, got.Revision)
	}

	want := []Chunk{
		{Text: first, SourcePath: path, LineStart: 1, LineEnd: 1},
		{Text: second, SourcePath: path, LineStart: 3, LineEnd: 3},
	}
	if len(got.Chunks) != len(want) {
		t.Fatalf("got %d chunks, want %d", len(got.Chunks), len(want))
	}
	for i, chunk := range got.Chunks {
		if chunk.Chunk != want[i] || chunk.PointID != ChunkPointID(got.Revision, i) {
			t.Fatalf("chunk %d has unexpected text, citation, or point ID", i)
		}
	}

	again, err := PrepareMarkdownFile(root, relativePath, "index-a")
	if err != nil {
		t.Fatal(err)
	}
	if again.Revision != got.Revision || !slices.Equal(again.Chunks, got.Chunks) {
		t.Fatal("preparing the same file should give the same revision and chunks")
	}
}

func TestPrepareMarkdownFileRejectsPathOutsideRoot(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "docs")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "outside.md"), []byte("outside the library"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := PrepareMarkdownFile(root, filepath.Join("..", "outside.md"), "index-a"); err == nil {
		t.Fatal("preparing a file outside the docs root should fail")
	}
}
