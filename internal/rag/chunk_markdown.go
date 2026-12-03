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
		line += strings.Count(string(runes[:next]), "\n")
		runes = runes[next:]
	}
	return chunks
}

func markdownChunkBoundary(runes []rune) (end, next int) {
	if len(runes) <= maxChunkRunes {
		return len(runes), len(runes)
	}

	for i := min(maxChunkRunes, len(runes)-2); i > 0; i-- {
		if runes[i] == '\n' && runes[i+1] == '\n' {
			return i, i + 2
		}
	}
	return maxChunkRunes, maxChunkRunes
}
