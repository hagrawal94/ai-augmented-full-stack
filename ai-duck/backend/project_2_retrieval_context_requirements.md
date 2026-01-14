# Project 2 Retrieval & Context Requirements

## 1. Retrieval Planner Enhancements

### Retrieval Intent
- `retrieval_intent` defines the type of information retrieval:
  - `strict`: top-k limited, high similarity threshold
  - `balanced`: moderate top-k and similarity
  - `exploratory`: high top-k, low similarity threshold

#### Query Templates per Intent (optional)
- Can provide intent-specific query hints for better vector matching
- Example:
```yaml
retrieval_intent_templates:
  strict: "Return only the most precise and relevant chunks for {query}."
  balanced: "Return moderately relevant chunks for {query}, include context."
  exploratory: "Return broad, potentially related chunks for {query}."
```
- Note: optional, can be simplified if intent-based weighting in RetrievalPlanner is sufficient.

### RetrievalPlannerOutput
- Extend to include:
  - `retrieval_intent`
  - `retrieved_chunks` with similarity scores
  - `filtered_chunks` after min_similarity threshold

## 2. Context Assembler Changes

- Reacts to `retrieval_intent`:
  - `strict`: only include chunks above `min_similarity`
  - `balanced`: include up to `top_k`, may include slightly lower similarity
  - `exploratory`: include broader context even with lower similarity

- Enforces token budgets
- Ensures `require_min_chunks` and `min_relevance_mass` are met
- Maintains separation: does not modify chunk content, only assembles context for LLM input

### Context Assembler Config
```yaml
context_assembler:
  strong_anchor_threshold: 0.40
  min_discrimination_gap: 0.05
  min_relevance_mass: 0.30
  require_min_chunks: 1
```

## 3. Vector Store Config
```yaml
vector_store:
  type: "chroma"
  host: "http://localhost:8000"
  collection: "ai_duck_docs_v2"
```

## 4. Embedding Profile
```yaml
embedding_profile:
  name: "nomic-embed-text"
  dimension: 768
  metric: "cosine"
  normalization: "l2"
```

### Retrieval Policies
```yaml
retrieval_policies:
  strict:
    top_k: 3
    min_similarity: 0.55
  balanced:
    top_k: 6
    min_similarity: 0.42
  exploratory:
    top_k: 10
    min_similarity: 0.35
```

## 5. Tokenizer Requirements

### Document Loader
- Tokenizer must be used for **chunking and metadata only**
- Each chunk annotated with `token_count` and tokenizer info
- No truncation for inference or reasoning
- Must enforce `max_chunk_tokens` and fail ingestion if violated

### Inference / Context Assembler
- Tokenizer is used to:
  - Enforce LLM token budget
  - Assemble concatenated chunks for input
- Must use **same tokenizer config** as Document Loader to maintain invariants

### Tokenizer Config
```yaml
tokenizer:
  name: llama3
  version: 0.13.5
```

## 6. Summary of Responsibilities

| Layer | Tokenizer Use | Notes |
|-------|---------------|-------|
| Document Loader | Chunk sizing + metadata | No inference trimming |
| Embedder | Model-specific tokenization | For embeddings only |
| Retrieval Planner | None | Works on vector similarity |
| Context Assembler | Token budget enforcement | Assembles chunks for LLM |
| LLM | Tokenizer for streaming inference | Standard model tokenizer |

## 7. Observability / Logging Enhancements
- Track: `retrieval_intent`, chunk scores, similarity stats, token counts
- Example log:
```
[VectorStore] Found 3 chunks for intent=balanced
[ContextAssembler] Assembled 2 chunks, TotalTokens=412, Status=sufficient_context
```

---

*This document consolidates Project 2 retrieval, context assembly, embedding, and tokenizer requirements for proper alignment and reproducibility.*

