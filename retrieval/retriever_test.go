package retrieval

import (
	"math"
	"research-agent-backend/sources"
	"testing"
)

func TestCosineSimilarityIdenticalVectors(t *testing.T) {

	a := []float64{1, 2, 3}
	b := []float64{1, 2, 3}

	similarity := CosineSimiliarity(a, b)

	if math.Abs(similarity-1.0) > 1e-9 {
		t.Errorf("Expected similarity 1, got %f", similarity)
	}

}

func TestCosineSimilarityOrthogonalVectors(t *testing.T) {

	a := []float64{1, 0}
	b := []float64{0, 1}

	similarity := CosineSimiliarity(a, b)

	if math.Abs(similarity) > 1e-9 {
		t.Errorf("Expected similarity 0, got %f", similarity)
	}
}

func TestRetrieveRanksMostRelevantChunkFirst(t *testing.T) {
	chunks := []sources.Chunk{
		{ID: "1", Content: "highly relevant", Embedding: []float64{1, 0}},
		{ID: "2", Content: "less relevant", Embedding: []float64{0.7, 0.7}},
		{ID: "3", Content: "irrelevant", Embedding: []float64{0, 1}},
	}

	queryEmbedding := []float64{1, 0}

	results := Retrieve(queryEmbedding, chunks, 2)

	if len(results) != 2 {
		t.Fatalf("Expected 2 results, got %d", len(results))
	}

	if results[0].Chunk.ID != "1" {
		t.Errorf("Expected most relevant chunk ID '1', got '%s'", results[0].Chunk.ID)
	}

}

func TestRetrieveHandlesTopKLargerThanAvailableChunks(t *testing.T) {
	chunks := []sources.Chunk{
		{ID: "1", Content: "chunk1", Embedding: []float64{1, 0}},
	}

	results := Retrieve([]float64{1, 0}, chunks, 5)

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}
}
