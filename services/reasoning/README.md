# Reasoning Service

This directory is reserved for the LLM-facing reasoning service.

Initial responsibilities:

- accept a bounded incident context payload
- produce structured hypotheses and remediation proposals
- keep prompt and schema iteration isolated from the Go control plane
- support offline evaluation of prompts and incident cases

The service is intentionally split from the control plane so the operational core stays conservative while reasoning logic can evolve faster.
