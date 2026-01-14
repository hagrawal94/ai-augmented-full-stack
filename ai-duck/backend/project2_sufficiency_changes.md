# Project 2 Incremental Changes: Sufficiency-Aware Retrieval & Assembly

This document captures **all required changes** to extend Project 1 into Project 2 with
**STRUCTURAL vs SEMANTIC sufficiency**, while preserving determinism, safety, and existing architecture.

---

## 1. High-Level Goal

Enable the system to:
- Correctly answer **structural questions** (enumeration, lookup, location)
- Preserve strict behavior for **semantic questions** (explanation, reasoning)
- Avoid global threshold relaxation
- Avoid modifying RefusalGate or StrategyPlanner behavior

This is achieved by introducing **sufficiency_mode** as a first-class concept.

---

## 2. New Concept: `sufficiency_mode`

### Definition

```yaml
sufficiency_mode: STRUCTURAL | SEMANTIC
```

### Meaning

- **STRUCTURAL**
  - Question expects *enumeration or lookup*
  - Partial context is acceptable
  - One authoritative chunk may be sufficient

- **SEMANTIC**
  - Question expects *explanation or synthesis*
  - Requires relevance mass and discrimination
  - Partial context is unsafe

---

## 3. RetrievalPlanner Changes

### Extended Output Contract

```yaml
RetrievalPlannerOutput:
  search_queries: list<string>
  top_k: number
  min_similarity: number
  retrieval_intent: enum(strict | balanced | exploratory)
  sufficiency_mode: enum(STRUCTURAL | SEMANTIC)
```

- `retrieval_intent` remains unchanged
- `sufficiency_mode` is **orthogonal** and passed downstream
- No thresholds are changed here

---

## 4. Sufficiency Classification Logic

Classification occurs **before retrieval**, inside RetrievalPlanner (or a dedicated classifier).

### Rule Group 1 — Explicit Structural Signals (Hard Override)

If **any** rule matches here:
- `sufficiency_mode = STRUCTURAL`
- Semantic rules are **never evaluated**

#### Structural Keywords (exact or stemmed)

```
method, methods, function, functions,
class, classes, interface,
endpoint, api,
field, property,
config, schema, table,
file, module, service,
handler, controller
```

#### Structural Phrases

```
"what methods are present"
"list the functions"
"where is ... defined"
"show me the ..."
"which files contain"
"how many ... exist"
```

---

### Rule Group 2 — Enumerative Question Forms

If the question implies enumeration:

- Starts with: `what`, `which`, `list`
- Ends with plural nouns (methods, files, classes)
- Contains quantifiers: `all`, `every`, `each`

➡ `sufficiency_mode = STRUCTURAL`

Example:
> What methods are present in auth service?

---

### Rule Group 3 — Semantic Intent Signals

Evaluated **only if no structural rule matched**.

Keywords:

```
why, how, explain, describe,
tradeoffs, behavior, impact,
reason, considerations
```

➡ `sufficiency_mode = SEMANTIC`

---

### Rule Group 4 — Mode-Based Default

If no rule matched:

| Mode        | Default sufficiency_mode |
|-------------|--------------------------|
| beginner    | SEMANTIC                 |
| peer        | SEMANTIC                 |
| architect  | SEMANTIC                 |

Default is **always SEMANTIC**, as it is safer and stricter.

---

## 5. ContextAssembler Changes (Intent-Aware Sufficiency)

### Input Extension

```yaml
ContextAssemblerInput:
  matched_chunks: list<Chunk>
  require_min_chunks: number
  sufficiency_mode: STRUCTURAL | SEMANTIC
```

### Behavior

#### STRUCTURAL Sufficiency

Context is **sufficient** if:
- `require_min_chunks` is met
- At least one chunk has:
  - similarity ≥ `min_similarity`
- Chunk contains authoritative symbols (code, definitions, declarations)

Ignores:
- relevance mass
- discrimination gap

#### SEMANTIC Sufficiency (unchanged)

Context is sufficient only if:
- `require_min_chunks` met
- relevance mass ≥ threshold
- discrimination gap ≥ threshold
- No weakly-related clusters

---

## 6. Explicit Non-Changes (Important)

### ❌ RefusalGate
- No changes
- Still reacts only to ContextAssembler status

### ❌ StrategyPlanner
- No changes
- Still selects RUBBER_DUCK vs DIRECT based on refusal output

### ❌ Global Thresholds
- No relaxation
- No per-question hacks

---

## 7. Semantic Classification Storage (Vector DB)

### Purpose

Store **classification examples**, not policies.

Used to:
- Improve robustness
- Support future sufficiency modes
- Enable semantic matching beyond keywords

### Stored Example (conceptual)

```
Text: "What methods are present in AuthService?"
Metadata:
  sufficiency_mode: STRUCTURAL
  answer_shape: enumeration
```

### Important Invariant

- Vector DB **suggests**
- Contracts **decide**

No vector lookup may directly cause ALLOW / REFUSE.

---

## 8. Architectural Invariants Preserved

- Single source of grounding truth
- Deterministic refusal behavior
- No LLM hallucination fallback
- Observability at every layer

---

## 9. Summary

This change:
- Fixes incorrect refusals for structural questions
- Matches real-world AI system behavior
- Preserves strict safety guarantees
- Scales cleanly to future sufficiency modes

No hacks. No magic. Just explicit contracts.
