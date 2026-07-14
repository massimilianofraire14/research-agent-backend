package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"research-agent-backend/embeddings"
	"research-agent-backend/retrieval"
	"research-agent-backend/sources"
)

const defaultTopK = 5

type researchRequest struct {
	Request string `json:"request"`
}

type researchResponse struct {
	Message string `json:"message"`
}

func researchHandler(store *sources.Store, embedder embeddings.Embedder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		var request researchRequest

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if strings.TrimSpace(request.Request) == "" {
			writeJSONError(w, http.StatusBadRequest, "request field is required")
			return
		}

		queryEmbeddings, err := embedder.Embed(r.Context(), []string{request.Request})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "failed to generate embeddings")
			return
		}

		if len(queryEmbeddings) == 0 {
			writeJSONError(w, http.StatusInternalServerError, "embedding service returned no query embedding")
			return
		}

		queryEmbedding := queryEmbeddings[0]

		chunks := store.ListAllChunks()

		results := retrieval.Retrieve(
			queryEmbedding,
			chunks,
			defaultTopK,
		)

		flusher, ok := w.(http.Flusher)
		if !ok {
			writeJSONError(w, http.StatusInternalServerError, "streaming is not supported")
			return
		}

		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")

		responseChunks := []string{
			"# Research Report\n\n",
			fmt.Sprintf("Research request: **%s**\n\n", request.Request),
			"## Retrieved local sources\n\n",
		}

		if len(results) == 0 {
			responseChunks = append(responseChunks, "No relevant local sources found.\n\n")
		} else {
			for i, result := range results {
				responseChunks = append(
					responseChunks,
					fmt.Sprintf(
						"### Source %d\n\nFile: `%s`\n\nSimilarity: `%.4f`\n\n%s\n\n",
						i+1,
						result.Chunk.FileName,
						result.Score,
						result.Chunk.Content,
					),
				)
			}
		}
		for _, chunk := range responseChunks {
			select {
			case <-r.Context().Done():
				return
			default:
			}

			if _, err := fmt.Fprint(w, chunk); err != nil {
				return
			}

			flusher.Flush()

			time.Sleep(500 * time.Millisecond)
		}
	}
}
