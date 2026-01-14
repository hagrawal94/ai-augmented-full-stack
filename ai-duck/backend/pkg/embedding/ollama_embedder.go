package embedding

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
)

// OllamaEmbedder implements Embedder using Ollama
type OllamaEmbedder struct {
	baseURL   string
	model     string
	dimension int
	client    *http.Client
}

// NewOllamaEmbedder creates a new Ollama embedder
func NewOllamaEmbedder(baseURL, model string, dimension int) *OllamaEmbedder {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if model == "" {
		model = "llama3"
	}
	return &OllamaEmbedder{
		baseURL:   baseURL,
		model:     model,
		dimension: dimension,
		client:    &http.Client{},
	}
}

type ollamaEmbedRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type ollamaEmbedResponse struct {
	Embeddings [][]float64 `json:"embeddings"`
	Embedding  []float64   `json:"embedding"` // Try both formats
}

// Embed generates an embedding for a single text
func (e *OllamaEmbedder) Embed(text string) ([]float64, error) {
	reqBody := ollamaEmbedRequest{
		Model:  e.model,
		Prompt: text,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	resp, err := e.client.Post(
		e.baseURL+"/api/embeddings",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("ollama embeddings request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama embeddings failed with status %d: %s", resp.StatusCode, string(body))
	}

	var embedResp ollamaEmbedResponse
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if err := json.Unmarshal(bodyBytes, &embedResp); err != nil {
		return nil, fmt.Errorf("decoding response: %w (body: %s)", err, string(bodyBytes))
	}

	var embedding []float64

	// Try embeddings array first (batch format)
	if len(embedResp.Embeddings) > 0 {
		embedding = embedResp.Embeddings[0]
	} else if len(embedResp.Embedding) > 0 {
		// Try single embedding format
		embedding = embedResp.Embedding
	} else {
		return nil, fmt.Errorf("ollama returned no embeddings (response: %s)", string(bodyBytes))
	}

	actualDim := len(embedding)
	if actualDim == 0 {
		return nil, fmt.Errorf("ollama returned empty embedding vector (response: %s)", string(bodyBytes))
	}

	// Auto-detect dimension on first call if mismatch
	if actualDim != e.dimension {
		fmt.Printf("Warning: Embedding dimension mismatch. Expected %d, got %d. Auto-updating.\n", e.dimension, actualDim)
		e.dimension = actualDim
	}

	// L2 Normalize
	return normalize(embedding), nil
}

func normalize(v []float64) []float64 {
	var norm float64
	for _, val := range v {
		norm += val * val
	}
	norm = math.Sqrt(norm)
	if norm == 0 {
		return v
	}
	res := make([]float64, len(v))
	for i, val := range v {
		res[i] = val / norm
	}
	return res
}

// EmbedBatch generates embeddings for multiple texts
func (e *OllamaEmbedder) EmbedBatch(texts []string) ([][]float64, error) {
	embeddings := make([][]float64, len(texts))
	for i, text := range texts {
		embedding, err := e.Embed(text)
		if err != nil {
			return nil, fmt.Errorf("embedding text %d: %w", i, err)
		}
		embeddings[i] = embedding
	}
	return embeddings, nil
}

// Dimension returns the embedding dimension
func (e *OllamaEmbedder) Dimension() int {
	return e.dimension
}
