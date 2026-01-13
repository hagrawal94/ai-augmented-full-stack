package stream

import (
	"fmt"
	"net/http"
)

type StreamOrchestrator interface {
	PipeToClient(w http.ResponseWriter, tokenChan <-chan string, errChan <-chan error) error
}

type sseOrchestrator struct{}

func NewSSEOrchestrator() StreamOrchestrator {
	return &sseOrchestrator{}
}

func (s *sseOrchestrator) PipeToClient(w http.ResponseWriter, tokenChan <-chan string, errChan <-chan error) error {
	rc := http.NewResponseController(w)

	for {
		select {
		case err, ok := <-errChan:
			if !ok {
				errChan = nil
				continue
			}
			if err != nil {
				return err
			}
		case token, ok := <-tokenChan:
			if !ok {
				return nil // Done
			}
			fmt.Fprintf(w, "data: %s\n\n", token)
			if err := rc.Flush(); err != nil {
				return err // Client disconnected
			}
		}
	}
}
