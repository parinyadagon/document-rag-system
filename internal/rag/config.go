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
}

func LoadConfig(envFile string) (Config, error) {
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
	}

	if strings.TrimSpace(cfg.GeminiAPIKey) == "" {
		return Config{}, fmt.Errorf("GEMINI_API_KEY is required")
	}

	return cfg, nil
}
