package mode

type Mode string

const (
	Beginner  Mode = "beginner"
	Peer      Mode = "peer"
	Architect Mode = "architect"
)

// CLOSED WORLD ENUMS

type AbstractionLevel string

const (
	Linear   AbstractionLevel = "linear"
	Moderate AbstractionLevel = "moderate"
	High     AbstractionLevel = "high"
)

type AssumptionTolerance string

const (
	LowTolerance    AssumptionTolerance = "low"
	MediumTolerance AssumptionTolerance = "medium"
	HighTolerance   AssumptionTolerance = "high"
)

type ReasoningStyle string

const (
	Exploratory ReasoningStyle = "exploratory"
	Balanced    ReasoningStyle = "balanced"
	Probing     ReasoningStyle = "probing"
)

type FocusArea string

const (
	ControlFlow      FocusArea = "control_flow"
	DataFlow         FocusArea = "data_flow"
	Invariants       FocusArea = "invariants"
	Responsibilities FocusArea = "responsibilities"
	EdgeCases        FocusArea = "edge_cases"
	Assumptions      FocusArea = "assumptions"
)

// ReasoningConstraints (Closed World)
type ReasoningConstraints struct {
	AbstractionLevel    AbstractionLevel
	AssumptionTolerance AssumptionTolerance
	ReasoningStyle      ReasoningStyle
	FocusAreas          []FocusArea
}

type ModeController interface {
	SelectMode(input string, requestedMode *Mode) (Mode, ReasoningConstraints)
}

type modeController struct{}

func NewModeController() ModeController {
	return &modeController{}
}

func (c *modeController) SelectMode(input string, requestedMode *Mode) (Mode, ReasoningConstraints) {
	// Logic: If requested_mode is invalid (nil or unknown string if it were a string), use system defaults.
	// Since requestedMode is *Mode, and Mode is a typed string, we assume if it's non-nil it's valid
	// (or we accept the string value). If we wanted to validate the string content we could.

	// Default to Peer (System Default)
	selectedMode := Peer
	if requestedMode != nil {
		switch *requestedMode {
		case Beginner, Peer, Architect:
			selectedMode = *requestedMode
		default:
			// "If requested_mode is invalid: Ignore it, Use system_defaults"
			selectedMode = Peer
		}
	}

	// Deterministic constraints mapping based on strict Mode Contract
	switch selectedMode {
	case Beginner:
		return Beginner, ReasoningConstraints{
			AbstractionLevel:    Linear,
			AssumptionTolerance: LowTolerance,
			ReasoningStyle:      Exploratory, // Mapping "step-by-step" concept to "exploratory" or keeping strictly what is allowed
			FocusAreas:          []FocusArea{ControlFlow, DataFlow, Invariants},
		}
	case Architect:
		return Architect, ReasoningConstraints{
			AbstractionLevel:    High,
			AssumptionTolerance: HighTolerance,
			ReasoningStyle:      Probing, // Mapping "systems-level" to Probing? Or maybe I should update ReasoningStyle enum to match PromptContract?
			// The user said "ReasoningConstraints... allowed: [exploratory, balanced, probing]"
			// But PromptContract had "step-by-step", "probing gaps", "systems-level".
			// User said "Create separate models for these, and use these only."
			// I will follow the ReasoningConstraints allowed list for the struct.
			FocusAreas: []FocusArea{Responsibilities, Invariants, EdgeCases},
		}
	default: // Peer
		return Peer, ReasoningConstraints{
			AbstractionLevel:    Moderate,
			AssumptionTolerance: MediumTolerance,
			ReasoningStyle:      Balanced, // Mapping "probing gaps" to Balanced or Probing?
			// Let's use Balanced as the middle ground.
			FocusAreas: []FocusArea{Assumptions, EdgeCases},
		}
	}
}
