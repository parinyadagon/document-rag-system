package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v5"
	"github.com/parinyadagon/document-rag-system/backend/internal/ai"

	qd "github.com/qdrant/go-client/qdrant"
)

type readyDocument struct {
	ID           string `db:"id"`
	OriginalName string `db:"original_name"`
}

func RegisterQuestionRoutes(
	app *echo.Echo,
	db *sqlx.DB,
	embedQuestion func(context.Context, string) ([]float32, error),
	searchChunks func(context.Context, []float32, []string) ([]*qd.ScoredPoint, error),
	answer func(context.Context, string, []ai.EvidenceChunk) (ai.AnswerResponse, error),
) {
	app.POST("/api/knowledge-bases/:knowledge_base_id/questions", func(c *echo.Context) error {
		ctx := c.Request().Context()

		knowledgeBaseID, err := uuid.Parse(c.Param("knowledge_base_id"))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid knowledge base ID")
		}

		var input struct {
			Question string `json:"question"`
		}
		if err := c.Bind(&input); err != nil {
			return err
		}
		question := strings.TrimSpace(input.Question)
		if question == "" {
			return echo.NewHTTPError(http.StatusBadRequest, "question is required")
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

		var documents []readyDocument
		if err := db.SelectContext(ctx, &documents, `
			SELECT id::text AS id, original_name
			FROM documents
			WHERE knowledge_base_id = $1 AND status = 'ready'
		`, knowledgeBaseID); err != nil {
			return fmt.Errorf("list ready documents: %w", err)
		}
		if len(documents) == 0 {
			return echo.NewHTTPError(http.StatusConflict, "knowledge_base_has_no_ready_documents")
		}

		documentIDs := make([]string, 0, len(documents))
		fileNames := make(map[string]string, len(documents))
		for _, doc := range documents {
			documentIDs = append(documentIDs, doc.ID)
			fileNames[doc.ID] = doc.OriginalName
		}

		vector, err := embedQuestion(ctx, question)
		if err != nil {
			return fmt.Errorf("embed question: %w", err)
		}
		points, err := searchChunks(ctx, vector, documentIDs)
		if err != nil {
			return fmt.Errorf("search chunks: %w", err)
		}

		chunks := make([]ai.EvidenceChunk, 0, len(points))
		for _, point := range points {
			payload := point.GetPayload()
			documentID := payload["document_id"].GetStringValue()
			fileName, allowed := fileNames[documentID]
			chunkID := point.GetId().GetUuid()
			if !allowed || chunkID == "" {
				return fmt.Errorf("invalid search result for knowledge base %s", knowledgeBaseID)
			}

			chunks = append(chunks, ai.EvidenceChunk{
				ChunkSource: ai.ChunkSource{
					ChunkID:     chunkID,
					DocumentID:  documentID,
					FileName:    fileName,
					HeadingPath: payload["heading_path"].GetStringValue(),
				},
				Text: payload["text"].GetStringValue(),
			})
		}

		reply, err := answer(ctx, question, chunks)
		if err != nil {
			return fmt.Errorf("answer question: %w", err)
		}

		return c.JSON(http.StatusOK, map[string]any{
			"knowledge_base_id": knowledgeBaseID.String(),
			"answers":           reply.Answers,
			"missing":           reply.Missing,
		})
	})

}
