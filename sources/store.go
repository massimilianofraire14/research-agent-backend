package sources

import (
	"strconv"
	"sync"
)

type Store struct {
	mu             sync.RWMutex
	documents      []Document
	chunks         []Chunk
	nextDocumentID int
	nextChunkID    int
}

//NewStore creates an empty in-memory document store.

func NewStore() *Store {
	return &Store{
		documents:      make([]Document, 0),
		chunks:         make([]Chunk, 0),
		nextDocumentID: 1,
		nextChunkID:    1,
	}
}

// Create stores a source document and returns the stored value.

func (store *Store) Create(name, contentType, content string) Document {
	store.mu.Lock()
	defer store.mu.Unlock()

	document := Document{
		ID:          strconv.Itoa(store.nextDocumentID),
		Name:        name,
		ContentType: contentType,
		Content:     content,
	}
	store.nextDocumentID++
	store.documents = append(store.documents, document)
	return document
}

// List returns all stored documents.

func (store *Store) List() []Document {
	store.mu.RLock()
	defer store.mu.RUnlock()

	result := make([]Document, len(store.documents))
	copy(result, store.documents)
	return result

}

// CreateChunks stores text chunks associated with a document.
func (store *Store) CreateChunks(documentID string, fileName string, contents []string, embeddings [][]float64) []Chunk {
	store.mu.Lock()
	defer store.mu.Unlock()

	if len(contents) != len(embeddings) {
		return []Chunk{}
	}

	created := make([]Chunk, 0, len(contents))

	for i, content := range contents {
		chunk := Chunk{
			ID:         strconv.Itoa(store.nextChunkID),
			DocumentID: documentID,
			FileName:   fileName,
			Content:    content,
			Embedding:  embeddings[i],
		}

		store.nextChunkID++
		store.chunks = append(store.chunks, chunk)
		created = append(created, chunk)

	}

	return created
}

// ListChunks returns all stored chunks for a given document ID.

func (store *Store) ListChunks(documentID string) []Chunk {
	store.mu.RLock()
	defer store.mu.RUnlock()

	result := make([]Chunk, len(store.chunks))
	copy(result, store.chunks)
	return result
}

// ListAllChunks returns a copy of all currently stored chunks.

func (store *Store) ListAllChunks() []Chunk {
	store.mu.RLock()
	defer store.mu.RUnlock()

	result := make([]Chunk, len(store.chunks))
	copy(result, store.chunks)

	return result
}
