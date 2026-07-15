package rest

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"research-agent-backend/agent"
	"research-agent-backend/sources"
	"research-agent-backend/websearch"
)

type testEmbedder struct{}

func (embedder *testEmbedder) Embed(ctx context.Context, texts []string) ([][]float64, error) {
	return [][]float64{{1, 0}}, nil
}

type testSearcher struct{}

func (searcher *testSearcher) Search(ctx context.Context, query string) ([]websearch.Result, error) {
	return []websearch.Result{
		{Title: "Test source",
			URL:     "https://example.com/",
			Content: "External evidence."},
	}, nil
}

type testLLM struct {
	response string
}

func (client *testLLM) Stream(ctx context.Context, prompt string, onChunk func(string) error) error {
	return onChunk(client.response)
}

func newTestResearchAgent() *agent.Agent {
	store := sources.NewStore()
	embedder := &testEmbedder{}
	searcher := &testSearcher{}
	llmClient := &testLLM{response: "# Test report"}

	return agent.New(store, embedder, searcher, llmClient)
}

func TestResearchHandlerRejectsWrongMethod(t *testing.T) {
	handler := researchHandler(newTestResearchAgent())

	request := httptest.NewRequest(http.MethodGet, "/api/research", nil)

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, recorder.Code)
	}
}

func TestResearchHandlerRejectsMalformedJSON(t *testing.T) {
	handler := researchHandler(newTestResearchAgent())

	request := httptest.NewRequest(http.MethodPost, "/api/research", strings.NewReader(`{"request":`))

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestResearchHandlerRejectsEmptyRequest(t *testing.T) {
	handler := researchHandler(newTestResearchAgent())

	body := []byte(`{"request":"    "}`)
	request := httptest.NewRequest(http.MethodPost, "/api/research", bytes.NewReader(body))

	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}

}

func TestResearchHandlerStreamsGeneratedReport(t *testing.T) {
	handler := researchHandler(newTestResearchAgent())

	body := []byte(`{"request":"test research question"}`)

	request := httptest.NewRequest(http.MethodPost, "/api/research", bytes.NewReader(body))

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, recorder.Code)
	}

	if !strings.Contains(recorder.Body.String(), "# Test report") {
		t.Errorf("Expected response to contain '# Test report', got %s", recorder.Body.String())
	}
}
