# Product Notes

## Problem Statement

Modern observability stacks tell operators that something is wrong. They usually do not tell them:

- which recent code change is most likely responsible
- whether the issue is safe to mitigate automatically
- what the best next action is right now

Operators still spend time switching between dashboards, logs, traces, Git history, deployment events, and team runbooks.

## Product Thesis

An incident response agent becomes much more useful when it is:

- telemetry-aware
- code-aware
- policy-aware
- action-capable

The value is not only better alert summaries. The value is reduced time-to-understand and time-to-mitigate.

## Primary User

Initial target users:

- startup or scale-up teams running Kubernetes
- backend-heavy product teams
- SRE or platform teams with Prometheus-based alerting
- teams that already use GitHub and Slack

These teams tend to have enough observability data but not enough operator time.

## Key User Stories

### 1. Fast triage

When a latency or error-rate alert fires, the operator wants a probable cause summary tied to recent deploys and code changes.

### 2. Safe automation

When a failure matches a known low-risk mitigation path, the system should take the action automatically and show what it did.

### 3. Human-in-the-loop remediation

When confidence is limited or the action is risky, the system should ask a human to choose among concrete, policy-compliant options.

### 4. Post-incident learning

The team wants an audit trail showing what evidence was used, what was proposed, what executed, and what worked.

## Product Boundaries

This project should not try to become:

- a full observability platform
- a general autonomous DevOps agent
- a replacement for incident commanders

It should stay focused on incident triage and constrained remediation.

## Trust Strategy

Trust will determine adoption more than raw model quality.

To earn trust:

- expose evidence for every recommendation
- make actions policy-driven, not free-form
- support self-hosting
- keep automated write actions narrow and auditable
- default to escalation when uncertain

## Suggested MVP UX

1. Alert fires
2. Slack incident thread appears
3. Bot posts:
   - short incident summary
   - likely causes
   - supporting evidence
   - recommended actions
4. Operator chooses:
   - approve action
   - request deeper analysis
   - ignore
5. Bot posts result and rollback guidance

## Policy Model

Example simplified policy dimensions:

- environment: dev, staging, production
- action class: low, medium, high
- confidence band: low, medium, high
- service tier: internal, customer-facing, critical

Example outcomes:

- low-risk + high-confidence + non-critical service = auto-execute
- medium-risk + high-confidence = require approval
- any high-risk action in production = require approval
- low-confidence = never auto-execute

## Open Source Positioning

The open-source core should include:

- alert ingestion
- context gathering
- reasoning interface
- policy checks
- core executor framework
- audit trail

Possible future commercial layer:

- hosted control plane
- multi-team governance
- analytics and incident memory
- enterprise connectors
- RBAC and compliance workflows

## Naming Direction

Qualities the project name should imply:

- protection
- caution
- operator trust
- code and production awareness

`Aegis` is a reasonable placeholder, but renaming later is cheap at this stage.
