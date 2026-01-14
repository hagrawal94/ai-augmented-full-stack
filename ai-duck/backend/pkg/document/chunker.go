package document

import (
	"backend/pkg/tokenizer"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// ChunkConfig defines chunking parameters
type ChunkConfig struct {
	MaxChunkTokens int // Maximum tokens per chunk
	Overlap        int // Overlap tokens between chunks
}

// DefaultChunkConfig returns sensible defaults
func DefaultChunkConfig() ChunkConfig {
	return ChunkConfig{
		MaxChunkTokens: 512,
		Overlap:        50,
	}
}

// Chunker splits documents into chunks deterministically
type Chunker struct {
	config    ChunkConfig
	tokenizer tokenizer.Tokenizer
}

// NewChunker creates a new chunker with the given configuration
func NewChunker(config ChunkConfig, t tokenizer.Tokenizer) *Chunker {
	return &Chunker{
		config:    config,
		tokenizer: t,
	}
}

// ChunkDocument splits a document into stable chunks based on tokens
func (c *Chunker) ChunkDocument(doc Document) ([]Chunk, error) {
	if doc.Content == "" {
		return nil, fmt.Errorf("document %s has empty content", doc.ID)
	}

	// 1. Normalize content
	normalizedContent := c.tokenizer.Normalize(doc.Content)

	totalTokens := c.tokenizer.CountTokens(normalizedContent)
	if totalTokens == 0 {
		return nil, fmt.Errorf("document %s has no tokens", doc.ID)
	}

	chunks := make([]Chunk, 0)
	startToken := 0

	for startToken < totalTokens {
		// Determine chunk end
		endToken := startToken + c.config.MaxChunkTokens
		if endToken > totalTokens {
			endToken = totalTokens
		}

		// Extract chunk text using token slicing
		chunkContent, err := c.tokenizer.SliceByTokens(normalizedContent, startToken, endToken)
		if err != nil {
			return nil, fmt.Errorf("failed to slice tokens for document %s: %v", doc.ID, err)
		}

		// Recalculate actual token count
		tokenCount := c.tokenizer.CountTokens(chunkContent)

		// Calculate character offsets (best effort)
		startOffset := strings.Index(normalizedContent, chunkContent)
		if startOffset == -1 {
			startOffset = startToken * 4
		}
		endOffset := startOffset + len(chunkContent)

		// Calculate content hash (Point 2)
		hash := sha256.Sum256([]byte(chunkContent))
		hashStr := hex.EncodeToString(hash[:])

		// Generate stable chunk ID
		chunkID := generateChunkID(doc.ID, startOffset)

		chunk := Chunk{
			ID:         chunkID,
			Content:    chunkContent,
			TokenCount: tokenCount,
			Hash:       hashStr,
			Source: SourceMetadata{
				DocumentID:   doc.ID,
				DocumentType: doc.Type,
				Path:         doc.Path,
				Title:        doc.Title,
				StartOffset:  startOffset,
				EndOffset:    endOffset,
				ContentHash:  hashStr,
			},
		}

		chunks = append(chunks, chunk)

		// Move to next chunk with overlap
		if endToken >= totalTokens {
			break
		}
		startToken = endToken - c.config.Overlap
		if startToken <= startToken-c.config.MaxChunkTokens { // prevent infinite loop
			startToken = endToken
		}
		if startToken < 0 {
			startToken = 0
		}
		// Ensure progress
		if startToken >= endToken {
			startToken = endToken // fallback
		}
	}

	return chunks, nil
}

// generateChunkID creates a stable ID for a chunk
// Format: hash(docID + offset)
func generateChunkID(docID string, offset int) string {
	data := fmt.Sprintf("%s:%d", docID, offset)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:16]) // Use first 16 bytes for brevity
}
