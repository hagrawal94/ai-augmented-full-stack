package llm

import (
	"backend/pkg/inference"
	"backend/pkg/prompt"
	"fmt"
	"strings"
	"time"
)

type LLMAdapter interface {
	Stream(p prompt.Prompt, config inference.InferenceConfig) (<-chan string, <-chan error)
}

type localMockLLM struct{}

func NewLocalLLMAdapter() LLMAdapter {
	return &localMockLLM{}
}

func (l *localMockLLM) Stream(p prompt.Prompt, config inference.InferenceConfig) (<-chan string, <-chan error) {
	tokenChan := make(chan string)
	errChan := make(chan error)

	go func() {
		defer close(tokenChan)
		defer close(errChan)

		// Simulate inference based on prompt
		response := fmt.Sprintf("[MOCK LLM] I see a '%s' prompt with system instructions: '%s'. Quack! tell me more about your code.", p.User, p.System)

		// Split and stream
		tokens := strings.Split(response, " ")
		for _, token := range tokens {
			time.Sleep(100 * time.Millisecond) // Simulate latency
			tokenChan <- token + " "
		}
	}()

	return tokenChan, errChan
}
