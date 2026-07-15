package rest

import (
	"net/http"
	"research-agent-backend/agent"
	"research-agent-backend/embeddings"
	"research-agent-backend/sources"
)

// NewRouter creates HTTP router and registers the API endpoints required by the frontend.

func NewRouter(store *sources.Store, embedder embeddings.Embedder, researchAgent *agent.Agent) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/research", researchHandler(researchAgent))
	mux.HandleFunc("/api/sources", sourceHandler(store, embedder))

	return corsMiddleware(mux)
}
