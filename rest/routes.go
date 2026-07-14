package rest

import (
	"net/http"
	"research-agent-backend/embeddings"
	"research-agent-backend/sources"
)

// NewRouter creates HTTP router and registers the API endpoints required by the frontend.

func NewRouter(store *sources.Store, embedder embeddings.Embedder) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/research", researchHandler(store, embedder))
	mux.HandleFunc("/api/sources", sourceHandler(store, embedder))

	return corsMiddleware(mux)
}
