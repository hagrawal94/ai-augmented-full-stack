package embedding

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// EmbeddingProfile defines the identity of an embedding model
type EmbeddingProfile struct {
	Name            string `json:"name" yaml:"name"`
	Dimension       int    `json:"dimension" yaml:"dimension"`
	Metric          string `json:"metric" yaml:"metric"`
	Normalization   string `json:"normalization" yaml:"normalization"`
	ProviderVersion string `json:"provider_version" yaml:"provider_version"`
}

// Fingerprint generates a SHA256 hash of the profile
// This is used to cryptographically bind retrieval policies to specific embedding setups
func (p EmbeddingProfile) Fingerprint() string {
	// Serialize to JSON for deterministic hashing
	data, err := json.Marshal(p)
	if err != nil {
		// This should never happen with valid struct
		panic(fmt.Sprintf("failed to marshal embedding profile: %v", err))
	}

	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// Validate checks if the profile is valid
func (p EmbeddingProfile) Validate() error {
	if p.Name == "" {
		return fmt.Errorf("embedding profile name cannot be empty")
	}
	if p.Dimension <= 0 {
		return fmt.Errorf("embedding dimension must be positive, got %d", p.Dimension)
	}
	if p.Metric != "cosine" && p.Metric != "dot" && p.Metric != "l2" {
		return fmt.Errorf("invalid metric %q, must be one of: cosine, dot, l2", p.Metric)
	}
	if p.Normalization != "l2" && p.Normalization != "none" {
		return fmt.Errorf("invalid normalization %q, must be one of: l2, none", p.Normalization)
	}
	return nil
}

// PolicyParams defines retrieval parameters for a specific strategy
type PolicyParams struct {
	TopK           int     `json:"top_k" yaml:"top_k"`
	MinSimilarity  float64 `json:"min_similarity" yaml:"min_similarity"`
	PromptTemplate string  `json:"prompt_template" yaml:"prompt_template"`
}

// SufficiencyConfig defines flags and defaults for sufficiency classification
type SufficiencyConfig struct {
	Enabled              bool   `json:"enabled" yaml:"enabled"`
	DefaultMode          string `json:"default_mode" yaml:"default_mode"`
	StructuralOverride   bool   `json:"structural_override" yaml:"structural_override"`
	ClassificationSource string `json:"classification_source" yaml:"classification_source"`
}

// AssemblerParams defines thresholds for a specific sufficiency mode
type AssemblerParams struct {
	StrongAnchorThreshold      float64 `json:"strong_anchor_threshold" yaml:"strong_anchor_threshold"`
	MinDiscriminationGap       float64 `json:"min_discrimination_gap" yaml:"min_discrimination_gap"`
	MinRelevanceMass           float64 `json:"min_relevance_mass" yaml:"min_relevance_mass"`
	RequireMinChunks           int     `json:"require_min_chunks" yaml:"require_min_chunks"`
	RequireExactAnchor         bool    `json:"require_exact_anchor" yaml:"require_exact_anchor"`
	AllowMultiChunkAggregation bool    `json:"allow_multi_chunk_aggregation" yaml:"allow_multi_chunk_aggregation"`
	RelevanceMassCheck         bool    `json:"relevance_mass_check" yaml:"relevance_mass_check"`
}

// AssemblerConfig defines thresholds for semantic and structural modes
type AssemblerConfig struct {
	RequireMinChunks int             `json:"require_min_chunks" yaml:"require_min_chunks"`
	Semantic         AssemblerParams `json:"semantic" yaml:"semantic"`
	Structural       AssemblerParams `json:"structural" yaml:"structural"`
}

// RetrievalPolicy defines retrieval strategies bound to an embedding profile
type RetrievalPolicy struct {
	ProfileID   string                  `json:"profile_id"` // SHA256 of EmbeddingProfile
	Strict      PolicyParams            `json:"strict"`
	Balanced    PolicyParams            `json:"balanced"`
	Intents     map[string]PolicyParams `json:"intents"`
	Sufficiency SufficiencyConfig       `json:"sufficiency"`
	Assembler   AssemblerConfig         `json:"assembler"`
}

// ValidateBinding ensures the policy is bound to the correct embedding profile
// This is a CRITICAL safety check - system must refuse to start if this fails
func ValidateBinding(profile EmbeddingProfile, policy RetrievalPolicy) error {
	expectedID := profile.Fingerprint()
	if policy.ProfileID != expectedID {
		return fmt.Errorf(
			"embedding profile mismatch: policy bound to %s, but current profile is %s",
			policy.ProfileID,
			expectedID,
		)
	}
	return nil
}
