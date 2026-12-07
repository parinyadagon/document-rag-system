package rag

import "testing"

func TestChunkPointID(t *testing.T) {
	original := ChunkPointID("revision-a", 0)

	tests := []struct {
		name       string
		revision   string
		chunkIndex int
		wantSame   bool
	}{
		{name: "same revision and index", revision: "revision-a", chunkIndex: 0, wantSame: true},
		{name: "different index", revision: "revision-a", chunkIndex: 1},
		{name: "different revision", revision: "revision-b", chunkIndex: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ChunkPointID(tt.revision, tt.chunkIndex)
			if (got == original) != tt.wantSame {
				t.Fatalf("got %q, original %q, want same: %t", got, original, tt.wantSame)
			}
		})
	}

}
