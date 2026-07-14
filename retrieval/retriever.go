package retrieval

import (
	"math"
	"research-agent-backend/sources"
	"sort"
)

// Result associates a source chunk with its similarity score.

type Result struct {
	Chunk sources.Chunk
	Score float64
}

// CosineSimiliarity measures the directional similarity between two vectors.

func CosineSimiliarity(a, b []float64) float64 {

	if len(a) == 0 || len(b) == 0 {
		return 0
	}

	if len(a) != len(b) {
		return 0
	}

	var dotProduct float64
	var normA float64
	var normB float64

	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// Retrieve ranks stored chunks by cosine similarity to the query embedding.

func Retrieve(queryEmbedding []float64, chunks []sources.Chunk, topK int) []Result {

	if topK <= 0 {
		return []Result{}
	}

	results := make([]Result, 0, len(chunks))

	for _, chunk := range chunks {
		if len(chunk.Embedding) == 0 {
			continue
		}

		score := CosineSimiliarity(queryEmbedding, chunk.Embedding)
		results = append(results, Result{Chunk: chunk, Score: score})

	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if topK > len(results) {
		topK = len(results)
	}

	return results[:topK]
}
