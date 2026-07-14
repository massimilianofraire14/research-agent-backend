package embeddings

import "context"

//Embedder converts text inputs into embeddings.

type Embedder interface {
	Embed(ctx context.Context,
		texts []string,
	) ([][]float64, error)
}
