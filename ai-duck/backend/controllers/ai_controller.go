package controllers

import (
	"backend/models"
	"backend/pkg/inference"
	"backend/pkg/llm"
	"backend/pkg/mode"
	"backend/pkg/prompt"
	"backend/pkg/state"
	"backend/pkg/stream"
	"backend/pkg/token"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
)

type AIController struct {
	modeController     mode.ModeController
	promptContract     prompt.PromptContract
	tokenBudget        token.TokenBudgetChecker
	llmAdapter         llm.LLMAdapter
	streamOrchestrator stream.StreamOrchestrator
}

func NewAIController(
	mc mode.ModeController,
	pc prompt.PromptContract,
	tb token.TokenBudgetChecker,
	la llm.LLMAdapter,
	so stream.StreamOrchestrator,
) *AIController {
	return &AIController{
		modeController:     mc,
		promptContract:     pc,
		tokenBudget:        tb,
		llmAdapter:         la,
		streamOrchestrator: so,
	}
}

func (c *AIController) GenerateStream(w http.ResponseWriter, r *http.Request) {
	// 1. Transport Adapter (Input Parsing)
	var req models.AIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 2. Mode Controller
	selectedMode, constraints := c.modeController.SelectMode(req.UserPrompt, req.Mode)
	log.Printf("Mode Selected: %s", selectedMode)

	// 3. Prompt Contract
	// Default to RUBBER_DUCK strategy for Project 1 controller
	p := c.promptContract.ConstructPrompt(prompt.RUBBER_DUCK, req.UserPrompt, constraints)

	// 4. Conversation State
	// Generate a request ID for this ephemeral state
	reqID := uuid.New().String()
	convState := state.NewConversationState(reqID)

	// 5. Token Budget Enforcer
	// 4000 limit, 100 reserved, truncate user
	safePrompt, _, status, err := c.tokenBudget.Enforce(p, convState, 4000, 100, token.TruncateUserInput)
	if err != nil {
		http.Error(w, fmt.Sprintf("Token Budget Error: %v", err), http.StatusRequestEntityTooLarge)
		return
	}
	if status == token.Truncated {
		log.Println("Warning: Prompt was truncated to fit budget")
	}

	// 6. Inference Config
	config := inference.DefaultConfig

	// 7. LLM Adapter (Streaming)
	tokenChan, errChan := c.llmAdapter.Stream(safePrompt, config)

	// 8. Transport Adapter (Headers)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// 9. Streaming Orchestrator
	if err := c.streamOrchestrator.PipeToClient(w, tokenChan, errChan); err != nil {
		log.Printf("Streaming error: %v", err)
	}
}
