package rag

import (
	"strings"
)

type Chunk struct {
	Text       string
	SourcePath string
	LineStart  int
	LineEnd    int
	Page       int
}

const maxChunkRunes = 1500
const pdfChunkOverlapRunes = 200

func ChunkBlocks(blocks []TextBlock) []Chunk {
	var chunks []Chunk
	for _, block := range blocks {
		if strings.TrimSpace(block.Text) == "" {
			continue
		}

		chunk := Chunk{
			Text:       block.Text,
			SourcePath: block.SourcePath,
			LineStart:  block.LineStart,
			LineEnd:    block.LineEnd,
			Page:       block.Page,
		}
		if block.Page == 0 {
			chunks = appendMarkdownChunks(chunks, chunk)
			continue
		}

		runes := []rune(block.Text)
		for len(runes) > 0 {
			end, next := pdfChunkBoundary(runes)
			chunk.Text = string(runes[:end])
			chunks = append(chunks, chunk)

			if next == end && next < len(runes) {
				next = max(1, next-pdfChunkOverlapRunes)
			}

			runes = runes[next:]
		}
	}

	return chunks
}

func pdfChunkBoundary(runes []rune) (end, next int) {
	limit := min(len(runes), maxChunkRunes)
	if len(runes) <= maxChunkRunes {
		return limit, limit
	}

	for i := min(limit, len(runes)-2); i > 0; i-- {
		if runes[i] == '\n' && runes[i+1] == '\n' {
			return i, i + 2
		}
	}

	return limit, limit
}
