package rag

import (
	"context"
	"fmt"
	"slices"

	"github.com/qdrant/go-client/qdrant"
)

func deleteInactiveRevisionPoints(ctx context.Context, client *qdrant.Client, manifest Manifest) error {
	if err := manifest.validate(); err != nil {
		return fmt.Errorf("validate manifest before revision cleanup: %w", err)
	}

	active := make([]string, 0, len(manifest.Files))
	for _, entry := range manifest.Files {
		active = append(active, entry.ActiveRevision)
	}
	slices.Sort(active)

	keep := []*qdrant.Condition{
		qdrant.NewIsEmpty("revision"),
		qdrant.NewMatch("revision", ""),
		qdrant.NewIsEmpty("source_path"),
		qdrant.NewMatch("source_path", ""),
	}
	if len(active) > 0 {
		keep = append(keep, qdrant.NewMatchKeywords("revision", active...))
	}

	result, err := client.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: manifest.Collection,
		Wait:           qdrant.PtrOf(true),
		Points:         qdrant.NewPointsSelectorFilter(&qdrant.Filter{MustNot: keep}),
	})
	if err != nil {
		return fmt.Errorf("clean up inactive revisions in %q: %w", manifest.Collection, err)
	}
	if result.GetStatus() != qdrant.UpdateStatus_Completed {
		return fmt.Errorf("clean up inactive revisions in %q: delete returned status %s",
			manifest.Collection, result.GetStatus())
	}
	return nil
}
