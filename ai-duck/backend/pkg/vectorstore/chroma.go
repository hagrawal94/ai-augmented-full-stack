package vectorstore

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"

	"backend/pkg/document"
)

// ChromaAdapter implements VectorStore for Chroma DB with multi-collection support
type ChromaAdapter struct {
	baseURL     string
	internalIDs map[string]string // map collection name -> internal UUID
	mu          sync.RWMutex
	httpClient  *http.Client
}

// NewChromaAdapter creates a new Chroma DB adapter
func NewChromaAdapter(baseURL string) *ChromaAdapter {
	return &ChromaAdapter{
		baseURL:     baseURL,
		internalIDs: make(map[string]string),
		httpClient:  &http.Client{},
	}
}

// ensureCollection resolves the internal ID for a given collection name, creating it if needed
func (c *ChromaAdapter) ensureCollection(name string) (string, error) {
	c.mu.RLock()
	id, ok := c.internalIDs[name]
	c.mu.RUnlock()
	if ok {
		return id, nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Double check
	if id, ok := c.internalIDs[name]; ok {
		return id, nil
	}

	// 1. Try to get the collection first
	getUrl := fmt.Sprintf("%s/api/v2/tenants/default_tenant/databases/default_database/collections/%s", c.baseURL, name)
	resp, err := c.httpClient.Get(getUrl)
	if err == nil && resp.StatusCode == http.StatusOK {
		defer resp.Body.Close()
		var colInfo struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&colInfo); err == nil {
			c.internalIDs[name] = colInfo.ID
			return colInfo.ID, nil
		}
	}
	if resp != nil {
		resp.Body.Close()
	}

	// 2. If not found, create it
	createReq := map[string]interface{}{
		"name": name,
		"metadata": map[string]interface{}{
			"hnsw:space": "cosine",
		},
	}

	jsonData, err := json.Marshal(createReq)
	if err != nil {
		return "", fmt.Errorf("marshaling create request: %w", err)
	}

	createUrl := fmt.Sprintf("%s/api/v2/tenants/default_tenant/databases/default_database/collections", c.baseURL)
	resp, err = c.httpClient.Post(createUrl, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("chroma create collection failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusConflict {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("chroma create collection failed with status %d: %s", resp.StatusCode, string(body))
	}

	// 3. Resolve ID
	resp, err = c.httpClient.Get(getUrl)
	if err != nil {
		return "", fmt.Errorf("fetching collection after creation: %w", err)
	}
	defer resp.Body.Close()

	var colInfo struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&colInfo); err != nil {
		return "", fmt.Errorf("decoding collection info: %w", err)
	}
	c.internalIDs[name] = colInfo.ID

	return colInfo.ID, nil
}

type ChromaAddRequest struct {
	IDs        []string      `json:"ids"`
	Embeddings [][]float64   `json:"embeddings"`
	Metadatas  []interface{} `json:"metadatas"`
	Documents  []string      `json:"documents"`
}

