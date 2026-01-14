package context

import (
	"backend/pkg/retrieval"
	"backend/pkg/tokenizer"
	"backend/pkg/vectorstore"
	"fmt"
	"strings"
)

// AssemblerInput defines inputs to the context assembler
type AssemblerInput struct {
	RetrievedChunks []vectorstore.RetrievedChunk
	TokenBudget     int
	AssemblyPolicy  AssemblyPolicy
	Intent          retrieval.RetrievalIntent
	SufficiencyMode retrieval.SufficiencyMode
}

// AssemblyPolicy defines how to assemble context
type AssemblyPolicy struct {
	Ordering           OrderingStrategy
	AllowPartialChunks bool
	RequireMinChunks   int
}

// OrderingStrategy defines chunk ordering
type OrderingStrategy string

const (
	SimilarityDesc OrderingStrategy = "similarity_desc"
	DocumentOrder  OrderingStrategy = "document_order"
)

// AssemblerOutput contains assembled context and metadata
type AssemblerOutput struct {
	AssembledContext string
	Citations        []Citation
	ContextStatus    ContextStatus
}

// Citation tracks source of context segments
type Citation struct {
	CitationID   string
	ChunkID      string
	DocumentID   string
	ExcerptRange [2]int
}

// ContextStatus provides diagnostics about assembled context
type ContextStatus struct {
	ChunkCount      int
	TotalTokens     int
	SimilarityStats SimilarityStats
	Status          AssemblyStatus
}

// SimilarityStats provides score shape analysis
type SimilarityStats struct {
	Max  float64
	Min  float64
	Mass float64 // Σ(score - min_similarity)
	Gap  float64 // score[0] - score[1]
}

// AssemblyStatus indicates context sufficiency
type AssemblyStatus string

const (
	SufficientContext   AssemblyStatus = "sufficient_context"
	InsufficientContext AssemblyStatus = "insufficient_context"
	TruncatedContext    AssemblyStatus = "truncated_context"
)

// Assembler assembles retrieved chunks into grounded context
type Assembler interface {
	Assemble(input AssemblerInput, thresholds AssemblyThresholds) (AssemblerOutput, error)
}

// AssemblyThresholds defines sufficiency thresholds
type AssemblyThresholds struct {
	StrongAnchorThreshold float64
	MinDiscriminationGap  float64
	MinRelevanceMass      float64
}

// SafeAssembler implements strict context assembly
type SafeAssembler struct {
	tokenizer tokenizer.Tokenizer
}

// NewSafeAssembler creates a new safe assembler
func NewSafeAssembler(t tokenizer.Tokenizer) *SafeAssembler {
	return &SafeAssembler{tokenizer: t}
}

// Assemble creates grounded context from retrieved chunks
func (a *SafeAssembler) Assemble(input AssemblerInput, thresholds AssemblyThresholds) (AssemblerOutput, error) {
	// 1. Filter chunks based on intent (Requirement 2)
	filteredChunks := a.filterChunksByIntent(input.RetrievedChunks, input.Intent)

	// 2. Check minimum chunk count
	if len(filteredChunks) < input.AssemblyPolicy.RequireMinChunks {
		return AssemblerOutput{
			ContextStatus: ContextStatus{
				ChunkCount: len(filteredChunks),
				Status:     InsufficientContext,
			},
		}, nil
	}

	// 3. Compute similarity stats
	stats := computeSimilarityStats(filteredChunks)

	// 4. Check sufficiency using score shape analysis
	status := determineSufficiency(stats, thresholds, input.AssemblyPolicy.RequireMinChunks, len(filteredChunks), input.SufficiencyMode)

	// 5. Assemble context (even if insufficient, for diagnostics)
	assembled, citations := a.assembleChunks(filteredChunks, input.TokenBudget, input.AssemblyPolicy)

	// 6. Calculate accurate token count with markers
	tokenCount := a.tokenizer.CountTokens(assembled)

	return AssemblerOutput{
		AssembledContext: assembled,
		Citations:        citations,
		ContextStatus: ContextStatus{
			ChunkCount:      len(filteredChunks),
			TotalTokens:     tokenCount,
			SimilarityStats: stats,
			Status:          status,
		},
	}, nil
}

