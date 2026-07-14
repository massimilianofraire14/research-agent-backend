package websearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type TavilySearcher struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// NewTavilySearcher creates a web search client backed by Tavily.

func NewTavilySearcher(apiKey string) *TavilySearcher {
	return &TavilySearcher{
		apiKey:  apiKey,
		baseURL: "https://api.tavily.com",
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type tavilySearchRequest struct {
	Query       string `json:"query"`
	SearchDepth string `json:"search_depth"`
	MaxResults  int    `json:"max_results"`
}

type tavilySearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

type tavilySearchResponse struct {
	Results []tavilySearchResult `json:"results"`
}

func (searcher *TavilySearcher) Search(ctx context.Context, query string) ([]Result, error) {

	if strings.TrimSpace(query) == "" {
		return []Result{}, nil
	}

	requestBody := tavilySearchRequest{
		Query:       query,
		SearchDepth: "basic",
		MaxResults:  5,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to encode Tavily search request: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, searcher.baseURL+"/search", bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create Tavily search request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(
		"Authorization",
		"Bearer "+searcher.apiKey,
	)

	response, err := searcher.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("Tavily search request failed: %w", err)
	}

	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))

		if readErr != nil {
			return nil, fmt.Errorf("Tavily API returned status %d", response.StatusCode)
		}

		return nil, fmt.Errorf("Tavily API returned status %d: %s", response.StatusCode, string(body))
	}

	var tavilyResponse tavilySearchResponse

	if err := json.NewDecoder(response.Body).Decode(&tavilyResponse); err != nil {
		return nil, fmt.Errorf("failed to decode Tavily search response: %w", err)
	}

	results := make([]Result, 0, len(tavilyResponse.Results))

	for _, tavilyResult := range tavilyResponse.Results {
		results = append(results, Result{
			Title:   tavilyResult.Title,
			URL:     tavilyResult.URL,
			Content: tavilyResult.Content,
		})
	}

	return results, nil
}
