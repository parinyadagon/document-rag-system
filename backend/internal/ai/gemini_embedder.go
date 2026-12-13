package ai

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

	embedded := make([]EmbeddedChunk, 0, len(chunks))
	for i, chunk := range chunks {
		title := chunk.HeadingPath
		if title == "" {
			title = "none"
		}

		input := fmt.Sprintf("title: %s | text: %s", title, chunk.Text)
		vector, err := e.embedText(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("embed chunk %d: %w", i+1, err)
		}

		embedded = append(embedded, EmbeddedChunk{
			Chunk:  chunk,
			Vector: vector,
		})
	}

	return embedded, nil
}

func (e *GeminiEmbedder) EmbedQuestion(
	ctx context.Context,
	question string,
) ([]float32, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return nil, errors.New("question is required")
	}

	return e.embedText(ctx, "task: question answering | query: "+question)
}

func (e *GeminiEmbedder) embedText(
	ctx context.Context,
	input string,
) ([]float32, error) {
	dimensions := int32(embeddingSize)
	content := genai.NewContentFromText(input, genai.RoleUser)

	response, err := e.client.Models.EmbedContent(
		ctx,
		embeddingModel,
		[]*genai.Content{content},
		&genai.EmbedContentConfig{OutputDimensionality: &dimensions},
	)
	if err != nil {
		return nil, err
	}
	if response == nil || len(response.Embeddings) != 1 ||
		response.Embeddings[0] == nil ||
		len(response.Embeddings[0].Values) != embeddingSize {
		return nil, fmt.Errorf("expected on %d-dimensional vector", embeddingSize)
	}

	return response.Embeddings[0].Values, nil
}
