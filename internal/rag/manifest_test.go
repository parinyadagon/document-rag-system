package rag

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestManifestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".rag", "manifest.json")
	want := Manifest{
		DocsRoot:       filepath.Join(dir, "docs"),
		Collection:     "rag_docs",
		IndexSignature: "index-a",
		Files:          make(map[string]ManifestEntry),
	}
	indexedAt := time.Date(2026, time.December, 9, 12, 0, 0, 0, time.UTC)

	for _, revision := range []string{"revision-a", "revision-b"} {
		want.Files["guide.md"] = ManifestEntry{
			ContentHash:    "hash-" + revision,
			ActiveRevision: revision,
			ChunkCount:     2,
			IndexedAt:      indexedAt,
		}
		if err := SaveManifest(path, want); err != nil {
			t.Fatalf("save %s: %v", revision, err)
		}
		got, err := LoadManifest(path)
		if err != nil {
			t.Fatalf("load %s: %v", revision, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	}
}
