package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"uuid"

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
	app.POST("/api/topics/:topic_id/questions", func(c *echo.Context) error {
		ctx := c.Request().Context()

		topicID, err := uuid.Parse(c.Param("topic_id"))
		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, "invalid topic ID")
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
			SELECT EXISTS (SELECT 1 FROM topics WHERE id = $1)
		`, topicID); err != nil {
			return fmt.Errorf("find topic: %w", err)
		}
		if !exists {
			return echo.NewHTTPError(http.StatusNotFound, "topic not found")
		}

		var documents []readyDocument
		if err := db.SelectContext(ctx, &documents, `
			SELECT id::text AS id, original_name
			FROM documents
			WHERE topic_id = $1 AND status = 'ready'
		`, topicID); err != nil {
			return fmt.Errorf("list ready documents: %w", err)
		}
		if len(documents) == 0 {
			return echo.NewHTTPError(http.StatusConflict, "topic_has_no_ready_documents")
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
				return fmt.Errorf("invalid search result for topic %s", topicID)
			}

			chunks = append(chunks, ai.EvidenceChunk{
				ChunkID:     chunkID,
				DocumentID:  documentID,
				FileName:    fileName,
				HeadingPath: payload["heading_path"].GetStringValue(),
				Text:        payload["text"].GetStringValue(),
			})
		}

		reply, err := answer(ctx, question, chunks)
		if err != nil {
			return fmt.Errorf("answer question: %w", err)
		}

		return c.JSON(http.StatusOK, map[string]any{
			"topic_id": topicID.String(),
			"answers":  reply.Answers,
			"missing":  reply.Missing,
		})
	})

}
