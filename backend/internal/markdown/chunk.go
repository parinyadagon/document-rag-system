package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

const (
	MaxChunkRunes    = 1200
	MaxDocumentBytes = 1 << 20
)

type Chunk struct {
	Text        string `json:"text"`
	HeadingPath string `json:"heading_path"`
}

func ChunkMarkdown(source []byte, maxRune int) []Chunk {
	if maxRune < 1 {
		return nil
	}

	source = bytes.TrimPrefix(source, []byte("\xef\xbb\xbf"))
	source = bytes.ReplaceAll(source, []byte("\r\n"), []byte("\n"))
	doc := goldmark.DefaultParser().Parse(text.NewReader(source))

	var chunks []Chunk
	var titles [6]string
	start := 0
	path := ""

	for node := doc.FirstChild(); node != nil; node = node.NextSibling() {
		heading, ok := node.(*ast.Heading)
		if !ok || heading.Lines().Len() == 0 {
			continue
		}

		lines := heading.Lines()
		title := strings.Join(strings.Fields(string(lines.Value(source))), "")
		if title == "" {
			continue
		}

		headingStart := bytes.LastIndexByte(source[:lines.At(0).Start], '\n') + 1
		chunks = appendSectionChunks(chunks, string(source[start:headingStart]), path, maxRune)
		start = headingStart

		titles[heading.Level-1] = title
		clear(titles[heading.Level:])

		var parts []string
		for _, part := range titles[:heading.Level] {
			if part != "" {
				parts = append(parts, part)
			}
		}
		path = strings.Join(parts, " > ")
	}

	return appendSectionChunks(chunks, string(source[start:]), path, maxRune)
}

func appendSectionChunks(chunks []Chunk, section, path string, maxRunes int) []Chunk {
	section = strings.TrimSpace(section)
	for section != "" {
		end := len(section)
		count := 0
		for offset := range section {
			if count == maxRunes {
				end = offset
				break
			}
			count++
		}

		if end < len(section) {
			if boundary := strings.LastIndex(section[:end], "\n\n"); boundary > 0 {
				end = boundary
			}
		}

		chunks = append(chunks, Chunk{
			Text:        strings.TrimSpace(section[:end]),
			HeadingPath: path,
		})
		section = strings.TrimSpace(section[end:])
	}
	return chunks
}
