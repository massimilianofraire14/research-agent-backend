package rest

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"research-agent-backend/embeddings"
	"research-agent-backend/retrieval"
	"research-agent-backend/sources"
	"research-agent-backend/websearch"
)

const defaultTopK = 5

type researchRequest struct {
	Request string `json:"request"`
}

func researchHandler(
	store *sources.Store,
	embedder embeddings.Embedder,
	searcher websearch.Searcher,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(
				w,
				http.StatusMethodNotAllowed,
				"method not allowed",
			)
			return
		}

		var request researchRequest

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeJSONError(
				w,
				http.StatusBadRequest,
				"invalid JSON body",
			)
			return
		}

		if strings.TrimSpace(request.Request) == "" {
			writeJSONError(
				w,
				http.StatusBadRequest,
				"request is required",
			)
			return
		}

		var localResults []retrieval.Result
		var localErr error

		var webResults []websearch.Result
		var webErr error

		var wg sync.WaitGroup
		wg.Add(2)

		go func() {
			defer wg.Done()

			queryEmbeddings, err := embedder.Embed(
				r.Context(),
				[]string{request.Request},
			)
			if err != nil {
				localErr = err
				return
			}

			if len(queryEmbeddings) == 0 {
				localErr = fmt.Errorf(
					"embedding service returned no query embedding",
				)
				return
			}

			chunks := store.ListAllChunks()

			localResults = retrieval.Retrieve(
				queryEmbeddings[0],
				chunks,
				defaultTopK,
			)
		}()

		go func() {
			defer wg.Done()

			webResults, webErr = searcher.Search(
				r.Context(),
				request.Request,
			)
		}()

		wg.Wait()

		if localErr != nil {
			log.Printf("local retrieval failed: %v", localErr)
		}

		if webErr != nil {
			log.Printf("web search failed: %v", webErr)
		}

		if localErr != nil && webErr != nil {
			writeJSONError(
				w,
				http.StatusBadGateway,
				"failed to retrieve research sources",
			)
			return
		}

		flusher, ok := w.(http.Flusher)
		if !ok {
			writeJSONError(
				w,
				http.StatusInternalServerError,
				"streaming is not supported by this server",
			)
			return
		}

		w.Header().Set(
			"Content-Type",
			"text/markdown; charset=utf-8",
		)

		w.Header().Set(
			"Cache-Control",
			"no-cache",
		)

		responseChunks := []string{
			"# Research Report\n\n",
			fmt.Sprintf(
				"Research request: **%s**\n\n",
				request.Request,
			),
		}

		responseChunks = append(
			responseChunks,
			"## Retrieved local sources\n\n",
		)

		if localErr != nil {
			responseChunks = append(
				responseChunks,
				"Local source retrieval was unavailable.\n\n",
			)
		} else if len(localResults) == 0 {
			responseChunks = append(
				responseChunks,
				"No relevant uploaded source chunks were found.\n\n",
			)
		} else {
			for i, result := range localResults {
				responseChunks = append(
					responseChunks,
					fmt.Sprintf(
						"### Local source %d\n\n"+
							"File: `%s`\n\n"+
							"Similarity: `%.4f`\n\n"+
							"%s\n\n",
						i+1,
						result.Chunk.FileName,
						result.Score,
						result.Chunk.Content,
					),
				)
			}
		}

		responseChunks = append(
			responseChunks,
			"## External web sources\n\n",
		)

		if webErr != nil {
			responseChunks = append(
				responseChunks,
				"External web search was unavailable.\n\n",
			)
		} else if len(webResults) == 0 {
			responseChunks = append(
				responseChunks,
				"No external web results were found.\n\n",
			)
		} else {
			for i, result := range webResults {
				responseChunks = append(
					responseChunks,
					fmt.Sprintf(
						"### Web source %d\n\n"+
							"**%s**\n\n"+
							"%s\n\n"+
							"Source: %s\n\n",
						i+1,
						result.Title,
						result.Content,
						result.URL,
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
		}
	}
}
