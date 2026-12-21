package httpapi

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
)

func RegisterQuestionRoutes(app *echo.Echo, service *rag.Service) {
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

		reply, err := service.Ask(ctx, knowledgeBaseID, input.Question)
		switch {
		case errors.Is(err, rag.ErrQuestionRequired):
			return echo.NewHTTPError(http.StatusBadRequest, "question is required")
		case errors.Is(err, rag.ErrKnowledgeBaseNotFound):
			return echo.NewHTTPError(http.StatusNotFound, "knowledge base not found")
		case errors.Is(err, rag.ErrNoReadyDocuments):
			return echo.NewHTTPError(http.StatusConflict, "knowledge_base_has_no_ready_documents")
		case err != nil:
			return err
		}

		return c.JSON(http.StatusOK, map[string]any{
			"knowledge_base_id": knowledgeBaseID.String(),
			"answers":           reply.Answers,
			"missing":           reply.Missing,
		})
	})
}
