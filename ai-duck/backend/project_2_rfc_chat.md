Excellent. This *is* the right next project.

I’ll treat this exactly like a backend RFC: precise, constrained, boring-in-a-good-way.
No implementation, no hype, no accidental intelligence.

---

# 📄 RFC: Project 2 — Second Brain Lite

**Section:** Retrieval & Context Assembly Contracts
**Status:** Draft (Design-Locked Once Approved)

---

## 1️⃣ Retrieval Planner Contract

### Purpose (Non-Negotiable)

The **Retrieval Planner** decides *how* to search — not *what the answer is*.

It exists to:

* Translate a user question into **explicit retrieval intent**
* Control recall vs precision deterministically
* Avoid “search everything” behavior
* Prevent the LLM from compensating with general knowledge

It is a **planning layer**, not an intelligence layer.

---

### Input Contract

#### `RetrievalPlannerInput`

```ts
RetrievalPlannerInput {
  user_question: string
  mode: Mode
  reasoning_constraints: ReasoningConstraints
}
```

#### Field Semantics

* **user_question**

  * Raw user query
  * Untrusted
  * No preprocessing assumptions
  * Must not be modified here

* **mode**

  * Passed through from Mode Controller
  * Influences *search strategy*, not wording
  * Example effects:

    * beginner → broader recall, fewer assumptions
    * architect → tighter scope, higher precision

* **reasoning_constraints**

  * Derived from Prompt Contract
  * Examples:

    * ask_clarifying_if_weak_context
    * no_external_knowledge
    * refuse_without_sources
  * Retrieval Planner must honor these constraints explicitly

---

### Output Contract

#### `RetrievalPlannerOutput`

```ts
RetrievalPlannerOutput {
  search_queries: string[]
  top_k: number
  min_similarity: number
}
```

#### Field Semantics

* **search_queries**

  * One or more *explicit semantic queries*
  * Closed-world: must be fully derived from `user_question`
  * No enrichment using external knowledge
  * Deterministic: same input → same queries

* **top_k**

  * Upper bound on chunks to retrieve
  * Must be intentionally chosen
  * Cannot exceed a system-defined hard limit

* **min_similarity**

  * Absolute cutoff (not relative ranking)
  * Below this → chunk is discarded
  * Prevents “best of bad matches” retrieval

---

### Invariants (Strict)

1. **No hallucinated intent**

   * Planner must not introduce concepts not present in the question

2. **No document awareness**

   * Planner does *not* know what documents exist

3. **No scoring logic**

   * Planner does not rank chunks
   * Only defines thresholds

4. **Determinism**

   * Same input → byte-identical output

---

### Explicit Non-Responsibilities

The Retrieval Planner must **not**:

* Inspect documents
* See embeddings
* Modify token budgets
* Ask the user questions
* Decide whether an answer is possible

---

## 2️⃣ Context Assembler Contract

### Purpose (Non-Negotiable)

The **Context Assembler** is the *only* layer allowed to turn retrieved chunks into model-visible context.

It exists to:

* Enforce grounding
* Enforce token limits
* Preserve provenance
* Make unsupported answers impossible

This is a **safety-critical layer**.

---

### Input Contract

#### `ContextAssemblerInput`

```ts
ContextAssemblerInput {
  retrieved_chunks: RetrievedChunk[]
  token_budget: TokenBudget
  assembly_policy: AssemblyPolicy
}
```

---

#### `RetrievedChunk`

```ts
RetrievedChunk {
  chunk_id: string
  content: string
  source: SourceMetadata
  similarity_score: number
}
```

#### `SourceMetadata`

```ts
SourceMetadata {
  document_id: string
  document_type: enum { markdown, code, design_doc }
  path: string
  title?: string
}
```

---

#### `TokenBudget`

```ts
TokenBudget {
  max_context_tokens: number
  reserved_output_tokens: number
}
```

---

#### `AssemblyPolicy`

```ts
AssemblyPolicy {
  ordering: enum { similarity_desc, document_order }
  allow_partial_chunks: boolean
  require_min_chunks: number
}
```

---

### Output Contract

