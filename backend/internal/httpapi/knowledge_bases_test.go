package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v5"
	"github.com/parinyadagon/document-rag-system/backend/internal/postgres"
	"github.com/parinyadagon/document-rag-system/backend/migrations"
	"github.com/testcontainers/testcontainers-go"
	pgcontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func testDatabase(t *testing.T) *sqlx.DB {
	t.Helper()
	ctx := t.Context()

	container, err := pgcontainer.Run(ctx, "postgres:17",
		pgcontainer.WithDatabase("rag_test"),
		pgcontainer.WithUsername("rag"),
		pgcontainer.WithPassword("rag_test"),
		pgcontainer.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("start PostgreSQL: %v", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}

	db, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestCreateThenListKnowledgeBase(t *testing.T) {
	db := testDatabase(t)
	if err := migrations.Up(t.Context(), db.DB); err != nil {
		t.Fatal(err)
	}

	app := echo.New()
	RegisterKnowledgeBaseRoutes(app, db)

	postReq := httptest.NewRequest(
		http.MethodPost, "/api/knowledge-bases", strings.NewReader(`{"name": " คู่มือ API "}`),
	)
	postReq.Header.Set("Content-Type", "application/json")
	postRes := httptest.NewRecorder()
	app.ServeHTTP(postRes, postReq)

	if postRes.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201, body = %s", postRes.Code, postRes.Body)
	}
	var created KnowledgeBase
	if err := json.Unmarshal(postRes.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.Name != "คู่มือ API" {
		t.Fatalf("unexpected knowledge base: %+v", created)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/knowledge-bases", nil)
	getRes := httptest.NewRecorder()
	app.ServeHTTP(getRes, getReq)

	if getRes.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200, body = %s", getRes.Code, getRes.Body)
	}
	var knowledgeBases []KnowledgeBase
	if err := json.Unmarshal(getRes.Body.Bytes(), &knowledgeBases); err != nil {
		t.Fatal(err)
	}
	if len(knowledgeBases) != 1 || knowledgeBases[0].ID != created.ID || knowledgeBases[0].Name != created.Name {
		t.Fatalf("GET knowledge bases = %+v, want only %+v", knowledgeBases, created)
	}

}
