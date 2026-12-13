package ai

import (
	"context"
	"errors"
	"fmt"

	"github.com/parinyadagon/document-rag-system/backend/internal/markdown"
	"google.golang.org/genai"
)

const (
	embeddingModel = "gemini-embedding-2"
	embeddingSize  = 768
)

type EmbeddedChunk struct {
	Chunk  markdown.Chunk
	Vector []float32
}

type GeminiEmbedder struct {
	client *genai.Client
}

func NewGeminiEmbedder(ctx context.Context, apiKey string) (*GeminiEmbedder, error) {
	if apiKey == "" {
		return nil, errors.New("GEMINI_API_KEY is required")
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("created Gemini client: %w", err)
	}

	return &GeminiEmbedder{client: client}, nil
}

func (e *GeminiEmbedder) EmbedChunk(
	ctx context.Context,
	chunks []markdown.Chunk,
) ([]EmbeddedChunk, error) {
	if len(chunks) == 0 {
		return nil, errors.New("no chunk to embed")
	}

	dimensions := int32(embeddingSize)
	config := &genai.EmbedContentConfig{
		OutputDimensionality: &dimensions,
	}

	embedded := make([]EmbeddedChunk, 0, len(chunks))
	for i, chunk := range chunks {
		title := chunk.HeadingPath
		if title == "" {
			title = "none"
		}

		input := fmt.Sprintf("title: %s | text: %s", title, chunk.Text)
		content := genai.NewContentFromText(input, genai.RoleUser)

		response, err := e.client.Models.EmbedContent(
			ctx, embeddingModel, []*genai.Content{content}, config,
		)
		if err != nil {
			return nil, fmt.Errorf("embed chunk %d: %w", i+1, err)
		}
		if response == nil || len(response.Embeddings) != 1 ||
			response.Embeddings[0] == nil || len(response.Embeddings[0].Values) != embeddingSize {
			return nil, fmt.Errorf("embed chunk %d: expected one %d-dimensional vector", i+1, embeddingSize)
		}

		embedded = append(embedded, EmbeddedChunk{
			Chunk:  chunk,
			Vector: response.Embeddings[0].Values,
		})
	}

	return embedded, nil
}
