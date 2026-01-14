package config

import (
	"backend/pkg/embedding"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config holds all application configuration
type Config struct {
	EmbeddingProfile  embedding.EmbeddingProfile        `yaml:"embedding_profile"`
	RetrievalPolicies RetrievalPoliciesConfig           `yaml:"retrieval_policies"`
	RetrievalIntents  map[string]embedding.PolicyParams `yaml:"retrieval_intents"`
	Sufficiency       embedding.SufficiencyConfig       `yaml:"sufficiency"`
	ContextAssembler  embedding.AssemblerConfig         `yaml:"context_assembler"`
	VectorStore       VectorStoreConfig                 `yaml:"vector_store"`
}

// RetrievalPoliciesConfig holds retrieval policy parameters
type RetrievalPoliciesConfig struct {
	Strict      embedding.PolicyParams `yaml:"strict"`
	Balanced    embedding.PolicyParams `yaml:"balanced"`
	Exploratory embedding.PolicyParams `yaml:"exploratory"`
}

// VectorStoreConfig holds vector store connection details
type VectorStoreConfig struct {
	Type        string            `yaml:"type"`
	Host        string            `yaml:"host"`
	Collections map[string]string `yaml:"collections"`
}

// LoadConfig loads configuration from YAML file
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// Validate embedding profile
	if err := config.EmbeddingProfile.Validate(); err != nil {
		return nil, fmt.Errorf("invalid embedding profile: %w", err)
	}

	return &config, nil
}

// ToRetrievalPolicy converts config to retrieval policy with fingerprint
func (c *Config) ToRetrievalPolicy() embedding.RetrievalPolicy {
	return embedding.RetrievalPolicy{
		ProfileID:   c.EmbeddingProfile.Fingerprint(),
		Strict:      c.RetrievalPolicies.Strict,
		Balanced:    c.RetrievalPolicies.Balanced,
		Intents:     c.RetrievalIntents,
		Sufficiency: c.Sufficiency,
		Assembler:   c.ContextAssembler,
	}
}
