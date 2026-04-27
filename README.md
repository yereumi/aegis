# Aegis

An open-source, code-aware incident investigation agent that correlates production alerts with code changes, proposes fixes, and notifies developers with evidence.

## Why

Prometheus, Grafana, and similar tools are good at collecting signals, visualizing systems, and notifying humans.

They do not understand application code, recent diffs, ownership, or whether an issue is safe to remediate automatically.

Aegis is aimed at the gap between observability and code investigation:

- Detect an incident from alerts, logs, traces, or deployment events
- Gather code-level context from recent commits, pull requests, service ownership, and runbooks
- Ask an LLM to explain likely causes and propose code-level fixes with evidence
- Point developers to the most relevant files, functions, queries, and diffs
- Notify developers through Slack or GitHub with concrete remediation options

## Core Idea

Aegis is not just another dashboard or alert router.

It is a reasoning layer on top of existing observability systems and source control.

The system should answer:

- What changed?
- Which code paths are likely involved?
- Is this a known failure pattern?
- Which code path likely caused the regression?
- What are the safest code or configuration fixes?
- Which developer should be notified right now?

## Principles

- Code-aware: relate incidents to code, deploys, and ownership rather than only metrics
- Safe by default: investigation and recommendation first, automation only behind policy
- Evidence first: every diagnosis and action includes supporting context
- Human escalation when needed: the system must be able to say "not confident"
- Pluggable: works with existing observability and deployment stacks

## Example Flow

1. Alertmanager sends a high-latency alert for `checkout-api`.
2. Aegis gathers recent deploys, logs, traces, SQL timing data, and recent Git diffs.
3. The reasoning engine identifies a likely N+1 query introduced in a recent handler change.
4. Aegis maps the slow path to candidate files and functions.
5. A Slack or GitHub notification is sent with:
   - likely root causes
   - confidence score
   - supporting evidence
   - candidate files and suspicious query path
   - suggested fixes such as eager loading, query batching, or index review
6. A developer reviews the recommendation and decides whether to apply a fix or rollback.

## Scope

Initial focus:

- Alert ingestion from Prometheus Alertmanager
- Context gathering from logs, traces, deploy metadata, and Git
- LLM-powered incident triage with structured outputs
- code-path mapping and fix suggestion generation
- GitHub and Slack notifications for developers
- Audit trail for every recommendation and execution

Explicitly out of scope for the first version:

- Autonomous code changes deployed directly to production
- General-purpose agentic infrastructure management
- Replacing Prometheus, Grafana, or OpenTelemetry

## MVP

The first usable open-source release should support:

- `Alert intake`
  - Alertmanager webhook ingestion
  - Basic service metadata and incident grouping
- `Context builder`
  - recent commits and deploys
  - linked pull requests
  - error logs and trace summaries
  - slow query and dependency timing summaries
  - service owner and runbook lookup
- `Reasoning`
  - likely cause ranking
  - confidence score
  - evidence summary
  - candidate files and functions
  - recommended code-level remediation options
- `Developer notification`
  - Slack incident message
  - GitHub issue creation with evidence bundle
- `Automatic recovery`
  - restart unhealthy workload
  - disable feature flag
  - other allowlisted low-risk actions
- `Human approval`
  - rollback deployment
  - code or config changes
  - any ambiguous or higher-risk action
- `Audit`
  - timeline of evidence, decisions, actions, and outcomes

## Architecture

High-level modules:

- `ingest`: receives alerts and system events
- `context`: builds incident context from telemetry and source control
- `reasoning`: turns context into cause hypotheses and code-fix proposals
- `notify`: sends developer-facing summaries to Slack and GitHub
- `policy`: decides whether automation is allowed
- `executor`: runs approved actions through adapters
- `audit`: stores evidence, decisions, and outcomes

See [docs/architecture.md](/Users/yezi.ce/Documents/Codex/2026-04-27-llm-ai/docs/architecture.md) for more detail.

## Why Open Source

This project handles sensitive production context:

- logs
- traces
- deploy events
- code diffs
- operational permissions

Open source improves trust, self-hosting, internal review, and ecosystem integrations. The likely long-term model is an open-source core with optional hosted or enterprise layers around policy management, analytics, and multi-org control planes.

## Distribution

The intended installation path for individual developers is:

- `brew install aegisops/tap/aegis`

The likely packaging model is:

- a Homebrew formula for the CLI and local control binary
- a container image for self-hosted API and worker deployment

See [docs/distribution.md](/Users/yezi.ce/Documents/Codex/2026-04-27-llm-ai/docs/distribution.md).

## Repository Layout

```text
.
├── README.md
├── CONTRIBUTING.md
├── LICENSE
├── go.mod
├── cmd
│   ├── aegis
│   ├── aegis-api
│   └── aegis-worker
├── internal
│   ├── app
│   ├── audit
│   ├── context
│   ├── executor
│   ├── httpapi
│   ├── incident
│   ├── ingest
│   ├── policy
│   └── workflow
├── services
│   └── reasoning
├── configs
│   └── example
├── deployments
│   └── docker-compose.yml
├── docs
│   ├── architecture.md
│   ├── distribution.md
│   ├── integrations.md
│   ├── product.md
│   └── use-cases.md
└── .gitignore
```

## Near-Term Roadmap

- Define the incident data model and structured reasoning output schema
- Implement Alertmanager ingestion
- Add GitHub and deploy-event adapters
- Add DB and trace bottleneck investigation flow
- Add Slack and GitHub developer notifications
- Design the policy engine and risk model
- Add a Homebrew-installable CLI
- Publish a minimal demo environment with Prometheus, Alertmanager, and a sample service

## Automation Policy

Aegis should split incident handling into two lanes:

- `Auto-recovery`
  - only for simple, reversible, allowlisted actions
  - examples: restart workload, disable feature flag, pause a canary
- `Developer approval`
  - for anything risky, ambiguous, or code-changing
  - examples: rollback, configuration revert, remediation PR, database-related changes

The rule is simple:

- if the system understands the issue well and the action is low-blast-radius, it may act
- otherwise it should present evidence and ask a developer

## Open Questions

- How should confidence be calibrated across different incident types?
- What is the smallest safe automatic action set for a first release?
- How should code retrieval be limited for large monorepos?
- Which deployment systems should be first-class targets?

## Contributing

Project contributions, design feedback, integrations, and operator experience reports are all useful early on.

See [CONTRIBUTING.md](/Users/yezi.ce/Documents/Codex/2026-04-27-llm-ai/CONTRIBUTING.md).

## Integrations

The first implementation is designed to integrate with existing systems rather than replace them.

- `Prometheus Alertmanager`
  - sends webhook payloads to the Aegis API
- `OpenTelemetry / tracing backend`
  - provides span summaries and error context for incidents
- `GitHub`
  - supplies recent commits, pull requests, ownership hints, and remediation issue or PR creation
- `Kubernetes / Argo Rollouts`
  - executes safe operational actions such as restart or rollback
- `Slack`
  - handles incident notifications and human approval loops

See [docs/integrations.md](/Users/yezi.ce/Documents/Codex/2026-04-27-llm-ai/docs/integrations.md) for the concrete integration model.
