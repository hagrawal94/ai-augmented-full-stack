Input Contract
RetrievalPlannerInput
RetrievalPlannerInput {
  user_question: string
  mode: Mode
  reasoning_constraints: ReasoningConstraints
}

Field Semantics

user_question

Raw user query

Untrusted

No preprocessing assumptions

Must not be modified here

mode

Passed through from Mode Controller

Influences search strategy, not wording

Example effects:

beginner → broader recall, fewer assumptions

architect → tighter scope, higher precision

reasoning_constraints

Derived from Prompt Contract

Examples:

ask_clarifying_if_weak_context

no_external_knowledge

refuse_without_sources

Retrieval Planner must honor these constraints explicitly

Output Contract
RetrievalPlannerOutput
RetrievalPlannerOutput {
  search_queries: string[]
  top_k: number
  min_similarity: number
}

Field Semantics

search_queries

One or more explicit semantic queries

Closed-world: must be fully derived from user_question

No enrichment using external knowledge

Deterministic: same input → same queries

top_k

Upper bound on chunks to retrieve

Must be intentionally chosen

Cannot exceed a system-defined hard limit

min_similarity

Absolute cutoff (not relative ranking)

Below this → chunk is discarded

Prevents “best of bad matches” retrieval

Invariants (Strict)

No hallucinated intent

Planner must not introduce concepts not present in the question

No document awareness

Planner does not know what documents exist

No scoring logic

Planner does not rank chunks

Only defines thresholds

Determinism

Same input → byte-identical output

Explicit Non-Responsibilities

The Retrieval Planner must not:

Inspect documents

See embeddings

Modify token budgets

Ask the user questions

Decide whether an answer is possible

2️⃣ Context Assembler Contract
Purpose (Non-Negotiable)

The Context Assembler is the only layer allowed to turn retrieved chunks into model-visible context.

It exists to:

Enforce grounding

Enforce token limits

Preserve provenance

Make unsupported answers impossible

This is a safety-critical layer.

Input Contract
ContextAssemblerInput
ContextAssemblerInput {
  retrieved_chunks: RetrievedChunk[]
  token_budget: TokenBudget
  assembly_policy: AssemblyPolicy
}

RetrievedChunk
RetrievedChunk {
  chunk_id: string
  content: string
  source: SourceMetadata
  similarity_score: number
}

SourceMetadata
SourceMetadata {
  document_id: string
  document_type: enum { markdown, code, design_doc }
  path: string
  title?: string
}

TokenBudget
TokenBudget {
  max_context_tokens: number
  reserved_output_tokens: number
}

AssemblyPolicy
AssemblyPolicy {
  ordering: enum { similarity_desc, document_order }
  allow_partial_chunks: boolean
  require_min_chunks: number
}

Output Contract
ContextAssemblerOutput
ContextAssemblerOutput {
  assembled_context: string
  citations: Citation[]
  assembly_status: AssemblyStatus
}

Citation
Citation {
  citation_id: string
  chunk_id: string
  document_id: string
  excerpt_range: [start, end]
}

AssemblyStatus
AssemblyStatus = enum {
  sufficient_context,
  insufficient_context,
  truncated_context
}

Assembly Rules (Strict)

Only retrieved chunks allowed

No paraphrasing

No synthesis

No gap-filling

Token budget is absolute

Context must fit within max_context_tokens

Truncation must be intentional and deterministic

Source boundaries preserved

No merging chunks from different documents

No reordering within a chunk

Citations are mandatory

Every context segment must map to a citation

Even if citations are hidden from the user

Weak retrieval handling

If retrieved_chunks.length < require_min_chunks
→ assembly_status = insufficient_context

Truncation Rules

If context exceeds budget:

Remove lowest-priority chunks first

Never truncate mid-sentence unless allow_partial_chunks = true

Record truncation explicitly in assembly_status

Invariants (Strict)

No chunk appears without a citation

No citation without a chunk

Context text is a pure subset of chunk content

Ordering is deterministic

Explicit Non-Responsibilities

The Context Assembler must not:

Answer the question

Re-rank similarity scores

Query the vector store

Modify prompts

Decide refusal wording
The Retrieval Planner chooses top_k and min_similarity by selecting from a fixed, pre-calibrated policy table tied to the embedding setup and reasoning mode — not by inspecting documents or similarity distributions.
The retrieval policy table lives in deployment configuration and is cryptographically bound to a specific embedding profile; the system must refuse to start if that binding is violated, preventing silent loss of determinism across deployments.
The Context Assembler declares insufficient_context when the retrieved chunks lack a strong anchor or discriminative score shape—detected via peak similarity, score gaps, or relevance mass—even if count and minimum similarity thresholds are technically met.
The Context Assembler derives confidence signals by applying fixed aggregate functions (min, max, difference, sum) over similarity scores already produced by the Vector Store.

It does not modify, reinterpret, or re-rank retrieved chunks.

These aggregates are compared against static thresholds to decide whether the retrieved context is structurally sufficient to ground an answer.
All similarity thresholds, including min_similarity and Context Assembler aggregate confidence thresholds, are defined within a single Embedding Profile associated with a specific embedding model and distance metric.

This profile is the sole authority on similarity semantics. Retrieval and assembly components consume these values read-only, ensuring that grounding decisions remain consistent and cannot drift independently across layers or deployments.
The Embedding Profile has become a god object for epistemic truth.

-- what future complexity will concentrate because of this?
depends on how this turns out, right now I'm doing it only for learning, so how the complete project turns out will decide this. Though I was thinking if it turns out real nice, I'll first use it personally for my day to day use, and then maybe for my team, and then maybe decide how to proceed with it? or design something else with the knowledge I gain from this project
RefusalGateInput {   user_question: string    mode: Mode    context_status: {     chunk_count: number     total_tokens: number     similarity_stats: {       max: number       min: number       mass: number       gap: number     }   }    retrieval_diagnostics: {     top_k: number     min_similarity: number     matched_chunks: number   }    constraints: {     allow_clarifying_questions: boolean     allow_refusal: boolean   } }  RefusalGateDecision =   | { type: "allow" }   | {       type: "ask_clarifying"       reason: ClarificationReason     }   | {       type: "refuse"       reason: RefusalReason     }  Key  Invariant: If the Refusal Gate returns anything other than allow, the LLM must not be invoked.