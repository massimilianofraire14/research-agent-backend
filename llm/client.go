package llm

import "context"

// Client streams generated text from a language model.

type Client interface {
	Stream(ctx context.Context, prompt string, onChunk func(string) error) error
}
