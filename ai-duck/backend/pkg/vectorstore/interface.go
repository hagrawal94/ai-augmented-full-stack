package vectorstore

import "backend/pkg/document"

// VectorStore is the abstract interface for vector storage and similarity search
// Implementations must be deterministic for the same inputs
type VectorStore interface {
	// Add stores chunks with their embeddings in a specific collection
	Add(collection string, chunks []document.Chunk, embeddings [][]float64) error

	// Query performs similarity search in a specific collection
	Query(collection string, vector []float64, topK int, Filter map[string]interface{}) ([]RetrievedChunk, error)

	// List retrieves all chunks from a collection (mainly for classification lookup)
	List(collection string) ([]document.Chunk, error)

	// Close releases resources
	Close() error
}

// RetrievedChunk represents a chunk with its similarity score
type RetrievedChunk struct {
	Chunk           document.Chunk
	SimilarityScore float64
}

// VectorStoreConfig holds connection configuration
type VectorStoreConfig struct {
	Type     string // "chroma", "qdrant", "weaviate"
	Host     string // e.g., "localhost:8000"
	Database string // database/collection name
}
