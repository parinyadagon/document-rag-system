package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/parinyadagon/document-rag-system/internal/config"
	"github.com/parinyadagon/document-rag-system/internal/rag"
)

func TestIngestReportsMissingMarkdownFile(t *testing.T) {
	root := t.TempDir()
	t.Setenv("RAG_STATE_DIR", filepath.Join(root, "state"))
	file := filepath.Join(root, "missing.md")
	cmd := newIngestCommand(&config.Config{
		DocsRoot:         root,
		QdrantCollection: "rag_markdown_trial",
		QdrantHost:       "127.0.0.1",
		QdrantPort:       1,
	})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{file})
	if err := cmd.Execute(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("ingest missing Markdown file: got %v, want file-not-found error", err)
	}
}

func TestIngestRejectsManifestForDifferentIndex(t *testing.T) {
	root := t.TempDir()
	stateDir := filepath.Join(root, "state")
	t.Setenv("RAG_STATE_DIR", stateDir)
	file := filepath.Join(root, "guide.md")
	if err := os.WriteFile(file, []byte("# Setup guide"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		DocsRoot:            root,
		QdrantCollection:    "rag_markdown_trial",
		EmbeddingModel:      "gemini-embedding-2",
		EmbeddingDimensions: 3072,
	}
	if err := rag.SaveManifest(filepath.Join(stateDir, "manifest.json"), rag.Manifest{
		DocsRoot:       root,
		Collection:     cfg.QdrantCollection,
		IndexSignature: "different-index",
		Files:          map[string]rag.ManifestEntry{},
	}); err != nil {
		t.Fatal(err)
	}

	cmd := newIngestCommand(&cfg)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{file})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "does not match docs root, collection, or index settings") {
		t.Fatalf("ingest with mismatched index signature: got %v", err)
	}
}

func TestIngestInspectPDFReportsBlankPage(t *testing.T) {
	t.Setenv("QDRANT_GRPC_PORT", "invalid")
	t.Setenv("GEMINI_API_KEY", "")

	envFile := filepath.Join(t.TempDir(), "missing.env")
	fixture := filepath.Join("..", "..", "internal", "rag", "testdata", "blank-middle-page.pdf")

	var output bytes.Buffer
	cmd := newRootCommand()
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"--env-file", envFile, "ingest", "--inspect", fixture})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	beforePage3, page3, found := strings.Cut(output.String(), "\nPage 3\n")
	if !strings.Contains(beforePage3, "(3 pages)") || !strings.Contains(beforePage3, "Page 2 (no extractable text)") {
		t.Errorf("expected a three-page PDF with page 2 reported as blank: %s", output.String())
	}
	if !found || !strings.Contains(page3, "Manchester City ไม่ได้จุดโทษ") {
		t.Errorf("expected the text to appear on page 3: %s", output.String())
	}
}

func TestIngestInspectMarkdownReportsLineRange(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setup.md")
	const text = "# ตั้งค่าระบบ\n\nDefault timeout is 30 seconds.\n"
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	cmd := newRootCommand()
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"ingest", "--inspect", path})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	want := path + "\nLines 1-3\n\n" + text
	if got := output.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
