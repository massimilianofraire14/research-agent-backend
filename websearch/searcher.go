package websearch

import "context"

// Result represents one external web search result.

type Result struct {
	Title   string
	URL     string
	Content string
}

// Searcher retrieves external web sources relevant to the query.

type Searcher interface {
	Search(ctx context.Context, query string) ([]Result, error)
}