#### `ContextAssemblerOutput`

```ts
ContextAssemblerOutput {
  assembled_context: string
  citations: Citation[]
  assembly_status: AssemblyStatus
}
```

---

#### `Citation`

```ts
Citation {
  citation_id: string
  chunk_id: string
  document_id: string
  excerpt_range: [start, end]
}
```

---

#### `AssemblyStatus`

```ts
AssemblyStatus = enum {
  sufficient_context,
  insufficient_context,
  truncated_context
}
```

---

### Assembly Rules (Strict)

1. **Only retrieved chunks allowed**

   * No paraphrasing
   * No synthesis
   * No gap-filling

2. **Token budget is absolute**

   * Context must fit within `max_context_tokens`
   * Truncation must be intentional and deterministic

3. **Source boundaries preserved**

   * No merging chunks from different documents
   * No reordering within a chunk

4. **Citations are mandatory**

   * Every context segment must map to a citation
   * Even if citations are hidden from the user

5. **Weak retrieval handling**

   * If `retrieved_chunks.length < require_min_chunks`
     → `assembly_status = insufficient_context`

---

### Truncation Rules

If context exceeds budget:

1. Remove lowest-priority chunks first
2. Never truncate mid-sentence *unless* `allow_partial_chunks = true`
3. Record truncation explicitly in `assembly_status`

---

### Invariants (Strict)

* No chunk appears without a citation
* No citation without a chunk
* Context text is a pure subset of chunk content
* Ordering is deterministic

---

### Explicit Non-Responsibilities

The Context Assembler must **not**:

* Answer the question
* Re-rank similarity scores
* Query the vector store
* Modify prompts
* Decide refusal wording

---

## 🧠 System-Level Safety Guarantees (Derived)

With these two contracts in place:

* The LLM **cannot answer** without retrieved evidence
* Missing knowledge becomes visible, not hidden
* Hallucinations become structurally impossible
* Refusal is a first-class outcome, not an error

This is no longer a chatbot.
This is a **bounded reasoning system**.

---

## Next Step (When You’re Ready)

When you say *go*, the next logical step is:

* Designing the **Refusal & Clarification Protocol**
* How weak context propagates to the Prompt Contract
* How the LLM is *forced* to say “I don’t know”

No code yet.
Still architecture.

🧠 Let me know when you want to lock this RFC or move to the next one.


How does the Retrieval Planner choose top_k and min_similarity deterministically without any document awareness, given that similarity score distributions are embedding-model–dependent?

This is a **very good question**, and it goes straight to the core tension in grounded systems.

Short answer first, then the deep reasoning:

> **The Retrieval Planner does not try to “optimize” top_k or min_similarity.
> It selects them from a *predefined, model-calibrated policy space*, not from document knowledge.**

Now let’s unpack this carefully.

---

## First: Why your concern is valid

You’re absolutely right that:

* Similarity scores are **embedding-model–dependent**
* Score distributions vary by:

  * embedding model
  * chunk size
  * normalization method
  * distance metric (cosine, dot, L2)
* Without document awareness, the planner **cannot inspect score distributions**

So if the planner tried to *infer* thresholds dynamically, it would:

* Leak responsibility
* Become nondeterministic
* Quietly reintroduce hallucination risk

That would violate your architecture.

So it must **not** do that.

---

## The Key Design Principle

> **Retrieval Planner does not discover thresholds.
> It *selects* thresholds from a fixed, pre-agreed policy table.**

Think of it as choosing a *retrieval profile*, not tuning a search.

---

## Where top_k and min_similarity actually come from

### 1️⃣ Offline calibration (one-time, human-driven)

Before runtime, you do this **once per embedding setup**:

* Pick embedding model (e.g. `text-embedding-3-large`)
* Pick chunking strategy
* Run representative queries
* Observe similarity score ranges

From this, you define **policy constants**, for example:

```text
HIGH_CONFIDENCE_SIMILARITY = 0.82
MEDIUM_CONFIDENCE_SIMILARITY = 0.70
LOW_CONFIDENCE_SIMILARITY = 0.60

SMALL_K = 3
MEDIUM_K = 6
LARGE_K = 10
```

