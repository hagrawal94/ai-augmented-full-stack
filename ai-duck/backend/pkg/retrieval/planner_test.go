package retrieval

import (
	"backend/pkg/document"
	"backend/pkg/embedding"
	"backend/pkg/mode"
	"backend/pkg/tokenizer"
	"backend/pkg/vectorstore"
	"strings"
	"testing"
)

type mockVectorStore struct{}

func (m *mockVectorStore) Add(collection string, chunks []document.Chunk, embeddings [][]float64) error {
	return nil
}

func (m *mockVectorStore) Query(collection string, vector []float64, topK int, filter map[string]interface{}) ([]vectorstore.RetrievedChunk, error) {
	return nil, nil
}

func (m *mockVectorStore) List(collection string) ([]document.Chunk, error) {
	return nil, nil
}

func (m *mockVectorStore) Close() error {
	return nil
}

func TestPolicyBasedPlanner_Determinism(t *testing.T) {
	policies := embedding.RetrievalPolicy{
		ProfileID: "test",
		Intents: map[string]embedding.PolicyParams{
			"exploratory": {
				TopK:          10,
				MinSimilarity: 0.60,
			},
			"direct_answer": {
				TopK:          3,
				MinSimilarity: 0.82,
			},
		},
	}

	mockVS := &mockVectorStore{}
	tzer := tokenizer.NewWordBasedTokenizer()
	planner := NewPolicyBasedPlanner(policies, mockVS, tzer)

	input := PlannerInput{
		UserQuestion: "What causes race conditions?",
		Mode:         mode.Peer,
		ReasoningConstraints: mode.ReasoningConstraints{
			AbstractionLevel:    mode.Moderate,
			AssumptionTolerance: mode.MediumTolerance,
			ReasoningStyle:      mode.Balanced,
			FocusAreas:          []mode.FocusArea{mode.Assumptions, mode.EdgeCases},
		},
	}

	// Plan twice with same input
	output1, err1 := planner.Plan(input)
	output2, err2 := planner.Plan(input)

	if err1 != nil || err2 != nil {
		t.Fatalf("Unexpected errors: %v, %v", err1, err2)
	}

	// Should be identical (determinism)
	if output1.TopK != output2.TopK {
		t.Errorf("TopK not deterministic: %d vs %d", output1.TopK, output2.TopK)
	}
	if output1.MinSimilarity != output2.MinSimilarity {
		t.Errorf("MinSimilarity not deterministic: %f vs %f", output1.MinSimilarity, output2.MinSimilarity)
	}
	if len(output1.SearchQueries) != len(output2.SearchQueries) {
		t.Errorf("SearchQueries length not deterministic")
	}
}

func TestPolicyBasedPlanner_ModeSelection(t *testing.T) {
	policies := embedding.RetrievalPolicy{
		ProfileID: "test",
		Strict: embedding.PolicyParams{
			TopK:          3,
			MinSimilarity: 0.82,
		},
		Balanced: embedding.PolicyParams{
			TopK:          6,
			MinSimilarity: 0.70,
		},
		Intents: map[string]embedding.PolicyParams{
			"exploratory": {
				TopK:          10,
				MinSimilarity: 0.60,
			},
			"balanced": {
				TopK:          6,
				MinSimilarity: 0.70,
			},
			"direct_answer": {
				TopK:          3,
				MinSimilarity: 0.82,
			},
		},
	}

	mockVS := &mockVectorStore{}
	tzer := tokenizer.NewWordBasedTokenizer()
	planner := NewPolicyBasedPlanner(policies, mockVS, tzer)

	tests := []struct {
		name           string
		mode           mode.Mode
		expectedTopK   int
		expectedMinSim float64
	}{
		{
			name:           "beginner mode uses exploratory",
			mode:           mode.Beginner,
			expectedTopK:   10,
			expectedMinSim: 0.60,
		},
		{
			name:           "peer mode uses balanced",
			mode:           mode.Peer,
			expectedTopK:   6,
			expectedMinSim: 0.70,
		},
		{
			name:           "architect mode uses strict",
			mode:           mode.Architect,
			expectedTopK:   3,
			expectedMinSim: 0.82,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := PlannerInput{
				UserQuestion: "test question",
				Mode:         tt.mode,
			}

			output, err := planner.Plan(input)
			if err != nil {
				t.Fatalf("Unexpected error: %v", err)
			}

			if output.TopK != tt.expectedTopK {
				t.Errorf("Expected TopK %d, got %d", tt.expectedTopK, output.TopK)
			}
			if output.MinSimilarity != tt.expectedMinSim {
				t.Errorf("Expected MinSimilarity %f, got %f", tt.expectedMinSim, output.MinSimilarity)
			}
		})
	}
}

func TestPolicyBasedPlanner_SearchQueries(t *testing.T) {
	policies := embedding.RetrievalPolicy{
		ProfileID: "test",
		Balanced: embedding.PolicyParams{
			TopK:          6,
			MinSimilarity: 0.70,
		},
	}

	mockVS := &mockVectorStore{}
	tzer := tokenizer.NewWordBasedTokenizer()
	planner := NewPolicyBasedPlanner(policies, mockVS, tzer)

	input := PlannerInput{
		UserQuestion: "How do I fix a deadlock?",
		Mode:         mode.Peer,
	}

	output, err := planner.Plan(input)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Should generate at least one search query
	if len(output.SearchQueries) == 0 {
		t.Error("Expected at least one search query")
	}

	// First query should be the normalized user question (Point 3 implementation)
	expected := strings.ToLower(strings.TrimSpace(input.UserQuestion))
	if output.SearchQueries[0] != expected {
		t.Errorf("Expected first query to be %s, got %s", expected, output.SearchQueries[0])
	}
}
