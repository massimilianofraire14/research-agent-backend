package rest

import (
	"net/http"
	"research-agent-backend/sources"
)

// NewRouter creates HTTP router and registers the API endpoints required by the frontend.

func NewRouter(store *sources.Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/research", researchHandler)
	mux.HandleFunc("/api/sources", sourceHandler(store))

	return corsMiddleware(mux)
}
