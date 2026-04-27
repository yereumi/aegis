# Use Cases

## 1. Database Bottleneck Investigation

This is the primary reference use case for the first versions of Aegis.

### Scenario

- traffic increases or a code change lands
- request latency rises
- database query latency becomes the dominant bottleneck
- Prometheus fires a latency or error-rate alert

### Desired Aegis behavior

1. receive the alert from Alertmanager
2. identify the affected service and endpoint
3. inspect recent deploys, commits, and pull requests
4. inspect trace data to find the slow operation path
5. inspect logs or query summaries to identify repeated or slow SQL activity
6. map the slow path to likely code files and functions
7. ask the LLM for a bounded analysis
8. decide whether a simple automatic recovery is safe
9. if not, produce developer-facing remediation suggestions
10. notify the responsible developer or team

### Example output

- `Likely issue`
  - N+1 query introduced in `OrderSummaryHandler`
- `Evidence`
  - p95 latency rose from 180ms to 1.9s after deploy
  - `db.query.orders` spans dominate slow traces
  - request path `POST /checkout` calls a looped query per line item
  - recent PR modified `services/checkout/summary.go`
- `Suggested fixes`
  - preload related records in a single query
  - batch line-item lookups
  - add or verify index on `orders(user_id, created_at)`
  - temporarily roll back the recent deploy if incident severity increases

### Decision example

- `Auto-recovery`
  - restart a saturated worker or pause a canary if the policy marks it low-risk
- `Ask developer`
  - propose query batching or index changes because code or schema decisions need human review

## 2. Who to Notify

The first notification targets should be:

- Slack channel for the owning team
- GitHub issue in the affected repo
- optional direct mention of recent PR author or code owner

## 3. What Not to Do Yet

The system should not, in early versions:

- auto-merge a code fix
- push code directly to production
- mutate databases automatically
- operate without bounded evidence
