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
)

type KnowledgeBase struct {
	ID        string    `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

func RegisterKnowledgeBaseRoutes(app *echo.Echo, db *sqlx.DB) {
	app.GET("/api/knowledge-bases", func(c *echo.Context) error {
		knowledgeBases := []KnowledgeBase{}
		err := db.SelectContext(c.Request().Context(), &knowledgeBases, `
			SELECT id::text AS id, name, created_at
			FROM knowledge_bases
			ORDER BY created_at DESC, id DESC
		`)
		if err != nil {
			return fmt.Errorf("list knowledge bases: %w", err)
		}

		return c.JSON(http.StatusOK, knowledgeBases)
	})

	app.POST("/api/knowledge-bases", func(c *echo.Context) error {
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

		var knowledgeBase KnowledgeBase
		err := db.GetContext(c.Request().Context(), &knowledgeBase, `
			INSERT INTO knowledge_bases (name)
			VALUES ($1)
			RETURNING id::text AS id, name, created_at
		`, name)
		if err != nil {
			return fmt.Errorf("create knowledge base: %w", err)
		}

		return c.JSON(http.StatusCreated, knowledgeBase)
	})

}

type chunkEmbedder interface {
	EmbedChunk(context.Context, []markdown.Chunk) ([]ai.EmbeddedChunk, error)
}

type chunkWriter interface {
	UpsertChunks(context.Context, string, []ai.EmbeddedChunk) error
}

func RegisterDocumentRoutes(app *echo.Echo, db *sqlx.DB, embedder chunkEmbedder, vectorIndex chunkWriter) {
	app.POST("/api/knowledge-bases/:knowledge_base_id/documents", func(c *echo.Context) error {
		ctx := c.Request().Context()
		id, err := uuid.Parse(c.Param("knowledge_base_id"))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "knowledge base ID is required")
		}

		var knowledgeBase KnowledgeBase
		err = db.GetContext(ctx, &knowledgeBase, `
			SELECT id::text AS id, name, created_at
			FROM knowledge_bases
			WHERE id = $1
			`, id)
		if errors.Is(err, sql.ErrNoRows) {
			return echo.NewHTTPError(http.StatusNotFound, "knowledge base not found")
		}
		if err != nil {
			return fmt.Errorf("find knowledge base: %w", err)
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

		content, err := io.ReadAll(io.LimitReader(src, markdown.MaxDocumentBytes+1))
		if err != nil {
			return fmt.Errorf("read uploaded file: %w", err)
		}
		if len(content) > markdown.MaxDocumentBytes {
			return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "file exceeds 1 MiB")
		}
		if !utf8.Valid(content) || strings.TrimSpace(string(content)) == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "file must contain UTF-8 text")
		}

		documentID := uuid.NewString()
		storagePath := filepath.Join("..", "data", "uploads", documentID+".md")

		_, err = db.ExecContext(ctx, `
			INSERT INTO documents (id, knowledge_base_id, original_name, storage_path)
			VALUES ($1, $2, $3, $4)
		`, documentID, knowledgeBase.ID, file.Filename, storagePath)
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
			return failDocument(fmt.Errorf("save markdown: %w", err))
		}

		chunks := markdown.ChunkMarkdown(content, markdown.MaxChunkRunes)
		embedded, err := embedder.EmbedChunk(ctx, chunks)
		if err != nil {
			return failDocument(err)
		}
		if len(embedded) == 0 || len(embedded) != len(chunks) {
			return failDocument(fmt.Errorf("received %d embeddings for %d chunks", len(embedded), len(chunks)))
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

	app.GET("/api/knowledge-bases/:knowledge_base_id/documents", func(c *echo.Context) error {
		ctx := c.Request().Context()

		knowledgeBaseID, err := uuid.Parse(c.Param("knowledge_base_id"))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid knowledge base ID")
		}

		var exists bool
		if err := db.GetContext(ctx, &exists, `
			SELECT EXISTS (SELECT 1 FROM knowledge_bases WHERE id = $1)
		`, knowledgeBaseID); err != nil {
			return fmt.Errorf("find knowledge base: %w", err)
		}
		if !exists {
			return echo.NewHTTPError(http.StatusNotFound, "knowledge base not found")
		}

		documents := []struct {
			ID           string `db:"id" json:"id"`
			OriginalName string `db:"original_name" json:"original_name"`
			Status       string `db:"status" json:"status"`
		}{}

		if err := db.SelectContext(ctx, &documents, `
			SELECT id::text AS id, original_name, status
			FROM documents
			WHERE knowledge_base_id = $1
			ORDER BY created_at DESC, id DESC
		`, knowledgeBaseID); err != nil {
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
