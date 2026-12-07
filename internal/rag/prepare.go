package rag

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
)

type PreparedChunk struct {
	Chunk
	PointID string
}

type PreparedDocument struct {
	RelativePath string
	ContentHash  string
	Revision     string
	Chunks       []PreparedChunk
}

func PrepareMarkdownFile(docsRoot, relativePath, indexSignature string) (PreparedDocument, error) {
	if !filepath.IsLocal(relativePath) {
		return PreparedDocument{}, fmt.Errorf("path must be relative to docs root: %q", relativePath)
	}
	path := filepath.ToSlash(filepath.Clean(relativePath))

	root, err := os.OpenRoot(docsRoot)
	if err != nil {
		return PreparedDocument{}, fmt.Errorf("open docs root: %w", err)
	}
	defer root.Close()

	block, data, err := readMarkdownFile(path, root.ReadFile)
	if err != nil {
		return PreparedDocument{}, err
	}
	contentHash := fmt.Sprintf("%x", sha256.Sum256(data))
	revision, err := DocumentRevision(path, contentHash, indexSignature)
	if err != nil {
		return PreparedDocument{}, err
	}

	chunks := ChunkBlocks([]TextBlock{block})
	prepared := make([]PreparedChunk, len(chunks))
	for i, chunk := range chunks {
		prepared[i] = PreparedChunk{Chunk: chunk, PointID: ChunkPointID(revision, i)}
	}

	return PreparedDocument{
		RelativePath: path,
		ContentHash:  contentHash,
		Revision:     revision,
		Chunks:       prepared,
	}, nil
}
