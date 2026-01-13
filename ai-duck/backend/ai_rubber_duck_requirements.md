# AI Rubber Duck — Technical Requirements Document

## 1. Objective

Build an **AI Rubber Duck** service that assists users in reasoning about software problems by:
- Asking clarifying questions
- Avoiding premature solutions
- Adapting reasoning depth based on explicit modes
- Streaming responses token-by-token

This system is **architecture-first**, not model-first.

The LLM is a **pluggable dependency**.  
Initial implementation uses a **local model**, but the design **must allow future hosted models without refactors**.

---

## 2. Non-Goals

The system must **not**:
- Persist conversation history (Project 1 scope)
- Perform multi-turn memory
- Optimize for answer correctness over reasoning discipline
- Hide failures or auto-retry silently
- Depend on any specific LLM vendor

---

## 3. High-Level Architecture (Locked)

User Input
↓
Mode Controller
↓
Prompt Contract
↓
Conversation State (ephemeral, single-request)
↓
Token Budget Enforcer ← wraps prompt + state
↓
Inference Config
↓
LLM Adapter (streaming, pluggable)
↓
Streaming Orchestrator
↓
Transport Adapter (Go REST streaming)

yaml
Copy code

This order is **non-negotiable**.

---

## 4. Runtime Environment

- Language: **Go**
- Service Type: **REST API**
- Output: **True streaming** (SSE or chunked HTTP)
- Current state:
  - Endpoint exists
  - Streaming output is mocked

---

## 5. Core Design Principles

### 5.1 Separation of Responsibilities

Each layer must:
- Have a single responsibility
- Be independently testable
- Avoid knowledge of downstream layers

No layer may:
- Reach across boundaries
- Modify concerns it does not own

---

### 5.2 Determinism

All non-LLM layers must be **fully deterministic**:
- Same input → same output
- No randomness
- No heuristics

---

### 5.3 Streaming Is Real

“Streaming” means:
- Tokens flow incrementally
- No buffering full responses
- Cancellation is supported
- Partial output is observable

If any layer returns a full string, the design has failed.

---

## 6. Component Requirements

---

### 6.1 Mode Controller

**Purpose**
- Select *how the AI should reason*, not what it should say

**Inputs**
- Raw user input (opaque)
- Optional explicit mode request
- System defaults

**Outputs**
- Selected mode: `beginner | peer | architect`
- Reasoning constraints (closed-world enums)

**Hard Rules**
- No prompt text generation
- No inference
- No temperature control
- No access to token budgets

---

### 6.2 Prompt Contract

**Purpose**
- Single source of truth for AI behavior

**Responsibilities**
- Define system identity
- Encode rubber-duck behavior
- Enforce:
  - Ask clarifying questions
  - Avoid premature answers
  - One-question-at-a-time discipline
- Translate reasoning constraints into prompt structure

**Rules**
- Prompt lives in code as a first-class object
- No runtime string hacks
- No coupling to transport or model
- No state mutation

---

### 6.3 Conversation State (Ephemeral)

**Purpose**
- Provide contextual framing for a *single inference*

**Scope**
- One request only
- No persistence
- No memory across requests

**Clarification**
This is **not chat history**.

It answers:
> “What context is relevant right now for this inference?”

---

### 6.4 Token Budget Enforcer (Locked Contract)

**Purpose**
- Prevent prompt overflow
- Make truncation intentional
- Fail predictably

**Inputs**
- Fully constructed prompt components
- Model token limit
- Reserved output tokens
- Enforcement policy:
  - `strict_fail`
  - `truncate_user_input`
  - `truncate_context`

**Outputs**
- Adjusted prompt components
- Budget status:
  - `within_budget`
  - `truncated`
  - `rejected`
- Diagnostics (mandatory)

**Hard Rules**
- Budget = prompt tokens + reserved output tokens
- Never truncate:
  - Identity
  - GlobalBehavioralRules
  - ModeReasoningRules
- No heuristics
- No retries
- Deterministic truncation

---

### 6.5 Inference Config

**Purpose**
- Control model sampling behavior

**Requirements**
- Configurable temperature
- Default temperature must be **non-zero**
- Static per request

**Non-Responsibilities**
- No token logic
- No prompt access
- No dynamic adjustment based on uncertainty

---

### 6.6 LLM Adapter (Pluggable)

**Purpose**
- Abstract the underlying model

**Requirements**
- Accept prompt + inference config
- Emit **true streaming tokens**
- Support cancellation
- No buffering
- No retries

