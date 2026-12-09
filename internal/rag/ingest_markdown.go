package rag

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofrs/flock"
	"github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/qdrant/go-client/qdrant"
)

func IngestDocumentFile(ctx context.Context, cfg *config.Config, filename, manifestPath string) (int, error) {
	if strings.TrimSpace(cfg.DocsRoot) == "" || strings.TrimSpace(cfg.QdrantCollection) == "" {
		return 0, fmt.Errorf("RAG_DOCS_ROOT and QDRANT_COLLECTION are required")
	}
	root, err := filepath.Abs(cfg.DocsRoot)
	if err != nil {
		return 0, fmt.Errorf("resolve docs root: %w", err)
	}
	path, err := filepath.Abs(filename)
	if err != nil {
		return 0, fmt.Errorf("resolve document path: %w", err)
	}
	relativePath, err := filepath.Rel(root, path)
	if err != nil {
		return 0, fmt.Errorf("resolve path relative to docs root: %w", err)
	}

	signature, err := IndexSignature(cfg)
	if err != nil {
		return 0, err
	}

	if err := os.MkdirAll(filepath.Dir(manifestPath), 0700); err != nil {
		return 0, fmt.Errorf("create state directory: %w", err)
	}
	lock := flock.New(manifestPath + ".lock")
	locked, err := lock.TryLock()
	if err != nil {
		return 0, fmt.Errorf("lock manifest %q: %w", manifestPath, err)
	}
	if !locked {
		return 0, fmt.Errorf("another process is using manifest %q", manifestPath)
	}
	defer lock.Close()

	var doc PreparedDocument
	switch strings.ToLower(filepath.Ext(relativePath)) {
	case ".pdf":
		doc, err = PreparePDFFile(ctx, root, relativePath, signature)
	case ".md", ".markdown":
		doc, err = PrepareMarkdownFile(root, relativePath, signature)
	default:
		return 0, fmt.Errorf("unsupported document file: %q", relativePath)
	}
	if err != nil {
		return 0, err
	}
	manifest, err := LoadManifest(manifestPath)
	missing := errors.Is(err, os.ErrNotExist)
	if missing {
		manifest = Manifest{
			DocsRoot:       root,
			Collection:     cfg.QdrantCollection,
			IndexSignature: signature,
			Files:          make(map[string]ManifestEntry),
		}
	} else if err != nil {
		return 0, err
	}
	if manifest.DocsRoot != root || manifest.Collection != cfg.QdrantCollection ||
		manifest.IndexSignature != signature {
		return 0, fmt.Errorf("manifest %q does not match docs root, collection, or index settings: use a matching index or rebuild", manifestPath)
	}

	client, err := NewQdrantClient(cfg)
	if err != nil {
		return 0, err
	}
	defer client.Close()
	if err := ensureDocumentCollection(ctx, client, cfg, len(manifest.Files) == 0); err != nil {
		return 0, err
	}
	if missing {
		count, err := client.Count(ctx, &qdrant.CountPoints{
			CollectionName: cfg.QdrantCollection,
			Exact:          qdrant.PtrOf(true),
		})
		if err != nil {
			return 0, fmt.Errorf("count points in collection %q: %w", cfg.QdrantCollection, err)
		}
		if count != 0 {
			return 0, fmt.Errorf("collection %q contains points but manifest %q is missing: restore or rebuild the index", cfg.QdrantCollection, manifestPath)
		}
		if err := SaveManifest(manifestPath, manifest); err != nil {
			return 0, err
		}
	} else if err := deleteInactiveRevisionPoints(ctx, client, manifest); err != nil {
		return 0, err
	}

	if entry, ok := manifest.Files[doc.RelativePath]; ok && entry.ContentHash == doc.ContentHash {
		return 0, nil
	}
	count, err := upsertDocument(ctx, client, cfg, doc)
	if err != nil {
		return 0, err
	}
	entry := ManifestEntry{
		ContentHash:    doc.ContentHash,
		ActiveRevision: doc.Revision,
		ChunkCount:     count,
		IndexedAt:      time.Now().UTC(),
	}
	if err := publishDocumentRevision(manifestPath, manifest, doc.RelativePath, entry, func(previous string) error {
		return deleteDocumentRevisionPoints(ctx, client, cfg.QdrantCollection, doc.RelativePath, previous)
	}); err != nil {
		return 0, err
	}
	return count, nil
}

func upsertDocument(ctx context.Context, client *qdrant.Client, cfg *config.Config, doc PreparedDocument) (int, error) {
	gemini, err := NewGeminiClient(ctx, cfg)
	if err != nil {
		return 0, err
	}
	points := make([]*qdrant.PointStruct, 0, len(doc.Chunks))
	for i, chunk := range doc.Chunks {
		vector, err := EmbedDocument(ctx, gemini, cfg, chunk.Text)
		if err != nil {
			return 0, fmt.Errorf("embed %q chunk %d: %w", doc.RelativePath, i+1, err)
		}
		payload := map[string]any{
			"text":        chunk.Text,
			"source_path": chunk.SourcePath,
			"revision":    doc.Revision,
			"chunk_index": i,
		}
		if chunk.Page > 0 {
			payload["page"] = chunk.Page
		} else {
			payload["line_start"] = chunk.LineStart
			payload["line_end"] = chunk.LineEnd
		}
		points = append(points, &qdrant.PointStruct{
			Id:      qdrant.NewIDUUID(chunk.PointID),
			Vectors: qdrant.NewVectors(vector...),
			Payload: qdrant.NewValueMap(payload),
		})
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

func ensureDocumentCollection(ctx context.Context, client *qdrant.Client, cfg *config.Config, allowCreate bool) error {
	name := cfg.QdrantCollection
	size := uint64(cfg.EmbeddingDimensions)

	exists, err := client.CollectionExists(ctx, name)
	if err != nil {
		return fmt.Errorf("check collection %q: %w", name, err)
	}
	if !exists {
		if !allowCreate {
			return fmt.Errorf("collection %q is missing: restore or rebuild the index", name)
		}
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
