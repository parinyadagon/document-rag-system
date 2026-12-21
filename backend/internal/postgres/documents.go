package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
)

type DocumentStore struct {
	DB *sqlx.DB
}

func (s DocumentStore) ListReadyDocuments(ctx context.Context, knowledgeBaseID uuid.UUID) ([]rag.ReadyDocument, error) {
	var exists bool
	if err := s.DB.GetContext(ctx, &exists, `
		SELECT EXISTS (SELECT 1 FROM knowledge_bases WHERE id = $1)
	`, knowledgeBaseID); err != nil {
		return nil, fmt.Errorf("find knowledge base: %w", err)
	}
	if !exists {
		return nil, rag.ErrKnowledgeBaseNotFound
	}

	var documents []rag.ReadyDocument
	if err := s.DB.SelectContext(ctx, &documents, `
		SELECT id::text AS id, original_name AS filename
		FROM documents
		WHERE knowledge_base_id = $1 AND status = 'ready'
	`, knowledgeBaseID); err != nil {
		return nil, fmt.Errorf("list ready documents: %w", err)
	}
	return documents, nil
}
