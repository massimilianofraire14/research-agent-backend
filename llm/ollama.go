package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type OllamaClient struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

// NewOllamaClient creates a streaming language-model client backed by Ollama.

func NewOllamaClient(baseURL, model string) *OllamaClient {
	return &OllamaClient{
		baseURL: baseURL,
		model:   model,
		httpClient: &http.Client{
			Timeout: 2 * time.Minute,
		},
	}
}

type ollamaGenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaGenerateChunk struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
	Error    string `json:"error"`
}

func (client *OllamaClient) Stream(
	ctx context.Context,
	prompt string,
	onChunk func(string) error,
) error {

	if strings.TrimSpace(prompt) == "" {
		return fmt.Errorf("prompt must not be empty")
	}

	if onChunk == nil {
		return fmt.Errorf("onChunk callback must not be nil")
	}

	requestBody := ollamaGenerateRequest{
		Model:  client.model,
		Prompt: prompt,
		Stream: true,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to encode Ollama generation request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.baseURL+"/api/generate", bytes.NewReader(jsonBody))

	if err != nil {
		return fmt.Errorf("failed to create Ollama generation request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := client.httpClient.Do(request)

	if err != nil {
		return fmt.Errorf("Ollama generation request failed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))

		if readErr != nil {
			return fmt.Errorf("Ollama generation API returned status %d", response.StatusCode)
		}

		return fmt.Errorf("Ollama generation API returned status %d: %s", response.StatusCode, string(body))

	}

	scanner := bufio.NewScanner(response.Body)

	scanner.Buffer(make([]byte, 64*1024), 1024*1024) // Set buffer size to 1MB

	for scanner.Scan() {

		var chunk ollamaGenerateChunk

		if err := json.Unmarshal(scanner.Bytes(), &chunk); err != nil {
			return fmt.Errorf("failed to decode Ollama stream chunk: %w", err)
		}

		if chunk.Error != "" {
			return fmt.Errorf("Ollama stream returned an error: %s", chunk.Error)
		}

		if chunk.Response != "" {
			if err := onChunk(chunk.Response); err != nil {
				return fmt.Errorf("failed to process generated chunk: %w", err)
			}
		}

		if chunk.Done {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading Ollama stream: %w", err)
	}

	return nil
}
