package sources

import "testing"

func TestChunkTextReturnsSingleChunkForShortText(t *testing.T) {
	text := "one two three four five"

	chunks := ChunkText(text, 10, 2)

	if len(chunks) != 1 {
		t.Errorf("Expected 1 chunk, got %d", len(chunks))
	}

	if chunks[0] != text {
		t.Errorf("expected %q, got %q", text, chunks[0])
	}
}

func TestChunkTextCreatesOverlappingChunks(t *testing.T) {
	text := "one two three four five six seven eight nine ten"

	chunks := ChunkText(text, 5, 2)

	expectedChunks := []string{
		"one two three four five",
		"four five six seven eight",
		"seven eight nine ten",
	}

	if len(chunks) != len(expectedChunks) {
		t.Fatalf("expected 3 chunks, got %d", len(chunks))
	}

	for i, expected := range expectedChunks {
		if chunks[i] != expected {
			t.Errorf("Expected chunk %d to be %q, got %q", i, expected, chunks[i])
		}
	}
}

func TestChunkTextRejectsInvalidConfiguration(t *testing.T) {
	text := "one two three"

	if chunks := ChunkText(text, 0, 0); len(chunks) != 0 {
		t.Errorf("Expected 0 chunks for chunkSize=0, got %d", len(chunks))
	}

	if chunks := ChunkText(text, 3, 3); len(chunks) != 0 {
		t.Errorf("Expected 0 chunks for overlap >= chunkSize, got %d", len(chunks))
	}
}
