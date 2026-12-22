# 0012. Offer a read-only MCP server to coding agents

- **Status:** Accepted
- **Date:** 2026-12-22

## Context

Many developers already work inside a coding agent such as Claude Code or Cursor. These agents can use other programs through the Model Context Protocol (MCP). Without Podtalk they run `kubectl` and `docker` directly, with no classifier, no redaction and no list of tested causes.

Podtalk's approval must come from a person. Over MCP, the program on the other side is a model, and Podtalk cannot tell whether a person saw a request.

## Decision

`podtalk mcp` starts an MCP server that offers the read tools and `scan`. It offers no change tool, whatever the settings say.

It talks over stdin and stdout only, so it opens no network port and needs no token. Every call goes through the same classifier, runner, redaction, anonymization setting and audit log as the rest of Podtalk. It lives in `internal/mcp`, a front end like `cli` and `server`, and uses the official MCP Go SDK.

## Alternatives considered

- Offer change tools and trust the agent to ask the user: Podtalk could no longer promise that a person approved each change.
- An HTTP server: useful for remote agents, but it adds a port and sign-in to protect, and local agents do not need it.
- No MCP server: simpler, but Podtalk's checks would not reach developers who work in a coding agent.

## Consequences

Coding agents get structured findings instead of raw output. To fix something, the user runs Podtalk in the terminal or the web UI and approves it there. Changes through MCP need a new decision about how a person approves them in Podtalk itself.
