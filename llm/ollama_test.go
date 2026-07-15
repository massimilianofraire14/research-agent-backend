package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOllamaClientStreamsGeneratedChunks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-ndjson")

		fmt.Fprintln(w, `{"response":"Hello","done":false}`)
		fmt.Fprintln(w, `{"response":"world","done":true}`)
		fmt.Fprintln(w, `{"response":"","done":true}`)
	}))

	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")

	callbackCalls := 0

	err := client.Stream(context.Background(), "rest prompt", func(chunk string) error {
		callbackCalls++
		return fmt.Errorf("client disconnected")
	})

	if err == nil {
		t.Fatal("Expected callback error, got nil")
	}

	if callbackCalls != 1 {
		t.Fatalf("Expected 1 callback call, got  %d", callbackCalls)
	}
}

func TestOllamaClientRespectsContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))

	defer server.Close()

	client := NewOllamaClient(server.URL, "test-model")

	ctx, cancel := context.WithCancel(context.Background())

	cancel()

	err := client.Stream(ctx, "test prompt", func(chunk string) error {
		return nil
	})

	if err == nil {
		t.Fatal("Expected context cancellation error, got nil")
	}
}
