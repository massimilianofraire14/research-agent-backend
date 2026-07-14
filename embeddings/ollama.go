package embeddings

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type OllamaEmbedder struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

//NewOllamaEmbedder creates an embedder backed by a local Ollama server.

func NewOllamaEmbedder(baseURL, model string) *OllamaEmbedder {
	return &OllamaEmbedder{
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

type ollamaEmbedRequest struct {
	Model string   `json:"model"`
	Input []string `json:"input"`
}

type ollamaEmbedResponse struct {
	Embeddings [][]float64 `json:"embeddings"`
}

func (embedder *OllamaEmbedder) Embed(
	ctx context.Context,
	texts []string,
) ([][]float64, error) {
	if len(texts) == 0 {
		return [][]float64{}, nil
	}

	requestBody := ollamaEmbedRequest{
		Model: embedder.model,
		Input: texts,
	}

	jsonBody, err := json.Marshal(requestBody)

	if err != nil {
		return nil, fmt.Errorf("failed to encode embedding request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, embedder.baseURL+"/api/embed", bytes.NewReader(jsonBody))

	if err != nil {
		return nil, fmt.Errorf("failed to create embedding request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := embedder.httpClient.Do(request)

	if err != nil {
		return nil, fmt.Errorf("embedding request failed: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))
		if readErr != nil {
			return nil, fmt.Errorf("Ollama embedding API returned status %d", response.StatusCode)
		}
		return nil, fmt.Errorf("Ollama embedding API returned status %d: %s", response.StatusCode, string(body))
	}

	var ollamaResponse ollamaEmbedResponse

	if err := json.NewDecoder(response.Body).Decode(&ollamaResponse); err != nil {
		return nil, fmt.Errorf("failed to decode embedding response: %w", err)
	}

	if len(ollamaResponse.Embeddings) != len(texts) {
		return nil, fmt.Errorf("embedding response length mismatch: expected %d embeddings, got %d", len(texts), len(ollamaResponse.Embeddings))
	}

	return ollamaResponse.Embeddings, nil
}
