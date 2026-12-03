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

	lineEnd, lineNext := 0, 0
	// An LF can sit one rune past the limit when a CRLF starts at it.
	for i := min(maxChunkRunes+1, len(runes)-1); i > 0; i-- {
		if runes[i] != '\n' {
			continue
		}
		end := i
		if runes[i-1] == '\r' {
			end--
		}
		if end == 0 || end > maxChunkRunes {
			continue
		}

		blankEnd := i + 1
		if blankEnd < len(runes) && runes[blankEnd] == '\r' {
			blankEnd++
		}
		if blankEnd < len(runes) && runes[blankEnd] == '\n' {
			return end, blankEnd + 1
		}
		if lineNext == 0 {
			lineEnd, lineNext = end, i+1
		}
	}
	if lineNext > 0 {
		return lineEnd, lineNext
	}
	return maxChunkRunes, maxChunkRunes
}
