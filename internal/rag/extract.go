package rag

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type TextBlock struct {
	Text       string
	SourcePath string
	LineStart  int
	LineEnd    int
}

func ReadTextFile(path string) (TextBlock, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".txt":
	default:
		return TextBlock{}, fmt.Errorf("unsupported text file: %q", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return TextBlock{}, fmt.Errorf("read text file: %w", err)
	}
	if !utf8.Valid(data) {
		return TextBlock{}, fmt.Errorf("file %q is not valid UTF-8", path)
	}

	text := string(data)
	if strings.TrimSpace(text) == "" {
		return TextBlock{}, fmt.Errorf("file %q contains no text", path)
	}

	// A final newline ends the Last line without creating another line.
	lineEnd := strings.Count(strings.TrimSuffix(text, "\n"), "\n") + 1

	return TextBlock{
		Text:       text,
		SourcePath: path,
		LineStart:  1,
		LineEnd:    lineEnd,
	}, nil
}
