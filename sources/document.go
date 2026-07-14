package sources

type Document struct {
	ID          string
	Name        string
	ContentType string
	Content     string
}

type Chunk struct {
	ID         string
	DocumentID string
	FileName   string
	Content    string
	Embedding  []float64
}
