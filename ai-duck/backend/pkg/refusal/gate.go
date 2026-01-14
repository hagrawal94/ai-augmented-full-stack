package refusal

import (
	"backend/pkg/context"
	"backend/pkg/mode"
)

// GateInput defines inputs to the refusal gate
type GateInput struct {
	UserQuestion         string
	Mode                 mode.Mode
	ContextStatus        context.ContextStatus
	RetrievalDiagnostics RetrievalDiagnostics
	Constraints          GateConstraints
}

// RetrievalDiagnostics provides retrieval metadata
type RetrievalDiagnostics struct {
	TopK          int
	MinSimilarity float64
	MatchedChunks int
}

// GateConstraints defines allowed behaviors
type GateConstraints struct {
	AllowClarifyingQuestions bool
	AllowRefusal             bool
}

// GateDecision is the output of the refusal gate
type GateDecision struct {
	Type   DecisionType
	Reason string
}

// DecisionType defines the gate decision
type DecisionType string

const (
	ALLOW   DecisionType = "ALLOW"
	CLARIFY DecisionType = "CLARIFY"
	REFUSE  DecisionType = "REFUSE"
)

// Gate decides whether to allow LLM invocation
type Gate interface {
	Decide(input GateInput) GateDecision
}

// DeterministicGate implements strict decision logic
type DeterministicGate struct{}

// NewDeterministicGate creates a new refusal gate
func NewDeterministicGate() *DeterministicGate {
	return &DeterministicGate{}
}

// Decide makes a deterministic decision based on context sufficiency
// CRITICAL: If this returns anything other than Allow, LLM must NOT be invoked
func (g *DeterministicGate) Decide(input GateInput) GateDecision {
	// Rule 1: Hard refusal - no chunks retrieved
	if input.RetrievalDiagnostics.MatchedChunks == 0 {
		return GateDecision{
			Type:   REFUSE,
			Reason: "no_supported_context",
		}
	}

	// Rule 2: Hard refusal - context assembler marked insufficient
	if input.ContextStatus.Status == context.InsufficientContext {
		// Check if we can ask for clarification
		if input.Constraints.AllowClarifyingQuestions {
			return GateDecision{
				Type:   CLARIFY,
				Reason: "insufficient_specificity",
			}
		}
		return GateDecision{
			Type:   REFUSE,
			Reason: "insufficient_context",
		}
	}

	// Rule 3: Context was truncated - might need clarification
	if input.ContextStatus.Status == context.TruncatedContext {
		if input.Constraints.AllowClarifyingQuestions {
			return GateDecision{
				Type:   CLARIFY,
				Reason: "context_truncated",
			}
		}
	}

	// Rule 4: All checks passed - allow LLM invocation
	return GateDecision{
		Type:   ALLOW,
		Reason: "sufficient_context",
	}
}