These are **not learned at runtime**.
They are **configuration**, like timeouts.

This is analogous to:

* HTTP timeouts
* DB connection pool sizes
* Retry limits

Not “AI behavior”.

---

### 2️⃣ Retrieval Planner selects, it does not compute

At runtime, the Retrieval Planner:

* Does **not** look at documents
* Does **not** look at vectors
* Does **not** look at score distributions

It only answers:

> “Given this question *shape* and reasoning constraints, which retrieval profile applies?”

Example logic (conceptual):

* Narrow factual question → high precision
* Exploratory / beginner mode → broader recall
* Architect mode → tighter scope, fewer chunks
* Safety-critical constraints → higher min_similarity

---

### 3️⃣ Determinism is preserved

Given the same input:

* Same mode
* Same constraints
* Same planner rules
* Same embedding configuration

→ **Same top_k and min_similarity**

No feedback loop.
No adaptation.
No guessing.

---

## Why this is architecturally sound

### The planner answers *policy*, not *statistics*

It answers:

> “How strict should we be?”

Not:

> “What did the data look like this time?”

This separation is crucial.

---

## What happens if the thresholds are “wrong”?

This is the important part.

If thresholds are too strict:

* Retrieval returns few or zero chunks
* Context Assembler emits `insufficient_context`
* System asks clarifying questions or refuses

If thresholds are too loose:

* More chunks retrieved
* Context Assembler still enforces:

  * token budget
  * citation tracking
  * source boundaries

**In neither case does the LLM hallucinate.**

The failure mode is *visible and safe*, not silent.

---

## Why not adaptive thresholds?

Because adaptive thresholds require:

* Score inspection
* Distribution estimation
* Feedback loops

That would:

* Break determinism
* Couple planner to embedding internals
* Turn “planning” into “inference”

That belongs in **future projects**, if ever.

---

## Mental Model (use this)

Think of the Retrieval Planner as choosing between **search modes**, not tuning knobs:

* “Strict lookup”
* “Broad recall”
* “Exploratory but bounded”

Each mode has **predefined constants**.

Just like a database query planner chooses:

* index scan vs full scan
* based on heuristics, not data inspection at runtime

---

## Final, crisp answer

> **The Retrieval Planner chooses `top_k` and `min_similarity` by selecting from a fixed, pre-calibrated policy table tied to the embedding setup and reasoning mode — not by inspecting documents or similarity distributions.**

That’s how you stay:

* Deterministic
* Grounded
* Hallucination-resistant
* Architecturally clean

If you want, next we can:

* Design the **retrieval policy table**
* Or design the **refusal/clarification protocol**
* Or stress-test this design with edge cases

Just say the word.

Where is that policy table allowed to live, and what guarantees that changing the embedding model cannot silently invalidate determinism across deployments?

Excellent follow-up. This question is *exactly* where most “RAG systems” quietly break their own guarantees.

I’ll answer in three layers:

1. **Where the policy table is allowed to live**
2. **What *must not* be allowed**
3. **The hard guarantees that prevent silent invalidation across deployments**

Then I’ll give you a concise mental contract you can actually enforce.

---

## 1️⃣ Where the Retrieval Policy Table is allowed to live

> **The policy table lives at the *embedding boundary*, not inside retrieval logic.**

### Concretely: it belongs to **Configuration**, not Code Paths

Acceptable locations:

* `retrieval_policy.yaml` / `retrieval_policy.json`
* Environment-versioned config
* Strongly typed config object injected at startup

Example (conceptual):

```yaml
embedding_profile:
  name: "ollama:llama3-8b-embed"
  vector_dim: 4096
  metric: cosine
  normalization: l2

retrieval_policies:
  strict:
    top_k: 3
    min_similarity: 0.82

  balanced:
    top_k: 6
    min_similarity: 0.70

  exploratory:
    top_k: 10
    min_similarity: 0.60
```

The **Retrieval Planner never hardcodes numbers**.
It selects a *policy key*, not values.

---

### Why this location matters

* Policies are **deployment-time decisions**
* They change **behavioral guarantees**
* They must be **visible, reviewable, diffable**

