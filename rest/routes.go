package rest

import (
	"net/http"
	"research-agent-backend/embeddings"
	"research-agent-backend/sources"
	"research-agent-backend/websearch"
)

// NewRouter creates HTTP router and registers the API endpoints required by the frontend.

func NewRouter(store *sources.Store, embedder embeddings.Embedder, searcher websearch.Searcher) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/research", researchHandler(store, embedder, searcher))
	mux.HandleFunc("/api/sources", sourceHandler(store, embedder))

	return corsMiddleware(mux)
}
