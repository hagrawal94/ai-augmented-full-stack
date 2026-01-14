package embedding

// Embedder is the abstract interface for generating embeddings
type Embedder interface {
	// Embed generates an embedding for a single text
	Embed(text string) ([]float64, error)

	// EmbedBatch generates embeddings for multiple texts
	// More efficient than calling Embed repeatedly
	EmbedBatch(texts []string) ([][]float64, error)

	// Dimension returns the embedding dimension
	Dimension() int
}
