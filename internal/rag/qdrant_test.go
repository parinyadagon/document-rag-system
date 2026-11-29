//go:build integration

package rag

import (
	"context"
	"testing"
	"time"

	"github.com/parinyadagon/document-rag-system/internal/config"
)

func TestQdrantConnection(t *testing.T) {
	cfg, err := config.Load("../../.env")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	client, err := NewQdrantClient(&cfg)
	if err != nil {
		t.Fatalf("create Qdrant client: %v", err)
	}

	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close client: %v", err)
		}
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if _, err := client.HealthCheck(ctx); err != nil {
		t.Fatalf("Qdrant health check: %v", err)
	}

	t.Log("Qdrant gRPC connection successful")
}
