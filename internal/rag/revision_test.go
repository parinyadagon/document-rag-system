package rag

import "testing"

func TestDocumentRevision(t *testing.T) {
	const path = "guide/setup.pdf"
	const contentHash = "hash-a"
	const indexSignature = "index-a"

	original, err := DocumentRevision(path, contentHash, indexSignature)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name           string
		path           string
		contentHash    string
		indexSignature string
		wantSame       bool
	}{
		{name: "same inputs", path: path, contentHash: contentHash, indexSignature: indexSignature, wantSame: true},
		{name: "path changed", path: "guides/install.pdf", contentHash: contentHash, indexSignature: indexSignature},
		{name: "content changed", path: path, contentHash: "hash-b", indexSignature: indexSignature},
		{name: "index signature changed", path: path, contentHash: contentHash, indexSignature: "index-b"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := DocumentRevision(tt.path, tt.contentHash, tt.indexSignature)
			if err != nil {
				t.Fatal(err)
			}
			if (got == original) != tt.wantSame {
				t.Fatalf("got %q, original %q, want same: %t", got, original, tt.wantSame)
			}
		})
	}
}
