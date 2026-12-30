# Architecture decision records

Each file records one significant decision: the context, the choice, and its consequences. Records are never edited to change their meaning; a new record supersedes an old one and both link to each other.

Write a new record when a change affects the safety model, the CLI or the local API, the package structure, a core dependency, or anything a future contributor would ask "why is it like this?" about. Copy [the template](0000-template.md) and take the next number.

| # | Decision | Status |
| --- | --- | --- |
| [0001](0001-record-architecture-decisions.md) | Record architecture decisions | Accepted |
| [0002](0002-code-decides-what-runs.md) | Code, not the model, decides what may run | Accepted |
| [0003](0003-agents-md-for-coding-agents.md) | One AGENTS.md and shared skills for every coding agent | Accepted |
| [0004](0004-mit-license.md) | License the project under MIT | Accepted |
| [0005](0005-check-manifest-content.md) | Check manifest content before approval | Accepted |
| [0006](0006-project-files-can-only-tighten-safety.md) | Project files can only tighten safety | Superseded by 0013 |
| [0007](0007-go-single-binary.md) | Build Podtalk as a single Go binary | Accepted |
| [0008](0008-own-agent-loop-with-official-sdks.md) | Write our own agent loop on the official model SDKs | Accepted |
| [0009](0009-call-kubernetes-and-docker-apis.md) | Call the Kubernetes and Docker APIs instead of running kubectl and docker | Accepted |
| [0010](0010-react-ui-embedded-in-the-binary.md) | Serve a React UI embedded in the binary | Accepted |
| [0011](0011-causes-need-evidence.md) | Every cause needs evidence, and AI insight is optional | Accepted |
| [0012](0012-read-only-mcp-server.md) | Offer a read-only MCP server to coding agents | Accepted |
| [0013](0013-project-files-cannot-choose-the-model.md) | Project files cannot choose the model or hold the keys | Accepted |
| [0014](0014-what-counts-as-a-safe-read.md) | What counts as a safe read | Accepted |
