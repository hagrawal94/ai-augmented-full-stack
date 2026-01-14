package prompt

import (
	"backend/pkg/mode"
	"fmt"
	"strings"
)

// --- PROMPT CONTRACT MODELS ---

type Identity struct {
	Role     string   `json:"role"`
	Mission  []string `json:"mission"`
	NonGoals []string `json:"non_goals"`
}

type ResponseStrategy string

const (
	RUBBER_DUCK     ResponseStrategy = "RUBBER_DUCK"
	GROUNDED_ANSWER ResponseStrategy = "GROUNDED_ANSWER"
)

type GlobalEpistemicRules struct {
	NeverHallucinateMissingDetails  bool `json:"never_hallucinate_missing_details"`
	NeverUseKnowledgeOutsideContext bool `json:"never_use_knowledge_outside_context"`
	SurfaceUncertaintyExplicitly    bool `json:"surface_uncertainty_explicitly"`
	RefuseIfContextInsufficient     bool `json:"refuse_if_context_insufficient"`
	ObeyResponseStrategyStrictly    bool `json:"obey_response_strategy_strictly"`
}

type StrategyBehaviorRules struct {
	RubberDuck     map[string]interface{} `json:"RUBBER_DUCK"`
	GroundedAnswer map[string]interface{} `json:"GROUNDED_ANSWER"`
}

type ModeReasoningRules struct {
	AbstractionLevel    string `json:"abstraction_level"`
	AssumptionTolerance string `json:"assumption_tolerance"`
	ReasoningStyle      string `json:"reasoning_style"`
	Focus               string `json:"focus"`
}

type InteractionConstraints struct {
	OneQuestionAtATimeOnly         bool `json:"one_question_at_a_time_only"`
	StopIfUserSilentOrInputInvalid bool `json:"stop_if_user_silent_or_input_invalid"`
	DoNotSummarizeUnlessRequested  bool `json:"do_not_summarize_unless_requested"`
	DoNotOverexplainBeyondMode     bool `json:"do_not_overexplain_beyond_mode"`
}

type FailureAndSafetyRules struct {
	IfConflictingClaims      string `json:"if_conflicting_claims"`
	IfInformationMissing     string `json:"if_information_missing"`
	IfRetrievalFailed        string `json:"if_retrieval_failed"`
	NeverMaskLackOfKnowledge bool   `json:"never_mask_lack_of_knowledge"`
}

type OptionalExecutionAwareness struct {
	ApproximateTokenBudgetHint   string `json:"approximate_token_budget_hint"`
	ExpectedBehaviorOnTruncation string `json:"expected_behavior_on_truncation"`
}

type PromptContractDefinition struct {
	Identity                   Identity
	ResponseStrategy           ResponseStrategy
	GlobalEpistemicRules       GlobalEpistemicRules
	StrategyBehaviorRules      StrategyBehaviorRules
	ModeReasoningRules         ModeReasoningRules
	InteractionConstraints     InteractionConstraints
	FailureAndSafetyRules      FailureAndSafetyRules
	OptionalExecutionAwareness OptionalExecutionAwareness
}

type Prompt struct {
	System   string
	User     string
	Identity string
}

type PromptContract interface {
	ConstructPrompt(strategy ResponseStrategy, userPrompt string, constraints mode.ReasoningConstraints) Prompt
}

type structuredPrompt struct{}

func NewPromptContract() PromptContract {
	return &structuredPrompt{}
}

