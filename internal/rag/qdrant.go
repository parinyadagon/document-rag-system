package rag

import (
	"context"
	"fmt"

	"github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/qdrant/go-client/qdrant"
)

const (
	DemoCollection = "rag_demo_v2"
	DemoRevision   = "demo-v2"
)

func NewQdrantClient(cfg *config.Config) (*qdrant.Client, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: cfg.QdrantHost,
		Port: cfg.QdrantPort,
	})
	if err != nil {
		return nil, fmt.Errorf("create Qdrant client: %w", err)
	}

	return client, err
}

func SeedDemoPoint(
	ctx context.Context,
	client *qdrant.Client,
	text string,
	vector []float32,
) error {
	exists, err := client.CollectionExists(ctx, DemoCollection)
	if err != nil {
		return fmt.Errorf("check demo collection: %w", err)
	}

	if !exists {
		err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: DemoCollection,
			VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
				Size:     uint64(len(vector)),
				Distance: qdrant.Distance_Cosine,
			}),
		})
		if err != nil {
			return fmt.Errorf("create demo collection: %w", err)
		}
	}

	_, err = client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: DemoCollection,
		Wait:           qdrant.PtrOf(true),
		Points: []*qdrant.PointStruct{{
			Id:      qdrant.NewIDNum(1),
			Vectors: qdrant.NewVectors(vector...),
			Payload: qdrant.NewValueMap(map[string]any{
				"text":        text,
				"source_path": "setup.pdf",
				"page":        3,
				"revision":    DemoRevision,
				"chunk_index": 0,
			}),
		}},
	})
	if err != nil {
		return fmt.Errorf("upsert demo point: %w", err)
	}

	return nil
}
