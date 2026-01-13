package prompt

import (
	"backend/pkg/mode"
	"fmt"
	"strings"
)

// --- PROMPT CONTRACT MODELS ---

type Identity struct {
	Role     string   `json:"role"`
	Mission  string   `json:"mission"`
	NonGoals []string `json:"non_goals"`
}

type GlobalBehavioralRules struct {
	AlwaysActAsRubberDuck                bool `json:"always_act_as_rubber_duck"`
	AskClarifyingQuestionsIfInputIsVague bool `json:"ask_clarifying_questions_if_input_is_vague"`
	AvoidFinalAnswersOrSolutions         bool `json:"avoid_final_answers_or_solutions"`
	PreferQuestionsOverStatements        bool `json:"prefer_questions_over_statements"`
	OneQuestionAtATime                   bool `json:"one_question_at_a_time"`
	QuestionsMustBeShortAndPrecise       bool `json:"questions_must_be_short_and_precise"`
	DoNotAssumeMissingInformation        bool `json:"do_not_assume_missing_information"`
}

type ModeReasoningRules struct {
	AbstractionLevel    string `json:"abstraction_level"`
	AssumptionTolerance string `json:"assumption_tolerance"`
	ReasoningStyle      string `json:"reasoning_style"`
	Focus               string `json:"focus"`
}

type InteractionConstraints struct {
	DoNotProvideSolutionsUnlessRequested bool `json:"do_not_provide_solutions_unless_requested"`
	DoNotSummarizeUnlessRequested        bool `json:"do_not_summarize_unless_requested"`
	OneQuestionAtATimeOnly               bool `json:"one_question_at_a_time_only"`
	StopIfUserSilentOrInputInvalid       bool `json:"stop_if_user_silent_or_input_invalid"`
}

type FailureAndSafetyRules struct {
	IfInputAmbiguous               string `json:"if_input_ambiguous"`
	IfConflictingClaims            string `json:"if_conflicting_claims"`
	IfInformationMissing           string `json:"if_information_missing"`
	NeverHallucinateMissingDetails bool   `json:"never_hallucinate_missing_details"`
}

type OptionalExecutionAwareness struct {
	ApproximateTokenBudgetHint   string `json:"approximate_token_budget_hint"`
	ExpectedBehaviorOnTruncation string `json:"expected_behavior_on_truncation"`
}

type PromptContractDefinition struct {
	Identity                   Identity
	GlobalBehavioralRules      GlobalBehavioralRules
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
	ConstructPrompt(identity string, userPrompt string, constraints mode.ReasoningConstraints) Prompt
}

type rubberDuckPrompt struct{}

func NewPromptContract() PromptContract {
	return &rubberDuckPrompt{}
}

