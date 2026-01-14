package vectorstore

import (
	"backend/pkg/document"
	"testing"
)

type mockVectorStore struct {
	chunks     map[string][]document.Chunk
	embeddings map[string][][]float64
}

func (m *mockVectorStore) Add(collection string, chunks []document.Chunk, embeddings [][]float64) error {
	if m.chunks == nil {
		m.chunks = make(map[string][]document.Chunk)
		m.embeddings = make(map[string][][]float64)
	}
	m.chunks[collection] = append(m.chunks[collection], chunks...)
	m.embeddings[collection] = append(m.embeddings[collection], embeddings...)
	return nil
}

func (m *mockVectorStore) Query(collection string, vector []float64, topK int, filter map[string]interface{}) ([]RetrievedChunk, error) {
	results := make([]RetrievedChunk, 0)
	chunks, ok := m.chunks[collection]
	if !ok {
		return results, nil
	}

	for i, chunk := range chunks {
		if i >= topK {
			break
		}
		results = append(results, RetrievedChunk{
			Chunk:           chunk,
			SimilarityScore: 0.95,
		})
	}
	return results, nil
}

func (m *mockVectorStore) List(collection string) ([]document.Chunk, error) {
	return m.chunks[collection], nil
}

func (m *mockVectorStore) Close() error {
	return nil
}

func TestVectorStoreContract(t *testing.T) {
	var vs VectorStore = &mockVectorStore{}

	chunks := []document.Chunk{
		{ID: "c1", Content: "content 1", Source: document.SourceMetadata{DocumentID: "d1"}},
		{ID: "c2", Content: "content 2", Source: document.SourceMetadata{DocumentID: "d1"}},
	}
	embeddings := [][]float64{
		{0.1, 0.2},
		{0.3, 0.4},
	}

	err := vs.Add("test_col", chunks, embeddings)
	if err != nil {
		t.Fatalf("Add failed: %v", err)
	}

	results, err := vs.Query("test_col", embeddings[0], 1, nil)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}

	if results[0].Chunk.ID != "c1" {
		t.Errorf("Expected chunk ID c1, got %s", results[0].Chunk.ID)
	}
}