**Design Constraint**
The service must be able to swap:
- Local model
- Hosted API model
without touching upstream layers.

---

### 6.7 Streaming Orchestrator

**Purpose**
- Translate raw token streams into client-safe output

**Responsibilities**
- Chunk tokens for transport
- Handle partial failures
- Detect completion vs abort

**Hard Rules**
- Must not modify content
- Must not interpret meaning
- Must not retry silently

---

### 6.8 Transport Adapter (Go REST)

**Purpose**
- Deliver streamed output to clients

**Requirements**
- Support streaming (SSE or chunked HTTP)
- Handle disconnects
- Propagate cancellation upstream

**Non-Responsibilities**
- No AI logic
- No prompt awareness

---

## 7. Model Strategy (Phase 1)

- Use a **local model**
- Treat it as an implementation detail
- Model token limits must be configurable
- No vendor-specific assumptions

---

## 8. Observability & Debuggability

Required:
- Token budget diagnostics exposed internally
- Clear failure states:
  - budget rejected
  - stream aborted
  - model failure

Optional (but encouraged):
- Structured logs per layer
- Traceable request IDs

---

## 9. Acceptance Criteria

The implementation is correct if:

- Prompt behavior can change without touching transport
- Token policy can change without touching prompt logic
- Model can be swapped without touching orchestration
- Streaming remains incremental end-to-end
- Failures are explicit and observable

---

## 10. Engineering Philosophy (Read This)

This system is designed to:
- **Fail loudly**
- **Reason carefully**
- **Stream honestly**
- **Scale architecturally, not tactically**

Shortcuts are bugs.

---

## End of Document
If you want, next we can:

Translate this into an implementation task graph

Define Go package boundaries

Or design the LLM Adapter interface in Go

Just tell me the next move.







You said:
please include all our locked contracts in it. For the layers.


ChatGPT said:
Below is the revised, complete technical requirements document, updated to explicitly embed all locked contracts (Mode Controller, Prompt Contract, Conversation State, Token Budget Enforcer, Inference Config, LLM Adapter, Streaming Orchestrator, Transport Adapter).

This version is suitable to hand directly to Google Antigravity (Gemini 3) for planning and decomposition, with zero ambiguity about boundaries.

md
Copy code
# AI Rubber Duck — Technical Requirements & Locked Contracts

## 1. Objective

Build an **AI Rubber Duck** service that helps users reason about software problems by:
- Asking clarifying questions
- Avoiding premature answers
- Adapting reasoning depth via explicit modes
- Streaming responses token-by-token

This system is **architecture-first** and **contract-driven**.

The LLM is a **pluggable dependency**.  
Phase 1 uses a **local model**, but the design must allow future hosted models without refactoring upstream layers.

---

## 2. Non-Goals

The system must NOT:
- Persist conversation history
- Maintain memory across requests
- Auto-retry failures
- Hide truncation or overflow
- Depend on a specific LLM vendor

Project 1 scope is **single-request, ephemeral inference only**.

---

## 3. Locked Architecture Order (Non-Negotiable)

User Input
↓
Mode Controller
↓
Prompt Contract
↓
Conversation State (ephemeral)
↓
Token Budget Enforcer ← wraps prompt + state
↓
Inference Config
↓
LLM Adapter (streaming, pluggable)
↓
Streaming Orchestrator
↓
Transport Adapter (Go REST streaming)

yaml
Copy code

No component may reorder, skip, or merge layers.

---

## 4. Runtime Environment

- Language: Go
- Service: REST API
- Output: True streaming (SSE or chunked HTTP)
- Current state:
  - Endpoint exists
  - Streaming output currently mocked

---

## 5. System-Wide Design Principles

### 5.1 Separation of Responsibility

Each layer:
- Owns exactly one concern
- Is independently testable
- Does not inspect or modify downstream concerns

Cross-layer knowledge is forbidden.

---

### 5.2 Determinism

All non-LLM layers must be deterministic:
- Same input → same output
- No randomness
- No heuristics

---

### 5.3 Streaming Is Real

Streaming means:
- Incremental token emission
- No buffering full responses
- Cancellation propagates upstream
- Partial output is observable

Returning a full string is a design failure.

---

## 6. Locked Layer Contracts

---

## 6.1 Mode Controller — Locked Contract

### Purpose
Select **how the AI should reason**, not what it should say.

