//go:build integration

package rag

import (
	"context"
	"testing"
	"time"

	"github.com/parinyadagon/document-rag-system/internal/config"
)

func TestGeminiEmbedding(t *testing.T) {
	cfg, err := config.Load("../../.env")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	client, err := NewGeminiClient(ctx, &cfg)
	if err != nil {
		t.Fatalf("create Gemini client: %v", err)
	}

	texts := []string{
		"ค่า timout เริ่มต้นของระบบคือ 30 วินาที",
		"The default system timeout is 30 seconds.",
	}

	for i, text := range texts {
		vector, err := EmbedDocument(ctx, client, &cfg, text)
		if err != nil {
			t.Fatalf("embed text %d: %v", i+1, err)
		}

		t.Logf(
			"text %d: dimensions=%d",
			i+1,
			len(vector),
		)
	}

	vector, err := EmbedQuery(ctx, client, &cfg, "ค่า timeout เริ่มต้นของระบบเท่าไร?")
	if err != nil {
		t.Fatalf("embed query: %v", err)
	}
	t.Logf("query: dimensions=%d", len(vector))
}
