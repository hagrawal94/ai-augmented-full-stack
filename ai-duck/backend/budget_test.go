package main

import (
	"backend/pkg/prompt"
	"backend/pkg/state"
	"backend/pkg/token"
	"backend/pkg/tokenizer"
	"strings"
	"testing"
)

func TestTokenBudgetEnforcer(t *testing.T) {
	tzer := tokenizer.NewTiktokenTokenizer()
	enforcer := token.NewTokenBudgetEnforcer(tzer)

	systemPrompt := "System rules: behave as a rubber duck AI. Ask questions, do not answer."
	identity := "Role: AI Rubber Duck. Mission: Help reasoning, no solutions."

	convState := state.ConversationState{}

	defaultLimit := 4000
	reserved := 100
	policy := token.TruncateUserInput

	tests := []struct {
		name           string
		userInputLen   int
		limit          int
		expectedStatus token.BudgetStatus
		expectError    bool
	}{
		{
			name:           "Within budget normal",
			userInputLen:   100,
			limit:          4000,
			expectedStatus: token.WithinBudget,
			expectError:    false,
		},
		{
			name:           "Truncate user input over budget",
			userInputLen:   2000,
			limit:          500, // Very small limit to force truncation
			expectedStatus: token.Truncated,
			expectError:    false,
		},
		{
			name:           "Impossible: system + identity too big",
			userInputLen:   0,
			limit:          20, // Even smaller than system prompt
			expectedStatus: token.Rejected,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userInput := ""
			if tt.userInputLen > 0 {
				userInput = strings.Repeat("test ", tt.userInputLen/5)
			}

			p := prompt.Prompt{
				System:   systemPrompt,
				Identity: identity,
				User:     userInput,
			}

			actualLimit := tt.limit
			if actualLimit == 0 {
				actualLimit = defaultLimit
			}

			safePrompt, _, status, err := enforcer.Enforce(p, convState, actualLimit, reserved, policy)

			if status != tt.expectedStatus {
				t.Errorf("Expected status %v, got %v (err: %v)", tt.expectedStatus, status, err)
			}

			if (err != nil) != tt.expectError {
				t.Errorf("Expected error? %v, got %v", tt.expectError, err)
			}

			if status == token.Truncated && len(safePrompt.User) >= len(userInput) {
				t.Errorf("Expected user input to be truncated, length %d, got %d", len(userInput), len(safePrompt.User))
			}
		})
	}
}
