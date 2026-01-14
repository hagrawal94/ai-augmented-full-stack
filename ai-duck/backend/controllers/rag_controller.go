package controllers

import (
	"backend/models"
	"backend/pkg/context"
	"backend/pkg/embedding"
	"backend/pkg/inference"
	"backend/pkg/llm"
	"backend/pkg/mode"
	"backend/pkg/prompt"
	"backend/pkg/refusal"
	"backend/pkg/retrieval"
	"backend/pkg/state"
	"backend/pkg/strategy"
	"backend/pkg/stream"
	"backend/pkg/token"
	"backend/pkg/tokenizer"
	"backend/pkg/vectorstore"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/google/uuid"
)

// RAGController handles document-grounded queries (Project 2)
type RAGController struct {
	modeController     mode.ModeController
	promptContract     prompt.PromptContract
	tokenBudget        token.TokenBudgetChecker
	llmAdapter         llm.LLMAdapter
	streamOrchestrator stream.StreamOrchestrator
	embedder           embedding.Embedder
	vectorStore        vectorstore.VectorStore
	retrievalPlanner   retrieval.Planner
	contextAssembler   context.Assembler
	refusalGate        refusal.Gate
	strategyPlanner    strategy.Planner
	assemblerConfig    embedding.AssemblerConfig
	tokenizer          tokenizer.Tokenizer
}

// NewRAGController creates a new RAG controller
func NewRAGController(
	mc mode.ModeController,
	pc prompt.PromptContract,
	tb token.TokenBudgetChecker,
	la llm.LLMAdapter,
	so stream.StreamOrchestrator,
	embedder embedding.Embedder,
	vs vectorstore.VectorStore,
	rp retrieval.Planner,
	ca context.Assembler,
	rg refusal.Gate,
	sp strategy.Planner,
	assemblerConfig embedding.AssemblerConfig,
	t tokenizer.Tokenizer,
) *RAGController {
	return &RAGController{
		modeController:     mc,
		promptContract:     pc,
		tokenBudget:        tb,
		llmAdapter:         la,
		streamOrchestrator: so,
		embedder:           embedder,
		vectorStore:        vs,
		retrievalPlanner:   rp,
		contextAssembler:   ca,
		refusalGate:        rg,
		strategyPlanner:    sp,
		assemblerConfig:    assemblerConfig,
		tokenizer:          t,
	}
}