func (a *SafeAssembler) filterChunksByIntent(chunks []vectorstore.RetrievedChunk, intent retrieval.RetrievalIntent) []vectorstore.RetrievedChunk {
	// The VectorStore already filters by MinSimilarity, but the Assembler
	// can apply additional intent-specific logic here if needed.
	// For now, we follow the spec:
	// strict: only include chunks above min_similarity (already done by VS)
	// balanced: include up to top_k, may include slightly lower similarity (already done by VS)
	// exploratory: include broader context even with lower similarity (already done by VS)

	// This layer acts as a safety gate.
	return chunks
}

// computeSimilarityStats calculates score distribution metrics
func computeSimilarityStats(chunks []vectorstore.RetrievedChunk) SimilarityStats {
	if len(chunks) == 0 {
		return SimilarityStats{}
	}

	scores := make([]float64, len(chunks))
	for i, chunk := range chunks {
		scores[i] = chunk.SimilarityScore
	}

	max := scores[0]
	min := scores[0]
	for _, score := range scores {
		if score > max {
			max = score
		}
		if score < min {
			min = score
		}
	}

	// Calculate gap (top score - second score)
	gap := 0.0
	if len(scores) >= 2 {
		gap = scores[0] - scores[1]
	}

	// Calculate relevance mass (sum of scores above minimum)
	mass := 0.0
	for _, score := range scores {
		mass += (score - min)
	}

	return SimilarityStats{
		Max:  max,
		Min:  min,
		Mass: mass,
		Gap:  gap,
	}
}

// determineSufficiency uses score shape to determine if context is sufficient
func determineSufficiency(stats SimilarityStats, thresholds AssemblyThresholds, requireMin, actualCount int, mode retrieval.SufficiencyMode) AssemblyStatus {
	// 1. Mandatory requirement for both modes: Require minimum chunks
	if actualCount < requireMin {
		return InsufficientContext
	}

	// 2. STRUCTURAL Sufficiency Logic (Point 154-165)
	if mode == retrieval.Structural {
		// Context is sufficient if:
		// - At least one chunk has similarity >= StrongAnchorThreshold
		// Ignores relevance mass and discrimination gap.
		if stats.Max >= thresholds.StrongAnchorThreshold {
			return SufficientContext
		}
		return InsufficientContext
	}

	// 3. SEMANTIC Sufficiency Logic (Point 166-174)
	// Check 1: Peak strength
	if stats.Max < thresholds.StrongAnchorThreshold {
		return InsufficientContext
	}

	// Check 2: Skip Gap/Mass for single chunk if requireMin is 1
	if actualCount == 1 && requireMin == 1 {
		return SufficientContext
	}

	// Check 3: Discrimination gap
	if stats.Gap < thresholds.MinDiscriminationGap {
		return InsufficientContext
	}

	// Check 4: Relevance mass
	if stats.Mass < thresholds.MinRelevanceMass {
		return InsufficientContext
	}

	return SufficientContext
}

// assembleChunks concatenates chunks with citations
func (a *SafeAssembler) assembleChunks(chunks []vectorstore.RetrievedChunk, tokenBudget int, policy AssemblyPolicy) (string, []Citation) {
	var builder strings.Builder
	citations := make([]Citation, 0)

	currentTokens := 0
	for i, chunk := range chunks {
		// Use pre-calculated TokenCount from chunk metadata
		// We add a small buffer for markers [cite_N]
		markerTokens := a.tokenizer.CountTokens(fmt.Sprintf("[cite_%d] \n\n", i+1))
		chunkTokens := chunk.Chunk.TokenCount + markerTokens

		// Check token budget
		if currentTokens+chunkTokens > tokenBudget {
			break
		}

		// Add chunk with citation marker
		citationID := fmt.Sprintf("cite_%d", i+1)
		builder.WriteString(fmt.Sprintf("[%s] %s\n\n", citationID, chunk.Chunk.Content))

		citations = append(citations, Citation{
			CitationID:   citationID,
			ChunkID:      chunk.Chunk.ID,
			DocumentID:   chunk.Chunk.Source.DocumentID,
			ExcerptRange: [2]int{chunk.Chunk.Source.StartOffset, chunk.Chunk.Source.EndOffset},
		})

		currentTokens += chunkTokens
	}

	return builder.String(), citations
}
