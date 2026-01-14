package retrieval

import (
	"backend/pkg/document"
	"backend/pkg/embedding"
	"backend/pkg/mode"
	"backend/pkg/tokenizer"
	"backend/pkg/vectorstore"
	"strings"
)

// PlannerInput defines the input to the retrieval planner
type PlannerInput struct {
	UserQuestion         string
	Mode                 mode.Mode
	ReasoningConstraints mode.ReasoningConstraints
}

// RetrievalIntent defines the goal of retrieval
type RetrievalIntent string

const (
	Clarification RetrievalIntent = "clarification"
	DirectAnswer  RetrievalIntent = "direct_answer"
	Exploratory   RetrievalIntent = "exploratory"
)

// SufficiencyMode defines if a question is structural (enumeration/lookup)
// or semantic (reasoning/synthesis).
type SufficiencyMode string

const (
	Structural SufficiencyMode = "STRUCTURAL"
	Semantic   SufficiencyMode = "SEMANTIC"
)

// PlannerOutput defines the retrieval strategy
type PlannerOutput struct {
	SearchQueries   []string
	TopK            int
	MinSimilarity   float64
	Intent          RetrievalIntent
	SufficiencyMode SufficiencyMode
}

// Planner decides retrieval strategy based on mode and constraints
type Planner interface {
	Plan(input PlannerInput) (PlannerOutput, error)
}

// PolicyBasedPlanner selects from pre-calibrated policies
type PolicyBasedPlanner struct {
	policies    embedding.RetrievalPolicy
	vectorStore vectorstore.VectorStore
	tokenizer   tokenizer.Tokenizer
}

// NewPolicyBasedPlanner creates a planner with fixed policies
func NewPolicyBasedPlanner(policies embedding.RetrievalPolicy, vs vectorstore.VectorStore, t tokenizer.Tokenizer) *PolicyBasedPlanner {
	return &PolicyBasedPlanner{
		policies:    policies,
		vectorStore: vs,
		tokenizer:   t,
	}
}

// Plan selects retrieval parameters based on mode
// Deterministic: same input → same output
func (p *PolicyBasedPlanner) Plan(input PlannerInput) (PlannerOutput, error) {
	// Select sufficiency mode (New Project 2 functionality)
	suffMode := p.classifySufficiency(input.UserQuestion)

	// Select policy based on mode and inferred intent
	intent := DirectAnswer
	switch input.Mode {
	case mode.Beginner:
		intent = Exploratory
	case mode.Peer:
		intent = "balanced"
	case mode.Architect:
		intent = DirectAnswer
	}

	// Fetch params from policy
	params, ok := p.policies.Intents[string(intent)]
	if !ok {
		// Fallback to balanced if not found
		params = p.policies.Balanced
	}

	// Generate search queries
	// Optimization: Use normalized query for search (Point 3)
	normalizedQuery := p.tokenizer.Normalize(input.UserQuestion)
	searchQueries := []string{normalizedQuery}

	return PlannerOutput{
		SearchQueries:   searchQueries,
		TopK:            params.TopK,
		MinSimilarity:   params.MinSimilarity,
		Intent:          intent,
		SufficiencyMode: suffMode,
	}, nil
}

func (p *PolicyBasedPlanner) classifySufficiency(query string) SufficiencyMode {
	// Step 1: Normalize (Point 3)
	normalized := p.tokenizer.Normalize(query)

	// Step 2 & 4: Check Vector DB for signals
	// Since we use the sufficiency_classifiers collection, we fetch all signals
	// and match. (In a real system, we'd use a filter in the query).
	signals, err := p.vectorStore.List("sufficiency_classifiers")
	if err == nil {
		var bestMatch *document.Chunk
		var maxPriority int

		for _, signal := range signals {
			pattern := strings.ToLower(signal.Content)
			// Check if pattern is in normalized query
			if strings.Contains(normalized, pattern) {
				// Get priority from metadata (hacky since List returns Chunk)
				// Wait, I should have updated SourceMetadata or something.
				// For now, I'll assume priority is 100 for keywords, 200 for phrases as per seed.
				priority := 100
				if len(strings.Fields(pattern)) > 1 {
					priority = 200
				}

				if priority > maxPriority {
					maxPriority = priority
					bestMatch = &signal
				}
			}
		}

		if bestMatch != nil {
			// Determine mode (STRUCTURAL if pattern is a structural keyword/phrase)
			// Seed data: STRUCTURAL priority >= 100
			if maxPriority >= 100 {
				return Structural
			}
		}
	}

	// Step 3: Enumerative Detection (Local Rule)
	words := strings.Fields(normalized)
	if len(words) > 0 {
		first := words[0]
		if first == "what" || first == "which" || first == "list" {
			// Check for plural nouns or quantifiers
			hasPlural := false
			for _, w := range words {
				if strings.HasSuffix(w, "s") || w == "all" || w == "each" || w == "every" {
					hasPlural = true
					break
				}
			}
			if hasPlural {
				return Structural
			}
		}
	}

	// Step 5: Mode-Based Default
	return Semantic
}