func (c *ChromaAdapter) Add(collection string, chunks []document.Chunk, embeddings [][]float64) error {
	internalID, err := c.ensureCollection(collection)
	if err != nil {
		return err
	}

	if len(chunks) != len(embeddings) {
		return fmt.Errorf("chunks and embeddings length mismatch")
	}

	ids := make([]string, len(chunks))
	metadatas := make([]interface{}, len(chunks))
	documents := make([]string, len(chunks))

	for i, chunk := range chunks {
		ids[i] = chunk.ID
		documents[i] = chunk.Content
		metadatas[i] = map[string]interface{}{
			"document_id":   chunk.Source.DocumentID,
			"document_type": string(chunk.Source.DocumentType),
			"path":          chunk.Source.Path,
			"title":         chunk.Source.Title,
			"start_offset":  chunk.Source.StartOffset,
			"end_offset":    chunk.Source.EndOffset,
			"content_hash":  chunk.Hash,
		}
	}

	reqBody := ChromaAddRequest{
		IDs:        ids,
		Embeddings: embeddings,
		Metadatas:  metadatas,
		Documents:  documents,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/api/v2/tenants/default_tenant/databases/default_database/collections/%s/add", c.baseURL, internalID)
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("chroma add failed (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

type ChromaQueryRequest struct {
	QueryEmbeddings [][]float64            `json:"query_embeddings"`
	NResults        int                    `json:"n_results"`
	Where           map[string]interface{} `json:"where,omitempty"`
}

type ChromaQueryResponse struct {
	IDs       [][]string      `json:"ids"`
	Distances [][]float64     `json:"distances"`
	Metadatas [][]interface{} `json:"metadatas"`
	Documents [][]string      `json:"documents"`
}

func (c *ChromaAdapter) Query(collection string, vector []float64, topK int, filter map[string]interface{}) ([]RetrievedChunk, error) {
	internalID, err := c.ensureCollection(collection)
	if err != nil {
		return nil, err
	}

	reqBody := ChromaQueryRequest{
		QueryEmbeddings: [][]float64{vector},
		NResults:        topK,
		Where:           filter,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v2/tenants/default_tenant/databases/default_database/collections/%s/query", c.baseURL, internalID)
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("chroma query failed (%d): %s", resp.StatusCode, string(body))
	}

	var queryResp ChromaQueryResponse
	if err := json.NewDecoder(resp.Body).Decode(&queryResp); err != nil {
		return nil, err
	}

	results := make([]RetrievedChunk, 0)
	if len(queryResp.IDs) > 0 {
		for i := range queryResp.IDs[0] {
			var metadata map[string]interface{}
			if queryResp.Metadatas != nil && len(queryResp.Metadatas) > 0 && queryResp.Metadatas[0][i] != nil {
				metadata = queryResp.Metadatas[0][i].(map[string]interface{})
			}

			chunk := document.Chunk{
				ID:      queryResp.IDs[0][i],
				Content: queryResp.Documents[0][i],
			}
			if metadata != nil {
				h := getString(metadata, "content_hash")
				chunk.Hash = h
				chunk.Source = document.SourceMetadata{
					DocumentID:   getString(metadata, "document_id"),
					DocumentType: document.DocumentType(getString(metadata, "document_type")),
					Path:         getString(metadata, "path"),
					Title:        getString(metadata, "title"),
					StartOffset:  getInt(metadata, "start_offset"),
					EndOffset:    getInt(metadata, "end_offset"),
					ContentHash:  h,
				}
			}

			similarity := 0.0
			if len(queryResp.Distances) > 0 && len(queryResp.Distances[0]) > i {
				similarity = 1.0 - queryResp.Distances[0][i]
			}

			results = append(results, RetrievedChunk{
				Chunk:           chunk,
				SimilarityScore: similarity,
			})
		}
	}

	return results, nil
}

func (c *ChromaAdapter) List(collection string) ([]document.Chunk, error) {
	internalID, err := c.ensureCollection(collection)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/api/v2/tenants/default_tenant/databases/default_database/collections/%s/get", c.baseURL, internalID)
	resp, err := c.httpClient.Post(url, "application/json", bytes.NewBuffer([]byte("{}")))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("chroma list failed (%d): %s", resp.StatusCode, string(body))
	}

	var listResp struct {
		IDs       []string      `json:"ids"`
		Metadatas []interface{} `json:"metadatas"`
		Documents []string      `json:"documents"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listResp); err != nil {
		return nil, err
	}

	chunks := make([]document.Chunk, 0)
	for i := range listResp.IDs {
		var metadata map[string]interface{}
		if listResp.Metadatas != nil && len(listResp.Metadatas) > i && listResp.Metadatas[i] != nil {
			metadata = listResp.Metadatas[i].(map[string]interface{})
		}

		h := getString(metadata, "content_hash")
		chunks = append(chunks, document.Chunk{
			ID:      listResp.IDs[i],
			Content: listResp.Documents[i],
			Hash:    h,
			Source: document.SourceMetadata{
				DocumentID:   getString(metadata, "document_id"),
				DocumentType: document.DocumentType(getString(metadata, "document_type")),
				Path:         getString(metadata, "path"),
				Title:        getString(metadata, "title"),
				StartOffset:  getInt(metadata, "start_offset"),
				EndOffset:    getInt(metadata, "end_offset"),
				ContentHash:  h,
			},
		})
	}

	return chunks, nil
}

func (c *ChromaAdapter) Close() error {
	return nil
}

func getString(m map[string]interface{}, key string) string {
	if val, ok := m[key]; ok {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return ""
}

func getInt(m map[string]interface{}, key string) int {
	if val, ok := m[key]; ok {
		if f, ok := val.(float64); ok {
			return int(f)
		}
	}
	return 0
}
