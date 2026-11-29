package rag

import (
	"context"
	"fmt"

	"github.com/qdrant/go-client/qdrant"
)

type SearchResult struct {
	Text       string
	SourcePath string
	Page       int64
	Revision   string
	Score      float32
}

func SearchChunks(
	ctx context.Context,
	client *qdrant.Client,
	collection, revision string,
	queryVector []float32,
) ([]SearchResult, error) {
	points, err := client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: collection,
		Query:          qdrant.NewQuery(queryVector...),
		Limit:          qdrant.PtrOf(uint64(6)),
		WithPayload:    qdrant.NewWithPayload(true),
		Filter: &qdrant.Filter{
			Must: []*qdrant.Condition{
				qdrant.NewMatch("revision", revision),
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
			Revision:   payload["revision"].GetStringValue(),
			Score:      point.GetScore(),
		}

		if hit.Text == "" || hit.SourcePath == "" || hit.Page < 1 {
			return nil, fmt.Errorf("missing text or PDF source location in %q", collection)
		}
		results = append(results, hit)
	}

	return results, nil
}
