package rag

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestPreparePDFFilePreservesPageNumbers(t *testing.T) {
	const root = "testdata"
	const path = "blank-middle-page.pdf"

	got, err := PreparePDFFile(t.Context(), root, path, "index-a")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("%x", sha256.Sum256(data)); got.ContentHash != want {
		t.Fatalf("content hash = %q, want %q", got.ContentHash, want)
	}

	wantPages := []int{1, 3}
	if len(got.Chunks) != len(wantPages) {
		t.Fatalf("got %d chunks, want %d", len(got.Chunks), len(wantPages))
	}
	for i, chunk := range got.Chunks {
		if chunk.Page != wantPages[i] || chunk.SourcePath != path ||
			chunk.Text == "" || chunk.PointID != ChunkPointID(got.Revision, i) {
			t.Fatalf("unexpected page, path, text or point ID for chunk %d: %+v", i, chunk)
		}
	}
}
