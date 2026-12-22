# 0010. Serve a React UI embedded in the binary, with no separate API or web server

- **Status:** Accepted
- **Date:** 2026-12-21

## Context

Podtalk needs a web UI that is friendly to newcomers. Podtalk is a single-user local tool with no database and no server-side rendering needs.

## Decision

The web UI is a React and TypeScript single-page app built with Vite into `web/dist`. `web/embed.go` embeds it with `go:embed`, and `podtalk ui` serves it and the API from one Go `net/http` server on `127.0.0.1`. The API uses the standard library router, server-sent events for chat, a session token in the URL fragment, and Host and Origin checks. In development, the Vite dev server proxies `/api` to the Go server.

## Alternatives considered

- A separate API server and web server (for example Next.js): extra processes and ports for a local single-user tool, and impossible to ship inside one binary.
- A terminal-only product: simpler, but the web UI is a large part of what makes Podtalk friendly to newcomers.
- Server-rendered HTML from Go templates (with htmx): no Node.js at all, but a richer chat and plan UI is easier in React.

## Consequences

One process, one origin and one port. The browser holds the token; no other server does. Contributors need Node.js only when working on the UI. A binary built with `go install` has no built UI and shows a placeholder page; release binaries include it.
