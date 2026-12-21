package evaluation

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
)

func TestScoresUseDistinctSourcesAndOnlyTopK(t *testing.T) {
	base := KnowledgeBase{DocumentIDs: map[string]bool{"a": true, "b": true}}
	a := rag.ChunkSource{DocumentID: "a", FileName: "a.md", HeadingPath: "Setup"}
	b := rag.ChunkSource{DocumentID: "b", FileName: "b.md", HeadingPath: "Test"}
	multi := Case{ExpectedSources: []Source{{"a.md", "Setup"}, {"b.md", "Test"}}, ExpectedMissing: []string{"approval"}}
	single := Case{ExpectedSources: multi.ExpectedSources[:1]}
	noAnswer := Case{ExpectedMissing: []string{"leave"}}
	answer := rag.AskResult{
		RetrievedChunks: []rag.EvidenceChunk{{ChunkSource: a}, {ChunkSource: a}, {ChunkSource: b}},
		Answers:         []rag.AnswerPart{{Text: "Go", Sources: []rag.ChunkSource{a, a}}},
	}
	one := compare(single, answer, base, 2)
	answer.Missing = []string{"approval"}
	two := compare(multi, answer, base, 2)
	none := compare(noAnswer, rag.AskResult{Missing: []string{"leave"}}, base, 2)
	m := summarize([]Result{
		{Case: single, Comparison: one, LatencyMS: 30},
		{Case: multi, Comparison: two, LatencyMS: 10},
		{Case: noAnswer, Comparison: none, LatencyMS: 20},
	})
	if m.AllEvidenceFoundAtK.String() != "1/2 (50.0%)" || m.CitationCoverage.String() != "2/3 (66.7%)" ||
		m.AllSourcesCited.String() != "1/2 (50.0%)" || m.MissingHandling.String() != "3/3 (100.0%)" {
		t.Fatalf("unexpected scores: %+v", m)
	}
	if *m.LatencyMS != (Latency{Samples: 3, Mean: 20, P95: 30}) {
		t.Fatalf("latency = %+v", m.LatencyMS)
	}
	if len(compare(multi, answer, base, 3).NotRetrieved) != 0 {
		t.Fatal("rank 3 should be included when k = 3")
	}
}

func TestLeakageCountsQuestionsOnceAndRejectsSameNameFromAnotherBase(t *testing.T) {
	base := KnowledgeBase{DocumentIDs: map[string]bool{"a": true}}
	c := Case{ExpectedSources: []Source{{"setup.md", "Setup"}}}
	foreign := rag.ChunkSource{DocumentID: "b", FileName: "setup.md", HeadingPath: "Setup"}
	hits := []rag.EvidenceChunk{{ChunkSource: foreign}, {ChunkSource: foreign}}
	answers := []rag.AnswerPart{{Text: "Wrong team", Sources: []rag.ChunkSource{foreign, foreign}}}
	var rows []Result
	for _, got := range []rag.AskResult{
		{RetrievedChunks: hits},
		{Answers: answers},
		{RetrievedChunks: hits, Answers: answers},
	} {
		rows = append(rows, Result{Case: c, Comparison: compare(c, got, base, 5)})
	}
	m := summarize(rows)
	if m.CrossKBLeakage != (Leakage{Checked: 3, Questions: 3, Retrieval: 2, Citations: 2}) ||
		m.AllEvidenceFoundAtK.Matched != 0 || m.CitationCoverage.Matched != 0 {
		t.Fatalf("foreign evidence counted incorrectly: %+v", m)
	}
}

func TestMissingHandlingRequiresTheExpectedAnswerShape(t *testing.T) {
	partial := Case{ExpectedSources: []Source{{"x", "Y"}}, ExpectedMissing: []string{"approval"}}
	unknown := Case{ExpectedMissing: []string{"leave"}}
	for _, test := range []struct {
		c       Case
		answer  string
		missing string
		want    bool
	}{
		{partial, "Go", "approval", true},
		{partial, "", "approval", false},
		{partial, "Go", " ", false},
		{unknown, "", "leave", true},
		{unknown, "10 days", "leave", false},
		{unknown, "", "", false},
	} {
		var answer rag.AskResult
		if test.answer != "" {
			answer.Answers = []rag.AnswerPart{{Text: test.answer}}
		}
		if test.missing != "" {
			answer.Missing = []string{test.missing}
		}
		if compare(test.c, answer, KnowledgeBase{}, 5).MissingHandlingMatches != test.want {
			t.Errorf("unexpected handling for %+v", test)
		}
	}
}

func TestGenerationFailurePreservesRetrievalOnly(t *testing.T) {
	base := KnowledgeBase{ID: uuid.New(), DocumentIDs: map[string]bool{"a": true}}
	service := rag.Service{
		ListReadyDocuments: func(context.Context, uuid.UUID) ([]rag.ReadyDocument, error) {
			return []rag.ReadyDocument{{ID: "a", FileName: "setup.md"}}, nil
		},
		EmbedQuestion: func(context.Context, string) ([]float32, error) { return []float32{1}, nil },
		SearchChunks: func(context.Context, []float32, []string) ([]rag.EvidenceChunk, error) {
			return []rag.EvidenceChunk{{ChunkSource: rag.ChunkSource{DocumentID: "a", ChunkID: "id", HeadingPath: "Setup"}}}, nil
		},
		GenerateAnswer: func(context.Context, string, []rag.EvidenceChunk) (rag.AnswerDraft, error) {
			return rag.AnswerDraft{}, errors.New("generation unavailable")
		},
	}
	report := Report{TopK: 5}
	c := Case{ID: "Q", KnowledgeBase: "team", Question: "Version?", ExpectedSources: []Source{{"setup.md", "Setup"}}}
	err := report.Run(t.Context(), io.Discard, []Case{c}, map[string]KnowledgeBase{"team": base}, &service)
	m := report.Metrics
	if err == nil || report.Failed != 1 || report.Results[0].Error != "generation_failed" ||
		m.AllEvidenceFoundAtK.Matched != 1 || m.CitationCoverage.String() != "0/1 (0.0%)" ||
		m.MissingHandling.Matched != 0 || m.LatencyMS != nil {
		t.Fatalf("unexpected failure report: %+v", report)
	}
}

func TestUndefinedMetricsAndNearestRank(t *testing.T) {
	m := summarize([]Result{{Error: "request_failed"}})
	var buf bytes.Buffer
	m.print(&buf, 5)
	if m.AllEvidenceFoundAtK.Percent != nil || m.CitationCoverage.Percent != nil ||
		m.CrossKBLeakage.Checked != 0 || m.LatencyMS != nil || strings.Count(buf.String(), "N/A") != 5 {
		t.Fatalf("missing data should be explicit: %s", buf.String())
	}
	rows := make([]Result, 20)
	for i := range rows {
		rows[i] = Result{LatencyMS: int64(20 - i), Comparison: &Comparison{}}
	}
	if d := summarize(rows).LatencyMS; d.P95 != 19 || d.Mean != 10.5 {
		t.Fatalf("latency = %+v", d)
	}
}
