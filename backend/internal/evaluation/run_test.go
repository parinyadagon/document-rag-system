package evaluation

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
)

func TestLoadValidatesReferencesAndIDs(t *testing.T) {
	dir := t.TempDir()
	docs := filepath.Join(dir, "documents", "team")
	if err := os.MkdirAll(docs, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docs, "a.md"), []byte("# Setup\nGo"), 0600); err != nil {
		t.Fatal(err)
	}
	const row = `{"id":"1","knowledge_base":"team","question":"Which language?",
		"expected_sources":[{"file_name":"a.md","heading_path":"Setup"}],
		"expected_facts":["Go"],"expected_missing":[]}`
	path := filepath.Join(dir, "set.json")
	for _, invalid := range []string{
		row + "," + row,
		strings.Replace(row, "Setup", "Unknown", 1),
		strings.Replace(row, "team", "../team", 1),
		strings.Replace(row, "expected_facts", "typo", 1),
	} {
		if err := os.WriteFile(path, []byte("["+invalid+"]"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil {
			t.Errorf("accepted invalid case: %s", invalid)
		}
	}
}

func TestRunContinuesAfterFailedQuestion(t *testing.T) {
	service := rag.Service{
		ListReadyDocuments: func(_ context.Context, id uuid.UUID) ([]rag.ReadyDocument, error) {
			return []rag.ReadyDocument{{ID: id.String(), FileName: "setup.md"}}, nil
		},
		EmbedQuestion: func(context.Context, string) ([]float32, error) { return []float32{1}, nil },
	}
	report := Report{TopK: 5}
	cases := []Case{{ID: "1", KnowledgeBase: "a", Question: "What?"}, {ID: "2", KnowledgeBase: "a", Question: "Why?"}}
	// A failed request must stay distinct from a valid no-answer response.
	first := true
	service.SearchChunks = func(context.Context, []float32, []string) ([]rag.EvidenceChunk, error) {
		if first {
			first = false
			return []rag.EvidenceChunk{{ChunkSource: rag.ChunkSource{DocumentID: "outside", ChunkID: "bad"}}}, nil
		}
		return []rag.EvidenceChunk{}, nil
	}
	base := KnowledgeBase{ID: uuid.New()}
	err := report.Run(t.Context(), io.Discard, cases, map[string]KnowledgeBase{"a": base}, &service)
	if err == nil || report.Failed != 1 || report.Completed != 1 || len(report.Results) != 2 {
		t.Fatalf("got %+v, %v", report, err)
	}
	if report.Results[0].Error != "document_out_of_scope" || report.Results[0].Actual != nil ||
		report.Results[1].Actual == nil || len(report.Results[1].Actual.Missing) == 0 {
		t.Fatalf("unexpected results: %+v", report.Results)
	}
	if got := report.Metrics.CrossKBLeakage; got != (Leakage{Checked: 2, Questions: 1, Retrieval: 1}) {
		t.Fatalf("blocked search must count as leakage: %+v", got)
	}
}

func TestCompareSeparatesRetrievalFromCitation(t *testing.T) {
	c := Case{ExpectedSources: []Source{{"a.md", "One"}, {"a.md", "Two"}}}
	first := rag.ChunkSource{DocumentID: "a", FileName: "a.md", HeadingPath: "One"}
	extra := rag.ChunkSource{DocumentID: "b", FileName: "b.md", HeadingPath: "One"}
	got := compare(c, rag.AskResult{
		RetrievedChunks: []rag.EvidenceChunk{{ChunkSource: first}, {ChunkSource: extra}},
		Answers:         []rag.AnswerPart{{Sources: []rag.ChunkSource{extra, extra}}},
	}, KnowledgeBase{DocumentIDs: map[string]bool{"a": true, "b": true}}, 5)
	if !slices.Equal(got.NotRetrieved, c.ExpectedSources[1:]) || !slices.Equal(got.NotCited, c.ExpectedSources) ||
		!slices.Equal(got.ExtraCitations, []Source{{"b.md", "One"}}) {
		t.Fatalf("unexpected source comparison: %+v", got)
	}
}
