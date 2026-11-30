package rag

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadTextFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "setup.md")
	text := "# ตั้งค่า\r\n\r\nDefault timeout is 30 seconds.\r\n"
	if err := os.WriteFile(path, []byte(text), 0600); err != nil {
		t.Fatal(err)
	}

	got, err := ReadTextFile(path)
	if err != nil {
		t.Fatal(err)
	}

	want := TextBlock{Text: text, SourcePath: path, LineStart: 1, LineEnd: 3}
	if got != want {
		t.Errorf("got %+v, want %+v", got, err)
	}
}

func TestReadTextFileInvalidUTF8(t *testing.T) {
	path := filepath.Join(t.TempDir(), "invalid.txt")
	if err := os.WriteFile(path, []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}

	_, err := ReadTextFile(path)
	if err == nil || !strings.Contains(err.Error(), "UTF-8") {
		t.Fatalf("expected UTF-8 error, got %v", err)
	}

}
