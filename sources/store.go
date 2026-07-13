package sources

import (
	"strconv"
	"sync"
)

type Store struct {
	mu        sync.RWMutex
	documents []Document
	nextID    int
}

//NewStore creates an empty in-memory document store.

func NewStore() *Store {
	return &Store{
		documents: make([]Document, 0),
		nextID:    1,
	}
}

// Create stores a source document and returns the stored value.

func (store *Store) Create(name, contentType, content string) Document {
	store.mu.Lock()
	defer store.mu.Unlock()

	document := Document{
		ID:          strconv.Itoa(store.nextID),
		Name:        name,
		ContentType: contentType,
		Content:     content,
	}
	store.nextID++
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
