package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	"github.com/parinyadagon/document-rag-system/backend/internal/ai"
	"github.com/parinyadagon/document-rag-system/backend/internal/markdown"
	"github.com/parinyadagon/document-rag-system/backend/internal/postgres"
	"github.com/parinyadagon/document-rag-system/backend/internal/qdrant"
	"github.com/parinyadagon/document-rag-system/backend/migrations"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const uploadMarkdown = "# Setup\nInstall Go\n\n# Tests\nRun go test"

func testUploadIndex(t *testing.T) *qdrant.Index {
	t.Helper()
	ctx := t.Context()
	container, err := testcontainers.Run(ctx, "qdrant/qdrant:v1.20.2",
		testcontainers.WithExposedPorts("6333/tcp", "6334/tcp"),
		testcontainers.WithWaitStrategy(wait.ForHTTP("/readyz").WithPort("6333/tcp")),
	)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := container.MappedPort(ctx, "6334/tcp")
	if err != nil {
		t.Fatal(err)
	}
	index, err := qdrant.Open(ctx, host, int(port.Num()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { index.Close() })
	return index
}

type uploadEmbedder struct {
	err        error
	incomplete bool
}

func (e uploadEmbedder) EmbedChunk(_ context.Context, chunks []markdown.Chunk) ([]ai.EmbeddedChunk, error) {
	if e.err != nil {
		return nil, e.err
	}
	if e.incomplete {
		chunks = chunks[:1]
	}
	embedded := make([]ai.EmbeddedChunk, len(chunks))
	for i, chunk := range chunks {
		v := make([]float32, 768)
		v[0] = 1
		embedded[i] = ai.EmbeddedChunk{Chunk: chunk, Vector: v}
	}
	return embedded, nil
}

type partialWriter struct{ index *qdrant.Index }

func (w partialWriter) UpsertChunks(ctx context.Context, id string, chunks []ai.EmbeddedChunk) error {
	if err := w.index.UpsertChunks(ctx, id, chunks[:1]); err != nil {
		return err
	}
	return errors.New("simulated failure after first chunk")
}

func uploadDocument(t *testing.T, app *echo.Echo, path string) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "guide.md")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte(uploadMarkdown)); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res := httptest.NewRecorder()
	app.ServeHTTP(res, req)
	return res
}

func TestDocumentUpload(t *testing.T) {
	db := testDatabase(t)
	if err := migrations.Up(t.Context(), db.DB); err != nil {
		t.Fatal(err)
	}
	store := postgres.DocumentStore{DB: db}
	index := testUploadIndex(t)
	for _, tc := range []struct {
		name       string
		blockSave  bool
		embedder   chunkEmbedder
		writer     chunkWriter
		wantPoints int
		wantStatus string
	}{
		{name: "save failure", blockSave: true, wantStatus: "failed"},
		{name: "embedding failure", embedder: uploadEmbedder{err: errors.New("embedding failed")}, wantStatus: "failed"},
		{name: "incomplete embeddings", embedder: uploadEmbedder{incomplete: true}, writer: index, wantStatus: "failed"},
		{name: "partial Qdrant write", embedder: uploadEmbedder{}, writer: partialWriter{index}, wantPoints: 1, wantStatus: "failed"},
		{name: "complete upload", embedder: uploadEmbedder{}, writer: index, wantPoints: 2, wantStatus: "ready"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			backend := filepath.Join(root, "backend")
			if err := os.Mkdir(backend, 0700); err != nil {
				t.Fatal(err)
			}
			t.Chdir(backend)
			// A regular file blocks creation of ../data/uploads even with elevated permissions.
			if tc.blockSave {
				if err := os.WriteFile(filepath.Join(root, "data"), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}

			id := uuid.New()
			db.MustExec("INSERT INTO knowledge_bases (id, name) VALUES ($1, 'test')", id)
			app := echo.New()
			RegisterDocumentRoutes(app, db, tc.embedder, tc.writer)
			path := "/api/knowledge-bases/" + id.String() + "/documents"
			res := uploadDocument(t, app, path)
			wantCode := http.StatusInternalServerError
			if tc.wantStatus == "ready" {
				wantCode = http.StatusOK
			}
			if res.Code != wantCode {
				t.Errorf("upload returned %d, want %d: %s", res.Code, wantCode, res.Body)
			}

			list := httptest.NewRecorder()
			app.ServeHTTP(list, httptest.NewRequest(http.MethodGet, path, nil))
			type document struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			}
			var docs []document
			if err := json.Unmarshal(list.Body.Bytes(), &docs); err != nil {
				t.Fatal(err)
			}
			if list.Code != http.StatusOK || len(docs) != 1 || docs[0].Status != tc.wantStatus {
				t.Fatalf("expected one %s document, got %s", tc.wantStatus, list.Body)
			}
			if !tc.blockSave {
				saved, err := os.ReadFile(filepath.Join(root, "data", "uploads", docs[0].ID+".md"))
				if err != nil || string(saved) != uploadMarkdown {
					t.Fatalf("unexpected saved document: %q, err: %v", saved, err)
				}
			}
			// A partial write can leave real points in Qdrant. Only ready files may enter a search.
			query := make([]float32, 768)
			query[0] = 1
			points, err := index.SearchChunks(t.Context(), query, []string{docs[0].ID})
			if err != nil || len(points) != tc.wantPoints {
				t.Fatalf("got %d indexed chunks, want %d, err: %v", len(points), tc.wantPoints, err)
			}
			ready, err := store.ListReadyDocuments(t.Context(), id)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantStatus == "ready" {
				var reply document
				if err := json.Unmarshal(res.Body.Bytes(), &reply); err != nil {
					t.Fatal(err)
				}
				if reply != docs[0] {
					t.Fatalf("upload response does not match the document list: %s", res.Body)
				}
				if len(ready) != 1 || ready[0].ID != docs[0].ID {
					t.Fatalf("uploaded document not searchable: %v", ready)
				}
			} else if len(ready) != 0 {
				t.Fatalf("unexpected searchable documents: %v", ready)
			}
		})
	}
}
