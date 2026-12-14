package httpapi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v5"
	"github.com/parinyadagon/document-rag-system/backend/internal/ai"
	"github.com/parinyadagon/document-rag-system/backend/internal/markdown"
	"github.com/parinyadagon/document-rag-system/backend/internal/qdrant"
)

type Topic struct {
	ID        string    `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

func RegisterTopicRoutes(app *echo.Echo, db *sqlx.DB) {
	app.GET("/api/topics", func(c *echo.Context) error {
		topics := []Topic{}
		err := db.SelectContext(c.Request().Context(), &topics, `
			SELECT id::text AS id, name, created_at
			FROM topics
			ORDER BY created_at DESC, id DESC
		`)
		if err != nil {
			return fmt.Errorf("list topics: %w", err)
		}

		return c.JSON(http.StatusOK, topics)
	})

	app.POST("/api/topics", func(c *echo.Context) error {
		var input struct {
			Name string `json:"name"`
		}
		if err := c.Bind(&input); err != nil {
			return err
		}

		name := strings.TrimSpace(input.Name)
		if name == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "name is required")
		}

		var topic Topic
		err := db.GetContext(c.Request().Context(), &topic, `
			INSERT INTO topics (name)
			VALUES ($1)
			RETURNING id::text AS id, name, created_at
		`, name)
		if err != nil {
			return fmt.Errorf("create topic: %w", err)
		}

		return c.JSON(http.StatusCreated, topic)
	})

}

func RegisterDocumentRoutes(app *echo.Echo, db *sqlx.DB, embedder *ai.GeminiEmbedder, vectorIndex *qdrant.Index) {
	app.POST("/api/topics/:topic_id/documents", func(c *echo.Context) error {
		ctx := c.Request().Context()
		id, err := uuid.Parse(c.Param("topic_id"))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "topic id is required")
		}

		var topic Topic
		err = db.GetContext(ctx, &topic, `
			SELECT id::text AS id, name, created_at
			FROM topics
			WHERE id = $1
			`, id)
		if errors.Is(err, sql.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "topic not found")
		}
		if err != nil {
			return fmt.Errorf("find topic: %w", err)
		}

		file, err := c.FormFile("file")
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "MD file required")
		}
		if !strings.EqualFold(filepath.Ext(file.Filename), ".md") {
			return echo.NewHTTPError(http.StatusBadRequest, "file must be .md")
		}

		src, err := file.Open()
		if err != nil {
			return fmt.Errorf("open uploaded file: %w", err)
		}
		defer src.Close()

		const maxMarkdownBytes = 1 << 20
		content, err := io.ReadAll(io.LimitReader(src, maxMarkdownBytes+1))
		if err != nil {
			return fmt.Errorf("read uploaded file: %w", err)
		}
		if len(content) > maxMarkdownBytes {
			return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "file exceeds 1 MiB")
		}
		if !utf8.Valid(content) || strings.TrimSpace(string(content)) == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "file must contain UTF-8 text")
		}

		documentID := uuid.NewString()
		storagePath := filepath.Join("..", "data", "uploads", documentID+".md")

		_, err = db.ExecContext(ctx, `
			INSERT INTO documents (id, topic_id, original_name, storage_path)
			VALUES ($1, $2, $3, $4)
		`, documentID, topic.ID, file.Filename, storagePath)
		if err != nil {
			return fmt.Errorf("create document: %w", err)
		}

		failDocument := func(cause error) error {
			updateCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
			defer cancel()
			_, statusErr := db.ExecContext(updateCtx, `
				UPDATE documents
				SET status = 'failed', updated_at = now()
				WHERE id = $1
			`, documentID)

			return errors.Join(cause, statusErr)
		}

		if err := saveMarkdown(storagePath, content); err != nil {
			return errors.Join(fmt.Errorf("save markdown: %w", err), err)
		}

		chunks := markdown.ChunkMarkdown(content, 1200)
		embedded, err := embedder.EmbedChunk(ctx, chunks)
		if err != nil {
			return failDocument(err)
		}

		if err := vectorIndex.UpsertChunks(ctx, documentID, embedded); err != nil {
			return failDocument(err)
		}

		var readyID string
		err = db.GetContext(ctx, &readyID, `
			UPDATE documents
			SET status = 'ready', updated_at = now()
			WHERE id = $1 AND status = 'processing'
			RETURNING id::text
		`, documentID)
		if err != nil {
			return failDocument(fmt.Errorf("mark document ready: %w", err))
		}

		return c.JSON(http.StatusOK, map[string]any{
			"id":               readyID,
			"status":           "ready",
			"chunk_count":      len(chunks),
			"embedding_count":  len(embedded),
			"vector_dimension": len(embedded[0].Vector),
		})
	})

	app.GET("/api/topics/:topic_id/documents", func(c *echo.Context) error {
		ctx := c.Request().Context()

		topicID, err := uuid.Parse(c.Param("topic_id"))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid topic ID")
		}

		var exists bool
		if err := db.GetContext(ctx, &exists, `
			SELECT EXISTS (SELECT 1 FROM topics WHERE id = $1)
		`, topicID); err != nil {
			return fmt.Errorf("find topic: %w", err)
		}
		if !exists {
			return echo.NewHTTPError(http.StatusNotFound, "topic not found")
		}

		documents := []struct {
			ID           string `db:"id" json:"id"`
			OriginalName string `db:"original_name" json:"original_name"`
			Status       string `db:"status" json:"status"`
		}{}

		if err := db.SelectContext(ctx, &documents, `
			SELECT id::text AS id, original_name, status
			FROM documents
			WHERE topic_id = $1
			ORDER BY created_at DESC, id DESC
		`, topicID); err != nil {
			return fmt.Errorf("list documents: %w", err)
		}

		return c.JSON(http.StatusOK, documents)
	})
}

func saveMarkdown(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o75); err != nil {
		return err
	}

	tempPath := path + ".tmp"
	defer os.Remove(tempPath)

	if err := os.WriteFile(tempPath, content, 0o600); err != nil {
		return err
	}
	return os.Rename(tempPath, path)
}
