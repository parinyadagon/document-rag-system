package qdrant

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"

	"github.com/parinyadagon/document-rag-system/backend/internal/ai"
	"github.com/parinyadagon/document-rag-system/backend/internal/rag"
	qd "github.com/qdrant/go-client/qdrant"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	collectionName = "document_chunks"
	vectorSize     = 768
	TopK           = 5
)

type Index struct {
	client *qd.Client
}

func Open(ctx context.Context, host string, port int) (*Index, error) {
	client, err := qd.NewClient(&qd.Config{Host: host, Port: port})
	if err != nil {
		return nil, fmt.Errorf("open Qdrant: %w", err)
	}

	if err := ensureCollection(ctx, client); err != nil {
		_ = client.Close()
		return nil, err
	}

	return &Index{client: client}, nil
}

func (i *Index) Close() error {
	return i.client.Close()
}

func ensureCollection(ctx context.Context, client *qd.Client) error {
	exists, err := client.CollectionExists(ctx, collectionName)
	if err != nil {
		return fmt.Errorf("check Qdrant collection: %w", err)
	}

	if !exists {
		err := client.CreateCollection(ctx, &qd.CreateCollection{
			CollectionName: collectionName,
			VectorsConfig: qd.NewVectorsConfig(&qd.VectorParams{
				Size:     vectorSize,
				Distance: qd.Distance_Cosine,
			}),
		})
		if err != nil && status.Code(err) != codes.AlreadyExists {
			return fmt.Errorf("create Qdrant collection: %w", err)
		}
	}

	info, err := client.GetCollectionInfo(ctx, collectionName)
	if err != nil {
		return fmt.Errorf("read Qdrant collection: %w", err)
	}
	params := info.GetConfig().GetParams().GetVectorsConfig().GetParams()
	if params.GetSize() != vectorSize || params.GetDistance() != qd.Distance_Cosine {
		return fmt.Errorf("collection %q must use a %d-dimensional cosine vector", collectionName, vectorSize)
	}

	return nil
}

func (i *Index) UpsertChunks(ctx context.Context, documentID string, chunks []ai.EmbeddedChunk) error {
	if len(chunks) == 0 {
		return errors.New("no embedding ot store")
	}
	docID, err := uuid.Parse(documentID)
	if err != nil {
		return fmt.Errorf("parse document ID: %w", err)
	}

	points := make([]*qd.PointStruct, 0, len(chunks))
	for position, chunk := range chunks {
		if len(chunk.Vector) != vectorSize {
			return fmt.Errorf("chunk %d: got %d dimensions, want %d", position+1, len(chunk.Vector), vectorSize)
		}

		pointID := uuid.NewSHA1(docID, []byte(strconv.Itoa(position)))
		points = append(points, &qd.PointStruct{
			Id:      qd.NewIDUUID(pointID.String()),
			Vectors: qd.NewVectors(chunk.Vector...),
			Payload: qd.NewValueMap(map[string]any{
				"document_id":  docID.String(),
				"heading_path": chunk.Chunk.HeadingPath,
				"text":         chunk.Chunk.Text,
			}),
		})
	}

	wait := true
	result, err := i.client.Upsert(ctx, &qd.UpsertPoints{
		CollectionName: collectionName,
		Wait:           &wait,
		Points:         points,
	})
	if err != nil {
		return fmt.Errorf("upsert Qdrant chunks: %w", err)
	}
	if result.GetStatus() != qd.UpdateStatus_Completed {
		return fmt.Errorf("Qdrant upsert did not complete: %s", result.GetStatus())
	}

	return nil
}

func (i *Index) SearchChunks(
	ctx context.Context,
	vector []float32,
	documentIDs []string,
) ([]rag.EvidenceChunk, error) {
	if len(documentIDs) == 0 {
		return nil, errors.New("no ready documents ot search")
	}
	if len(vector) != vectorSize {
		return nil, fmt.Errorf(
			"query vector has %d dimensions, want %d",
			len(vector), vectorSize,
		)
	}

	limit := uint64(TopK)
	points, err := i.client.Query(ctx, &qd.QueryPoints{
		CollectionName: collectionName,
		Query:          qd.NewQuery(vector...),
		Filter: &qd.Filter{
			Must: []*qd.Condition{
				qd.NewMatchKeywords("document_id", documentIDs...),
			},
		},
		Limit:       &limit,
		WithPayload: qd.NewWithPayload(true),
	})
	if err != nil {
		return nil, fmt.Errorf("search Qdrant chunks: %w", err)
	}

	chunks := make([]rag.EvidenceChunk, 0, len(points))
	for _, point := range points {
		payload := point.GetPayload()
		chunks = append(chunks, rag.EvidenceChunk{
			ChunkSource: rag.ChunkSource{
				ChunkID:     point.GetId().GetUuid(),
				DocumentID:  payload["document_id"].GetStringValue(),
				HeadingPath: payload["heading_path"].GetStringValue(),
			},
			Text: payload["text"].GetStringValue(),
		})
	}
	return chunks, nil
}
