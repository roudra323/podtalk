# 0001. Record architecture decisions

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

Podtalk will be built by several people and by coding agents over time. Without a record, the reasons behind the safety model and the structure get lost, and they get undone by accident.

## Decision

We keep short architecture decision records in `docs/decisions/`, one decision per file, numbered in order, using the template.

## Alternatives considered

- Decisions only in pull request descriptions: hard to find later.
- A single design document: becomes long and out of date.

## Consequences

Significant changes need a record in the same pull request. Agents are told about this in `AGENTS.md`.
