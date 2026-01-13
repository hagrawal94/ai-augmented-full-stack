package token

import (
	"backend/pkg/prompt"
	"backend/pkg/state"
	"errors"
)

type EnforcementPolicy string

const (
	StrictFail        EnforcementPolicy = "strict_fail"
	TruncateUserInput EnforcementPolicy = "truncate_user_input"
	TruncateContext   EnforcementPolicy = "truncate_context"
)

type BudgetStatus string

const (
	WithinBudget BudgetStatus = "within_budget"
	Truncated    BudgetStatus = "truncated"
	Rejected     BudgetStatus = "rejected"
)

type TokenBudgetChecker interface {
	// Requirement 6.4: Enforcer wraps prompt + state
	Enforce(p prompt.Prompt, s state.ConversationState, limit int, reserved int, policy EnforcementPolicy) (prompt.Prompt, state.ConversationState, BudgetStatus, error)
}

type simpleBudgetEnforcer struct{}

func NewTokenBudgetEnforcer() TokenBudgetChecker {
	return &simpleBudgetEnforcer{}
}

func (e *simpleBudgetEnforcer) Enforce(p prompt.Prompt, s state.ConversationState, limit int, reserved int, policy EnforcementPolicy) (prompt.Prompt, state.ConversationState, BudgetStatus, error) {
	// Simple char count approximation for now
	currentTokens := len(p.System) + len(p.Identity) + len(p.User)

	// If we had state context, we'd add it here
	// currentTokens += len(s.History...)

	budget := limit - reserved

	if currentTokens <= budget {
		return p, s, WithinBudget, nil
	}

	if policy == StrictFail {
		return p, s, Rejected, errors.New("token budget exceeded")
	}

	if policy == TruncateUserInput {
		// Calculate available space
		fixedCost := len(p.System) + len(p.Identity)
		availableForUser := budget - fixedCost

		if availableForUser <= 0 {
			return p, s, Rejected, errors.New("token budget too small even for system prompt")
		}

		// Truncate
		if len(p.User) > availableForUser {
			p.User = p.User[:availableForUser] + "...[truncated]"
			return p, s, Truncated, nil
		}
	}

	return p, s, WithinBudget, nil
}