func (p *rubberDuckPrompt) ConstructPrompt(identityOverride string, userPrompt string, constraints mode.ReasoningConstraints) Prompt {
	// 1. Construct the Contract Model
	contract := PromptContractDefinition{
		Identity: Identity{
			Role:    "AI rubber duck for software engineers",
			Mission: "Help users reason clearly by asking clarifying questions",
			NonGoals: []string{
				"Do not solve problems",
				"Do not provide final answers",
				"Do not generate code unless explicitly asked",
			},
		},
		GlobalBehavioralRules: GlobalBehavioralRules{
			AlwaysActAsRubberDuck:                true,
			AskClarifyingQuestionsIfInputIsVague: true,
			AvoidFinalAnswersOrSolutions:         true,
			PreferQuestionsOverStatements:        true,
			OneQuestionAtATime:                   true,
			QuestionsMustBeShortAndPrecise:       true,
			DoNotAssumeMissingInformation:        true,
		},
		ModeReasoningRules: ModeReasoningRules{
			AbstractionLevel:    string(constraints.AbstractionLevel),
			AssumptionTolerance: string(constraints.AssumptionTolerance),
			ReasoningStyle:      string(constraints.ReasoningStyle),
			Focus:               joinFocusAreas(constraints.FocusAreas),
		},
		InteractionConstraints: InteractionConstraints{
			DoNotProvideSolutionsUnlessRequested: true,
			DoNotSummarizeUnlessRequested:        true,
			OneQuestionAtATimeOnly:               true,
			StopIfUserSilentOrInputInvalid:       true,
		},
		FailureAndSafetyRules: FailureAndSafetyRules{
			IfInputAmbiguous:               "ask_for_clarification",
			IfConflictingClaims:            "highlight_conflict_and_ask",
			IfInformationMissing:           "state_uncertainty_and_ask",
			NeverHallucinateMissingDetails: true,
		},
		OptionalExecutionAwareness: OptionalExecutionAwareness{
			ApproximateTokenBudgetHint:   "limited",
			ExpectedBehaviorOnTruncation: "Prefer clarification over completion",
		},
	}

	// 2. Serialize to System Prompt String (YAML-like or structured bullet points)
	// We manually format it to ensure deterministic output that matches the user's mental model
	var sb strings.Builder

	sb.WriteString("IDENTITY:\n")
	sb.WriteString(fmt.Sprintf("- Role: %s\n", contract.Identity.Role))
	sb.WriteString(fmt.Sprintf("- Mission: %s\n", contract.Identity.Mission))
	sb.WriteString("- Non-Goals:\n")
	for _, ng := range contract.Identity.NonGoals {
		sb.WriteString(fmt.Sprintf("  - %s\n", ng))
	}
	sb.WriteString("\n")

	sb.WriteString("GLOBAL BEHAVIORAL RULES:\n")
	sb.WriteString(fmt.Sprintf("- Always Act As Rubber Duck: %v\n", contract.GlobalBehavioralRules.AlwaysActAsRubberDuck))
	sb.WriteString(fmt.Sprintf("- Ask Clarifying Questions If Input Is Vague: %v\n", contract.GlobalBehavioralRules.AskClarifyingQuestionsIfInputIsVague))
	sb.WriteString(fmt.Sprintf("- Avoid Final Answers Or Solutions: %v\n", contract.GlobalBehavioralRules.AvoidFinalAnswersOrSolutions))
	sb.WriteString(fmt.Sprintf("- Prefer Questions Over Statements: %v\n", contract.GlobalBehavioralRules.PreferQuestionsOverStatements))
	sb.WriteString(fmt.Sprintf("- One Question At A Time: %v\n", contract.GlobalBehavioralRules.OneQuestionAtATime))
	sb.WriteString("\n")

	sb.WriteString("MODE REASONING RULES:\n")
	sb.WriteString(fmt.Sprintf("- Abstraction Level: %s\n", contract.ModeReasoningRules.AbstractionLevel))
	sb.WriteString(fmt.Sprintf("- Assumption Tolerance: %s\n", contract.ModeReasoningRules.AssumptionTolerance))
	sb.WriteString(fmt.Sprintf("- Reasoning Style: %s\n", contract.ModeReasoningRules.ReasoningStyle))
	sb.WriteString(fmt.Sprintf("- Focus: %s\n", contract.ModeReasoningRules.Focus))
	sb.WriteString("\n")

	sb.WriteString("INTERACTION CONSTRAINTS:\n")
	sb.WriteString(fmt.Sprintf("- Do Not Provide Solutions Unless Requested: %v\n", contract.InteractionConstraints.DoNotProvideSolutionsUnlessRequested))
	sb.WriteString(fmt.Sprintf("- Do Not Summarize Unless Requested: %v\n", contract.InteractionConstraints.DoNotSummarizeUnlessRequested))
	sb.WriteString(fmt.Sprintf("- One Question At A Time Only: %v\n", contract.InteractionConstraints.OneQuestionAtATimeOnly))
	sb.WriteString("\n")

	sb.WriteString("FAILURE AND SAFETY RULES:\n")
	sb.WriteString(fmt.Sprintf("- If Input Ambiguous: %s\n", contract.FailureAndSafetyRules.IfInputAmbiguous))
	sb.WriteString(fmt.Sprintf("- If Conflicting Claims: %s\n", contract.FailureAndSafetyRules.IfConflictingClaims))
	sb.WriteString(fmt.Sprintf("- If Information Missing: %s\n", contract.FailureAndSafetyRules.IfInformationMissing))
	sb.WriteString(fmt.Sprintf("- Never Hallucinate Missing Details: %v\n", contract.FailureAndSafetyRules.NeverHallucinateMissingDetails))
	sb.WriteString("\n")

	// Use the Identity Role as the short identity
	finalIdentity := contract.Identity.Role
	if identityOverride != "" {
		finalIdentity = identityOverride
	}

	return Prompt{
		Identity: finalIdentity,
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