### Input Contract
```text
ModeControllerInput
 ├── user_input: string (opaque)
 ├── requested_mode: enum | null
 │    allowed: [beginner, peer, architect]
 └── system_defaults: object
Output Contract
text
Copy code
ModeControllerOutput
 ├── mode: enum [beginner, peer, architect]
 └── reasoning_constraints
ReasoningConstraints (Closed World)
text
Copy code
 ├── abstraction_level: [linear, moderate, high]
 ├── assumption_tolerance: [low, medium, high]
 ├── reasoning_style: [exploratory, balanced, probing]
 └── focus_areas: list of enums
      allowed:
        - control_flow
        - data_flow
        - invariants
        - responsibilities
        - edge_cases
        - assumptions
Invariants
Deterministic

Emits only allowed values

No prompt text

No inference

No token awareness

6.2 Prompt Contract — Locked Contract
Purpose
Single source of truth for AI behavior and identity.

Responsibilities
Define system identity (“AI Rubber Duck”)

Encode rubber-duck behavior:

Ask clarifying questions

Avoid premature answers

One-question-at-a-time discipline

Translate reasoning constraints into prompt structure

Rules
Prompt lives in code as a first-class object

No runtime string concatenation hacks

No coupling to transport or model

No state mutation

6.3 Conversation State — Locked Contract
Purpose
Provide contextual framing for a single inference.

Scope
Ephemeral

One request only

No persistence

No post-response updates

Clarification
This is not chat history.

It answers:

“What context is relevant right now for this inference?”

6.4 Token Budget Enforcer — Locked Contract
Purpose (Non-Negotiable)
Prevent prompt overflow

Make truncation intentional

Fail predictably

Protect downstream layers

Placement (Locked)
Operates after prompt + conversation state, before inference config.

Input Contract
text
Copy code
TokenBudgetInput
 ├── prompt_components: object
 ├── model_token_limit: integer
 ├── reserved_output_tokens: integer
 └── enforcement_policy: enum
      allowed:
        - strict_fail
        - truncate_user_input
        - truncate_context
Output Contract
text
Copy code
TokenBudgetOutput
 ├── adjusted_prompt_components: object
 ├── budget_status: enum
 │    allowed:
 │      - within_budget
 │      - truncated
 │      - rejected
 └── diagnostics: object
Behavioral Rules (Strict)
Budget Calculation

nginx
Copy code
prompt_tokens + reserved_output_tokens ≤ model_token_limit
Enforcement Policies

strict_fail: reject, do not modify prompt

truncate_user_input: only user content may be truncated

truncate_context: context may be truncated

🚫 Never truncate:

Identity

GlobalBehavioralRules

ModeReasoningRules

Determinism

Same input → same truncation

No randomness

Observability
Diagnostics must include:

Token counts (pre/post)

What was truncated

Tokens removed

Remaining budget

6.5 Inference Config — Locked Contract
Purpose
Control sampling behavior.

Requirements
Configurable temperature

Default temperature must be non-zero

Static per request

Non-Responsibilities
No prompt access

No token logic

No dynamic adjustment

6.6 LLM Adapter — Locked Contract
Purpose
Abstract the underlying model.

Requirements
Accept prompt + inference config

Emit true streaming tokens

Support cancellation

No buffering

No retries

Design Constraint
Must support swapping:

Local model

Hosted model
without upstream changes.

6.7 Streaming Orchestrator — Locked Contract
Purpose
Translate raw token streams into client-safe output.

Responsibilities
Chunk tokens

Handle partial failures

Distinguish completion vs abort

Hard Rules
Must not modify content

Must not interpret meaning

Must not retry silently

6.8 Transport Adapter — Locked Contract
Purpose
Deliver streamed output to clients.

Requirements
Streaming over HTTP (SSE or chunked)

Handle disconnects

Propagate cancellation upstream

Non-Responsibilities
No AI logic

No prompt awareness

7. Model Strategy (Phase 1)
Use a local model

Treat model as an implementation detail

Model token limits must be configurable

No vendor-specific assumptions

8. Observability & Debuggability
Required:

Token budget diagnostics

Explicit failure states:

budget rejected

stream aborted

model failure

Optional:

Structured logs per layer

Request/trace IDs

9. Acceptance Criteria
The system is correct if:

Prompt behavior can change without touching transport

Token policy can change without touching prompt code

Model can be swapped without touching orchestration

Streaming is incremental end-to-end

Failures are explicit and visible

10. Engineering Philosophy (Read Carefully)
This system is designed to:

Fail loudly

Stream honestly

Reason carefully

Scale architecturally

Shortcuts are bugs.