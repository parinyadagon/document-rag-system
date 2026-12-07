package rag

import (
	"testing"

	"github.com/parinyadagon/document-rag-system/internal/config"
)

func TestIndexSignature(t *testing.T) {
	cfg := config.Config{
		EmbeddingModel:      "gemini-embedding-2",
		EmbeddingDimensions: 3072,
	}
	signature := func(t *testing.T, cfg config.Config) string {
		t.Helper()
		got, err := IndexSignature(&cfg)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	original := signature(t, cfg)

	t.Run("same settings", func(t *testing.T) {
		if got := signature(t, cfg); got != original {
			t.Fatalf("got %q, want %q", got, original)
		}
	})

	t.Run("dimensions changed", func(t *testing.T) {
		changed := cfg
		changed.EmbeddingDimensions = 768

		if got := signature(t, changed); got == original {
			t.Fatalf("signature did not change: %q", got)
		}
	})
}
