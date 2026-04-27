# Architecture

## Goal

Build a code-aware incident response agent that can:

- ingest production incidents
- correlate them with code and change history
- propose remediations
- auto-execute simple low-risk remediations
- escalate risky or ambiguous decisions to a developer

## System Overview

```mermaid
flowchart LR
    A["Prometheus / Alertmanager"] --> I["Ingest"]
    B["Logs / Traces / Errors"] --> C["Context Builder"]
    D["Git / PRs / Deploy Events"] --> C
    E["Runbooks / Ownership"] --> C
    I --> C
    C --> R["Reasoning Engine"]
    R --> P["Policy Engine"]
    P --> X["Executor"]
    P --> H["Developer Approval"]
    X --> U["Audit Store"]
    H --> U
    R --> U
    C --> U
```

## Main Components

### 1. Ingest

Responsibilities:

- receive Alertmanager webhooks
- normalize alert payloads
- group or deduplicate related alerts
- create an incident envelope

Example incident envelope fields:

- service
- environment
- severity
- alert labels and annotations
- observed start time
- impacted SLO or symptom category

### 2. Context Builder

Responsibilities:

- pull recent deploy events for the affected service
- gather recent commits and pull requests
- summarize recent log spikes and stack traces
- query trace backends for dominant slow or failing spans
- attach service owner, runbook, and dependency metadata

This layer should produce a bounded, explainable context package rather than dumping raw data into the model.

Suggested outputs:

- `service_profile`
- `recent_changes`
- `telemetry_summary`
- `known_failure_matches`
- `candidate_files`
- `operator_runbook_refs`

### 3. Reasoning Engine

Responsibilities:

- rank likely causes
- recommend remediations
- estimate confidence
- produce a structured explanation

The LLM should not directly execute actions. It should emit structured proposals with evidence references.

Suggested schema:

- `incident_summary`
- `cause_hypotheses[]`
- `supporting_evidence[]`
- `recommended_actions[]`
- `confidence`
- `unknowns[]`
- `needs_human_review`

### 4. Policy Engine

Responsibilities:

- decide whether a proposed action is allowed
- evaluate blast radius and risk
- require developer approval when confidence is too low or action is too risky

The policy engine is the safety boundary of the system.

Inputs:

- action type
- service criticality
- environment
- confidence score
- historical action success rate
- current incident severity

Example action classes:

- `low-risk`
  - restart pod
  - disable feature flag
  - scale worker pool within limit
- `medium-risk`
  - rollback canary
  - revert config
  - create automated PR
- `high-risk`
  - full production rollback
  - direct database mutation
  - code patch with live deployment

Recommended default handling:

- `low-risk`
  - auto-execute if action type is allowlisted and evidence is sufficient
- `medium-risk`
  - always ask a developer
- `high-risk`
  - always ask a developer

### 5. Executor

Responsibilities:

- execute approved actions through adapters
- support dry-run mode
- collect execution results
- emit rollback information where applicable

The executor should only receive actions after policy approval. It should not make risk decisions itself.

Initial adapters:

- Kubernetes
- Argo Rollouts or deployment controller
- feature flag provider
- GitHub
- Slack

### 6. Audit Store

Responsibilities:

- store incident evidence
- persist model outputs and policy decisions
- record action attempts and outcomes
- support postmortem review

Every automated step should be reproducible from audit records.

## Safety Model

Automation must be constrained by explicit rules.

Requirements:

- allowlist actions only
- confidence threshold by action type
- mandatory developer approval for medium-risk and high-risk actions
- reversible actions preferred
- full evidence and decision logging
- dry-run support for rollout and testing

The system should treat "insufficient evidence" as a valid outcome.

## Data Flow

1. Receive alert
2. Build normalized incident object
3. Gather bounded telemetry and code context
4. Ask reasoning engine for structured hypotheses and actions
5. Run proposals through policy checks
6. Auto-execute simple approved actions or request developer approval
7. Record results and notify operators

## Deployment Model

Recommended early deployment style:

- self-hosted control service
- stateless API and worker processes
- Postgres for audit and incident state
- queue or event bus for async workflows
- connector-based adapters for telemetry and execution systems

## Early Technical Choices

Pragmatic starting point:

- `Go`
  - ingest
  - policy engine
  - executor
  - long-running service runtime
- `Python`
  - reasoning orchestration
  - experimentation
  - prompt and evaluation pipeline

This split can be collapsed later if needed, but it helps move quickly without compromising the systems layer.