If this table lives:

* inside the planner → hidden coupling
* inside vector store → runtime leakage
* inside LLM prompts → unrecoverable nondeterminism

---

## 2️⃣ What must NOT be allowed (non-negotiable)

❌ The embedding model must **never be swappable silently**

That means:

* No “just change the model name”
* No “it still runs, so it’s fine”
* No auto-fallback embeddings
* No default thresholds

If *any* of these happen, determinism is already broken.

---

## 3️⃣ The determinism guarantee (this is the core)

> **Determinism is guaranteed by *binding* the retrieval policy to an explicit embedding profile fingerprint, and refusing to start if they don’t match.**

This is not optional.

---

### The embedding profile fingerprint

At startup, you define a **strict embedding identity**, e.g.:

```json
{
  "name": "ollama:llama3-8b-embed",
  "dimension": 4096,
  "metric": "cosine",
  "normalization": "l2",
  "provider_version": "0.13.5"
}
```

You hash this into:

```text
embedding_profile_id = sha256(...)
```

---

### The policy table is bound to that ID

The retrieval policy file **declares compatibility**:

```yaml
embedding_profile_id: "b9c8a1d4..."

retrieval_policies:
  strict: ...
```

---

### Startup invariant (hard stop)

At service boot:

```
IF current_embedding_profile_id != policy.embedding_profile_id
THEN refuse to start
```

Not a warning.
Not a log.
A hard failure.

This guarantees:

* No silent score-scale shifts
* No cross-deployment drift
* No “it mostly works” degradation

---

## 4️⃣ Why this is enough (and nothing more is needed)

You don’t need:

* Runtime score calibration
* Statistical checks
* Dynamic thresholding
* Adaptive heuristics

Because:

* The **planner is policy-selecting**, not data-observing
* The **vector store is execution-only**
* The **context assembler enforces grounding**
* The **LLM never sees unvetted text**

Every layer has a single responsibility.

---

## 5️⃣ Failure modes are explicit and safe

If someone changes the embedding model:

* Service fails at boot
* CI catches it
* Review catches it
* No user ever sees degraded behavior

If someone loosens policies intentionally:

* Config diff shows it
* Reviewable change
* Reproducible behavior

Nothing is silent.
Nothing is emergent.

---

## 6️⃣ The mental contract (memorize this)

> **Embedding model changes are breaking changes unless the retrieval policy is explicitly re-calibrated and re-bound.**

This is the same rule as:

* Changing a database schema
* Changing a cryptographic primitive
* Changing a serialization format

If you treat embeddings like “just another model”, you lose determinism.
If you treat them like **infrastructure**, you keep it.

---

## One-sentence summary

> **The retrieval policy table lives in deployment configuration and is cryptographically bound to a specific embedding profile; the system must refuse to start if that binding is violated, preventing silent loss of determinism across deployments.**

If you want, next we can:

* Design the **embedding profile contract**
* Formalize **startup invariants**
* Or design a **policy review checklist** that enforces this culturally, not just technically

This is excellent systems thinking.


What exact signal does the Context Assembler use to decide insufficient_context versus sufficient_context when require_min_chunks is met but all chunks are barely above min_similarity

This is a *very sharp* question — you’ve hit the exact seam where many systems lie to themselves.

Short answer up front:

> **The Context Assembler must not use similarity alone.
> It decides sufficiency using a *second, deterministic signal derived from score shape*, not raw thresholds.**

Now let’s unpack this precisely and cleanly.

---

## First: restate the problem precisely

You already enforce:

* `top_k`
* `min_similarity`
* `require_min_chunks`

So you may end up with:

* ✔️ `N >= require_min_chunks`
* ✔️ each chunk `similarity >= min_similarity`

Yet intuitively:

* All chunks are *barely* relevant
* None strongly ground the question
* Answering would be risky / hallucination-prone

So the question becomes:

> **How does the Context Assembler *deterministically* decide “this is weak context” without peeking at documents semantically or using the LLM?**

---

## The key principle (non-negotiable)

