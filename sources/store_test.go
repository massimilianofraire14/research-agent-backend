package sources

import "testing"

func TestCreateChunksStoresDocumentAssociation(t *testing.T) {
	store := NewStore()
	document := store.Create("notes.txt", "text/plain", "one two three four five six seven eight")
	contents := []string{"one two three four five", "four five six seven eight"}
	chunks := store.CreateChunks(document.ID, contents)

	if len(chunks) != len(contents) {
		t.Fatalf("Expected %d chunks, got %d", len(contents), len(chunks))
	}

	for _, chunk := range chunks {
		if chunk.DocumentID != document.ID {
			t.Errorf("Expected chunk to be associated with document ID %s, got %s", document.ID, chunk.DocumentID)
		}
	}
}

func TestListChunksReturnsStoredChunks(t *testing.T) {
	store := NewStore()
	document := store.Create(
		"test.txt",
		"text/plain",
		"some content",
	)

	store.CreateChunks(
		document.ID,
		[]string{"chunk1", "chunk2"},
	)

	chunks := store.ListChunks(document.ID)

	if len(chunks) != 2 {
		t.Fatalf("Expected 2 chunks, got %d", len(chunks))
	}
}
