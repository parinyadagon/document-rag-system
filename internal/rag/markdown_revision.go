package rag

import (
	"context"
	"fmt"
	"maps"

	"github.com/qdrant/go-client/qdrant"
)

func publishDocumentRevision(
	manifestPath string,
	manifest Manifest,
	path string,
	entry ManifestEntry,
	deletePrevious func(string) error,
) error {
	previous := manifest.Files[path].ActiveRevision
	next := manifest
	next.Files = maps.Clone(manifest.Files)
	next.Files[path] = entry
	if err := SaveManifest(manifestPath, next); err != nil {
		return err
	}

	if previous == "" || previous == entry.ActiveRevision {
		return nil
	}
	if err := deletePrevious(previous); err != nil {
		return fmt.Errorf("delete old revision %q for %q after activating %q: %w",
			previous, path, entry.ActiveRevision, err)
	}
	return nil
}

func deleteDocumentRevisionPoints(ctx context.Context, client *qdrant.Client, collection, path, revision string) error {
	result, err := client.Delete(ctx, &qdrant.DeletePoints{
		CollectionName: collection,
		Wait:           qdrant.PtrOf(true),
		Points: qdrant.NewPointsSelectorFilter(&qdrant.Filter{
			Must: []*qdrant.Condition{
				qdrant.NewMatch("source_path", path),
				qdrant.NewMatch("revision", revision),
			},
		}),
	})
	if err != nil {
		return err
	}
	if result.GetStatus() != qdrant.UpdateStatus_Completed {
		return fmt.Errorf("delete returned status %s", result.GetStatus())
	}
	return nil
}
