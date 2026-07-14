package main

import (
	"log"
	"net/http"
	"research-agent-backend/embeddings"
	"research-agent-backend/rest"
	"research-agent-backend/sources"
)

func main() {

	store := sources.NewStore()

	embedder := embeddings.NewOllamaEmbedder("http://localhost:11434", "embeddinggemma")

	router := rest.NewRouter(store, embedder)

	log.Println("Backend listening on http://localhost:8787")

	if err := http.ListenAndServe(":8787", router); err != nil {
		log.Fatal(err)
	}

}
