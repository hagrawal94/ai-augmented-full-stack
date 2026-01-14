package strategy

import (
	"testing"
)

func TestDeterministicStrategyPlanner_Plan(t *testing.T) {
	tests := []struct {
		name          string
		refusal       RefusalGateResult
		feasibility   RetrievalFeasibility
		expectedStrat ResponseStrategy
	}{
		{
			name:          "Refusal gate refuse -> Rubber Duck",
			refusal:       REFUSE,
			feasibility:   LIKELY,
			expectedStrat: RUBBER_DUCK,
		},
		{
			name:          "Refusal gate clarify -> Rubber Duck",
			refusal:       CLARIFY,
			feasibility:   LIKELY,
			expectedStrat: RUBBER_DUCK,
		},
		{
			name:          "Allow + Likely -> Grounded Answer",
			refusal:       ALLOW,
			feasibility:   LIKELY,
			expectedStrat: GROUNDED_ANSWER,
		},
		{
			name:          "Allow + Uncertain -> Rubber Duck",
			refusal:       ALLOW,
			feasibility:   UNCERTAIN,
			expectedStrat: RUBBER_DUCK,
		},
		{
			name:          "Allow + Unlikely -> Rubber Duck",
			refusal:       ALLOW,
			feasibility:   UNLIKELY,
			expectedStrat: RUBBER_DUCK,
		},
	}

	planner := NewStrategyPlanner()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := PlannerInput{
				RefusalGateResult:    tt.refusal,
				RetrievalFeasibility: tt.feasibility,
			}
			output := planner.Plan(input)
			if output.ResponseStrategy != tt.expectedStrat {
				t.Errorf("Expected %s, got %s", tt.expectedStrat, output.ResponseStrategy)
			}
		})
	}
}
