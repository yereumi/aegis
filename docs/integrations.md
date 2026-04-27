# Integrations

## Integration Philosophy

Aegis should sit between observability signals and operational actions.

It does not replace Prometheus, Grafana, GitHub, Slack, Kubernetes, or tracing systems. It connects them, adds code-aware reasoning, and applies policy before execution.

## 1. Prometheus and Alertmanager

Purpose:

- incident entry point
- alert grouping and metadata

How it connects:

- Alertmanager sends webhook events to `POST /api/v1/alerts/alertmanager`
- Aegis converts the webhook payload into an internal incident envelope
- labels such as `service`, `severity`, and `environment` become routing inputs

Recommended first setup:

- keep alert rules in Prometheus
- keep dashboards in Grafana
- add Aegis as an Alertmanager receiver for selected services

## 2. Logs and Traces

Purpose:

- explain what is failing
- narrow the affected operation or dependency

How it connects:

- Aegis should query a log backend for recent errors around the incident window
- Aegis should query a tracing backend for dominant failed or slow spans
- the context builder must summarize, not dump, raw telemetry

Good first target:

- OpenTelemetry-compatible traces
- any log system that can return recent structured errors by service name

## 3. GitHub

Purpose:

- connect incidents to code changes
- inspect recent commits and PRs
- create issues or remediation PRs

How it connects:

- map service name to repository
- fetch recent commits for the deployment window
- fetch recently merged PRs and changed files
- optionally use `CODEOWNERS` or repo metadata for ownership

Useful early capabilities:

- recent diff summary
- candidate file ranking
- auto-create issue with incident evidence
- later: auto-create rollback or fix PR

## 4. Kubernetes and Deployment Systems

Purpose:

- execute safe remediation actions

How it connects:

- map incident service to workload name and namespace
- run actions through an executor adapter
- support dry-run before write actions

Good first actions:

- restart deployment or pod
- pause or abort rollout
- scale worker deployment within bounds

Better with an explicit deployment system:

- Argo Rollouts for canary rollback
- Helm metadata for release correlation

## 5. Slack

Purpose:

- incident communication
- approval workflow

How it connects:

- post an incident summary into a channel or thread
- include likely causes, confidence, and recommended actions
- capture operator approval or rejection for gated actions

Slack is the easiest first control surface because operators already live there.

## 6. LLM Provider

Purpose:

- structured reasoning over bounded incident context

How it connects:

- Go control plane prepares a compact context package
- reasoning service calls the model with a fixed schema
- model output returns hypotheses, evidence links, and action proposals
- policy engine decides whether any proposal may execute

Important boundary:

- the LLM never gets direct infrastructure credentials
- the LLM proposes actions
- the policy and executor layers decide what really happens

## Practical First Integration Path

If you want a realistic MVP, wire integrations in this order:

1. Alertmanager webhook
2. Slack notification
3. GitHub recent-commit lookup
4. tracing summary
5. Kubernetes restart action
6. rollout rollback

This order gives you a usable demo early without taking unsafe shortcuts.
