package sources

import "testing"

func TestCreateChunksStoresDocumentAssociation(t *testing.T) {
	store := NewStore()
	document := store.Create("notes.txt", "text/plain", "one two three four five six seven eight")
	contents := []string{"one two three four five", "four five six seven eight"}
	embeddings := [][]float64{
		{1.0, 0.0},
		{0.0, 1.0},
	}
	chunks := store.CreateChunks(document.ID, document.Name, contents, embeddings)

	if len(chunks) != len(contents) {
		t.Fatalf("Expected %d chunks, got %d", len(contents), len(chunks))
	}

	for _, chunk := range chunks {
		if chunk.DocumentID != document.ID {
			t.Errorf("Expected chunk to be associated with document ID %s, got %s", document.ID, chunk.DocumentID)
		}

		if chunk.FileName != document.Name {
			t.Errorf("Expected chunk to have file name %s, got %s", document.Name, chunk.FileName)
		}

		if len(chunk.Embedding) == 0 {
			t.Errorf("Expected chunk embedding to be stored")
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
	embeddings := [][]float64{
		{1.0},
		{2.0},
	}

	store.CreateChunks(
		document.ID,
		document.Name,
		[]string{"chunk1", "chunk2"},
		embeddings,
	)

	chunks := store.ListChunks(document.ID)

	if len(chunks) != 2 {
		t.Fatalf("Expected 2 chunks, got %d", len(chunks))
	}
}
