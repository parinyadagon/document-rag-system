package qdrant

import (
	"testing"

	"github.com/google/uuid"
	"github.com/parinyadagon/document-rag-system/backend/internal/ai"
	"github.com/parinyadagon/document-rag-system/backend/internal/markdown"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestSearchChunksReturnsOnlyRequestedEvidence(t *testing.T) {
	ctx := t.Context()
	container, err := testcontainers.Run(ctx, "qdrant/qdrant:v1.20.2",
		testcontainers.WithExposedPorts("6333/tcp", "6334/tcp"),
		testcontainers.WithWaitStrategy(wait.ForHTTP("/readyz").WithPort("6333/tcp")),
	)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := container.MappedPort(ctx, "6334/tcp")
	if err != nil {
		t.Fatal(err)
	}
	index, err := Open(ctx, host, int(port.Num()))
	if err != nil {
		t.Fatal(err)
	}
	defer index.Close()

	docID := uuid.NewString()
	query := make([]float32, vectorSize)
	query[0] = 1
	for _, id := range []string{docID, uuid.NewString()} {
		err := index.UpsertChunks(ctx, id, []ai.EmbeddedChunk{{
			Chunk:  markdown.Chunk{HeadingPath: "Setup > Go", Text: "Install Go"},
			Vector: query,
		}})
		if err != nil {
			t.Fatal(err)
		}
	}

	chunks, err := index.SearchChunks(ctx, query, []string{docID})
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 || chunks[0].DocumentID != docID || chunks[0].ChunkID == "" ||
		chunks[0].HeadingPath != "Setup > Go" || chunks[0].Text != "Install Go" {
		t.Fatalf("unexpected evidence: %+v", chunks)
	}
}
