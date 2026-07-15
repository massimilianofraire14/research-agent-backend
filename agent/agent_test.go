package agent

import (
	"context"
	"strings"
	"testing"

	"research-agent-backend/sources"
	"research-agent-backend/websearch"
)

type fakeEmbedder struct {
	embedding []float64
	err       error
}

func (fake *fakeEmbedder) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	if fake.err != nil {
		return nil, fake.err
	}

	return [][]float64{fake.embedding}, nil
}

type fakeSearcher struct {
	results []websearch.Result
	err     error
}

func (fake *fakeSearcher) Search(ctx context.Context, query string) ([]websearch.Result, error) {
	return fake.results, fake.err
}

type fakeLLM struct {
	receivedPrompt string
	response       string
	err            error
}

func (fake *fakeLLM) Stream(ctx context.Context, prompt string, onChunk func(string) error) error {
	fake.receivedPrompt = prompt
	if fake.err != nil {
		return fake.err
	}
	return onChunk(fake.response)
}

func TestAgentResearchCombinesLocalAndWebEvidence(t *testing.T) {
	store := sources.NewStore()
	document := store.Create(
		"battery.txt",
		"text/plain",
		"High temperatures accelerate battery degradation.",
	)

	store.CreateChunks(
		document.ID,
		document.Name,
		[]string{"High temperatures accelerate battery degradation."},
		[][]float64{{1, 0}},
	)

	embedder := &fakeEmbedder{embedding: []float64{1, 0}}

	searcher := &fakeSearcher{results: []websearch.Result{
		{
			Title:   "Battery aging study",
			URL:     "https://example.com/battery-aging",
			Content: "External evidence about thermal battery aging.",
		},
	}}

	llmClient := &fakeLLM{response: "# Generated report"}

	researchAgent := New(store, embedder, searcher, llmClient)

	var output strings.Builder

	err := researchAgent.Research(context.Background(), "How does temperature affect battery life?", func(chunk string) error {
		_, err := output.WriteString(chunk)
		return err
	})

	if err != nil {

		t.Fatalf("Research failed: %v", err)
	}

	if output.String() != "# Generated report" {
		t.Errorf("Unexpected output: %s", output.String())
	}

	if !strings.Contains(llmClient.receivedPrompt, "High temperatures accelerate battery degradation.") {
		t.Errorf("Local evidence not included in prompt")
	}

	if !strings.Contains(llmClient.receivedPrompt, "External evidence about thermal battery aging.") {
		t.Errorf("Web evidence not included in prompt")
	}
}
