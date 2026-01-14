package token

import (
	"backend/pkg/prompt"
	"backend/pkg/state"
	"backend/pkg/tokenizer"
	"errors"
	"log"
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

type simpleBudgetEnforcer struct {
	tokenizer tokenizer.Tokenizer
}

func NewTokenBudgetEnforcer(t tokenizer.Tokenizer) TokenBudgetChecker {
	return &simpleBudgetEnforcer{tokenizer: t}
}

func (e *simpleBudgetEnforcer) Enforce(p prompt.Prompt, s state.ConversationState, limit int, reserved int, policy EnforcementPolicy) (prompt.Prompt, state.ConversationState, BudgetStatus, error) {
	// Use actual tokenizer for counting
	systemTokens := e.tokenizer.CountTokens(p.System)
	identityTokens := e.tokenizer.CountTokens(p.Identity)
	userTokens := e.tokenizer.CountTokens(p.User)
	currentTokens := systemTokens + identityTokens + userTokens

	log.Printf("[DEBUG] TokenBudget: system=%d, identity=%d, user=%d -> total_tokens=%d",
		systemTokens, identityTokens, userTokens, currentTokens)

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
		fixedCost := systemTokens + identityTokens
		availableForUserTokens := budget - fixedCost

		if availableForUserTokens <= 0 {
			return p, s, Rejected, errors.New("token budget too small even for system prompt")
		}

		// Truncate if user input exceeds available token budget
		if userTokens > availableForUserTokens {
			p.User = e.tokenizer.TruncateTokens(p.User, availableForUserTokens)
			return p, s, Truncated, nil
		}
	}

	return p, s, WithinBudget, nil
}
