package rag

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
)

func DocumentRevision(relativePath, contentHash, indexSignature string) (string, error) {
	input := struct {
		Path           string `json:"path"`
		ContentHash    string `json:"content_hash"`
		IndexSignature string `json:"index_signature"`
	}{
		Path:           relativePath,
		ContentHash:    contentHash,
		IndexSignature: indexSignature,
	}

	data, err := json.Marshal(input)
	if err != nil {
		return "", fmt.Errorf("encode document revision: %s", err)
	}

	return fmt.Sprintf("%x", sha256.Sum256(data)), nil
}
