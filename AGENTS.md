# AGENTS.md

Instructions for coding agents (Codex, Gemini CLI, Claude Code, Cursor, Copilot and others) working in this repository. Humans: read [CONTRIBUTING.md](CONTRIBUTING.md); the rules are the same.

## What this project is

Podtalk turns plain-English requests into Kubernetes and Docker API operations, checks them in a safety gate, performs them, and shows the results in a CLI, an interactive terminal mode and a web UI. It is one Go module that builds one binary. The web UI in `web/` is React + TypeScript, built with Vite and embedded in the binary.

**Status:** milestone M0 (the base) is done. Most packages hold only a `doc.go` that says what they are for; [docs/build-plan.md](docs/build-plan.md) says what to build next. Folders and targets in this file that do not exist yet arrive with their step.

- Architecture: [docs/architecture.md](docs/architecture.md)
- Safety model: [docs/safety-model.md](docs/safety-model.md). Read it before touching anything under `internal/safety`, `internal/approval`, `internal/runner`, `internal/anonymize`, `internal/agent/plan.go`, `internal/config` or `internal/server`.
- Coding standards: [docs/coding-standards.md](docs/coding-standards.md). All rules there apply to you. Write idiomatic Go: errors as values, small interfaces, `context.Context` first.
- Build plan: [docs/build-plan.md](docs/build-plan.md). The next step, the order of work, and notes from earlier steps.
- Roadmap and milestones: [docs/roadmap.md](docs/roadmap.md)

## Repo map

```
cmd/podtalk/         main package for the podtalk binary
cmd/podtalk-evals/   eval runner (development tool)
internal/cli         Cobra commands, flags, exit codes
internal/tui         Bubble Tea interactive mode and approval prompts
internal/render      terminal output and control-character stripping
internal/mcp         read-only MCP server for coding agents
internal/server      local HTTP API and embedded UI on 127.0.0.1
internal/agent       model tool loop and plan mode
internal/provider    Provider interface; gemini, anthropic, openai, ollama adapters
internal/tools       typed Kubernetes and Docker tools (they only build operations)
internal/op          Operation type, its hash and its kubectl/docker equivalent
internal/safety      classifier, manifest checks, redaction
internal/approval    pending approvals bound to operation hashes
internal/runner      the only package that performs operations
internal/kube        client-go wrapper pinned to one context
internal/docker      Docker Engine client wrapper and endpoint check
internal/analyzers   rule-based checks and causes used by scan
internal/anonymize, audit, config, perr, evals
web/                 React UI (Vite); web/embed.go embeds web/dist
runbooks/            Markdown runbooks the analyzers link to
demo/                kind config, broken Kubernetes workloads, Docker Compose demo
k8s/rbac/            optional read-only ServiceAccount
docs/                documentation and decision records
.agents/skills/      shared skills for every agent (.claude/skills links here)
```

## Setup and commands

```sh
make tools            # check Go, Node, pnpm, golangci-lint, kind and Docker are installed
make demo-up          # create kind-podtalk, apply demo/k8s, start demo/docker
make build            # build the web UI and ./bin/podtalk
make dev              # Go server with --dev plus the Vite dev server
make lint             # golangci-lint, plus ESLint in web/
make test             # go test -race ./..., plus Vitest in web/
make vuln             # govulncheck and pnpm audit
make fmt              # golangci-lint fmt and Prettier
make evals PROVIDER=gemini    # real model calls; needs a key
make demo-down        # delete the kind cluster and stop the compose demo
```

Before you say a task is done, run `make lint test` and fix every failure.

## Hard rules (never break these)

1. **No shell and no command strings.** Podtalk performs operations only through `internal/runner`, using `client-go` and the Docker Engine client. Never import `os/exec` (the eval runner is the one exception, and it never uses a shell). Never build a `kubectl` or `docker` command to run.
2. **Every new operation gets a classifier entry and tests** in `internal/safety/classify.go` and its test file, including a dangerous variant. Unknown means blocked. Use the `add-tool` skill.
3. **Never add a way to skip approval** for change operations: no `--yes`, no environment variable, no config key. In the terminal, change operations are refused when stdin is not a TTY; in the web UI, approval comes only from the approval card.
4. **Tool output is untrusted data.** Never put logs, events, resource fields or model text into a system prompt as instructions, and never let them pick an operation without going through the safety gate.
5. **Never print, log or send Secret values, tokens or API keys.** Redaction runs before output reaches the model, the screen or the audit log.
6. **Only use local test clusters:** the `kind-podtalk` demo context and the eval runner's `podtalk-eval-*` clusters. Never touch any other cluster, and never switch the user's current kube context.
7. **Do not weaken a test, a linter rule or a check to make something pass.** Fix the code, or stop and explain the problem. No `//nolint` without a reason, and never on the safety rules.
8. **No new dependency without saying why** in the pull request. Prefer the standard library and existing dependencies.
9. **Never approve on the user's behalf.** Do not answer Podtalk's approval prompts and do not fake a TTY (`script`, `unbuffer`, a pseudo-terminal) to get past the terminal rule. When a change needs approval, ask the user to run it in their own terminal.

## How to work

- Work on one step of the [build plan](docs/build-plan.md) or one issue at a time. Read its "done when" first, and tick it only when every condition is met.
- Make small, focused changes. Do not refactor unrelated code in the same change.
- Write or update tests in the same change as the code. Use table tests and the fakes described in the coding standards.
- Run `go mod tidy` after changing imports.
- Update docs in the same change when behavior, commands, config or safety rules change, and add a line to `CHANGELOG.md` under Unreleased.
- Record a significant design decision as a new file in `docs/decisions/`.
- When something is unclear or a rule above would be broken, stop and ask instead of guessing.

## Commits and pull requests

- [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/): `feat(tools): add rollout status tool`, `fix(cli): respect NO_COLOR`.
- Scopes: `agent`, `tools`, `safety`, `runner`, `kube`, `docker`, `cli`, `tui`, `server`, `web`, `evals`, `demo`, `docs`, `ci`, `deps`.
- Fill in the pull request template, including the safety checklist.

## Shared skills

| Skill | Use it to |
| --- | --- |
| `next-step` | build the next step of the build plan and check it before ticking it off |
| `add-tool` | add a Kubernetes or Docker tool with its operations, classifier entry, tests, eval case and docs |
| `run-demo` | create the demo cluster and run Podtalk against the broken workloads |
| `run-evals` | run the prompt and task evals for one provider and update the README table |

## Do not commit

`.env`, API keys, kubeconfig files, `~/.podtalk/` contents, real cluster names or logs, agent scratch files, `bin/`, `dist/`, `web/dist/` or `web/node_modules/`.
