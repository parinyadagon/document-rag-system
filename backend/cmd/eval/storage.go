package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/parinyadagon/document-rag-system/backend/internal/ai"
	"github.com/parinyadagon/document-rag-system/backend/internal/evaluation"
	"github.com/parinyadagon/document-rag-system/backend/internal/markdown"
	"github.com/parinyadagon/document-rag-system/backend/internal/postgres"
	"github.com/parinyadagon/document-rag-system/backend/internal/qdrant"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
	"github.com/parinyadagon/document-rag-system/backend/migrations"
	"github.com/testcontainers/testcontainers-go"
	pgcontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

type embedder interface {
	EmbedChunk(context.Context, []markdown.Chunk) ([]ai.EmbeddedChunk, error)
	EmbedQuestion(context.Context, string) ([]float32, error)
}

type answerer interface {
	GenerateAnswer(context.Context, string, []rag.EvidenceChunk) (rag.AnswerDraft, error)
}

// Both stores belong to this run. Never connect to the app's database or Qdrant collection.
func evaluate(ctx context.Context, out io.Writer, data evaluation.Dataset, report *evaluation.Report, embed embedder, model answerer) (err error) {
	fmt.Fprintln(out, "Starting temporary PostgreSQL and Qdrant containers...")
	pg, err := pgcontainer.Run(ctx, "postgres:17",
		pgcontainer.WithDatabase("rag_eval"), pgcontainer.WithUsername("eval"),
		pgcontainer.WithPassword(uuid.NewString()), pgcontainer.BasicWaitStrategies())
	if err != nil {
		return fmt.Errorf("start PostgreSQL: %w", err)
	}
	defer func() { err = errors.Join(err, testcontainers.TerminateContainer(pg)) }()
	dsn, err := pg.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return err
	}
	db, err := postgres.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := migrations.Up(ctx, db.DB); err != nil {
		return err
	}

	qd, err := testcontainers.Run(ctx, "qdrant/qdrant:v1.20.2",
		testcontainers.WithExposedPorts("6333/tcp", "6334/tcp"),
		testcontainers.WithWaitStrategy(wait.ForHTTP("/readyz").WithPort("6333/tcp")))
	if err != nil {
		return fmt.Errorf("start Qdrant: %w", err)
	}
	defer func() { err = errors.Join(err, testcontainers.TerminateContainer(qd)) }()
	host, err := qd.Host(ctx)
	if err != nil {
		return err
	}
	port, err := qd.MappedPort(ctx, "6334/tcp")
	if err != nil {
		return err
	}
	index, err := qdrant.Open(ctx, host, int(port.Num()))
	if err != nil {
		return err
	}
	defer index.Close()

	bases, err := prepare(ctx, out, data.Documents, db, index, embed)
	if err != nil {
		return err
	}
	service := &rag.Service{
		ListReadyDocuments: postgres.DocumentStore{DB: db}.ListReadyDocuments,
		EmbedQuestion:      embed.EmbedQuestion,
		SearchChunks:       index.SearchChunks,
		GenerateAnswer:     model.GenerateAnswer,
	}
	return report.Run(ctx, out, data.Cases, bases, service)
}

func prepare(ctx context.Context, out io.Writer, docs []evaluation.Document, db *sqlx.DB, index *qdrant.Index, embed embedder) (map[string]evaluation.KnowledgeBase, error) {
	bases := make(map[string]evaluation.KnowledgeBase)
	for _, doc := range docs {
		kb := doc.KnowledgeBase
		if _, ok := bases[kb]; !ok {
			var id uuid.UUID
			if err := db.GetContext(ctx, &id, "INSERT INTO knowledge_bases (name) VALUES ($1) RETURNING id", kb); err != nil {
				return nil, fmt.Errorf("create %s: %w", kb, err)
			}
			bases[kb] = evaluation.KnowledgeBase{ID: id, DocumentIDs: make(map[string]bool)}
		}
		path := "documents/" + kb + "/" + doc.FileName
		fmt.Fprintf(out, "Indexing %s (%d chunks)\n", path, len(doc.Chunks))
		vectors, err := embed.EmbedChunk(ctx, doc.Chunks)
		if err != nil {
			return nil, fmt.Errorf("embed %s: %w", path, err)
		}
		if len(vectors) != len(doc.Chunks) {
			return nil, fmt.Errorf("%s: received %d embeddings for %d chunks", path, len(vectors), len(doc.Chunks))
		}
		id := uuid.NewString()
		if err := index.UpsertChunks(ctx, id, vectors); err != nil {
			return nil, fmt.Errorf("index %s: %w", path, err)
		}
		_, err = db.ExecContext(ctx, `
			INSERT INTO documents (id, knowledge_base_id, original_name, storage_path, status)
			VALUES ($1, $2, $3, $4, 'ready')
		`, id, bases[kb].ID, doc.FileName, path)
		if err != nil {
			return nil, fmt.Errorf("register %s: %w", path, err)
		}
		bases[kb].DocumentIDs[id] = true
	}
	return bases, nil
}
