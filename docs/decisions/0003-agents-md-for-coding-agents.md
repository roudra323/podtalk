# 0003. One AGENTS.md and shared skills for every coding agent

- **Status:** Accepted
- **Date:** 2026-12-17

## Context

Contributors use different coding agents: Codex, Gemini CLI, Claude Code, Cursor, Copilot and others. Each reads instructions from a different place by default, and keeping several copies in sync fails quickly.

## Decision

- `AGENTS.md` at the root is the single source of agent instructions.
- Shared skills live in `.agents/skills/<name>/SKILL.md`, which Codex, Gemini CLI, Cursor, Copilot and most other agents read.
- Gemini CLI is pointed at `AGENTS.md` by `.gemini/settings.json`.
- Claude Code reads `AGENTS.md` when no `CLAUDE.md` exists, and loads skills only from `.claude/skills/`, so `.claude/skills` is a committed symlink to `.agents/skills`; `scripts/link-agent-skills.sh` recreates it where symlinks were not checked out. We do not add a `CLAUDE.md`; contributors on older Claude Code versions can create a local one whose first line is `@AGENTS.md`.

## Alternatives considered

- One file per agent (`CLAUDE.md`, `GEMINI.md`, `.cursorrules`): copies drift apart.
- Symlinking `CLAUDE.md` to `AGENTS.md`: becomes a plain text file on Windows checkouts.

## Consequences

One place to update rules. The symlink needs `git config core.symlinks true` and Developer Mode on Windows.
