package refusal

import (
	"backend/pkg/context"
	"backend/pkg/mode"
	"testing"
)

func TestDeterministicGate_NoChunks(t *testing.T) {
	gate := NewDeterministicGate()

	input := GateInput{
		UserQuestion: "test question",
		Mode:         mode.Peer,
		ContextStatus: context.ContextStatus{
			ChunkCount: 0,
			Status:     context.InsufficientContext,
		},
		RetrievalDiagnostics: RetrievalDiagnostics{
			TopK:          6,
			MinSimilarity: 0.70,
			MatchedChunks: 0,
		},
		Constraints: GateConstraints{
			AllowClarifyingQuestions: true,
			AllowRefusal:             true,
		},
	}

	decision := gate.Decide(input)

	if decision.Type != REFUSE {
		t.Errorf("Expected refuse for no chunks, got %s", decision.Type)
	}
	if decision.Reason != "no_supported_context" {
		t.Errorf("Expected reason 'no_supported_context', got %s", decision.Reason)
	}
}

func TestDeterministicGate_InsufficientContext_WithClarification(t *testing.T) {
	gate := NewDeterministicGate()

	input := GateInput{
		UserQuestion: "test question",
		Mode:         mode.Peer,
		ContextStatus: context.ContextStatus{
			ChunkCount: 2,
			Status:     context.InsufficientContext,
		},
		RetrievalDiagnostics: RetrievalDiagnostics{
			MatchedChunks: 2,
		},
		Constraints: GateConstraints{
			AllowClarifyingQuestions: true,
			AllowRefusal:             true,
		},
	}

	decision := gate.Decide(input)

	if decision.Type != CLARIFY {
		t.Errorf("Expected ask_clarifying, got %s", decision.Type)
	}
}

func TestDeterministicGate_InsufficientContext_NoClarification(t *testing.T) {
	gate := NewDeterministicGate()

	input := GateInput{
		UserQuestion: "test question",
		Mode:         mode.Peer,
		ContextStatus: context.ContextStatus{
			ChunkCount: 2,
			Status:     context.InsufficientContext,
		},
		RetrievalDiagnostics: RetrievalDiagnostics{
			MatchedChunks: 2,
		},
		Constraints: GateConstraints{
			AllowClarifyingQuestions: false,
			AllowRefusal:             true,
		},
	}

	decision := gate.Decide(input)

	if decision.Type != REFUSE {
		t.Errorf("Expected refuse when clarification not allowed, got %s", decision.Type)
	}
}

func TestDeterministicGate_SufficientContext(t *testing.T) {
	gate := NewDeterministicGate()

	input := GateInput{
		UserQuestion: "test question",
		Mode:         mode.Peer,
		ContextStatus: context.ContextStatus{
			ChunkCount: 3,
			Status:     context.SufficientContext,
			SimilarityStats: context.SimilarityStats{
				Max:  0.90,
				Min:  0.70,
				Gap:  0.15,
				Mass: 0.50,
			},
		},
		RetrievalDiagnostics: RetrievalDiagnostics{
			TopK:          6,
			MinSimilarity: 0.70,
			MatchedChunks: 3,
		},
		Constraints: GateConstraints{
			AllowClarifyingQuestions: true,
			AllowRefusal:             true,
		},
	}

	decision := gate.Decide(input)

	if decision.Type != ALLOW {
		t.Errorf("Expected allow for sufficient context, got %s", decision.Type)
	}
}

func TestDeterministicGate_Determinism(t *testing.T) {
	gate := NewDeterministicGate()

	input := GateInput{
		UserQuestion: "test question",
		Mode:         mode.Peer,
		ContextStatus: context.ContextStatus{
			ChunkCount: 2,
			Status:     context.SufficientContext,
		},
		RetrievalDiagnostics: RetrievalDiagnostics{
			MatchedChunks: 2,
		},
		Constraints: GateConstraints{
			AllowClarifyingQuestions: true,
			AllowRefusal:             true,
		},
	}

	// Call twice with same input
	decision1 := gate.Decide(input)
	decision2 := gate.Decide(input)

	if decision1.Type != decision2.Type {
		t.Errorf("Gate not deterministic: %s vs %s", decision1.Type, decision2.Type)
	}
	if decision1.Reason != decision2.Reason {
		t.Errorf("Gate reason not deterministic: %s vs %s", decision1.Reason, decision2.Reason)
	}
}

func TestDeterministicGate_TruncatedContext(t *testing.T) {
	gate := NewDeterministicGate()

	input := GateInput{
		UserQuestion: "test question",
		Mode:         mode.Peer,
		ContextStatus: context.ContextStatus{
			ChunkCount: 5,
			Status:     context.TruncatedContext,
		},
		RetrievalDiagnostics: RetrievalDiagnostics{
			MatchedChunks: 5,
		},
		Constraints: GateConstraints{
			AllowClarifyingQuestions: true,
			AllowRefusal:             true,
		},
	}

	decision := gate.Decide(input)

	if decision.Type != CLARIFY {
		t.Errorf("Expected ask_clarifying for truncated context, got %s", decision.Type)
	}
}
