package strategy

import (
	"backend/pkg/context"
	"backend/pkg/prompt"
	"backend/pkg/refusal"
)

// RefusalGateResult matches refusal.DecisionType
type RefusalGateResult string

const (
	ALLOW   RefusalGateResult = RefusalGateResult(refusal.ALLOW)
	CLARIFY RefusalGateResult = RefusalGateResult(refusal.CLARIFY)
	REFUSE  RefusalGateResult = RefusalGateResult(refusal.REFUSE)
)

// RetrievalFeasibility represents the likelihood of a high-quality grounded answer
type RetrievalFeasibility string

const (
	LIKELY    RetrievalFeasibility = "LIKELY"
	UNCERTAIN RetrievalFeasibility = "UNCERTAIN"
	UNLIKELY  RetrievalFeasibility = "UNLIKELY"
)

// ResponseStrategy defines the interaction style injected into the prompt
type ResponseStrategy = prompt.ResponseStrategy

const (
	RUBBER_DUCK     = prompt.RUBBER_DUCK
	GROUNDED_ANSWER = prompt.GROUNDED_ANSWER
)

// PlannerInput defines the signals for strategy selection
type PlannerInput struct {
	UserInput            string
	RefusalGateResult    RefusalGateResult
	RetrievalFeasibility RetrievalFeasibility
}

// PlannerOutput contains the selected strategy
type PlannerOutput struct {
	ResponseStrategy ResponseStrategy
}

// Planner decides the interaction strategy deterministically
type Planner interface {
	Plan(input PlannerInput) PlannerOutput
}

// MapFeasibility converts context status metrics to strategy feasibility levels
func MapFeasibility(status context.ContextStatus) RetrievalFeasibility {
	if status.Status == context.InsufficientContext || status.ChunkCount == 0 {
		return UNLIKELY
	}

	if status.Status == context.TruncatedContext {
		return UNCERTAIN
	}

	if status.Status == context.SufficientContext {
		if status.SimilarityStats.Max >= 0.45 {
			return LIKELY
		}
		return UNCERTAIN
	}

	return UNLIKELY
}

// DeterministicStrategyPlanner implements the policy table
type DeterministicStrategyPlanner struct{}

func NewStrategyPlanner() *DeterministicStrategyPlanner {
	return &DeterministicStrategyPlanner{}
}

// Plan executes the deterministic policy mapping
func (p *DeterministicStrategyPlanner) Plan(input PlannerInput) PlannerOutput {
	// Policy Logic:
	// | Refusal Gate | Retrieval Feasible | Strategy |
	// |-------------|-------------------|----------|
	// | REFUSE      | any               | RUBBER_DUCK (refusal) |
	// | CLARIFY     | any               | RUBBER_DUCK |
	// | ALLOW       | LIKELY            | GROUNDED_ANSWER |
	// | ALLOW       | UNCERTAIN         | RUBBER_DUCK |
	// | ALLOW       | UNLIKELY          | RUBBER_DUCK |

	if input.RefusalGateResult == REFUSE || input.RefusalGateResult == CLARIFY {
		return PlannerOutput{ResponseStrategy: RUBBER_DUCK}
	}

	if input.RefusalGateResult == ALLOW {
		if input.RetrievalFeasibility == LIKELY {
			return PlannerOutput{ResponseStrategy: GROUNDED_ANSWER}
		}
		// All other ALLOW cases fall back to RUBBER_DUCK
		return PlannerOutput{ResponseStrategy: RUBBER_DUCK}
	}

	// Default fallback
	return PlannerOutput{ResponseStrategy: RUBBER_DUCK}
}
