//go:build integration

package rag

import (
	"context"
	"maps"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/qdrant/go-client/qdrant"
)

func TestSearchChunksUsesActiveRevisions(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	client, err := qdrant.NewClient(&qdrant.Config{Host: "127.0.0.1", Port: 6334})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Close() })

	collection := "rag_search_test_" + uuid.NewString()
	if err := client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: collection,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size: 2, Distance: qdrant.Distance_Cosine,
		}),
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.DeleteCollection(ctx, collection); err != nil {
			t.Errorf("delete test collection: %v", err)
		}
	})

	payloads := []map[string]any{
		{"source_path": "guide.pdf", "page": 3, "text": "PDF evidence", "revision": "pdf-active"},
		{"source_path": "setup.md", "line_start": 4, "line_end": 7, "text": "Markdown evidence", "revision": "md-active"},
		{"source_path": "guide.pdf", "page": 3, "text": "Outdated PDF", "revision": "pdf-old"},
	}
	vector := []float32{1, 0}
	points := make([]*qdrant.PointStruct, 0, len(payloads))
	for i, payload := range payloads {
		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewIDNum(uint64(i + 1)),
			Vectors: qdrant.NewVectors(vector...),
			Payload: qdrant.NewValueMap(payload),
		})
	}
	if _, err := client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: collection, Wait: qdrant.PtrOf(true), Points: points,
	}); err != nil {
		t.Fatal(err)
	}

	hits, err := SearchChunks(ctx, client, collection, []string{"pdf-active", "md-active"}, vector)
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]string, len(hits))
	for _, hit := range hits {
		got[hit.Revision] = hit.Citation()
	}
	want := map[string]string{
		"pdf-active": "guide.pdf page 3",
		"md-active":  "setup.md lines 4-7",
	}
	if len(hits) != len(want) || !maps.Equal(got, want) {
		t.Fatalf("citations = %v, want %v", got, want)
	}

	hits, err = SearchChunks(ctx, nil, collection, nil, vector)
	if err != nil || len(hits) != 0 {
		t.Fatalf("empty active revisions returned (%v, %v)", hits, err)
	}
}
