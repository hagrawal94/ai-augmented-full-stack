package document

import (
	"backend/pkg/tokenizer"
	"strings"
	"testing"
)

func TestChunker_ChunkDocument_Determinism(t *testing.T) {
	config := ChunkConfig{
		MaxChunkTokens: 10,
		Overlap:        2,
	}
	tzer := tokenizer.NewTiktokenTokenizer()
	chunker := NewChunker(config, tzer)

	doc := Document{
		ID:      "test-doc-1",
		Path:    "/test/doc.md",
		Type:    Markdown,
		Title:   "Test Document",
		Content: "This is a test document with some content that should be chunked deterministically",
	}

	// Chunk twice
	chunks1, err1 := chunker.ChunkDocument(doc)
	chunks2, err2 := chunker.ChunkDocument(doc)

	if err1 != nil || err2 != nil {
		t.Fatalf("Unexpected errors: %v, %v", err1, err2)
	}

	// Should produce identical results
	if len(chunks1) != len(chunks2) {
		t.Fatalf("Different number of chunks: %d vs %d", len(chunks1), len(chunks2))
	}

	for i := range chunks1 {
		if chunks1[i].ID != chunks2[i].ID {
			t.Errorf("Chunk %d: different IDs: %s vs %s", i, chunks1[i].ID, chunks2[i].ID)
		}
		if chunks1[i].Content != chunks2[i].Content {
			t.Errorf("Chunk %d: different content", i)
		}
	}
}

func TestChunker_ChunkDocument_Overlap(t *testing.T) {
	config := ChunkConfig{
		MaxChunkTokens: 5,
		Overlap:        2,
	}
	tzer := tokenizer.NewTiktokenTokenizer()
	chunker := NewChunker(config, tzer)

	doc := Document{
		ID:      "test-doc-2",
		Path:    "/test/doc.md",
		Type:    Markdown,
		Title:   "Test",
		Content: "one two three four five six seven eight nine ten",
	}

	chunks, err := chunker.ChunkDocument(doc)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// With size 5 and overlap 2, we should get multiple chunks
	if len(chunks) < 2 {
		t.Fatalf("Expected at least 2 chunks, got %d", len(chunks))
	}

	// Check that chunks overlap
	for i := 0; i < len(chunks)-1; i++ {
		chunk1Words := strings.Fields(chunks[i].Content)
		chunk2Words := strings.Fields(chunks[i+1].Content)

		// Last words of chunk1 should appear in chunk2
		if len(chunk1Words) >= config.Overlap && len(chunk2Words) >= config.Overlap {
			overlap1 := chunk1Words[len(chunk1Words)-config.Overlap:]
			overlap2 := chunk2Words[:config.Overlap]

			if strings.Join(overlap1, " ") != strings.Join(overlap2, " ") {
				t.Errorf("Chunks %d and %d don't have expected overlap", i, i+1)
			}
		}
	}
}

func TestChunker_ChunkDocument_EmptyContent(t *testing.T) {
	tzer := tokenizer.NewTiktokenTokenizer()
	chunker := NewChunker(DefaultChunkConfig(), tzer)

	doc := Document{
		ID:      "empty-doc",
		Path:    "/test/empty.md",
		Type:    Markdown,
		Title:   "Empty",
		Content: "",
	}

	_, err := chunker.ChunkDocument(doc)
	if err == nil {
		t.Error("Expected error for empty content, got nil")
	}
}

func TestChunker_ChunkDocument_Metadata(t *testing.T) {
	config := ChunkConfig{
		MaxChunkTokens: 10,
		Overlap:        0,
	}
	tzer := tokenizer.NewTiktokenTokenizer()
	chunker := NewChunker(config, tzer)

	doc := Document{
		ID:      "metadata-test",
		Path:    "/test/metadata.md",
		Type:    Code,
		Title:   "Metadata Test",
		Content: "This is a test document for metadata validation",
	}

	chunks, err := chunker.ChunkDocument(doc)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	for i, chunk := range chunks {
		// Verify source metadata
		if chunk.Source.DocumentID != doc.ID {
			t.Errorf("Chunk %d: wrong document ID: %s", i, chunk.Source.DocumentID)
		}
		if chunk.Source.DocumentType != doc.Type {
			t.Errorf("Chunk %d: wrong document type: %s", i, chunk.Source.DocumentType)
		}
		if chunk.Source.Path != doc.Path {
			t.Errorf("Chunk %d: wrong path: %s", i, chunk.Source.Path)
		}
		if chunk.Source.Title != doc.Title {
			t.Errorf("Chunk %d: wrong title: %s", i, chunk.Source.Title)
		}

		// Verify offsets are sensible
		if chunk.Source.StartOffset < 0 {
			t.Errorf("Chunk %d: negative start offset: %d", i, chunk.Source.StartOffset)
		}
		if chunk.Source.EndOffset <= chunk.Source.StartOffset {
			t.Errorf("Chunk %d: end offset not greater than start: %d <= %d", i, chunk.Source.EndOffset, chunk.Source.StartOffset)
		}
	}
}

func TestGenerateChunkID_Stability(t *testing.T) {
	docID := "test-doc"
	offset := 100

	id1 := generateChunkID(docID, offset)
	id2 := generateChunkID(docID, offset)

	if id1 != id2 {
		t.Errorf("Chunk IDs not stable: %s vs %s", id1, id2)
	}

	// Different offset should produce different ID
	id3 := generateChunkID(docID, 200)
	if id1 == id3 {
		t.Error("Different offsets produced same ID")
	}
}
