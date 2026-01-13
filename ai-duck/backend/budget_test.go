package main

import (
	"backend/pkg/prompt"
	"backend/pkg/state"
	"backend/pkg/token"
	"strings"
	"testing"
)

func TestTokenBudgetEnforcer(t *testing.T) {
	enforcer := token.NewTokenBudgetEnforcer()

	systemPrompt := "System rules: behave as a rubber duck AI. Ask questions, do not answer."
	identity := "Role: AI Rubber Duck. Mission: Help reasoning, no solutions."

	convState := state.ConversationState{}

	limit := 4000
	reserved := 100
	policy := token.TruncateUserInput

	tests := []struct {
		name           string
		userInputLen   int
		expectedStatus token.BudgetStatus
		expectError    bool
	}{
		{
			name:           "Within budget normal",
			userInputLen:   1000,
			expectedStatus: token.WithinBudget,
			expectError:    false,
		},
		{
			name:           "Edge case: exactly fits budget",
			userInputLen:   3900 - len(systemPrompt) - len(identity),
			expectedStatus: token.WithinBudget,
			expectError:    false,
		},
		{
			name:           "Truncate user input over budget",
			userInputLen:   4000,
			expectedStatus: token.Truncated,
			expectError:    false,
		},
		{
			name:           "Impossible: system + identity too big",
			userInputLen:   -1, // we'll simulate impossible by manually reducing budget below system+identity
			expectedStatus: token.Rejected,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userInput := ""
			if tt.userInputLen > 0 {
				userInput = strings.Repeat("A", tt.userInputLen)
			}

			p := prompt.Prompt{
				System:   systemPrompt,
				Identity: identity,
				User:     userInput,
			}

			// Simulate impossible case
			actualLimit := limit
			if tt.userInputLen == -1 {
				actualLimit = len(systemPrompt) + len(identity) - 1
				p.User = ""
			}

			safePrompt, _, status, err := enforcer.Enforce(p, convState, actualLimit, reserved, policy)

			if status != tt.expectedStatus {
				t.Errorf("Expected status %v, got %v", tt.expectedStatus, status)
			}

			if (err != nil) != tt.expectError {
				t.Errorf("Expected error? %v, got %v", tt.expectError, err)
			}

			if status == token.Truncated && len(safePrompt.User) >= tt.userInputLen {
				t.Errorf("Expected user input to be truncated, length %d, got %d", tt.userInputLen, len(safePrompt.User))
			}
		})
	}
}
