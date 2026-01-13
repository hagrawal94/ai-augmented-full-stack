package llm

import (
	"backend/pkg/inference"
	"backend/pkg/prompt"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type OllamaRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Options  Options   `json:"options"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Options struct {
	Temperature float64 `json:"temperature"`
	TopP        float64 `json:"top_p"`
	NumPredict  int     `json:"num_predict,omitempty"` // map to reserved tokens if needed
}

type OllamaResponse struct {
	Model     string `json:"model"`
	CreatedAt string `json:"created_at"`
	Message   struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
	Done bool `json:"done"`
}

type ollamaAdapter struct {
	baseURL string
	model   string
}

func NewOllamaAdapter(baseURL string, model string) LLMAdapter {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if model == "" {
		model = "llama3"
	}
	return &ollamaAdapter{
		baseURL: baseURL,
		model:   model,
	}
}

func (o *ollamaAdapter) Stream(p prompt.Prompt, config inference.InferenceConfig) (<-chan string, <-chan error) {
	tokenChan := make(chan string)
	errChan := make(chan error)

	go func() {
		defer close(tokenChan)
		defer close(errChan)

		// 1. Build Request
		reqBody := OllamaRequest{
			Model: o.model,
			Messages: []Message{
				{Role: "system", Content: p.System},
				// Identity is inextricably linked to the System prompt in Ollama usually,
				// or we can add it as a separate system message if supported, but appending is safer.
				// However, PromptContract puts Identity in System usually.
				// Let's assume p.System contains the constructed prompt including identity instructions.
				{Role: "user", Content: p.User},
			},
			Stream: true,
			Options: Options{
				Temperature: config.Temperature,
				TopP:        config.TopP,
			},
		}

		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			errChan <- fmt.Errorf("marshaling request: %w", err)
			return
		}

		// 2. Make HTTP Request
		resp, err := http.Post(o.baseURL+"/api/chat", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			errChan <- fmt.Errorf("connection to ollama failed: %w", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			errChan <- fmt.Errorf("ollama API error: %s", resp.Status)
			return
		}

		// 3. Stream Response
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			var chunk OllamaResponse
			if err := json.Unmarshal(scanner.Bytes(), &chunk); err != nil {
				// Don't kill stream on single bad chunk, but log/warn?
				// Strict mode: Fail loudly? Requirement says "Fail loudly".
				errChan <- fmt.Errorf("unmarshaling chunk: %w", err)
				return
			}

			if chunk.Done {
				return
			}

			tokenChan <- chunk.Message.Content
		}

		if err := scanner.Err(); err != nil {
			errChan <- fmt.Errorf("stream read error: %w", err)
		}
	}()

	return tokenChan, errChan
}
