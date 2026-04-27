# Distribution

## Goal

Make Aegis easy to try locally and easy to deploy in self-hosted environments.

## Installation Modes

### 1. Developer CLI via Homebrew

Target install command:

```bash
brew install aegisops/tap/aegis
```

The CLI should support:

- validating config
- sending test alerts
- inspecting incident summaries
- registering GitHub and LLM credentials
- running local demo mode

Suggested command surface:

- `aegis doctor`
- `aegis config init`
- `aegis serve`
- `aegis demo trigger`

### 2. Self-hosted service

The control plane should also run as containers:

- `aegis-api`
- `aegis-worker`
- `aegis-reasoning`

## Homebrew Strategy

To support Homebrew well:

- ship a single static Go binary for the CLI and API
- keep runtime config external
- avoid requiring local Python for basic CLI flows
- publish GitHub releases with checksums

Practical release path:

1. build darwin and linux binaries in CI
2. attach tarballs to GitHub releases
3. publish a tap repo with a formula referencing those assets
4. add `brew test` coverage for a basic command such as `aegis doctor`

## Packaging Split

Recommended split:

- Go binary:
  - CLI
  - API
  - worker entrypoints
  - config loading
  - adapters and policy engine
- Python service:
  - LLM reasoning service only

This keeps Homebrew installation simple while allowing the LLM side to evolve independently in container deployments.

## Credentials and Config

Expected local config inputs:

- GitHub token
- LLM API key or base URL
- Slack webhook or bot token
- tracing backend URL
- optional Kubernetes context

These should come from:

- environment variables first
- config file second

## First Release Recommendation

For the first public release, keep Homebrew support limited to:

- local CLI
- config bootstrap
- demo alert flow
- local investigation report rendering

Do not block the first release on fully packaging the reasoning service into Homebrew. Container-first is acceptable for the LLM side.
