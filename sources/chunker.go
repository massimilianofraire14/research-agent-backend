package sources

import "strings"

// ChunkText splits text into overlappling word-based chunks.

func ChunkText(text string, chunkSize, overlap int) []string {

	if chunkSize <= 0 {
		return []string{}
	}

	if overlap < 0 || overlap >= chunkSize {
		return []string{}
	}

	words := strings.Fields(text)

	if len(words) == 0 {
		return []string{}
	}

	chunks := make([]string, 0)

	step := chunkSize - overlap

	for start := 0; start < len(words); start += step {

		end := start + chunkSize

		if end > len(words) {
			end = len(words)
		}

		chunk := strings.Join(words[start:end], " ")

		chunks = append(chunks, chunk)

		if end == len(words) {
			break
		}
	}

	return chunks

}