> **The Context Assembler is allowed to reason only over retrieval metadata, not content meaning.**

That means:

* ❌ No LLM calls
* ❌ No semantic interpretation
* ❌ No “this feels weak”
* ❌ No heuristics tied to specific documents

Only:

* Similarity scores
* Rank ordering
* Counts
* Gaps
* Aggregates

---

## The exact signal: *score distribution shape*

The Context Assembler evaluates **how strong the retrieval set is as a whole**, not whether it passes individual gates.

### The core signal is:

> **Score separation and concentration**

This is embedding-model–agnostic *as long as the model is fixed* (which you already guarantee).

---

## Canonical signals you are allowed to use

You should define **one or more of these** as part of the Context Assembler contract.

### 1️⃣ Peak strength (top score)

```text
max_similarity
```

If the best chunk is weak, the whole context is weak — regardless of count.

Example rule:

```
IF max_similarity < strong_anchor_threshold
→ insufficient_context
```

This protects against:

* Broad but shallow matches
* Topic drift
* Keyword overlap without substance

---

### 2️⃣ Score gap (discriminativeness)

```text
gap = score[0] - score[last]
```

or more commonly:

```text
gap = score[0] - score[1]
```

Interpretation:

* Large gap → one chunk clearly anchors the answer
* Flat scores → fuzzy retrieval

Example rule:

```
IF gap < min_discrimination_gap
→ insufficient_context
```

This is extremely powerful and widely underused.

---

### 3️⃣ Score variance / spread

```text
variance(scores)
or
stddev(scores)
```

Low variance + low absolute scores = danger zone.

Example rule:

```
IF variance < min_variance AND max_similarity < high_confidence_threshold
→ insufficient_context
```

---

### 4️⃣ Weighted relevance mass (optional but strong)

Compute:

```text
relevance_mass = Σ (score_i - min_similarity)
```

This measures **how much signal exists above the floor**, not just whether chunks clear it.

Example rule:

```
IF relevance_mass < min_mass
→ insufficient_context
```

This avoids “barely passing” sets.

---

## What the Context Assembler must NOT do

❌ It must NOT:

* Inspect chunk text for meaning
* Decide based on document type
* Infer intent
* Call the LLM
* Adjust thresholds dynamically

Those belong elsewhere (or nowhere).

---

## Deterministic decision flow (clean mental model)

> The Context Assembler performs a **post-retrieval confidence check**, not retrieval itself.

Example decision ladder:

```
1. If no chunks → insufficient_context
2. If chunks < require_min_chunks → insufficient_context
3. If max_similarity < strong_anchor_threshold → insufficient_context
4. If score_gap < min_discrimination_gap → insufficient_context
5. Else → sufficient_context
```

Every step is:

* Numeric
* Auditable
* Deterministic
* Embedding-bound

---

## Where these thresholds live (important)

Just like retrieval policies:

> **These thresholds live in Context Assembler configuration and are bound to the same embedding profile.**

They are not:

* Hardcoded
* Learned
* Tuned at runtime

---

## Why this works even when scores are “barely above min”

Because:

* `min_similarity` is a *floor*
* **Sufficiency requires structure, not just survival**

You are asking:

> “Is there evidence of grounding, not just eligibility?”

That’s the correct question.

---

## One-sentence answer (the essence)

> **The Context Assembler declares insufficient_context when the retrieved chunks lack a strong anchor or discriminative score shape—detected via peak similarity, score gaps, or relevance mass—even if count and minimum similarity thresholds are technically met.**

This is how you stay honest.

If you want next, we can:

* Formalize this into the **ContextAssemblerOutput contract**
* Define **exact numeric invariants**
* Or design the **clarifying-question trigger** vs **hard refusal** boundary

You’re building this the *right* way.

cool, Next: Refusal Gate

Excellent. This is the **right next component**.

The Refusal Gate is where “no hallucinations” stops being a slogan and becomes an invariant.

I’ll treat this like an RFC section, consistent with how you’ve been thinking.

---

# Refusal Gate

## Purpose

The **Refusal Gate** is a deterministic decision boundary that executes **before** the LLM is invoked.

