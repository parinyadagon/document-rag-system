package evaluation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/parinyadagon/document-rag-system/backend/internal/markdown"
)

type Source struct {
	FileName    string `json:"file_name"`
	HeadingPath string `json:"heading_path"`
}

type Case struct {
	ID              string   `json:"id"`
	KnowledgeBase   string   `json:"knowledge_base"`
	Question        string   `json:"question"`
	ExpectedSources []Source `json:"expected_sources"`
	ExpectedFacts   []string `json:"expected_facts"`
	ExpectedMissing []string `json:"expected_missing"`
}

type Document struct {
	KnowledgeBase string
	FileName      string
	Chunks        []markdown.Chunk
}

type Dataset struct {
	Cases     []Case
	Documents []Document
}

// Load validates the entire dataset before starting containers or calling Gemini.
func Load(path string) (Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return Dataset{}, err
	}
	defer file.Close()
	var data Dataset
	dec := json.NewDecoder(file)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&data.Cases); err != nil {
		return Dataset{}, fmt.Errorf("decode dataset: %w", err)
	}
	if dec.Decode(new(any)) != io.EOF || len(data.Cases) == 0 {
		return Dataset{}, fmt.Errorf("expected one non-empty JSON array of questions")
	}

	root, err := os.OpenRoot(filepath.Join(filepath.Dir(path), "documents"))
	if err != nil {
		return Dataset{}, err
	}
	defer root.Close()
	seen := make(map[string]bool)
	sources := make(map[string]map[Source]bool)
	for _, c := range data.Cases {
		kb := c.KnowledgeBase
		if strings.TrimSpace(c.ID) == "" || seen[c.ID] || strings.TrimSpace(c.Question) == "" {
			return Dataset{}, fmt.Errorf("case %q: unique ID and non-empty question required", c.ID)
		}
		seen[c.ID] = true
		if !fs.ValidPath(kb) || kb == "." || strings.ContainsAny(kb, "/\\") || strings.TrimSpace(kb) == "" {
			return Dataset{}, fmt.Errorf("%s: invalid knowledge base %q", c.ID, kb)
		}
		if c.ExpectedSources == nil || c.ExpectedFacts == nil || c.ExpectedMissing == nil ||
			(len(c.ExpectedSources) == 0) != (len(c.ExpectedFacts) == 0) ||
			len(c.ExpectedFacts)+len(c.ExpectedMissing) == 0 {
			return Dataset{}, fmt.Errorf("%s: provide expected_sources and expected_facts for supported parts and expected_missing for unknowns", c.ID)
		}
		if sources[kb] == nil {
			docs, err := loadDocuments(root.FS(), kb)
			if err != nil {
				return Dataset{}, fmt.Errorf("%s: %w", kb, err)
			}
			data.Documents = append(data.Documents, docs...)
			sources[kb] = make(map[Source]bool)
			for _, doc := range docs {
				for _, chunk := range doc.Chunks {
					sources[kb][Source{doc.FileName, chunk.HeadingPath}] = true
				}
			}
		}
		for i, source := range c.ExpectedSources {
			if !sources[kb][source] || slices.Contains(c.ExpectedSources[:i], source) {
				return Dataset{}, fmt.Errorf("%s: unknown or duplicate source %s/%s > %s", c.ID, kb, source.FileName, source.HeadingPath)
			}
		}
	}
	return data, nil
}

// Index every fixture in the selected bases, including distractors not named in the answers.
func loadDocuments(files fs.FS, kb string) ([]Document, error) {
	entries, err := fs.ReadDir(files, kb)
	if err != nil {
		return nil, err
	}
	var docs []Document
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.EqualFold(filepath.Ext(name), ".md") {
			continue
		}
		content, err := fs.ReadFile(files, kb+"/"+name)
		if err != nil {
			return nil, err
		}
		if len(content) > markdown.MaxDocumentBytes || !utf8.Valid(content) || len(bytes.TrimSpace(content)) == 0 {
			return nil, fmt.Errorf("%s must be non-empty UTF-8 Markdown up to 1 MiB", name)
		}
		chunks := markdown.ChunkMarkdown(content, markdown.MaxChunkRunes)
		if len(chunks) == 0 {
			return nil, fmt.Errorf("%s contains no chunks", name)
		}
		docs = append(docs, Document{KnowledgeBase: kb, FileName: name, Chunks: chunks})
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("no Markdown documents")
	}
	return docs, nil
}
