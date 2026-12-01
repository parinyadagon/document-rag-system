package main

import (
	"bytes"
	"os"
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
