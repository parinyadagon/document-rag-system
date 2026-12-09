package rag

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/qdrant/go-client/qdrant"
)

func IngestMarkdownFile(ctx context.Context, cfg *config.Config, filename string) (int, error) {
	if strings.TrimSpace(cfg.DocsRoot) == "" || strings.TrimSpace(cfg.QdrantCollection) == "" {
		return 0, fmt.Errorf("RAG_DOCS_ROOT and QDRANT_COLLECTION are required")
	}
	root, err := filepath.Abs(cfg.DocsRoot)
	if err != nil {
		return 0, fmt.Errorf("resolve docs root: %w", err)
	}
	path, err := filepath.Abs(filename)
	if err != nil {
		return 0, fmt.Errorf("resolve Markdown path: %w", err)
	}
	relativePath, err := filepath.Rel(root, path)
	if err != nil {
		return 0, fmt.Errorf("resolve path relative to docs root: %w", err)
	}

	signature, err := IndexSignature(cfg)
	if err != nil {
		return 0, err
	}
	doc, err := PrepareMarkdownFile(root, relativePath, signature)
	if err != nil {
		return 0, err
	}

	gemini, err := NewGeminiClient(ctx, cfg)
	if err != nil {
		return 0, err
	}
	points := make([]*qdrant.PointStruct, 0, len(doc.Chunks))
	for i, chunk := range doc.Chunks {
		vector, err := EmbedDocument(ctx, gemini, cfg, chunk.Text)
		if err != nil {
			return 0, fmt.Errorf("embed %q lines %d-%d: %w",
				doc.RelativePath, chunk.LineStart, chunk.LineEnd, err)
		}
		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewIDUUID(chunk.PointID),
			Vectors: qdrant.NewVectors(vector...),
			Payload: qdrant.NewValueMap(map[string]any{
				"text":        chunk.Text,
				"source_path": chunk.SourcePath,
				"line_start":  chunk.LineStart,
				"line_end":    chunk.LineEnd,
				"revision":    doc.Revision,
				"chunk_index": i,
			}),
		})
	}

	client, err := NewQdrantClient(cfg)
	if err != nil {
		return 0, err
	}
	defer client.Close()

	if err := ensureMarkdownCollection(ctx, client, cfg); err != nil {
		return 0, err
	}
	result, err := client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: cfg.QdrantCollection,
		Wait:           qdrant.PtrOf(true),
		Points:         points,
	})
	if err != nil {
		return 0, fmt.Errorf("upsert %q: %w", doc.RelativePath, err)
	}
	if result.GetStatus() != qdrant.UpdateStatus_Completed {
		return 0, fmt.Errorf("upsert %q returned status %s", doc.RelativePath, result.GetStatus())
	}
	return len(points), nil
}

func ensureMarkdownCollection(ctx context.Context, client *qdrant.Client, cfg *config.Config) error {
	name := cfg.QdrantCollection
	size := uint64(cfg.EmbeddingDimensions)

	exists, err := client.CollectionExists(ctx, name)
	if err != nil {
		return fmt.Errorf("check collection %q: %w", name, err)
	}
	if !exists {
		if err := client.CreateCollection(ctx, &qdrant.CreateCollection{
			CollectionName: name,
			VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
				Size:     size,
				Distance: qdrant.Distance_Cosine,
			}),
		}); err != nil {
			return fmt.Errorf("create collection %q: %w", name, err)
		}
		return nil
	}

	info, err := client.GetCollectionInfo(ctx, name)
	if err != nil {
		return fmt.Errorf("read collection %q: %w", name, err)
	}
	params := info.GetConfig().GetParams().GetVectorsConfig().GetParams()
	if params.GetSize() != size || params.GetDistance() != qdrant.Distance_Cosine {
		return fmt.Errorf("collection %q must use an unnamed %d-dimensional Cosine vector", name, size)
	}
	return nil
}