Its sole responsibility is to decide **whether an answer is allowed to be generated at all**, based strictly on retrieval and context sufficiency signals.

It does **not** reason.
It does **not** ask the model.
It does **not** soften failures.

It only decides:

> **Answer / Ask / Refuse**

---

## Position in the Pipeline

```
Retrieval Planner
   ↓
Vector Store
   ↓
Context Assembler
   ↓
Refusal Gate        ← YOU ARE HERE
   ↓
Inference Config
   ↓
LLM
```

The Refusal Gate sees **assembled context + diagnostics**, never raw user input alone.

---

## Inputs (Contract-Level)

```ts
RefusalGateInput {
  user_question: string

  mode: Mode

  context_status: {
    chunk_count: number
    total_tokens: number
    similarity_stats: {
      max: number
      min: number
      mass: number
      gap: number
    }
  }

  retrieval_diagnostics: {
    top_k: number
    min_similarity: number
    matched_chunks: number
  }

  constraints: {
    allow_clarifying_questions: boolean
    allow_refusal: boolean
  }
}
```

No embeddings.
No vectors.
No hidden scores.

Only **facts** produced earlier.

---

## Outputs (Explicit and Non-Negotiable)

```ts
RefusalGateDecision =
  | { type: "allow" }
  | {
      type: "ask_clarifying"
      reason: ClarificationReason
    }
  | {
      type: "refuse"
      reason: RefusalReason
    }
```

There is no “maybe”.

---

## Decision Rules (Deterministic)

### 1️⃣ Hard Refusal

Triggered when:

* `matched_chunks == 0`
* OR `context_status.chunk_count == 0`
* OR `similarity_stats.max < min_similarity`

**Decision**

```ts
{ type: "refuse", reason: "no_supported_context" }
```

This is non-negotiable.

---

### 2️⃣ Clarifying Question

Triggered when:

* `matched_chunks < require_min_chunks`
* OR `similarity_stats.mass < min_mass_threshold`
* OR `similarity_stats.gap < min_gap_threshold`

AND `allow_clarifying_questions == true`

**Decision**

```ts
{ type: "ask_clarifying", reason: "insufficient_specificity" }
```

This means:

> “We might have something, but not enough to be safe.”

---

### 3️⃣ Allow Answer

Triggered only when:

* All required chunk counts are met
* All similarity thresholds are satisfied
* Context fits token budget
* No ambiguity flags raised

**Decision**

```ts
{ type: "allow" }
```

This is the *only* path that reaches the LLM.

---

## What the Refusal Gate Explicitly Does NOT Do

🚫 It does NOT:

* Inspect document content
* Re-rank chunks
* Interpret similarity semantically
* Ask the LLM for help
* “Try anyway”

If the gate is unsure, it blocks.

---

## Why This Is a Separate Component

Because:

* Retrieval answers **what exists**
* Context assembly answers **what fits**
* Refusal Gate answers **whether answering is safe**

Mixing these breaks determinism.

---

## User-Facing Behavior Mapping

| Gate Decision  | User Experience                                      |
| -------------- | ---------------------------------------------------- |
| allow          | Normal answer                                        |
| ask_clarifying | “I don’t have enough context yet. Can you clarify…?” |
| refuse         | “I can’t answer this using your documents.”          |

No hedging.
No filler.
No hallucination.

---

## Key Invariant (Write This in Bold in Your Docs)

> **If the Refusal Gate returns anything other than `allow`, the LLM must not be invoked.**

This is the kill-switch.

---

## Why This Works with Ollama / Local LLMs

Local models hallucinate **more**, not less.

This gate ensures:

* The model never sees a question it shouldn’t answer
* The model never fills gaps with world knowledge
* The system remains trustworthy even with weaker models

---

## Next Logical Steps (when you’re ready)

1. Define **RefusalReason enum**
2. Define **ClarificationReason enum**
3. Decide whether refusal messages are templated or static
4. Add refusal events to your tracing/logging

---

If you want, next we can:

* Stress-test this gate with adversarial examples
* Align refusal language with UX expectations
* Or formalize it as a state machine

This is solid progress.
