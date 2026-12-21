package rag

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrQuestionRequired      = errors.New("question is required")
	ErrKnowledgeBaseNotFound = errors.New("knowledge base not found")
	ErrNoReadyDocuments      = errors.New("knowledge base has no ready documents")
	ErrDocumentOutOfScope    = errors.New("search returned a document outside the ready set")
)

type ReadyDocument struct {
	ID       string
	FileName string
}

type ChunkSource struct {
	ChunkID     string `json:"chunk_id"`
	DocumentID  string `json:"document_id"`
	FileName    string `json:"file_name"`
	HeadingPath string `json:"heading_path"`
}

type EvidenceChunk struct {
	ChunkSource
	Text string `json:"text"`
}

type AnswerPart struct {
	Text    string        `json:"text"`
	Sources []ChunkSource `json:"sources"`
}

type DraftPart struct {
	Text     string   `json:"text"`
	ChunkIDs []string `json:"chunk_ids"`
}

type AnswerDraft struct {
	Answers []DraftPart `json:"answers"`
	Missing []string    `json:"missing"`
}

type AskResult struct {
	// RetrievedChunks includes uncited evidence in search rank order.
	RetrievedChunks []EvidenceChunk `json:"retrieved_chunks"`
	Answers         []AnswerPart    `json:"answers"`
	Missing         []string        `json:"missing"`
}

type Service struct {
	ListReadyDocuments func(context.Context, uuid.UUID) ([]ReadyDocument, error)
	EmbedQuestion      func(context.Context, string) ([]float32, error)
	SearchChunks       func(context.Context, []float32, []string) ([]EvidenceChunk, error)
	GenerateAnswer     func(context.Context, string, []EvidenceChunk) (AnswerDraft, error)
}

func (s *Service) Ask(ctx context.Context, knowledgeBaseID uuid.UUID, question string) (AskResult, error) {
	question = strings.TrimSpace(question)
	if question == "" {
		return AskResult{}, ErrQuestionRequired
	}

	documents, err := s.ListReadyDocuments(ctx, knowledgeBaseID)
	if err != nil {
		return AskResult{}, err
	}
	if len(documents) == 0 {
		return AskResult{}, ErrNoReadyDocuments
	}

	documentIDs := make([]string, 0, len(documents))
	fileNames := make(map[string]string, len(documents))
	for _, doc := range documents {
		documentIDs = append(documentIDs, doc.ID)
		fileNames[doc.ID] = doc.FileName
	}

	vector, err := s.EmbedQuestion(ctx, question)
	if err != nil {
		return AskResult{}, fmt.Errorf("embed question: %w", err)
	}
	chunks, err := s.SearchChunks(ctx, vector, documentIDs)
	if err != nil {
		return AskResult{}, fmt.Errorf("search chunks: %w", err)
	}
	for i, chunk := range chunks {
		fileName, allowed := fileNames[chunk.DocumentID]
		if !allowed {
			return AskResult{}, fmt.Errorf("%w for knowledge base %s", ErrDocumentOutOfScope, knowledgeBaseID)
		}
		if chunk.ChunkID == "" {
			return AskResult{}, fmt.Errorf("invalid search result for knowledge base %s", knowledgeBaseID)
		}
		chunks[i].FileName = fileName
	}

	if len(chunks) == 0 {
		return AskResult{
			RetrievedChunks: chunks,
			Answers:         []AnswerPart{},
			Missing:         []string{"No evidence was found for this question in the selected knowledge base."},
		}, nil
	}
	draft, err := s.GenerateAnswer(ctx, question, chunks)
	if err != nil {
		// Evaluation can still score the validated retrieval if generation failed.
		return AskResult{RetrievedChunks: chunks}, fmt.Errorf("answer question: %w", err)
	}
	return resolveCitations(chunks, draft), nil
}

func resolveCitations(chunks []EvidenceChunk, draft AnswerDraft) AskResult {
	result := AskResult{
		RetrievedChunks: chunks,
		Answers:         make([]AnswerPart, 0, len(draft.Answers)),
		Missing:         append([]string{}, draft.Missing...),
	}
	byID := make(map[string]ChunkSource, len(chunks))
	for _, chunk := range chunks {
		byID[chunk.ChunkID] = chunk.ChunkSource
	}

	invalidCitation := false
	for _, item := range draft.Answers {
		sources := make([]ChunkSource, 0, len(item.ChunkIDs))
		for _, id := range item.ChunkIDs {
			source, ok := byID[id]
			if !ok {
				break
			}
			sources = append(sources, source)
		}

		if len(sources) == 0 || len(sources) != len(item.ChunkIDs) {
			invalidCitation = true
			continue
		}
		result.Answers = append(result.Answers, AnswerPart{
			Text:    item.Text,
			Sources: sources,
		})
	}

	if invalidCitation || (len(result.Answers) == 0 && len(result.Missing) == 0) {
		result.Missing = append(result.Missing, "There isn't enough verifiable evidence to answer every part of this question.")
	}

	return result
}
