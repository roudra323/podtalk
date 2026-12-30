<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/brand/podtalk-logo-dark.svg">
    <img src="assets/brand/podtalk-logo.svg" alt="Podtalk" width="320">
  </picture>
</p>

<p align="center">
  Talk to your Kubernetes cluster and Docker in plain English.<br>
  Podtalk works out what to do, shows you the equivalent <code>kubectl</code> or <code>docker</code> command, does it safely, and explains the result.
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue.svg"></a>
  <img alt="Status: early development" src="https://img.shields.io/badge/status-early%20development-orange.svg">
  <img alt="Written in Go" src="https://img.shields.io/badge/go-1.26%2B-00ADD8.svg">
</p>

> **Status: early development.** Podtalk is being built in the open. The features below describe the v1 goal; see the [roadmap](docs/roadmap.md) for what works today.

## What it does

```text
$ podtalk "why is memory-hog crashing?"
◆ kind-podtalk / demo   gemini-3.8-flash   names hidden   changes need approval

✓ kubectl describe pod memory-hog-58d4b-w7tnc -n demo                                                0.4s
✓ kubectl logs memory-hog-58d4b-w7tnc -n demo --container=memory-hog --previous=true --tail=100      0.3s
  rule matched: oom-killed   runbook: runbooks/oom-killed.md

● CRITICAL  deployment/memory-hog  OOMKilled · 6 restarts · 1 of 1 pods
The container is killed for using too much memory (exit code 137).
Its limit is 32Mi. Fix: raise the memory limit to 128Mi.

Next   podtalk "fix memory-hog"
```

- **Ask in plain English.** "What's running in demo?", "Which containers use the most memory?", "Why is checkout failing?"
- **Learn the real commands.** Podtalk talks to the Kubernetes and Docker APIs directly, and shows the equivalent `kubectl` or `docker` command for everything it does, so you learn the syntax as you go.
- **Find problems without AI.** `podtalk scan` runs rule-based checks for CrashLoopBackOff, ImagePullBackOff, OOMKilled, Pending pods, services with no endpoints, missing configuration, failing probes and unhealthy containers. It names the cause, shows the evidence, and says how sure it is.
- **AI insight when you want it.** Turn on `--insight` and the model investigates what the rules could not explain, with read-only checks you can follow live.
- **See what changed.** `podtalk changes` compares a broken workload with its previous version, and `podtalk logs` puts the logs of all its pods together.
- **Fix with one approval.** A fix with several steps becomes one plan with a dry-run diff. Nothing changes until you approve it.
- **Use the model you want.** Gemini (default, free tier), Claude, OpenAI, or a local model through Ollama.
- **One binary, three ways to use it.** One-shot commands for scripts, an interactive terminal mode, and a web UI (`podtalk ui`) built into the same binary. In the web UI, click a pod and ask "why is this broken?".
- **Works with your coding agent.** `podtalk mcp` gives Claude Code, Cursor and others Podtalk's checks, read-only.

## Safety first

Podtalk changes real things, so safety is decided by code, never by the model:

| Class | Examples (as `kubectl` / `docker`) | What happens |
| --- | --- | --- |
| Read | `kubectl get`, `describe`, `logs`; `docker ps`, `logs`, `stats` | Runs at once |
| Change | `kubectl scale`, `apply`, `rollout restart`; `docker stop`, `container prune` | Waits for your approval, with a preview |
| Blocked | `kubectl exec`, reading Secret values, `docker run`, privileged or host-mounting manifests | Refused |

There is no shell and no command string anywhere. Secrets are redacted, real names can be hidden from the model, every operation is written to an audit log, clusters other than local ones are read-only unless you allow them, and a cloned repository's config can only make Podtalk stricter. Read the full [safety model](docs/safety-model.md).

## Install

Podtalk is not released yet. From v0.1.0 (milestone M2) you will be able to download a binary for macOS, Linux and Windows, and from v0.3.0 (milestone M5) to install it with Homebrew:

```sh
brew install --cask roudra323/tap/podtalk   # once released
```

Until then, build from source.

## Build from source

Today you can build the binary and start the demo. The other commands arrive with the milestones in the [roadmap](docs/roadmap.md).

**You need:** Go 1.26 or later (1.27 recommended), Node.js 24 or later with pnpm (only to build the web UI), Docker, [kind](https://kind.sigs.k8s.io/), `kubectl` (for the demo scripts), `make`, and either a Gemini API key or [Ollama](https://ollama.com/).

```sh
git clone https://github.com/roudra323/podtalk.git
cd podtalk
mkdir -p ~/.podtalk
cp -n .env.example ~/.podtalk/.env   # then set GEMINI_API_KEY in it, or PODTALK_PROVIDER=ollama
chmod 600 ~/.podtalk/.env            # readable only by you
make build                    # builds the web UI and ./bin/podtalk
make demo-up                  # creates the kind-podtalk cluster and broken demo workloads
./bin/podtalk scan
./bin/podtalk "why is bad-image failing?"
./bin/podtalk ui              # prints the address of the web UI
```

## Usage

```sh
podtalk "show failing pods"          # ask a question
podtalk "fix memory-hog"             # get a plan, approve it, watch it run
podtalk scan                         # rule-based health check
podtalk scan --json                  # machine-readable output; exit code 1 if anything is critical
podtalk scan --insight               # let the model investigate critical findings
podtalk logs deployment/checkout     # recent logs of all its pods
podtalk changes deployment/checkout  # what changed since the previous version
podtalk ui                           # the web UI on 127.0.0.1
podtalk mcp                          # read-only MCP server for coding agents
podtalk                              # interactive terminal mode
```

Common flags: `--context`, `--namespace` (`-n`), `--provider`, `--model`, `--read-only`, `--json`, `--no-color`, `--verbose`. See [configuration](docs/configuration.md).

## How it is built

A single Go binary: Cobra for the CLI, Bubble Tea for the interactive mode, `client-go` and the Docker Engine client for the APIs, the official Gemini, Claude and OpenAI Go SDKs with Podtalk's own agent loop, and a React + TypeScript UI built with Vite and embedded in the binary. See [architecture](docs/architecture.md).

## Documentation

- [Architecture](docs/architecture.md): how the pieces fit together
- [Safety model](docs/safety-model.md): what runs, what waits, what is refused
- [Configuration](docs/configuration.md): model providers, environment variables, config file
- [Coding standards](docs/coding-standards.md): rules every contributor follows
- [Adding a tool](docs/adding-a-tool.md) and [evals](docs/evals.md)
- [UI guidelines](docs/ui-guidelines.md) and [roadmap](docs/roadmap.md)
- [Build plan](docs/build-plan.md): the steps from here to v1, in order
- [Runbooks](runbooks/README.md) and [architecture decisions](docs/decisions/README.md)

## Contributing

Contributions are welcome, from humans and from coding agents working for them. Start with [CONTRIBUTING.md](CONTRIBUTING.md). Agents read [AGENTS.md](AGENTS.md).

Please follow the [Code of Conduct](CODE_OF_CONDUCT.md). To report a security problem, see [SECURITY.md](SECURITY.md); do not open a public issue.

## License

[MIT](LICENSE). Podtalk is an independent project and is not affiliated with Docker, Inc., the Cloud Native Computing Foundation or the Kubernetes project.
