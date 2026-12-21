package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/parinyadagon/document-rag-system/backend/internal/ai"
	"github.com/parinyadagon/document-rag-system/backend/internal/evaluation"
	"github.com/parinyadagon/document-rag-system/backend/internal/markdown"
	"github.com/parinyadagon/document-rag-system/backend/internal/qdrant"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
)

// Rank each team's installation section first without using the answer key.
type localModel struct{}

func (localModel) EmbedChunk(_ context.Context, chunks []markdown.Chunk) ([]ai.EmbeddedChunk, error) {
	var vectors []ai.EmbeddedChunk
	for _, chunk := range chunks {
		v := make([]float32, 768)
		v[1] = 1
		if chunk.HeadingPath == "การติดตั้ง" {
			v[0] = 1
		}
		vectors = append(vectors, ai.EmbeddedChunk{Chunk: chunk, Vector: v})
	}
	return vectors, nil
}

func (localModel) EmbedQuestion(context.Context, string) ([]float32, error) {
	v := make([]float32, 768)
	v[0] = 1
	return v, nil
}

func (localModel) GenerateAnswer(_ context.Context, question string, chunks []rag.EvidenceChunk) (rag.AnswerDraft, error) {
	if strings.Contains(question, "ลาพักร้อน") {
		return rag.AnswerDraft{Missing: []string{"Leave policy"}}, nil
	}
	return rag.AnswerDraft{Answers: []rag.DraftPart{{Text: chunks[0].Text, ChunkIDs: []string{chunks[0].ChunkID}}}}, nil
}

func TestEvalWithTemporaryStores(t *testing.T) {
	path := filepath.Join("..", "..", "eval", "dataset.json")
	data, err := evaluation.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Cases) != 6 || len(data.Documents) != 3 {
		t.Fatalf("unexpected dataset: %d cases, %d documents", len(data.Cases), len(data.Documents))
	}

	output := filepath.Join(t.TempDir(), "results.json")
	report := evaluation.Report{AnswerModel: "local", TopK: qdrant.TopK}
	var log bytes.Buffer
	err = runAndSave(path, output, &report, func() error {
		return evaluate(t.Context(), &log, data, &report, localModel{}, localModel{})
	})
	if err != nil {
		t.Fatalf("%v\n%s", err, log.String())
	}
	body, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	var saved evaluation.Report
	if err := json.Unmarshal(body, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Completed != 6 || saved.Failed != 0 || len(saved.Results) != 6 || saved.TopK != qdrant.TopK {
		t.Fatalf("unexpected summary: %s", log.String())
	}
	m := saved.Metrics
	if m.AllEvidenceFoundAtK.Total != 5 || m.AllSourcesCited.Matched != 3 || m.AllSourcesCited.Total != 5 ||
		m.CitationCoverage.Matched != 4 || m.CitationCoverage.Total != 6 || m.CitationCoverage.Percent == nil ||
		m.MissingHandling.Matched != 5 || m.MissingHandling.Total != 6 ||
		m.CrossKBLeakage != (evaluation.Leakage{Checked: 6}) || m.LatencyMS == nil || m.LatencyMS.Samples != 6 {
		t.Fatalf("unexpected metrics: %+v", m)
	}
	for _, label := range []string{"All evidence found @5", "4/6 (66.7%)", "Cross-KB leakage", "Ask latency"} {
		if !strings.Contains(log.String(), label) {
			t.Fatalf("missing %q in output: %s", label, log.String())
		}
	}
	for i, row := range saved.Results {
		if row.ID != data.Cases[i].ID || row.Actual == nil || len(row.Actual.RetrievedChunks) != qdrant.TopK || row.Comparison == nil {
			t.Fatalf("incomplete result %d: %+v", i, row)
		}
	}
	a, b := saved.Results[0], saved.Results[5]
	if a.KnowledgeBaseID == b.KnowledgeBaseID || !strings.Contains(a.Actual.Answers[0].Text, "1.27.1") ||
		!strings.Contains(b.Actual.Answers[0].Text, "1.26.4") {
		t.Fatal("identical questions did not return team-specific evidence")
	}
	if len(saved.Results[2].Comparison.NotCited) != 1 || saved.Results[3].Comparison.MissingPresenceMatches ||
		!saved.Results[4].Comparison.MissingPresenceMatches || len(saved.Results[4].Actual.Answers) != 0 {
		t.Fatal("expected citation gap, missing item mismatch and no-answer case")
	}
}

func TestReportFileSafety(t *testing.T) {
	dir := t.TempDir()
	input, output := filepath.Join(dir, "dataset.json"), filepath.Join(dir, "out.json")
	for _, path := range []string{input, output} {
		if err := os.WriteFile(path, []byte("[]"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	report := &evaluation.Report{}
	if err := runAndSave(input, input, report, func() error {
		t.Fatal("allowed overwriting the input")
		return nil
	}); err == nil {
		t.Fatal("expected input path error")
	}
	failure := errors.New("setup failure")
	if err := runAndSave(input, output, report, func() error { return failure }); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if body, err := os.ReadFile(output); err != nil || string(body) != "[]" {
		t.Fatal("failed setup replaced previous report")
	}
}
