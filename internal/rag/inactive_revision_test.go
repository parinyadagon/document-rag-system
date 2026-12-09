//go:build integration

package rag

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/qdrant/go-client/qdrant"
)

func TestDeleteInactiveRevisionPoints(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")

	root := t.TempDir()
	const relativePath = "guide.md"
	file := filepath.Join(root, relativePath)
	if err := os.WriteFile(file, []byte("# Cleanup test guide"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		DocsRoot:            root,
		QdrantHost:          "127.0.0.1",
		QdrantPort:          6334,
		QdrantCollection:    "rag_cleanup_test_" + uuid.NewString(),
		EmbeddingModel:      "gemini-embedding-2",
		EmbeddingDimensions: 128,
	}

	signature, err := IndexSignature(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := PrepareMarkdownFile(root, relativePath, signature)
	if err != nil {
		t.Fatal(err)
	}

	client, err := NewQdrantClient(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })

	if err := client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: cfg.QdrantCollection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     uint64(cfg.EmbeddingDimensions),
			Distance: qdrant.Distance_Cosine,
		}),
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.DeleteCollection(ctx, cfg.QdrantCollection); err != nil {
			t.Errorf("delete test collection: %v", err)
		}
	})

	payloads := []map[string]any{
		{"source_path": relativePath, "revision": doc.Revision},
		{"source_path": "other.md", "revision": "active-b"},
		{"source_path": relativePath, "revision": "old-a"},
		{"source_path": "unpublished.md", "revision": "staged"},
		{"source_path": "missing-revision.md"},
		{"source_path": "empty-revision.md", "revision": ""},
		{"revision": "missing-path"},
		{"source_path": "", "revision": "empty-path"},
	}
	vector := make([]float32, cfg.EmbeddingDimensions)
	vector[0] = 1
	points := make([]*qdrant.PointStruct, 0, len(payloads))
	for i, payload := range payloads {
		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewIDNum(uint64(i + 1)),
			Vectors: qdrant.NewVectors(vector...),
			Payload: qdrant.NewValueMap(payload),
		})
	}
	if _, err := client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: cfg.QdrantCollection,
		Wait:           qdrant.PtrOf(true),
		Points:         points,
	}); err != nil {
		t.Fatal(err)
	}

	assertIDs := func(want ...uint64) {
		t.Helper()
		gotPoints, err := client.Scroll(ctx, &qdrant.ScrollPoints{CollectionName: cfg.QdrantCollection})
		if err != nil {
			t.Fatal(err)
		}
		ids := make([]uint64, 0, len(gotPoints))
		for _, point := range gotPoints {
			ids = append(ids, point.GetId().GetNum())
		}
		slices.Sort(ids)
		if !slices.Equal(ids, want) {
			t.Fatalf("remaining IDs = %v, want %v", ids, want)
		}
	}

	now := time.Now().UTC()
	manifest := Manifest{
		DocsRoot:       root,
		Collection:     cfg.QdrantCollection,
		IndexSignature: signature,
		Files: map[string]ManifestEntry{
			relativePath: {
				ContentHash: doc.ContentHash, ActiveRevision: doc.Revision, ChunkCount: len(doc.Chunks), IndexedAt: now,
			},
			"other.md": {
				ContentHash: "hash-b", ActiveRevision: "active-b", ChunkCount: 1, IndexedAt: now,
			},
		},
	}
	invalid := manifest
	invalid.Files = nil
	if err := deleteInactiveRevisionPoints(ctx, client, invalid); err == nil {
		t.Fatal("expected cleanup to reject an invalid manifest")
	}
	assertIDs(1, 2, 3, 4, 5, 6, 7, 8)

	manifestPath := filepath.Join(root, "state", "manifest.json")
	if err := SaveManifest(manifestPath, manifest); err != nil {
		t.Fatal(err)
	}
	count, err := IngestMarkdownFile(ctx, &cfg, file, manifestPath)
	if err != nil || count != 0 {
		t.Fatalf("unchanged ingest = (%d, %v), want (0, nil)", count, err)
	}
	assertIDs(1, 2, 5, 6, 7, 8)

	manifest.Files = map[string]ManifestEntry{}
	if err := deleteInactiveRevisionPoints(ctx, client, manifest); err != nil {
		t.Fatal(err)
	}
	assertIDs(5, 6, 7, 8)
}