// QueryWithRetrieval handles document-grounded queries
func (c *RAGController) QueryWithRetrieval(w http.ResponseWriter, r *http.Request) {
	// 1. Parse request
	var req models.AIRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	log.Printf("RAG Query: %s", req.UserPrompt)

	// Set up SSE headers early to prevent timeouts during slow embedder/retrieval steps
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	// 2. Mode Controller
	selectedMode, constraints := c.modeController.SelectMode(req.UserPrompt, req.Mode)
	log.Printf("Mode Selected: %s", selectedMode)

	// 3. Retrieval Planner
	plannerInput := retrieval.PlannerInput{
		UserQuestion:         req.UserPrompt,
		Mode:                 selectedMode,
		ReasoningConstraints: constraints,
	}
	log.Printf("[OBSERVABILITY] Layer: RetrievalPlanner | Input: %+v", plannerInput)
	plan, err := c.retrievalPlanner.Plan(plannerInput)
	if err != nil {
		fmt.Fprintf(w, "data: Error: Retrieval planning failed: %v\n\n", err)
		return
	}
	log.Printf("[OBSERVABILITY] Layer: RetrievalPlanner | Output: %+v", plan)

	// 4. Generate query embedding (Point 3)
	normalizedPrompt := c.tokenizer.Normalize(req.UserPrompt)
	log.Printf("[OBSERVABILITY] Layer: Embedder | Input: UserPrompt=\"%s\" (Normalized: \"%s\")", req.UserPrompt, normalizedPrompt)
	queryEmbedding, err := c.embedder.Embed(normalizedPrompt)
	if err != nil {
		fmt.Fprintf(w, "data: Error: Embedding failed: %v\n\n", err)
		return
	}
	log.Printf("[OBSERVABILITY] Layer: Embedder | Output: Generated embedding with dimension %d", len(queryEmbedding))

	// 5. Query vector store
	log.Printf("[OBSERVABILITY] Layer: VectorStore | Input: topK=%d", plan.TopK)
	// We use the "documents" collection for grounding
	retrievedChunks, err := c.vectorStore.Query("ai_duck_docs_v4", queryEmbedding, plan.TopK, nil)
	if err != nil {
		fmt.Fprintf(w, "data: Error: Vector store query failed: %v\n\n", err)
		return
	}

	// Filter by minimum similarity
	filteredChunks := make([]vectorstore.RetrievedChunk, 0)
	for _, chunk := range retrievedChunks {
		if chunk.SimilarityScore >= plan.MinSimilarity {
			filteredChunks = append(filteredChunks, chunk)
		}
	}
	log.Printf("[OBSERVABILITY] Layer: VectorStore | Output: Found %d chunks. Filtered down to %d chunks (min_sim=%.2f)", len(retrievedChunks), len(filteredChunks), plan.MinSimilarity)
	if len(retrievedChunks) > 0 {
		for i, chunk := range retrievedChunks {
			snippet := chunk.Chunk.Content
			if len(snippet) > 100 {
				snippet = snippet[:100] + "..."
			}
			log.Printf("[OBSERVABILITY]   - Chunk %d: Score=%.4f ID=%s Snippet=\"%s\"", i, chunk.SimilarityScore, chunk.Chunk.ID, snippet)
		}
	}

	// 6. Context Assembler
	// Select thresholds based on SufficiencyMode
	var thresholds context.AssemblyThresholds
	params := c.assemblerConfig.Semantic
	if plan.SufficiencyMode == retrieval.Structural {
		params = c.assemblerConfig.Structural
	}
	thresholds = context.AssemblyThresholds{
		StrongAnchorThreshold: params.StrongAnchorThreshold,
		MinDiscriminationGap:  params.MinDiscriminationGap,
		MinRelevanceMass:      params.MinRelevanceMass,
	}

	assemblerInput := context.AssemblerInput{
		RetrievedChunks: filteredChunks,
		TokenBudget:     2000, // Reserve space for prompt + output
		AssemblyPolicy: context.AssemblyPolicy{
			Ordering:         context.SimilarityDesc,
			RequireMinChunks: c.assemblerConfig.RequireMinChunks,
		},
		Intent:          plan.Intent,
		SufficiencyMode: plan.SufficiencyMode,
	}
	log.Printf("[OBSERVABILITY] Layer: ContextAssembler | Input: MatchedChunks=%d, RequireMin=%d, Intent=%s, Mode=%s",
		len(filteredChunks), c.assemblerConfig.RequireMinChunks, plan.Intent, plan.SufficiencyMode)
	assembled, err := c.contextAssembler.Assemble(assemblerInput, thresholds)
	if err != nil {
		fmt.Fprintf(w, "data: Error: Context assembly failed: %v\n\n", err)
		return
	}

	outputJSON, _ := json.Marshal(assembled.ContextStatus)
	log.Printf("[OBSERVABILITY] Layer: ContextAssembler | Output (Status): %s", string(outputJSON))

	// 7. Refusal Gate
	gateInput := refusal.GateInput{
		UserQuestion:  req.UserPrompt,
		Mode:          selectedMode,
		ContextStatus: assembled.ContextStatus,
		RetrievalDiagnostics: refusal.RetrievalDiagnostics{
			TopK:          plan.TopK,
			MinSimilarity: plan.MinSimilarity,
			MatchedChunks: len(filteredChunks),
		},
		Constraints: refusal.GateConstraints{
			AllowClarifyingQuestions: true,
			AllowRefusal:             true,
		},
	}
	log.Printf("[OBSERVABILITY] Layer: RefusalGate | Input: %+v", gateInput)
	decision := c.refusalGate.Decide(gateInput)
	log.Printf("[OBSERVABILITY] Layer: RefusalGate | Output (Decision): Type=%s, Reason=%s", decision.Type, decision.Reason)

	// 8. Strategy Planner
	feasibility := strategy.MapFeasibility(assembled.ContextStatus)
	log.Printf("[OBSERVABILITY] Layer: StrategyPlanner | Input: refusal=%s, feasibility=%s, status=%s, max_sim=%.4f",
		decision.Type, feasibility, assembled.ContextStatus.Status, assembled.ContextStatus.SimilarityStats.Max)
	strategyPlan := c.strategyPlanner.Plan(strategy.PlannerInput{
		UserInput:            req.UserPrompt,
		RefusalGateResult:    strategy.RefusalGateResult(decision.Type),
		RetrievalFeasibility: feasibility,
	})
	log.Printf("[OBSERVABILITY] Layer: StrategyPlanner | Output: Strategy=%s", strategyPlan.ResponseStrategy)

	// 9. Construct prompt based on strategy
	p := c.promptContract.ConstructPrompt(strategyPlan.ResponseStrategy, req.UserPrompt, constraints)

	// If strategy is GROUNDED_ANSWER, inject the context
	if strategyPlan.ResponseStrategy == prompt.GROUNDED_ANSWER {
		p.System = fmt.Sprintf(
			"%s\n\nRETRIEVED CONTEXT:\n%s\n\nYou MUST base your answer ONLY on the retrieved context above.",
			p.System,
			assembled.AssembledContext,
		)
	}

	// 10. Token Budget Enforcer
	reqID := uuid.New().String()
	convState := state.NewConversationState(reqID)
	log.Printf("[OBSERVABILITY] Layer: TokenBudget | Input: SystemLen=%d, IdentityLen=%d, UserLen=%d, Limit=%d",
		len(p.System), len(p.Identity), len(p.User), 4000)
	safePrompt, _, status, err := c.tokenBudget.Enforce(p, convState, 4000, 100, token.TruncateUserInput)
	if err != nil || status == token.Rejected {
		fmt.Fprintf(w, "data: Error: Token budget exceeded\n\n")
		return
	}

	// 11. Invoke LLM (streaming)
	inferenceConfig := inference.InferenceConfig{
		Temperature: 0.7,
		TopP:        0.9,
	}
	tokenChan, errChan := c.llmAdapter.Stream(safePrompt, inferenceConfig)
	c.streamOrchestrator.PipeToClient(w, tokenChan, errChan)
}
