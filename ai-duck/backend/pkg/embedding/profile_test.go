package embedding

import (
	"testing"
)

func TestEmbeddingProfile_Fingerprint(t *testing.T) {
	profile1 := EmbeddingProfile{
		Name:            "ollama:llama3-8b-embed",
		Dimension:       4096,
		Metric:          "cosine",
		Normalization:   "l2",
		ProviderVersion: "0.13.5",
	}

	profile2 := EmbeddingProfile{
		Name:            "ollama:llama3-8b-embed",
		Dimension:       4096,
		Metric:          "cosine",
		Normalization:   "l2",
		ProviderVersion: "0.13.5",
	}

	// Same profile should produce same fingerprint (determinism)
	fp1 := profile1.Fingerprint()
	fp2 := profile2.Fingerprint()

	if fp1 != fp2 {
		t.Errorf("Expected identical fingerprints for identical profiles, got %s and %s", fp1, fp2)
	}

	// Fingerprint should be 64 hex characters (SHA256)
	if len(fp1) != 64 {
		t.Errorf("Expected fingerprint length 64, got %d", len(fp1))
	}
}

func TestEmbeddingProfile_Fingerprint_Sensitivity(t *testing.T) {
	base := EmbeddingProfile{
		Name:            "ollama:llama3-8b-embed",
		Dimension:       4096,
		Metric:          "cosine",
		Normalization:   "l2",
		ProviderVersion: "0.13.5",
	}

	tests := []struct {
		name         string
		modify       func(*EmbeddingProfile)
		shouldDiffer bool
	}{
		{
			name: "different dimension",
			modify: func(p *EmbeddingProfile) {
				p.Dimension = 2048
			},
			shouldDiffer: true,
		},
		{
			name: "different metric",
			modify: func(p *EmbeddingProfile) {
				p.Metric = "dot"
			},
			shouldDiffer: true,
		},
		{
			name: "different provider version",
			modify: func(p *EmbeddingProfile) {
				p.ProviderVersion = "0.14.0"
			},
			shouldDiffer: true,
		},
	}

	baseFP := base.Fingerprint()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			modified := base
			tt.modify(&modified)
			modifiedFP := modified.Fingerprint()

			if tt.shouldDiffer && baseFP == modifiedFP {
				t.Errorf("Expected different fingerprints, but got same: %s", baseFP)
			}
		})
	}
}

func TestEmbeddingProfile_Validate(t *testing.T) {
	tests := []struct {
		name      string
		profile   EmbeddingProfile
		wantError bool
	}{
		{
			name: "valid profile",
			profile: EmbeddingProfile{
				Name:            "test",
				Dimension:       1024,
				Metric:          "cosine",
				Normalization:   "l2",
				ProviderVersion: "1.0",
			},
			wantError: false,
		},
		{
			name: "empty name",
			profile: EmbeddingProfile{
				Name:            "",
				Dimension:       1024,
				Metric:          "cosine",
				Normalization:   "l2",
				ProviderVersion: "1.0",
			},
			wantError: true,
		},
		{
			name: "invalid dimension",
			profile: EmbeddingProfile{
				Name:            "test",
				Dimension:       0,
				Metric:          "cosine",
				Normalization:   "l2",
				ProviderVersion: "1.0",
			},
			wantError: true,
		},
		{
			name: "invalid metric",
			profile: EmbeddingProfile{
				Name:            "test",
				Dimension:       1024,
				Metric:          "invalid",
				Normalization:   "l2",
				ProviderVersion: "1.0",
			},
			wantError: true,
		},
		{
			name: "invalid normalization",
			profile: EmbeddingProfile{
				Name:            "test",
				Dimension:       1024,
				Metric:          "cosine",
				Normalization:   "invalid",
				ProviderVersion: "1.0",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.profile.Validate()
			if (err != nil) != tt.wantError {
				t.Errorf("Validate() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestValidateBinding(t *testing.T) {
	profile := EmbeddingProfile{
		Name:            "ollama:llama3-8b-embed",
		Dimension:       4096,
		Metric:          "cosine",
		Normalization:   "l2",
		ProviderVersion: "0.13.5",
	}

	correctFP := profile.Fingerprint()

	tests := []struct {
		name      string
		policy    RetrievalPolicy
		wantError bool
	}{
		{
			name: "correct binding",
			policy: RetrievalPolicy{
				ProfileID: correctFP,
			},
			wantError: false,
		},
		{
			name: "incorrect binding",
			policy: RetrievalPolicy{
				ProfileID: "wrong_fingerprint",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateBinding(profile, tt.policy)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidateBinding() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}
