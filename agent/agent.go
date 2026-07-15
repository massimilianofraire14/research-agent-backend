package agent

import (
	"context"
	"fmt"
	"research-agent-backend/embeddings"
	"research-agent-backend/llm"
	"research-agent-backend/retrieval"
	"research-agent-backend/sources"
	"research-agent-backend/websearch"
	"sync"
)

const defaultTopK = 5

// Agent coordinates local retrieval, external search, prompt construction and streamed language-model generation.

type Agent struct {
	store     *sources.Store
	embedder  embeddings.Embedder
	searcher  websearch.Searcher
	llmClient llm.Client
}

// New creates a research agent with the required application dependencies.

func New(store *sources.Store, embedder embeddings.Embedder, searcher websearch.Searcher, llmClient llm.Client) *Agent {
	return &Agent{
		store:     store,
		embedder:  embedder,
		searcher:  searcher,
		llmClient: llmClient,
	}
}

// Research gathers relevant local and external evidence and streams a grounded research report through onChunk.

func (agent *Agent) Research(ctx context.Context, request string, onChunk func(string) error) error {

	if onChunk == nil {
		return fmt.Errorf("onChunk callback is required")
	}

	var localResults []retrieval.Result
	var localErr error

	var webResults []websearch.Result
	var webErr error

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		queryEmbeddings, err := agent.embedder.Embed(ctx, []string{request})

		if err != nil {
			localErr = fmt.Errorf("failed to embed research request: %w", err)
			return
		}

		if len(queryEmbeddings) == 0 {
			localErr = fmt.Errorf("embedding service returned no query embedding")
			return
		}

		chunks := agent.store.ListAllChunks()
		localResults = retrieval.Retrieve(queryEmbeddings[0], chunks, defaultTopK)
	}()

	go func() {
		defer wg.Done()
		webResults, webErr = agent.searcher.Search(ctx, request)
	}()

	wg.Wait()

	if localErr != nil {
		return fmt.Errorf("local retrieval failed: %w", localErr)
	}

	if webErr != nil {
		return fmt.Errorf("web search failed: %w", webErr)
	}

	if localErr != nil && webErr != nil {
		return fmt.Errorf("both local retrieval and web search failed: local error: %v, web error: %v", localErr, webErr)
	}

	prompt := buildResearchPrompt(request, localResults, webResults)

	return agent.llmClient.Stream(ctx, prompt, onChunk)

}
