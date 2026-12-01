package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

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
