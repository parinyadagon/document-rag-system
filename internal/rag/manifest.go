package rag

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/natefinch/atomic"
)

type Manifest struct {
	DocsRoot       string                   `json:"docs_root"`
	Collection     string                   `json:"collection"`
	IndexSignature string                   `json:"index_signature"`
	Files          map[string]ManifestEntry `json:"files"`
}

type ManifestEntry struct {
	ContentHash    string    `json:"content_hash"`
	ActiveRevision string    `json:"active_revision"`
	ChunkCount     int       `json:"chunk_count"`
	IndexedAt      time.Time `json:"indexed_at"`
}

func LoadManifest(path string) (Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("read manifest %q: %w", path, err)
	}

	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode manifest %q: %w", path, err)
	}
	if err := manifest.validate(); err != nil {
		return Manifest{}, fmt.Errorf("invalid manifest %q: %w", path, err)
	}
	return manifest, nil
}

func SaveManifest(path string, manifest Manifest) error {
	if err := manifest.validate(); err != nil {
		return fmt.Errorf("invalid manifest %q: %w", path, err)
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest %q: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create manifest directory: %w", err)
	}
	if err := atomic.WriteFile(path, bytes.NewReader(data)); err != nil {
		return fmt.Errorf("write manifest %q: %w", path, err)
	}
	return nil
}

func (m Manifest) validate() error {
	if !filepath.IsAbs(m.DocsRoot) || strings.TrimSpace(m.Collection) == "" ||
		strings.TrimSpace(m.IndexSignature) == "" || m.Files == nil {
		return fmt.Errorf("absolute docs_root, collection, index_signature and files are required")
	}
	for path, entry := range m.Files {
		if path == "" || entry.ContentHash == "" || entry.ActiveRevision == "" ||
			entry.ChunkCount < 1 || entry.IndexedAt.IsZero() {
			return fmt.Errorf("incomplete file entry %q", path)
		}
	}
	return nil
}
