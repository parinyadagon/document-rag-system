package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/labstack/echo/v5"
	"github.com/parinyadagon/document-rag-system/backend/internal/postgres"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
	"github.com/parinyadagon/document-rag-system/backend/migrations"
)

func TestKnowledgeBaseSchema(t *testing.T) {
	db := testDatabase(t)
	ctx := t.Context()
	if err := migrations.Up(ctx, db.DB); err != nil {
		t.Fatal(err)
	}

	db.MustExec(`INSERT INTO knowledge_bases (name) VALUES ('A')`)
	db.MustExec(`INSERT INTO documents (knowledge_base_id, original_name, storage_path)
		SELECT id, 'setup.md', 'a/setup.md' FROM knowledge_bases`)
	if err := migrations.Up(ctx, db.DB); err != nil {
		t.Fatal(err)
	}

	var count int
	if err := db.Get(&count, `SELECT count(*) FROM documents d
		JOIN knowledge_bases k ON k.id = d.knowledge_base_id
		WHERE k.name = 'A' AND d.storage_path = 'a/setup.md'`); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("got %d documents after repeated migration, want 1", count)
	}

	_, err := db.Exec(`INSERT INTO documents (knowledge_base_id, original_name, storage_path)
		VALUES (gen_random_uuid(), 'orphan.md', 'orphan.md')`)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" || pgErr.ConstraintName != "documents_knowledge_base_id_fkey" {
		t.Fatalf("expected foreign key violation, got %v", err)
	}
}

func TestKnowledgeBaseRoutes(t *testing.T) {
	db := testDatabase(t)
	if err := migrations.Up(t.Context(), db.DB); err != nil {
		t.Fatal(err)
	}
	a, b, empty := uuid.NewString(), uuid.NewString(), uuid.NewString()
	ready, other := uuid.NewString(), uuid.NewString()
	db.MustExec(`INSERT INTO knowledge_bases (id,name) VALUES ($1,'A'), ($2,'B'), ($3,'Empty')`, a, b, empty)
	db.MustExec(`INSERT INTO documents (id, knowledge_base_id, original_name, storage_path, status) VALUES
        ($1,$2,'setup.md','a.md','ready'), ($3,$4,'setup.md','b.md','ready'),
        (gen_random_uuid(),$2,'pending.md','pending.md','processing'),
        (gen_random_uuid(),$2,'failed.md','failed.md','failed')`, ready, a, other, b)

	app := echo.New()
	RegisterKnowledgeBaseRoutes(app, db)
	RegisterDocumentRoutes(app, db, nil, nil)
	resultID := ready
	chunkID := uuid.NewString()
	RegisterQuestionRoutes(app, &rag.Service{
		ListReadyDocuments: postgres.DocumentStore{DB: db}.ListReadyDocuments,
		EmbedQuestion:      func(context.Context, string) ([]float32, error) { return []float32{1}, nil },
		SearchChunks: func(_ context.Context, _ []float32, ids []string) ([]rag.EvidenceChunk, error) {
			if len(ids) != 1 || ids[0] != ready {
				t.Fatalf("wrong search scope: %v", ids)
			}
			return []rag.EvidenceChunk{{
				ChunkSource: rag.ChunkSource{ChunkID: chunkID, DocumentID: resultID, HeadingPath: "Setup"},
				Text:        "Private retrieved text",
			}}, nil
		},
		GenerateAnswer: func(_ context.Context, _ string, chunks []rag.EvidenceChunk) (rag.AnswerDraft, error) {
			if len(chunks) != 1 || chunks[0].DocumentID != ready || chunks[0].FileName != "setup.md" {
				t.Fatalf("unexpected evidence: %+v", chunks)
			}
			return rag.AnswerDraft{
				Answers: []rag.DraftPart{{Text: "Example", ChunkIDs: []string{chunkID}}},
			}, nil
		},
	})

	request := func(method, path string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(`{"question":"Which version?"}`))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		app.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.Code, status, res.Body)
		}
		return res.Body.String()
	}
	for _, path := range []string{"/api/topics", "/api/topics/" + a + "/documents"} {
		request("GET", path, 404)
		request("POST", path, 404)
	}
	request("POST", "/api/topics/"+a+"/questions", 404)
	const root = "/api/knowledge-bases/"
	request("POST", root+"invalid/questions", 400)
	request("POST", root+uuid.NewString()+"/questions", 404)
	if body := request("POST", root+empty+"/questions", 409); !strings.Contains(body, "knowledge_base_has_no_ready_documents") {
		t.Fatal(body)
	}
	docs := request("GET", root+a+"/documents", 200)
	if !strings.Contains(docs, ready) || strings.Contains(docs, other) {
		t.Fatalf("wrong documents: %s", docs)
	}
	request("POST", root+a+"/documents", 400) // No multipart file.
	path := root + a + "/questions"
	body := request("POST", path, 200)
	var reply struct {
		ID      string           `json:"knowledge_base_id"`
		Answers []rag.AnswerPart `json:"answers"`
		Missing []string         `json:"missing"`
	}
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&reply); err != nil {
		t.Fatal(err)
	}
	if reply.ID != a || len(reply.Answers) != 1 || reply.Answers[0].Text != "Example" || reply.Missing == nil || len(reply.Missing) != 0 {
		t.Fatalf("unexpected reply: %s", body)
	}
	want := rag.ChunkSource{ChunkID: chunkID, DocumentID: ready, FileName: "setup.md", HeadingPath: "Setup"}
	if sources := reply.Answers[0].Sources; len(sources) != 1 || sources[0] != want {
		t.Fatalf("unexpected sources: %+v", sources)
	}
	resultID = other
	request("POST", path, 500)
}
