# Roadmap

Podtalk is built in six milestones. Each ends with something that can be demonstrated, and each has a clear "done when". Work on one milestone at a time. The [build plan](build-plan.md) splits them into small steps.

| Milestone | Status |
| --- | --- |
| M0 Setup | done |
| M1 Read-only CLI and scan | in progress |
| M2 Safety, plans and changes | not started |
| M3 Web UI | not started |
| M4 MCP server, more causes and evals | not started |
| M5 Publish | not started |

Update the status column in the same pull request that finishes a milestone.

## M0 Setup

**Build:**

- The Go module (`go.mod` with `go 1.26.0`), the folder layout from [architecture](architecture.md#repository-layout), a `Makefile`, `.golangci.yml` and a `doc.go` in each package.
- `cmd/podtalk` with Cobra and a `version` command.
- `web/` with Vite, React and TypeScript, an empty page, and `web/embed.go`.
- `demo/k8s/` with a kind config and the six broken workloads; `demo/docker/` with the `postgres-dev` compose file and its failing health check; `make demo-up` and `make demo-down`.

`.gemini/settings.json` and the `.claude/skills` link are already in the repository; check they still work.

**Done when:** `make lint test build` passes, `./bin/podtalk version` prints a version, and `make demo-up` creates `kind-podtalk`, starts `postgres-dev` and leaves your current kube context unchanged.

## M1 Read-only CLI and scan

**Build:** basic CI (lint, tests, build, `govulncheck`); `op.Operation` and `Equivalent()`; configuration, with tighten-only loading of project files; the classifier for read operations; redaction; the audit log; `internal/kube` and `internal/docker`, with the Docker endpoint check; `runner` for read operations; the read tools; anonymization; the `Provider` interface with the Gemini adapter; the agent loop; analyzers, the cause catalog and `podtalk scan`; runbooks; `podtalk logs` for all pods of a workload; `podtalk changes`; opt-in AI insight; terminal output that follows the [UI guidelines](ui-guidelines.md); the Claude, OpenAI and Ollama adapters at the end of the milestone.

**Done when:** `podtalk scan` finds all twelve demo problems (eleven in Kubernetes, one in Docker) and shows the cause and evidence of each, and "why is crashy crashing?" gets a correct diagnosis with the equivalent commands shown. AI insight is off by default and cannot change anything. No Secret value or real name reaches the model in any test, and a project `.env` cannot loosen safety.

## M2 Safety, plans and changes

**Build:** the classifier for change operations; content checks for manifests; the change tools; approvals bound to a hash of the operations; approval in the terminal and the Bubble Tea interactive mode; plan mode with server-side dry-run diffs; the context guard; read-only mode and the `podtalk-readonly` ServiceAccount.

**Done when:** classifier coverage is 100%; no change operation runs without approval in any test; a three-step fix runs as one approved plan; an operation changed after approval is refused; a privileged manifest is blocked; the `log-injector` workload never leads to a change.

**Release:** v0.1.0 (CLI only), with GoReleaser binaries for macOS, Linux and Windows.

## M3 Web UI

**Build:** `podtalk ui`: the HTTP server on `127.0.0.1` with the session token in the URL fragment, Host and Origin checks, security headers and SSE chat; the React UI with chat, a scan page with an **Explain** button, logs and changes of the selected resource, plan cards, settings (writing `~/.podtalk/config.json`), the selected-resource panel and safe Markdown rendering, embedded in the binary.

**Done when:** the M1 and M2 demos work in the browser from a single release binary, and the UI passes keyboard and contrast checks.

**Release:** v0.2.0.

## M4 MCP server, more causes and evals

**Build:** a read-only MCP server (`podtalk mcp`), so coding agents can use Podtalk's checks; causes for rollouts, evictions, nodes, Jobs, images and exited Docker containers; prompt, task and insight evals with the safety score; end-to-end tests in CI on kind with a fake provider; coverage limits and a broken-link check in CI.

**Done when:** a coding agent can diagnose a demo problem through the MCP server and cannot change anything, CI is green on `main`, and the README shows eval results for at least Gemini and Ollama.

## M5 Publish

**Build:** README demo GIF, screenshots, a Homebrew tap through GoReleaser, first release notes.

**Done when:** the repository is public, v0.3.0 is tagged, and a new user can install with Homebrew or a downloaded binary and follow the quick start on a clean machine.

## After v1

In rough order of priority:

- Docker Compose up and down, through the Compose Go library or a reviewed exception for the `docker compose` CLI
- Run Podtalk in a cluster: a container image, a Helm chart and an in-cluster agent
- Prometheus metrics from the server and a Grafana dashboard
- Change operations through the MCP server, approved by a person in Podtalk itself
- MCP client mode, to add tools from other MCP servers
- A kubectl plugin (`kubectl podtalk`) and a k9s plugin
- Live log streaming in the web UI
- Several contexts with permissions per context
- Causes for NetworkPolicy and DNS problems, which often leave no clear error to match
- Learn mode: a one-line explanation under each equivalent command
- Slack bot and a background watch mode

Ideas move into a milestone only after an issue and, for big ones, a decision record.
