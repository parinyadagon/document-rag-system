package rag

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

func TestAskReturnsRankedEvidenceAndResolvesCitations(t *testing.T) {
	kb := uuid.New()
	const question = "How do we test?"
	service := Service{
		ListReadyDocuments: func(_ context.Context, id uuid.UUID) ([]ReadyDocument, error) {
			if id != kb {
				t.Fatalf("wrong knowledge base: %s", id)
			}
			return []ReadyDocument{{ID: "a", FileName: "setup.md"}, {ID: "b", FileName: "testing.md"}}, nil
		},
		EmbedQuestion: func(_ context.Context, q string) ([]float32, error) {
			if q != question {
				t.Fatalf("embedded question = %q", q)
			}
			return []float32{1}, nil
		},
		SearchChunks: func(_ context.Context, vector []float32, ids []string) ([]EvidenceChunk, error) {
			if !slices.Equal(vector, []float32{1}) || !slices.Equal(ids, []string{"a", "b"}) {
				t.Fatalf("search vector = %v, documents = %v", vector, ids)
			}
			return []EvidenceChunk{
				{ChunkSource: ChunkSource{ChunkID: "test", DocumentID: "b", HeadingPath: "Tests"}, Text: "Run go test"},
				{ChunkSource: ChunkSource{ChunkID: "other", DocumentID: "b"}, Text: "Coverage"},
				{ChunkSource: ChunkSource{ChunkID: "setup", DocumentID: "a"}, Text: "Install Go"},
			}, nil
		},
		GenerateAnswer: func(_ context.Context, q string, chunks []EvidenceChunk) (AnswerDraft, error) {
			if q != question || len(chunks) != 3 || chunks[0].FileName != "testing.md" || chunks[2].FileName != "setup.md" {
				t.Fatalf("unexpected generation input: %q %+v", q, chunks)
			}
			return AnswerDraft{
				Answers: []DraftPart{
					{Text: "Install Go and run go test", ChunkIDs: []string{"setup", "test"}},
					{Text: "Invented", ChunkIDs: []string{"test", "unknown"}},
					{Text: "No citation"},
				},
				Missing: []string{"Approver"},
			}, nil
		},
	}

	got, err := service.Ask(t.Context(), kb, "  "+question+"\n")
	if err != nil {
		t.Fatal(err)
	}
	chunks := got.RetrievedChunks
	if len(chunks) != 3 || chunks[0].ChunkID != "test" || chunks[1].Text != "Coverage" || chunks[2].ChunkID != "setup" {
		t.Fatalf("ranked evidence = %+v", chunks)
	}
	wantSources := []ChunkSource{chunks[2].ChunkSource, chunks[0].ChunkSource}
	if len(got.Answers) != 1 || !slices.Equal(got.Answers[0].Sources, wantSources) {
		t.Fatalf("answers = %+v", got.Answers)
	}
	if len(got.Missing) != 2 || got.Missing[0] != "Approver" {
		t.Fatalf("expected original missing item and citation warning, got %v", got.Missing)
	}
}

func TestAskStopsBeforeEmbedding(t *testing.T) {
	var service Service
	if _, err := service.Ask(t.Context(), uuid.New(), "  "); !errors.Is(err, ErrQuestionRequired) {
		t.Fatalf("blank question: %v", err)
	}
	service.ListReadyDocuments = func(context.Context, uuid.UUID) ([]ReadyDocument, error) {
		return nil, nil
	}
	if _, err := service.Ask(t.Context(), uuid.New(), "Question"); !errors.Is(err, ErrNoReadyDocuments) {
		t.Fatalf("empty knowledge base: %v", err)
	}
}

func TestAskStopsBeforeGeneration(t *testing.T) {
	var hits []EvidenceChunk
	service := Service{
		ListReadyDocuments: func(context.Context, uuid.UUID) ([]ReadyDocument, error) {
			return []ReadyDocument{{ID: "ready", FileName: "setup.md"}}, nil
		},
		EmbedQuestion: func(context.Context, string) ([]float32, error) { return []float32{1}, nil },
		SearchChunks: func(context.Context, []float32, []string) ([]EvidenceChunk, error) {
			return hits, nil
		},
	}
	kb := uuid.New()
	got, err := service.Ask(t.Context(), kb, "Question")
	if err != nil || got.Answers == nil || len(got.Answers) != 0 || len(got.Missing) == 0 {
		t.Fatalf("empty search: %+v, %v", got, err)
	}

	hits = []EvidenceChunk{{ChunkSource: ChunkSource{ChunkID: "id", DocumentID: "other"}}}
	if _, err := service.Ask(t.Context(), kb, "Question"); !errors.Is(err, ErrDocumentOutOfScope) {
		t.Fatalf("out-of-scope result: %v", err)
	}
	hits = []EvidenceChunk{{ChunkSource: ChunkSource{DocumentID: "ready"}}}
	if _, err := service.Ask(t.Context(), kb, "Question"); err == nil {
		t.Fatal("accepted evidence without a chunk ID")
	}
}
