package rag

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("read PDF %q: %w", path, err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read PDF %q: %w", path, err)
	}

	snapshot, err := os.CreateTemp("", "rag-*.pdf")
	if err != nil {
		return nil, fmt.Errorf("create snapshot for PDF %q: %w", path, err)
	}
	input := snapshot.Name()
	defer os.Remove(input)

	_, writeErr := snapshot.Write(data)
	closeErr := snapshot.Close()

	if writeErr != nil {
		return nil, fmt.Errorf("write snapshot for PDF %q: %w", path, writeErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("close snapshot for PDF %q: %w", path, closeErr)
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
	pageCount, err := readPDFPageCount(ctx, input)
	if err != nil {
		return nil, err
	}
	if len(pages) != pageCount {
		return nil, fmt.Errorf("PDF %q: pdftotext returned %d pages, pfdinfo reported %d",
			path, len(pages), pageCount)
	}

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

func readPDFPageCount(ctx context.Context, path string) (int, error) {
	output, err := exec.CommandContext(ctx, "pdfinfo", path).Output()
	if err != nil {
		return 0, fmt.Errorf("read page count for PDF %q: %w:", path, err)
	}

	for _, line := range strings.Split(string(output), "\n") {
		value, found := strings.CutPrefix(line, "Pages:")
		if !found {
			continue
		}

		value = strings.TrimSpace(value)
		count, err := strconv.Atoi(value)
		if err != nil || count < 1 {
			return 0, fmt.Errorf("PDF %q has an invalid page count %q", path, value)
		}
		return count, nil
	}

	return 0, fmt.Errorf("pdfinfo did not report a page count for PDF %q", path)
}
