package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/qdrant/go-client/qdrant"
)

type SearchResult struct {
	Text       string
	SourcePath string
	Page       int64
	LineStart  int64
	LineEnd    int64
	Revision   string
	Score      float32
}

func (s SearchResult) Citation() string {
	if s.Page > 0 {
		return fmt.Sprintf("%s page %d", s.SourcePath, s.Page)
	}
	return fmt.Sprintf("%s lines %d-%d", s.SourcePath, s.LineStart, s.LineEnd)
}

func SearchChunks(
	ctx context.Context,
	client *qdrant.Client,
	collection string,
	activeRevisions []string,
	queryVector []float32,
) ([]SearchResult, error) {
	if len(activeRevisions) == 0 {
		return nil, nil
	}

	points, err := client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: collection,
		Query:          qdrant.NewQuery(queryVector...),
		Limit:          qdrant.PtrOf(uint64(6)),
		WithPayload:    qdrant.NewWithPayload(true),
		Filter: &qdrant.Filter{
			Must: []*qdrant.Condition{
				qdrant.NewMatchKeywords("revision", activeRevisions...),
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("search Qdrant collection %q: %w", collection, err)
	}

	results := make([]SearchResult, 0, len(points))
	for _, point := range points {
		payload := point.GetPayload()
		hit := SearchResult{
			Text:       payload["text"].GetStringValue(),
			SourcePath: payload["source_path"].GetStringValue(),
			Page:       payload["page"].GetIntegerValue(),
			LineStart:  payload["line_start"].GetIntegerValue(),
			LineEnd:    payload["line_end"].GetIntegerValue(),
			Revision:   payload["revision"].GetStringValue(),
			Score:      point.GetScore(),
		}

		pdf := hit.Page > 0 && hit.LineStart == 0 && hit.LineEnd == 0
		markdown := hit.Page == 0 && hit.LineStart > 0 && hit.LineEnd >= hit.LineStart
		if strings.TrimSpace(hit.Text) == "" || strings.TrimSpace(hit.SourcePath) == "" ||
			hit.Revision == "" || (!pdf && !markdown) {
			return nil, fmt.Errorf("invalid evidence payload for %q in %q", hit.SourcePath, collection)
		}
		results = append(results, hit)
	}

	return results, nil
}
