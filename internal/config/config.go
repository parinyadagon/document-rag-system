package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	GeminiAPIKey     string
	DocsRoot         string
	QdrantHost       string
	QdrantPort       int
	QdrantCollection string

	EmbeddingModel      string
	EmbeddingDimensions int

	GenerationModel string
}

func Load(envFile string) (Config, error) {
	if err := godotenv.Load(envFile); err != nil {
		return Config{}, fmt.Errorf("load env file %q: %w", envFile, err)
	}

	port, err := strconv.Atoi(os.Getenv("QDRANT_GRPC_PORT"))
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf(
			"QDRANT_GRPC_PORT must be an integer between 1 and 65535",
		)

	}

	cfg := Config{
		GeminiAPIKey:     os.Getenv("GEMINI_API_KEY"),
		DocsRoot:         os.Getenv("RAG_DOCS_ROOT"),
		QdrantHost:       os.Getenv("QDRANT_HOST"),
		QdrantPort:       port,
		QdrantCollection: os.Getenv("QDRANT_COLLECTION"),
		GenerationModel:  os.Getenv("GEMINI_GENERATION_MODEL"),
	}

	if strings.TrimSpace(cfg.GeminiAPIKey) == "" {
		return Config{}, fmt.Errorf("GEMINI_API_KEY is required")
	}

	cfg.EmbeddingModel = strings.TrimPrefix(strings.TrimSpace(os.Getenv("GEMINI_EMBEDDING_MODEL")), "models/")
	if cfg.EmbeddingModel != "gemini-embedding-2" {
		return Config{}, fmt.Errorf("GEMINI_EMBEDDING_MODEL must be gemini-embedding-2, got %q", cfg.EmbeddingModel)
	}

	dimensions, err := strconv.Atoi(
		os.Getenv("GEMINI_EMBEDDING_DIMENSIONS"),
	)
	if err != nil || dimensions < 128 || dimensions > 3072 {
		return Config{}, fmt.Errorf(
			"GEMINI_EMBEDDING_DIMENSIONS must be between 128 and 3072",
		)
	}
	cfg.EmbeddingDimensions = dimensions

	return cfg, nil
}
