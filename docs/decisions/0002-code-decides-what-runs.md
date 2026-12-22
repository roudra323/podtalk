# 0002. Code, not the model, decides what may run

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

Models make mistakes and can be manipulated by text in logs or resources (prompt injection). A tool that changes clusters needs guarantees that do not depend on the model behaving.

## Decision

A classifier in code labels every API operation `read`, `change` or `blocked`; anything unknown is blocked. Reads run, changes need explicit user approval with a preview, blocked operations never run. There is no user-facing way to skip approval, and change operations are refused when no person can approve them. Plans with several steps get one approval and stop at the first failure.

## Alternatives considered

- Ask the model to judge safety: not reliable.
- Approve everything automatically in local clusters: convenient, but teaches users to trust the model blindly.

## Consequences

Every new operation needs a classifier entry and tests. Some legitimate operations (`exec`, `port-forward`) are unavailable in v1. Users click Approve more often; plans keep that to once per fix.
