package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"github.com/parinyadagon/document-rag-system/backend/internal/ai"
	"github.com/parinyadagon/document-rag-system/backend/internal/bootstrap"
	"github.com/parinyadagon/document-rag-system/backend/internal/httpapi"
	"github.com/parinyadagon/document-rag-system/backend/internal/postgres"
	"github.com/parinyadagon/document-rag-system/backend/internal/qdrant"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
	"github.com/parinyadagon/document-rag-system/backend/migrations"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := bootstrap.LoadConfig()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := postgres.Open(ctx, cfg.DatabaseURL())
	if err != nil {
		return err
	}
	defer db.Close()

	if err := migrations.Up(ctx, db.DB); err != nil {
		return err
	}

	app := echo.New()
	app.Use(middleware.RequestLogger())
	app.Use(middleware.Recover())

	app.GET("/api/health", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, []string{})
	})

	embedder, err := ai.NewGeminiEmbedder(ctx, os.Getenv("GEMINI_API_KEY"))
	if err != nil {
		return err
	}

	vectorIndex, err := qdrant.Open(ctx, "127.0.0.1", 6334)
	if err != nil {
		return err
	}
	defer vectorIndex.Close()

	httpapi.RegisterKnowledgeBaseRoutes(app, db)
	httpapi.RegisterDocumentRoutes(app, db, embedder, vectorIndex)

	answerer, err := ai.NewADKAnswerer(
		ctx,
		os.Getenv("GEMINI_API_KEY"),
		os.Getenv("GEMINI_MODEL"),
	)
	if err != nil {
		return err
	}

	httpapi.RegisterQuestionRoutes(app, &rag.Service{
		ListReadyDocuments: postgres.DocumentStore{DB: db}.ListReadyDocuments,
		EmbedQuestion:      embedder.EmbedQuestion,
		SearchChunks:       vectorIndex.SearchChunks,
		GenerateAnswer:     answerer.GenerateAnswer,
	})

	log.Fatal(app.Start("127.0.0.1:8080"))

	return nil
}
