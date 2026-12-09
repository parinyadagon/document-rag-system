package rag

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestPublishMarkdownRevision(t *testing.T) {
	const path = "guide.md"
	deleteErr := errors.New("Qdrant delete failed")
	tests := []struct {
		name        string
		previous    string
		newRevision string
		deleteErr   error
		wantDeleted string
		wantActive  string
		wantError   bool
	}{
		{name: "save before delete", previous: "old", newRevision: "new", wantDeleted: "old", wantActive: "new"},
		{name: "save failed", previous: "old", wantActive: "old", wantError: true},
		{name: "delete failed", previous: "old", newRevision: "new", deleteErr: deleteErr, wantDeleted: "old", wantActive: "new", wantError: true},
		{name: "first revision", newRevision: "new", wantActive: "new"},
		{name: "same revision", previous: "old", newRevision: "old", wantActive: "old"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			manifestPath := filepath.Join(root, "manifest.json")
			indexedAt := time.Date(2026, time.December, 9, 12, 0, 0, 0, time.UTC)
			manifest := Manifest{
				DocsRoot:       root,
				Collection:     "rag_docs",
				IndexSignature: "index-a",
				Files:          make(map[string]ManifestEntry),
			}
			if tt.previous != "" {
				manifest.Files[path] = ManifestEntry{
					ContentHash:    "hash-old",
					ActiveRevision: tt.previous,
					ChunkCount:     1,
					IndexedAt:      indexedAt,
				}
			}
			if err := SaveManifest(manifestPath, manifest); err != nil {
				t.Fatal(err)
			}
			entry := ManifestEntry{
				ContentHash:    "hash-new",
				ActiveRevision: tt.newRevision,
				ChunkCount:     1,
				IndexedAt:      indexedAt.Add(time.Minute),
			}

			deleted := ""
			err := publishMarkdownRevision(manifestPath, manifest, path, entry, func(revision string) error {
				deleted = revision
				saved, err := LoadManifest(manifestPath)
				if err != nil {
					t.Fatal(err)
				}
				if saved.Files[path].ActiveRevision != tt.newRevision {
					t.Fatal("delete called before the new revision was saved")
				}
				return tt.deleteErr
			})
			if (err != nil) != tt.wantError || (tt.deleteErr != nil && !errors.Is(err, tt.deleteErr)) {
				t.Fatalf("got error %v, want error: %t", err, tt.wantError)
			}
			if deleted != tt.wantDeleted {
				t.Fatalf("deleted %q, want %q", deleted, tt.wantDeleted)
			}
			saved, err := LoadManifest(manifestPath)
			if err != nil {
				t.Fatal(err)
			}
			if got := saved.Files[path].ActiveRevision; got != tt.wantActive {
				t.Fatalf("active revision = %q, want %q", got, tt.wantActive)
			}
		})
	}
}
