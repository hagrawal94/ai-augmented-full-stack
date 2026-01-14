# Project 1: AI Rubber Duck — Implementation Planning

## Overview

Project 1 implements a deterministic, safe, and streamable AI Rubber Duck for reasoning over code and software design discussions. The goal is to guide the user step-by-step without providing premature answers, ensuring clarity and adherence to explicit contracts.

The system is designed as a **backend service** with a streaming API that can be integrated into multiple clients.

This document is meant to provide full context to an LLM (Claude 4.5) for **implementation planning**.

---

## High-Level Architecture

```
User Input
   ↓
Mode Controller
   ↓
Prompt Contract
   ↓
Conversation State (ephemeral)
   ↓
Token Budget Enforcer   ← wraps prompt + state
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
- All components are decoupled.
- The model layer is abstracted so any local or hosted model can be used.
- Streaming is real, token-by-token.
- The system is deterministic: same input → same output (unless streaming introduces chunking artifacts).

---

## Component Contracts

### 1. User Input
- Raw, untrusted text from the user.
- No assumptions are made about intent.
- Only discipline is to remain dumb and pass input along.

### 2. Mode Controller

**Purpose**: Determines behavioral reasoning style.

**Input:**
```ts
ModeControllerInput {
  user_prompt: string
}
```

**Output:**
```ts
ModeControllerOutput {
  reasoning_style: enum // allowed: [exploratory, balanced, probing]
  focus_areas: enum[]   // allowed: [control_flow, data_flow, invariants, responsibilities, edge_cases, assumptions]
}
```
- **Rule:** Outputs only values, never text or interpretations.
- Closed-world enums ensure determinism.

### 3. Prompt Contract

**Purpose:** Holds non-negotiable behavioral rules.

**Components:**
- System instructions: rubber duck behavior, ask clarifying questions, avoid premature answers
- Mode-specific constraints
- InteractionConstraints: one question at a time, stop if silent
- Optional: hint for token truncation

**Behavior:**
- Single source of truth
- Deterministic structure
- No runtime string concatenation hacks

### 4. Conversation State (Ephemeral)

**Purpose:** Holds request-scoped metadata only.

**Example:**
```go
type ConversationState struct {
    RequestID string
}
```
- **Project 1 rule:** strictly single-inference, no history persistence
- Provides context to Token Budget Enforcer and Prompt Contract

### 5. Token Budget Enforcer

**Purpose:** Prevent prompt overflow, enforce truncation policies.

**Input:**
```ts
TokenBudgetInput {
  prompt_components: object // system + mode + user + constraints
  model_token_limit: int
  reserved_output_tokens: int
  enforcement_policy: enum [strict_fail, truncate_user_input, truncate_context]
}
```

**Output:**
```ts
TokenBudgetOutput {
  adjusted_prompt_components: object
  budget_status: enum [within_budget, truncated, rejected]
  diagnostics: object
}
```
**Rules:**
- Compute total tokens (prompt + reserved output)
- Apply enforcement policy deterministically
- Do not touch temperature, reasoning, or streaming

### 6. Inference Config

**Purpose:** Holds model parameters.

**Example:**
```go
type InferenceConfig struct {
    Temperature float64 // default 0.7
    TopP        float64 // default 0.9
}
```
- Determines stochasticity, not safety
- Independent of prompt content or token budget

### 7. LLM (Streaming)

**Purpose:** Token-by-token response generation.
- True streaming, cancelable
- Does not re-rank or re-interpret chunks
- Receives fully vetted prompt only

### 8. Streaming Orchestrator

**Purpose:** Converts token stream → UI-friendly chunks
- Handles partial failures
- Tracks completion or abortion
- Does not modify content, interpret meaning, or silently retry

### 9. Transport Adapter

**Purpose:** Abstracts communication protocol
- Supports REST, SSE, WebSockets, gRPC
- Does not contain AI logic

---

## Implementation Notes

- All contracts are frozen for Project 1
- ConversationState is ephemeral
- Mode Controller is deterministic
- TokenBudgetEnforcer wraps prompt + state
- Inference Config is independent
- LLM is abstracted for local or hosted model
- Streaming Orchestrator handles partial responses only
- Transport Adapter is fully decoupled

---

## Safety & Determinism

- **Determinism:** All decisions must be reproducible
- **No hallucinations:** Model cannot answer outside prompt
- **Token safety:** Enforced by TokenBudgetEnforcer
- **Mode adherence:** Controlled by ModeControllerOutput

---

## Deliverable for LLM Planning

This file provides:
1. Full layer architecture
2. All frozen contracts (Prompt Contract, Mode Controller, Token Budget Enforcer, Conversation State, Inference Config)
3. Deterministic rules and responsibilities
4. Notes on streaming, safety, and model decoupling

Use this as the **single authoritative source** for planning implementation.

---

**End of Document**

