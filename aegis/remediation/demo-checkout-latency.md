# Aegis Remediation Draft

```json
{
  "incident": {
    "ID": "demo-checkout-latency",
    "Service": "checkout-api",
    "Environment": "production",
    "Severity": "critical",
    "Summary": "Checkout latency spiked after a recent deploy; database spans dominate the slow traces.",
    "Source": "demo",
    "Labels": {
      "environment": "production",
      "service": "checkout-api",
      "severity": "critical"
    },
    "StartedAt": "2026-04-27T14:36:11.19832+09:00"
  },
  "analysis": {
    "Summary": "Investigated checkout-api in production and generated a fallback analysis without an external reasoning service.",
    "Hypotheses": [
      {
        "Title": "Recent change may have introduced a slow dependency path or query regression",
        "Confidence": 0.64,
        "Evidence": [
          "dominant trace operations: POST /checkout, db.query.orders",
          "top errors: timeout while calling dependency",
          "candidate files: services/checkout-api/handler.go"
        ]
      }
    ],
    "RecommendedActions": [
      {
        "Type": "pause_canary",
        "Description": "Pause the active canary while developers inspect the suspected regression",
        "Risk": "low"
      }
    ],
    "Unknowns": [
      "external reasoning service not reachable",
      "primary reasoning failed: Post \"http://localhost:8090/v1/chat/completions\": dial tcp [::1]:8090: connect: connection refused"
    ]
  },
  "candidate_files": [
    "services/checkout-api/handler.go"
  ]
}
```
