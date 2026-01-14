# Project 2: Second Brain Lite — Incremental Changes to Project 1

## Overview

Project 2 builds on **Project 1 (AI Rubber Duck)** to create a deterministic reasoning system over **user-owned documents and code**. It adds retrieval-based context handling while keeping the core architecture, contracts, and safety invariants intact.

This document describes **incremental changes** to Project 1, focusing on retrieval, context assembly, and refusal behaviors.

---

## High-Level Architecture (Incremental)

```
User Input
   ↓
Mode Controller
   ↓
Prompt Contract
   ↓
Conversation State
   ↓
Token Budget Enforcer
   ↓
Retrieval Planner        ← NEW
   ↓
Vector Store             ← NEW
   ↓
Context Assembler        ← NEW
   ↓
Inference Config
   ↓
LLM (streaming)
   ↓
Streaming Orchestrator
   ↓
Transport Adapter
```

### Notes
- Core layers from Project 1 remain unchanged.
- Only add components necessary for document-grounded reasoning.
- Determinism, token safety, and streaming rules remain strict.

---

## Incremental Components

### 1. Document Store (Static)
- Holds Markdown files, notes, code snippets, design docs
- No live crawling or web access
- Immutable for Project 2

### 2. Chunker
- Splits documents into **stable, meaningful chunks**
- Calculates SHA256 **Content Hash** for idempotency
- Normalizes content before chunking
- Each chunk has a stable ID and source metadata

### 3. Embedder & Tokenizer
- **Tiktoken Integration**: Uses `cl100k_base` for precise token counting and budget enforcement.
- **Normalization Contract**: Explicitly standardizes all text (lowercased, trimmed) before embedding or classification.
- Abstract interface; can be mocked or real.

### 4. Vector Store (Multi-Collection)
- Supports:
  - `Add(collection, chunks, embeddings)`
  - `Query(collection, vector, topK, filter)` → metadata-filtered retrieval
  - `List(collection)` → returns all chunks (used for idempotency checks)
- Collections: `documents` (grounding) and `sufficiency_classifiers` (diagnostic signals).

### 5. Retrieval Planner (Sufficiency-Aware)

**Input:**
```ts
RetrievalPlannerInput {
  user_question: string
  mode: Mode
  reasoning_constraints: ReasoningConstraints
}
```

**Output:**
```ts
RetrievalPlannerOutput {
  search_queries: string[]
  top_k: number
  min_similarity: number
  intent: string
  sufficiency_mode: "STRUCTURAL" | "SEMANTIC"
}
```

**Classification Logic:**
- **Mode Selection**: Deterministically classifies query as `STRUCTURAL` (enumeration/lookup) or `SEMANTIC` (reasoning/synthesis).
- **Pattern Matching**: Checks `sufficiency_classifiers` for keywords/phrases (e.g., "method", "list all").
- **Enumerative Rules**: Local regex/string logic for structural question detection.

### 6. Context Assembler (Mode-Aware)

**Input:**
```ts
ContextAssemblerInput {
  retrieved_chunks: Chunk[]
  token_budget: number
  sufficiency_mode: "STRUCTURAL" | "SEMANTIC"
  intent: string
}
```

**Output:**
```ts
ContextAssemblerOutput {
  assembled_context: string
  citations: string[]
  context_status: {
    chunk_count: number
    total_tokens: number
    similarity_stats: { max: number, min: number, mass: number, gap: number }
  }
  sufficient_context: boolean
}
```

**Rules:**
- **STRUCTURAL Mode**: Relaxed sufficiency. Bypasses "Relevance Mass" and "Discrimination Gap" checks. Only requires a "Strong Anchor" (max similarity >= threshold).
- **SEMANTIC Mode**: Strict sufficiency. Requires high relevance mass and clear discrimination gap to prevent hallucinations.
- Respects token budget and emits citations.

### 7. Refusal Gate
- Decides deterministically whether the LLM should answer.
- Inputs: `context_status` + `sufficiency_mode` + `retrieval_diagnostics`.
- Outputs: `allow` | `ask_clarifying` | `refuse`.
- Structural queries proceed even with limited context if anchor pieces are found.
- Prevents hallucinations

### 8. Hashing & Idempotency
- **Content Hashing**: Uses SHA256 of normalized text to identify unique chunks.
- **Idempotent Indexing**: System checks existing hashes in the Vector Store before generating embeddings for file changes or re-seeding classifiers.
- **Unified Normalization**: Synchronizes text processing across indexing, seeding, and query pipelines.

### 9. Safety and Determinism (Inherited)
- All Project 1 rules still apply
- Deterministic retrieval and context handling
- Refusal Gate ensures no LLM invocation without sufficient grounding
- Streaming behavior remains token-level, cancelable

---

## Deliverables for Planning

This file contains:
1. Incremental architecture changes
2. New component contracts (Retrieval Planner, Context Assembler, Refusal Gate)
3. Explicit rules for deterministic behavior
4. Links to Project 1 layers as foundation

This can be used as a **single authoritative spec** for Project 2 implementation planning.

---

**End of Document**

