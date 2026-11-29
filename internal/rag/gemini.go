package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/parinyadagon/document-rag-system/internal/config"
	"google.golang.org/genai"
)

func NewGeminiClient(
	ctx context.Context,
	cfg *config.Config,
) (*genai.Client, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  cfg.GeminiAPIKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("create Gemini client: %w", err)
	}

	return client, nil
}

func EmbedDocument(
	ctx context.Context,
	client *genai.Client,
	cfg *config.Config,
	text string,
) ([]float32, error) {
	return embedText(ctx, client, cfg, text, "RETRIEVAL_DOCUMENT")
}

func EmbedQuery(
	ctx context.Context,
	client *genai.Client,
	cfg *config.Config,
	question string,
) ([]float32, error) {
	return embedText(ctx, client, cfg, question, "RETRIEVAL_QUERY")
}

func embedText(
	ctx context.Context,
	client *genai.Client,
	cfg *config.Config,
	text string,
	taskType string,
) ([]float32, error) {
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("embedding text must not be empty")
	}

	dimensions := int32(cfg.EmbeddingDimensions)

	result, err := client.Models.EmbedContent(
		ctx,
		cfg.EmbeddingModel,
		[]*genai.Content{
			genai.NewContentFromText(text, genai.RoleUser),
		},
		&genai.EmbedContentConfig{
			TaskType:             taskType,
			OutputDimensionality: &dimensions,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create document embedding: %w", err)
	}

	if result == nil ||
		len(result.Embeddings) != 1 ||
		result.Embeddings[0] == nil {
		return nil, fmt.Errorf("expected on embedding in response")
	}

	vector := result.Embeddings[0].Values

	if len(vector) != cfg.EmbeddingDimensions {
		return nil, fmt.Errorf(
			"embedding dimensions mismatch: got %d, want %d",
			len(vector),
			cfg.EmbeddingDimensions,
		)
	}

	return vector, nil
}
