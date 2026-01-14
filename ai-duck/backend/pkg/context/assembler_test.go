package context

import (
	"backend/pkg/document"
	"backend/pkg/tokenizer"
	"backend/pkg/vectorstore"
	"testing"
)

func TestSafeAssembler_InsufficientChunks(t *testing.T) {
	tzer := tokenizer.NewTiktokenTokenizer()
	assembler := NewSafeAssembler(tzer)

	input := AssemblerInput{
		RetrievedChunks: []vectorstore.RetrievedChunk{
			{
				Chunk: document.Chunk{
					ID:      "chunk1",
					Content: "test content",
				},
				SimilarityScore: 0.85,
			},
		},
		TokenBudget: 1000,
		AssemblyPolicy: AssemblyPolicy{
			RequireMinChunks: 2, // Require at least 2 chunks
		},
	}

	thresholds := AssemblyThresholds{
		StrongAnchorThreshold: 0.75,
		MinDiscriminationGap:  0.10,
		MinRelevanceMass:      0.50,
	}

	output, err := assembler.Assemble(input, thresholds)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if output.ContextStatus.Status != InsufficientContext {
		t.Errorf("Expected insufficient_context, got %s", output.ContextStatus.Status)
	}
}

func TestSafeAssembler_WeakAnchor(t *testing.T) {
	tzer := tokenizer.NewTiktokenTokenizer()
	assembler := NewSafeAssembler(tzer)

	input := AssemblerInput{
		RetrievedChunks: []vectorstore.RetrievedChunk{
			{
				Chunk: document.Chunk{
					ID:      "chunk1",
					Content: "weak match",
				},
				SimilarityScore: 0.65, // Below threshold
			},
			{
				Chunk: document.Chunk{
					ID:      "chunk2",
					Content: "another weak match",
				},
				SimilarityScore: 0.63,
			},
		},
		TokenBudget: 1000,
		AssemblyPolicy: AssemblyPolicy{
			RequireMinChunks: 2,
		},
	}

	thresholds := AssemblyThresholds{
		StrongAnchorThreshold: 0.75, // Higher than max score
		MinDiscriminationGap:  0.10,
		MinRelevanceMass:      0.50,
	}

	output, err := assembler.Assemble(input, thresholds)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if output.ContextStatus.Status != InsufficientContext {
		t.Errorf("Expected insufficient_context due to weak anchor, got %s", output.ContextStatus.Status)
	}
}

func TestSafeAssembler_LowDiscrimination(t *testing.T) {
	tzer := tokenizer.NewTiktokenTokenizer()
	assembler := NewSafeAssembler(tzer)

	input := AssemblerInput{
		RetrievedChunks: []vectorstore.RetrievedChunk{
			{
				Chunk: document.Chunk{
					ID:      "chunk1",
					Content: "first chunk",
				},
				SimilarityScore: 0.80,
			},
			{
				Chunk: document.Chunk{
					ID:      "chunk2",
					Content: "second chunk",
				},
				SimilarityScore: 0.79, // Very close to first
			},
		},
		TokenBudget: 1000,
		AssemblyPolicy: AssemblyPolicy{
			RequireMinChunks: 2,
		},
	}

	thresholds := AssemblyThresholds{
		StrongAnchorThreshold: 0.75,
		MinDiscriminationGap:  0.10, // Gap is only 0.01
		MinRelevanceMass:      0.01,
	}

	output, err := assembler.Assemble(input, thresholds)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if output.ContextStatus.Status != InsufficientContext {
		t.Errorf("Expected insufficient_context due to low discrimination, got %s", output.ContextStatus.Status)
	}
}

func TestSafeAssembler_SufficientContext(t *testing.T) {
	tzer := tokenizer.NewTiktokenTokenizer()
	assembler := NewSafeAssembler(tzer)

	input := AssemblerInput{
		RetrievedChunks: []vectorstore.RetrievedChunk{
			{
				Chunk: document.Chunk{
					ID:      "chunk1",
					Content: "highly relevant content about race conditions",
					Source: document.SourceMetadata{
						DocumentID: "doc1",
						Path:       "/test/doc1.md",
					},
				},
				SimilarityScore: 0.90,
			},
			{
				Chunk: document.Chunk{
					ID:      "chunk2",
					Content: "less relevant content",
					Source: document.SourceMetadata{
						DocumentID: "doc2",
						Path:       "/test/doc2.md",
					},
				},
				SimilarityScore: 0.70,
			},
		},
		TokenBudget: 1000,
		AssemblyPolicy: AssemblyPolicy{
			RequireMinChunks: 2,
			Ordering:         SimilarityDesc,
		},
	}

	thresholds := AssemblyThresholds{
		StrongAnchorThreshold: 0.75,
		MinDiscriminationGap:  0.10,
		MinRelevanceMass:      0.10,
	}

	output, err := assembler.Assemble(input, thresholds)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if output.ContextStatus.Status != SufficientContext {
		t.Errorf("Expected sufficient_context, got %s", output.ContextStatus.Status)
	}

	// Verify citations
	if len(output.Citations) != 2 {
		t.Errorf("Expected 2 citations, got %d", len(output.Citations))
	}

	// Verify assembled context contains chunks
	if output.AssembledContext == "" {
		t.Error("Assembled context should not be empty")
	}
}

func TestComputeSimilarityStats(t *testing.T) {
	chunks := []vectorstore.RetrievedChunk{
		{SimilarityScore: 0.90},
		{SimilarityScore: 0.75},
		{SimilarityScore: 0.60},
	}

	stats := computeSimilarityStats(chunks)

	if stats.Max != 0.90 {
		t.Errorf("Expected max 0.90, got %f", stats.Max)
	}
	if stats.Min != 0.60 {
		t.Errorf("Expected min 0.60, got %f", stats.Min)
	}
	if stats.Gap < 0.14 || stats.Gap > 0.16 { // 0.90 - 0.75 = 0.15
		t.Errorf("Expected gap ~0.15, got %f", stats.Gap)
	}
	if stats.Mass <= 0 {
		t.Errorf("Expected positive mass, got %f", stats.Mass)
	}
}
