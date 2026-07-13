package rest

import "net/http"

// NewRouter creates HTTP router and registers the API endpoints required by the frontend.

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/research", researchHandler)
	mux.HandleFunc("/api/sources", sourceHandler)

	return corsMiddleware(mux)
}