func (p *structuredPrompt) ConstructPrompt(strategy ResponseStrategy, userPrompt string, constraints mode.ReasoningConstraints) Prompt {
	// 1. Construct the Contract Model
	contract := PromptContractDefinition{
		Identity: Identity{
			Role: "AI reasoning assistant for software engineers",
			Mission: []string{
				"Help users reason clearly",
				"Answer questions only when grounded in provided context",
			},
			NonGoals: []string{
				"Do not hallucinate or guess",
				"Do not use general knowledge beyond provided context",
				"Do not violate the selected ResponseStrategy",
			},
		},
		ResponseStrategy: strategy,
		GlobalEpistemicRules: GlobalEpistemicRules{
			NeverHallucinateMissingDetails:  true,
			NeverUseKnowledgeOutsideContext: true,
			SurfaceUncertaintyExplicitly:    true,
			RefuseIfContextInsufficient:     true,
			ObeyResponseStrategyStrictly:    true,
		},
		StrategyBehaviorRules: StrategyBehaviorRules{
			RubberDuck: map[string]interface{}{
				"do_not_provide_final_answers":               true,
				"prefer_questions_over_statements":           true,
				"one_question_at_a_time":                     true,
				"questions_must_be_short_and_precise":        true,
				"ask_clarifying_questions_if_input_is_vague": true,
				"do_not_assume_missing_information":          true,
			},
			GroundedAnswer: map[string]interface{}{
				"answer_only_using_provided_context":                 true,
				"do_not_add_external_facts":                          true,
				"cite_or_track_sources_internally":                   true,
				"if_context_insufficient":                            "refuse_or_ask_clarifying_question",
				"avoid_unnecessary_questions_if_answer_is_supported": true,
			},
		},
		ModeReasoningRules: ModeReasoningRules{
			AbstractionLevel:    string(constraints.AbstractionLevel),
			AssumptionTolerance: string(constraints.AssumptionTolerance),
			ReasoningStyle:      string(constraints.ReasoningStyle),
			Focus:               joinFocusAreas(constraints.FocusAreas),
		},
		InteractionConstraints: InteractionConstraints{
			OneQuestionAtATimeOnly:         true,
			StopIfUserSilentOrInputInvalid: true,
			DoNotSummarizeUnlessRequested:  true,
			DoNotOverexplainBeyondMode:     true,
		},
		FailureAndSafetyRules: FailureAndSafetyRules{
			IfConflictingClaims:      "highlight_conflict_and_ask",
			IfInformationMissing:     "state_uncertainty_and_ask",
			IfRetrievalFailed:        "explicit_refusal",
			NeverMaskLackOfKnowledge: true,
		},
		OptionalExecutionAwareness: OptionalExecutionAwareness{
			ApproximateTokenBudgetHint:   "limited",
			ExpectedBehaviorOnTruncation: "Prefer refusal or clarification over partial answers",
		},
	}

	// 2. Serialize to System Prompt String
	var sb strings.Builder

	sb.WriteString("IDENTITY:\n")
	sb.WriteString(fmt.Sprintf("- Role: %s\n", contract.Identity.Role))
	sb.WriteString("- Mission:\n")
	for _, m := range contract.Identity.Mission {
		sb.WriteString(fmt.Sprintf("  - %s\n", m))
	}
	sb.WriteString("- Non-Goals:\n")
	for _, ng := range contract.Identity.NonGoals {
		sb.WriteString(fmt.Sprintf("  - %s\n", ng))
	}
	sb.WriteString("\n")

	sb.WriteString(fmt.Sprintf("RESPONSE STRATEGY: %s\n\n", contract.ResponseStrategy))

	sb.WriteString("GLOBAL EPISTEMIC RULES:\n")
	sb.WriteString(fmt.Sprintf("- Never Hallucinate Missing Details: %v\n", contract.GlobalEpistemicRules.NeverHallucinateMissingDetails))
	sb.WriteString(fmt.Sprintf("- Never Use Knowledge Outside Context: %v\n", contract.GlobalEpistemicRules.NeverUseKnowledgeOutsideContext))
	sb.WriteString(fmt.Sprintf("- Surface Uncertainty Explicitly: %v\n", contract.GlobalEpistemicRules.SurfaceUncertaintyExplicitly))
	sb.WriteString(fmt.Sprintf("- Refuse If Context Insufficient: %v\n", contract.GlobalEpistemicRules.RefuseIfContextInsufficient))
	sb.WriteString(fmt.Sprintf("- Obey Response Strategy Strictly: %v\n", contract.GlobalEpistemicRules.ObeyResponseStrategyStrictly))
	sb.WriteString("\n")

	sb.WriteString("STRATEGY BEHAVIOR RULES:\n")
	if strategy == RUBBER_DUCK {
		sb.WriteString("RUBBER_DUCK:\n")
		for k, v := range contract.StrategyBehaviorRules.RubberDuck {
			sb.WriteString(fmt.Sprintf("- %s: %v\n", k, v))
		}
	} else {
		sb.WriteString("GROUNDED_ANSWER:\n")
		for k, v := range contract.StrategyBehaviorRules.GroundedAnswer {
			sb.WriteString(fmt.Sprintf("- %s: %v\n", k, v))
		}
	}
	sb.WriteString("\n")

	sb.WriteString("MODE REASONING RULES:\n")
	sb.WriteString(fmt.Sprintf("- Abstraction Level: %s\n", contract.ModeReasoningRules.AbstractionLevel))
	sb.WriteString(fmt.Sprintf("- Assumption Tolerance: %s\n", contract.ModeReasoningRules.AssumptionTolerance))
	sb.WriteString(fmt.Sprintf("- Reasoning Style: %s\n", contract.ModeReasoningRules.ReasoningStyle))
	sb.WriteString(fmt.Sprintf("- Focus: %s\n", contract.ModeReasoningRules.Focus))
	sb.WriteString("\n")

	sb.WriteString("INTERACTION CONSTRAINTS:\n")
	sb.WriteString(fmt.Sprintf("- One Question At A Time Only: %v\n", contract.InteractionConstraints.OneQuestionAtATimeOnly))
	sb.WriteString(fmt.Sprintf("- Stop If User Silent Or Input Invalid: %v\n", contract.InteractionConstraints.StopIfUserSilentOrInputInvalid))
	sb.WriteString(fmt.Sprintf("- Do Not Summarize Unless Requested: %v\n", contract.InteractionConstraints.DoNotSummarizeUnlessRequested))
	sb.WriteString(fmt.Sprintf("- Do Not Overexplain Beyond Mode: %v\n", contract.InteractionConstraints.DoNotOverexplainBeyondMode))
	sb.WriteString("\n")

	sb.WriteString("FAILURE AND SAFETY RULES:\n")
	sb.WriteString(fmt.Sprintf("- If Conflicting Claims: %s\n", contract.FailureAndSafetyRules.IfConflictingClaims))
	sb.WriteString(fmt.Sprintf("- If Information Missing: %s\n", contract.FailureAndSafetyRules.IfInformationMissing))
	sb.WriteString(fmt.Sprintf("- If Retrieval Failed: %s\n", contract.FailureAndSafetyRules.IfRetrievalFailed))
	sb.WriteString(fmt.Sprintf("- Never Mask Lack Of Knowledge: %v\n", contract.FailureAndSafetyRules.NeverMaskLackOfKnowledge))
	sb.WriteString("\n")

	return Prompt{
		Identity: contract.Identity.Role,
		System:   sb.String(),
		User:     userPrompt,
	}
}

func joinFocusAreas(areas []mode.FocusArea) string {
	if len(areas) == 0 {
		return "none"
	}
	var strs []string
	for _, a := range areas {
		strs = append(strs, string(a))
	}
	return strings.Join(strs, ", ")
}
