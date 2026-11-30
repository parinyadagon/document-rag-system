package rag

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

type TextBlock struct {
	Text       string
	SourcePath string
	LineStart  int
	LineEnd    int
	Page       int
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

func ReadPDF(ctx context.Context, path string) ([]TextBlock, error) {
	input, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve PDF path %q: %w", path, err)
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "pdftotext",
		"-enc", "UTF-8", "-eol", "unix", input, "-",
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	output, err := cmd.Output()
	if err != nil {
		if detail := strings.TrimSpace(stderr.String()); detail != "" {
			return nil, fmt.Errorf("extract PDF %q; %w: %s", path, err, detail)
		}
		return nil, fmt.Errorf("extract PDF %q: %w", path, err)
	}

	pages := strings.Split(strings.TrimSuffix(string(output), "\f"), "\f")
	blocks := make([]TextBlock, 0, len(pages))
	hasText := false

	for i, page := range pages {
		text := strings.TrimSpace(page)
		if text != "" {
			hasText = true
		}
		blocks = append(blocks, TextBlock{
			Text:       text,
			SourcePath: path,
			Page:       i + 1,
		})
	}

	if !hasText {
		return nil, fmt.Errorf("PDF %q contains no extractable text", path)
	}

	return blocks, nil
}
