package rag

import "strings"

func appendMarkdownChunks(chunks []Chunk, chunk Chunk) []Chunk {
	runes := []rune(chunk.Text)
	if len(runes) <= maxChunkRunes {
		return append(chunks, chunk)
	}

	line := chunk.LineStart
	for len(runes) > 0 {
		end, next := markdownChunkBoundary(runes)
		text := string(runes[:end])
		if strings.TrimSpace(text) != "" {
			chunk.Text = text
			chunk.LineStart = line
			chunk.LineEnd = line + strings.Count(strings.TrimSuffix(text, "\n"), "\n")
			chunks = append(chunks, chunk)
		}
		if next == end && next < len(runes) {
			next = max(1, next-chunkOverlapRunes)
		}
		line += strings.Count(string(runes[:next]), "\n")
		runes = runes[next:]
	}
	return chunks
}

func markdownChunkBoundary(runes []rune) (end, next int) {
	if len(runes) <= maxChunkRunes {
		return len(runes), len(runes)
	}

	lineBreak := 0
	for i := maxChunkRunes; i > 0; i-- {
		if runes[i] != '\n' {
			continue
		}
		if i+1 < len(runes) && runes[i+1] == '\n' {
			return i, i + 2
		}
		if lineBreak == 0 {
			lineBreak = i
		}
	}
	if lineBreak > 0 {
		return lineBreak, lineBreak + 1
	}
	return maxChunkRunes, maxChunkRunes
}
