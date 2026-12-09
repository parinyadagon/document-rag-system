package rag

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

type TextBlock struct {
	Text       string
	SourcePath string
	LineStart  int
	LineEnd    int
	Page       int
}

func ReadTextFile(path string) (TextBlock, error) {
	block, _, err := readMarkdownFile(path, os.ReadFile)
	return block, err
}

func readMarkdownFile(path string, readFile func(string) ([]byte, error)) (TextBlock, []byte, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
	default:
		return TextBlock{}, nil, fmt.Errorf("unsupported text file: %q", path)
	}

	data, err := readFile(path)
	if err != nil {
		return TextBlock{}, nil, fmt.Errorf("read text file: %w", err)
	}
	if !utf8.Valid(data) {
		return TextBlock{}, nil, fmt.Errorf("file %q is not valid UTF-8", path)
	}

	text := string(data)
	if strings.TrimSpace(text) == "" {
		return TextBlock{}, nil, fmt.Errorf("file %q contains no text", path)
	}

	// A final newline ends the last line without creating another line.
	lineEnd := strings.Count(strings.TrimSuffix(text, "\n"), "\n") + 1

	return TextBlock{
		Text:       text,
		SourcePath: path,
		LineStart:  1,
		LineEnd:    lineEnd,
	}, data, nil
}

func ReadPDF(ctx context.Context, path string) ([]TextBlock, error) {
	blocks, _, err := readPDFFile(ctx, path, os.ReadFile)
	return blocks, err
}

func readPDFFile(ctx context.Context, path string, readFile func(string) ([]byte, error)) ([]TextBlock, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := ctx.Err(); err != nil {
		return nil, nil, fmt.Errorf("read PDF %q: %w", path, err)
	}
	data, err := readFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read PDF %q: %w", path, err)
	}

	blocks, err := extractPDF(ctx, path, data)
	if err != nil {
		return nil, nil, fmt.Errorf("read PDF %q: %w", path, err)
	}
	return blocks, data, nil
}

func extractPDF(ctx context.Context, path string, data []byte) (blocks []TextBlock, err error) {
	currentPage := 0
	defer func() {
		if cause := recover(); cause != nil {
			blocks = nil
			if ctxErr := ctx.Err(); ctxErr != nil {
				err = ctxErr
			} else if currentPage > 0 {
				err = fmt.Errorf("page %d: malformed PDF: %v", currentPage, cause)
			} else {
				err = fmt.Errorf("malformed PDF: %v", cause)
			}
		}
	}()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, err
	}

	return readPDFPages(ctx, path, reader.NumPage(), func(pageNumber int) (string, error) {
		currentPage = pageNumber
		page := reader.Page(pageNumber)
		if page.V.IsNull() {
			return "", errors.New("page is missing from the PDF")
		}
		return readPDFPageText(page), nil
	})
}

// readPDFPageText decodes text operands with the active font. Line breaks
// are written directly because a font can map byte 0x0A to a glyph.
func readPDFPageText(page pdf.Page) string {
	contents := page.V.Key("Contents")
	if contents.IsNull() {
		return ""
	}

	var text strings.Builder
	fonts := make(map[string]pdf.TextEncoding)
	var encoding pdf.TextEncoding
	writeText := func(value pdf.Value) {
		raw := value.RawString()
		if encoding != nil {
			raw = encoding.Decode(raw)
		}
		text.WriteString(raw)
	}

	pdf.Interpret(contents, func(operands *pdf.Stack, op string) {
		switch op {
		case "BT", "T*":
			text.WriteByte('\n')
		case "Tf":
			if operands.Len() != 2 {
				panic("invalid PDF font operands")
			}
			operands.Pop() // font size
			name := operands.Pop().Name()
			if _, ok := fonts[name]; !ok {
				font := page.Font(name)
				if !font.V.IsNull() {
					fonts[name] = font.Encoder()
				} else {
					fonts[name] = nil
				}
			}
			encoding = fonts[name]
		case "Tj", "'", "\"":
			value := operands.Pop()
			if value.Kind() != pdf.String {
				panic("invalid PDF text operand")
			}
			if op != "Tj" {
				text.WriteByte('\n')
			}
			writeText(value)
		case "TJ":
			values := operands.Pop()
			if values.Kind() != pdf.Array {
				panic("invalid PDF text array")
			}
			for i := 0; i < values.Len(); i++ {
				value := values.Index(i)
				if value.Kind() == pdf.String {
					writeText(value)
				}
			}
		}
		for operands.Len() > 0 {
			operands.Pop()
		}
	})
	return text.String()
}

func readPDFPages(ctx context.Context, path string, pageCount int, readPage func(int) (string, error)) ([]TextBlock, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if pageCount < 1 {
		return nil, errors.New("PDF has no pages")
	}

	var blocks []TextBlock
	hasText := false
	for i := range pageCount {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		pageNumber := i + 1
		text, err := readPage(pageNumber)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", pageNumber, err)
		}

		text = strings.TrimSpace(text)
		hasText = hasText || text != ""
		blocks = append(blocks, TextBlock{Text: text, SourcePath: path, Page: pageNumber})
	}
	if !hasText {
		return nil, errors.New("contains no extractable text")
	}
	return blocks, nil
}
