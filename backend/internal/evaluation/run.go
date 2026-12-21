package evaluation

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
)

// Keep the fixture membership independent of the service's own document filter.
type KnowledgeBase struct {
	ID          uuid.UUID
	DocumentIDs map[string]bool
}

type Comparison struct {
	NotRetrieved           []Source `json:"expected_but_not_retrieved"`
	NotCited               []Source `json:"expected_but_not_cited"`
	ExtraCitations         []Source `json:"unexpected_citations"`
	MissingPresenceMatches bool     `json:"missing_presence_matches"`
	MissingHandlingMatches bool     `json:"missing_handling_matches"`
	RetrievalLeak          bool     `json:"retrieval_leak"`
	CitationLeak           bool     `json:"citation_leak"`
}

type Result struct {
	Case
	KnowledgeBaseID uuid.UUID      `json:"knowledge_base_id"`
	LatencyMS       int64          `json:"latency_ms"`
	Actual          *rag.AskResult `json:"actual,omitempty"`
	Comparison      *Comparison    `json:"comparison,omitempty"`
	Error           string         `json:"error,omitempty"`
}

type Report struct {
	EmbeddingModel string   `json:"embedding_model"`
	AnswerModel    string   `json:"answer_model"`
	TopK           int      `json:"top_k"`
	ChunkRunes     int      `json:"max_chunk_runes"`
	Total          int      `json:"total"`
	Results        []Result `json:"results"`
	Completed      int      `json:"completed"`
	Failed         int      `json:"failed"`
	Metrics        Metrics  `json:"metrics"`
}

// Run keeps expectations out of the model input. A completed request may still have incorrect answers.
func (report *Report) Run(ctx context.Context, out io.Writer, cases []Case, bases map[string]KnowledgeBase, service *rag.Service) error {
	if report.TopK < 1 {
		return errors.New("top-k must be positive")
	}
	report.Total = len(cases)
	report.Results, report.Completed, report.Failed = nil, 0, 0
	var runErr error
	fmt.Fprintln(out, "Case   Base         Time  Hits  Answers  Missing  Not found  Uncited  Extra  Handling OK")
	for _, c := range cases {
		if err := ctx.Err(); err != nil {
			runErr = err
			break
		}
		base, ok := bases[c.KnowledgeBase]
		if !ok {
			runErr = fmt.Errorf("%s: knowledge base %s was not prepared", c.ID, c.KnowledgeBase)
			break
		}
		row := Result{Case: c, KnowledgeBaseID: base.ID}
		start := time.Now()
		answer, err := service.Ask(ctx, base.ID, c.Question)
		row.LatencyMS = time.Since(start).Milliseconds()
		if err == nil || len(answer.RetrievedChunks) > 0 {
			row.Actual = &answer
			row.Comparison = compare(c, answer, base, report.TopK)
		}
		if err != nil {
			report.Failed++
			row.Error = "request_failed"
			if errors.Is(err, rag.ErrDocumentOutOfScope) {
				row.Error = outOfScope
			} else if row.Actual != nil {
				row.Error = "generation_failed"
			}
			fmt.Fprintf(out, "%s [%s] ERROR %v\n", c.ID, c.KnowledgeBase, err)
		} else {
			report.Completed++
			check := row.Comparison
			fmt.Fprintf(out, "%-6s %-8s %5d ms  %4d  %7d  %7d  %9d  %7d  %5d  %t\n",
				c.ID, c.KnowledgeBase, row.LatencyMS, len(answer.RetrievedChunks), len(answer.Answers), len(answer.Missing),
				len(check.NotRetrieved), len(check.NotCited), len(check.ExtraCitations), check.MissingHandlingMatches)
		}
		if check := row.Comparison; check != nil && (check.RetrievalLeak || check.CitationLeak) {
			fmt.Fprintf(out, "%s [%s] OUT OF SCOPE: retrieval=%t citations=%t\n", c.ID, c.KnowledgeBase, check.RetrievalLeak, check.CitationLeak)
		}
		report.Results = append(report.Results, row)
	}
	report.Metrics = summarize(report.Results)
	report.Metrics.print(out, report.TopK)
	if report.Metrics.CrossKBLeakage.Questions > 0 {
		runErr = errors.Join(runErr, errors.New("evidence outside the selected knowledge base detected"))
	}
	if report.Failed != 0 {
		runErr = errors.Join(runErr, fmt.Errorf("%d question requests failed", report.Failed))
	}
	return runErr
}

const outOfScope = "document_out_of_scope"

func compare(c Case, got rag.AskResult, base KnowledgeBase, k int) *Comparison {
	check := &Comparison{
		NotRetrieved: []Source{}, NotCited: []Source{}, ExtraCitations: []Source{},
		MissingPresenceMatches: (len(c.ExpectedMissing) > 0) == (len(got.Missing) > 0),
	}
	check.MissingHandlingMatches = check.MissingPresenceMatches &&
		(len(c.ExpectedSources) > 0) == (len(got.Answers) > 0)
	for _, item := range got.Missing {
		if strings.TrimSpace(item) == "" {
			check.MissingHandlingMatches = false
		}
	}
	retrieved := make(map[Source]bool)
	for rank, chunk := range got.RetrievedChunks {
		if !base.DocumentIDs[chunk.DocumentID] {
			check.RetrievalLeak = true
		} else if rank < k {
			retrieved[Source{chunk.FileName, chunk.HeadingPath}] = true
		}
	}
	cited := make(map[Source]bool)
	for _, answer := range got.Answers {
		if strings.TrimSpace(answer.Text) == "" {
			check.MissingHandlingMatches = false
		}
		for _, citation := range answer.Sources {
			if !base.DocumentIDs[citation.DocumentID] {
				check.CitationLeak = true
				continue
			}
			source := Source{citation.FileName, citation.HeadingPath}
			if !cited[source] && !slices.Contains(c.ExpectedSources, source) {
				check.ExtraCitations = append(check.ExtraCitations, source)
			}
			cited[source] = true
		}
	}
	for _, source := range c.ExpectedSources {
		if !retrieved[source] {
			check.NotRetrieved = append(check.NotRetrieved, source)
		}
		if !cited[source] {
			check.NotCited = append(check.NotCited, source)
		}
	}
	return check
}
