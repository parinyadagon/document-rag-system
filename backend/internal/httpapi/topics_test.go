package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/parinyadagon/document-rag-system/backend/internal/postgres"
	"github.com/parinyadagon/document-rag-system/backend/migrations"
	"github.com/testcontainers/testcontainers-go"
	pgcontainer "github.com/testcontainers/testcontainers-go/modules/postgres"
)

func TestCreateThenListTopic(t *testing.T) {
	ctx := t.Context()

	container, err := pgcontainer.Run(ctx, "postgres:17",
		pgcontainer.WithDatabase("rag_test"),
		pgcontainer.WithUsername("rag"),
		pgcontainer.WithPassword("rag_test"),
		pgcontainer.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("start PostgresSQL: %v", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}

	db, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := migrations.Up(ctx, db.DB); err != nil {
		t.Fatal(err)
	}

	app := echo.New()
	RegisterTopicRoutes(app, db)

	postReq := httptest.NewRequest(
		http.MethodPost, "/api/topics", strings.NewReader(`{"name": " คู่มือ API "}`),
	)
	postReq.Header.Set("Content-Type", "application/json")
	postRes := httptest.NewRecorder()
	app.ServeHTTP(postRes, postReq)

	if postRes.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, want 201, body = %s", postRes.Code, postRes.Body)
	}
	var created Topic
	if err := json.Unmarshal(postRes.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.Name != "คู่มือ API" {
		t.Fatalf("unexpected topic: %v+v", created)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/topics", nil)
	getRes := httptest.NewRecorder()
	app.ServeHTTP(getRes, getReq)

	if getRes.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200, body = %s", getRes.Code, getRes.Body)
	}
	var topics []Topic
	if err := json.Unmarshal(getRes.Body.Bytes(), &topics); err != nil {
		t.Fatal(err)
	}
	if len(topics) != 1 || topics[0].ID != created.ID || topics[0].Name != created.Name {
		t.Fatalf("GET topics = %+v, want only %+v", topics, created)
	}

}
