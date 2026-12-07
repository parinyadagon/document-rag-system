package rag

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/parinyadagon/document-rag-system/internal/config"
)

const (
	documentReaderVersion = 1
	chunkingVersion       = 1
)

type indexSetting struct {
	ReaderVersion      int    `json:"reader_version"`
	ChunkingVersion    int    `json:"chunking_version"`
	MaxChunkRunes      int    `json:"max_chunk_runes"`
	OverlapRunes       int    `json:"overlap_runes"`
	DocumentPrefix     string `json:"document_prefix"`
	EmbeddingModel     string `json:"embedding_model"`
	EmbeddingDimension int    `json:"embedding_dimensions"`
}

func IndexSignature(cfg *config.Config) (string, error) {
	settings := indexSetting{
		ReaderVersion:      documentReaderVersion,
		ChunkingVersion:    chunkingVersion,
		MaxChunkRunes:      maxChunkRunes,
		OverlapRunes:       chunkOverlapRunes,
		DocumentPrefix:     "title: none | text: ",
		EmbeddingModel:     cfg.EmbeddingModel,
		EmbeddingDimension: cfg.EmbeddingDimensions,
	}

	data, err := json.Marshal(settings)
	if err != nil {
		return "", fmt.Errorf("encode index settings: %w", err)
	}

	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}
