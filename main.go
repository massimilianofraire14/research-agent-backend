package main

import (
	"log"
	"net/http"
	"os"

	"research-agent-backend/agent"
	"research-agent-backend/embeddings"
	"research-agent-backend/llm"
	"research-agent-backend/rest"
	"research-agent-backend/sources"
	"research-agent-backend/websearch"
)

func main() {

	store := sources.NewStore()

	embedder := embeddings.NewOllamaEmbedder("http://localhost:11434", "embeddinggemma")

	tavilyAPIKey := os.Getenv("TAVILY_API_KEY")

	if tavilyAPIKey == "" {
		log.Fatal("TAVILY_API_KEY environment variable is required")
	}

	searcher := websearch.NewTavilySearcher(tavilyAPIKey)

	llmClient := llm.NewOllamaClient("http://localhost:11434", "qwen3:4b")

	researchAgent := agent.New(store, embedder, searcher, llmClient)

	router := rest.NewRouter(store, embedder, researchAgent)

	log.Println("Backend listening on http://localhost:8787")

	if err := http.ListenAndServe(":8787", router); err != nil {
		log.Fatal(err)
	}
}
