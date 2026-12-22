# 0007. Build Podtalk as a single Go binary

- **Status:** Accepted
- **Date:** 2026-12-21

## Context

Podtalk is a tool people run on their own machine. It should be easy to install and should not need a language runtime. Kubernetes and Docker are written in Go, their official client libraries are Go, and the tools Kubernetes users already trust (kubectl, kind, k9s, K8sGPT, kubectl-ai) are Go programs.

## Decision

Podtalk is one Go module that builds one binary, `podtalk`. The same binary is the CLI (Cobra), the interactive terminal UI (Bubble Tea v2) and the local web server, which serves a React UI embedded with `go:embed` (see [0010](0010-react-ui-embedded-in-the-binary.md)). Go 1.27 is the reference version and `go.mod` says `go 1.26.0`, so both supported Go releases build it. All packages live under `internal/`. Releases are built with GoReleaser for macOS, Linux and Windows, with a Homebrew tap.

## Alternatives considered

- TypeScript: one language for the UI and the backend, but users would need Node.js, and it could not use the Kubernetes and Docker Go libraries.
- Rust: a single binary too, but a smaller Kubernetes ecosystem and a steeper learning curve for contributors.

## Consequences

Users install one file. Contributors need Go, and Node.js only to build the web UI. The agent loop and provider adapters are written by us ([0008](0008-own-agent-loop-with-official-sdks.md)). The web UI is a separate TypeScript project in `web/` with its own lint and tests.
