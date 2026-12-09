package rag

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gofrs/flock"
	"github.com/parinyadagon/document-rag-system/internal/config"
)

func SearchDocumentEvidence(
	ctx context.Context,
	cfg *config.Config,
	manifestPath, question string,
) ([]SearchResult, error) {
	if strings.TrimSpace(cfg.DocsRoot) == "" || strings.TrimSpace(cfg.QdrantCollection) == "" {
		return nil, fmt.Errorf("RAG_DOCS_ROOT and QDRANT_COLLECTION are required")
	}
	root, err := filepath.Abs(cfg.DocsRoot)
	if err != nil {
		return nil, fmt.Errorf("resolve docs root: %w", err)
	}
	signature, err := IndexSignature(cfg)
	if err != nil {
		return nil, err
	}

	lock := flock.New(manifestPath + ".lock")
	locked, err := lock.TryRLock()
	if err != nil {
		return nil, fmt.Errorf("lock manifest %q: %w", manifestPath, err)
	}
	if !locked {
		return nil, fmt.Errorf("another process is updating manifest %q", manifestPath)
	}
	defer lock.Close()

	manifest, err := LoadManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	if manifest.DocsRoot != root || manifest.Collection != cfg.QdrantCollection ||
		manifest.IndexSignature != signature {
		return nil, fmt.Errorf("manifest %q does not match docs root, collection, or index settings", manifestPath)
	}

	active := make([]string, 0, len(manifest.Files))
	for _, file := range manifest.Files {
		active = append(active, file.ActiveRevision)
	}
	if len(active) == 0 {
		return nil, nil
	}

	gemini, err := NewGeminiClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	vector, err := EmbedQuery(ctx, gemini, cfg, question)
	if err != nil {
		return nil, err
	}

	client, err := NewQdrantClient(cfg)
	if err != nil {
		return nil, err
	}
	defer client.Close()
	return SearchChunks(ctx, client, manifest.Collection, active, vector)
}
